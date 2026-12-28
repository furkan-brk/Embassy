// The peer API other nodes call: checks the sender, signature, nonce and
// size.

package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// Registry is the on-chain node lookup the server trusts (EmbassyRegistry v2;
// *chain.EmbassyNodeReader satisfies it).
type Registry interface {
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
	FrozenFinalized(ctx context.Context, node common.Address) (bool, error)
}

// Server defaults (plan §6.4, NFR-P5, NFR-X8).
const (
	DefaultRatePerSec        = 20
	DefaultMaxConcurrent     = 32
	DefaultMaxBody           = 2 << 20 // 2 MiB (SDD §3.3)
	DefaultMaxAuthFailures   = 5
	DefaultAuthFailureWindow = 10 * time.Minute
	DefaultAuthBlockDuration = 15 * time.Minute
	registryCacheTTL         = time.Minute
)

// ServerConfig wires the /peer/v1 server.
type ServerConfig struct {
	DB                *gorm.DB
	Registry          Registry
	API               embassyports.IPeerAPI
	Self              common.Address
	RatePerSec        int           // per peer; burst = rate
	MaxConcurrent     int           // bounded worker pool; a full pool answers 503
	MaxBody           int64
	MaxAuthFailures   int           // failed peer auth attempts before lockout (default 5, NFR-X8)
	AuthFailureWindow time.Duration // sliding window for failed attempts (default 10m, NFR-X8)
	AuthBlockDuration time.Duration // lockout duration after reaching limit (default 15m, NFR-X8)
	OnAuthFailure     func(ctx context.Context, actor, code, reason string, blockedUntil time.Time)
	Now               func() time.Time
	// ScopeList answers GET /peer/v1/links/{from}/{to}/scope?hash=… (UC-19:
	// the counterparty fetches the tool list behind an on-chain scope hash
	// instead of typing it). It returns the list stored under hash for the
	// link from → to, ok=false when unknown. Nil = route not served.
	LinkCatalog   func(context.Context, common.Address) ([]string, bool)
	ScopeDocument func(context.Context, string, string, string) json.RawMessage
	ScopeList     func(ctx context.Context, from, to, hash string) ([]string, bool, error)
}

// Server is the node's /peer/v1 handler (F-FED-01). It authenticates every
// request — signature from a registered, active, unfrozen node, inside the
// clock window, with a fresh nonce — before the message reaches the API.
type Server struct {
	cfg  ServerConfig
	pool chan struct{}

	mu           sync.Mutex
	buckets      map[common.Address]*bucket
	reg          map[common.Address]regEntry
	authFailures map[string]*authFailureState
}

type authFailureState struct {
	attempts     []time.Time
	blockedUntil time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

type regEntry struct {
	ok  bool
	at  time.Time
	err error
}

// NewServer applies defaults.
func NewServer(cfg ServerConfig) *Server {
	if cfg.RatePerSec <= 0 {
		cfg.RatePerSec = DefaultRatePerSec
	}
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = DefaultMaxConcurrent
	}
	if cfg.MaxBody <= 0 {
		cfg.MaxBody = DefaultMaxBody
	}
	if cfg.MaxAuthFailures <= 0 {
		cfg.MaxAuthFailures = DefaultMaxAuthFailures
	}
	if cfg.AuthFailureWindow <= 0 {
		cfg.AuthFailureWindow = DefaultAuthFailureWindow
	}
	if cfg.AuthBlockDuration <= 0 {
		cfg.AuthBlockDuration = DefaultAuthBlockDuration
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Server{cfg: cfg, pool: make(chan struct{}, cfg.MaxConcurrent),
		buckets: map[common.Address]*bucket{}, reg: map[common.Address]regEntry{},
		authFailures: map[string]*authFailureState{}}
}

// Envelope is the POST /peer/v1/messages body.
type Envelope struct {
	MessageID string          `json:"message_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
}

// Peer API error codes (match the dashboard catalogue names).
const (
	CodeUnsigned    = "SIGNATURE_INVALID"
	CodeStale       = "PEER_CLOCK_SKEW"
	CodeReplay      = "PEER_REPLAY"
	CodeUntrusted   = "PEER_UNTRUSTED"
	CodePeerBlocked = "PEER_BLOCKED"
	CodeRateLimited = "RATE_LIMITED"
	CodeBusy        = "SERVICE_UNAVAILABLE"
	CodeTooLarge    = "PAYLOAD_TOO_LARGE"
	CodeBadRequest  = "BAD_REQUEST"
	CodeNotFound    = "NOT_FOUND"
	CodeInternal    = "INTERNAL"
	// CodeUnsupportedVersion: /peer/vN with N other than 1 (NFR-S5).
	CodeUnsupportedVersion = "UNSUPPORTED_VERSION"
	// CodeTermsMismatch: received agreement terms do not match the
	// finalized on-chain proposal (UC-08 E1); answered with 409.
	CodeTermsMismatch = "TERMS_MISMATCH"
)

// APIVersion is the peer API version this node speaks.
const APIVersion = "v1"

var reVersion = regexp.MustCompile(`^/peer/v[0-9]+(/|$)`)

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "error": msg})
}

// allow is a per-peer token bucket (rate = burst = RatePerSec).
func (s *Server) allow(node common.Address, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	rate := float64(s.cfg.RatePerSec)
	b, ok := s.buckets[node]
	if !ok {
		b = &bucket{tokens: rate, last: now}
		s.buckets[node] = b
	}
	b.tokens += now.Sub(b.last).Seconds() * rate
	if b.tokens > rate {
		b.tokens = rate
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// registered reports whether node is an active, unfrozen registry node
// (cached for a minute; a failed lookup is not cached).
func (s *Server) registered(ctx context.Context, node common.Address, now time.Time) (bool, error) {
	s.mu.Lock()
	e, ok := s.reg[node]
	s.mu.Unlock()
	if ok && now.Sub(e.at) < registryCacheTTL {
		return e.ok, nil
	}
	rec, err := s.cfg.Registry.Node(ctx, node)
	if err != nil {
		return false, err
	}
	frozen, err := s.cfg.Registry.FrozenFinalized(ctx, node)
	if err != nil {
		return false, err
	}
	okNode := rec.Active && rec.KeyVersion > 0 && !frozen
	s.mu.Lock()
	s.reg[node] = regEntry{ok: okNode, at: now}
	s.mu.Unlock()
	return okNode, nil
}

func peerClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func peerLockKeys(claimedNode, clientIP string, verifiedNode *common.Address) []string {
	var keys []string
	if common.IsHexAddress(claimedNode) {
		keys = append(keys, "peer:"+strings.ToLower(common.HexToAddress(claimedNode).Hex())+"|ip:"+clientIP)
	} else {
		keys = append(keys, "anon|ip:"+clientIP)
	}
	if verifiedNode != nil && *verifiedNode != (common.Address{}) {
		keys = append(keys, "node:"+strings.ToLower(verifiedNode.Hex()))
	}
	return keys
}

func (s *Server) isAuthBlocked(keys []string, now time.Time) (bool, int, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var maxUntil time.Time
	for _, k := range keys {
		st, ok := s.authFailures[k]
		if !ok {
			continue
		}
		if now.Before(st.blockedUntil) && st.blockedUntil.After(maxUntil) {
			maxUntil = st.blockedUntil
		}
	}
	if !maxUntil.IsZero() {
		sec := int(math.Ceil(maxUntil.Sub(now).Seconds()))
		if sec < 1 {
			sec = 1
		}
		return true, sec, maxUntil
	}
	return false, 0, time.Time{}
}

func (s *Server) recordAuthFailure(ctx context.Context, actor, code, reason string, keys []string, now time.Time) (bool, int, time.Time) {
	s.mu.Lock()
	cutoff := now.Add(-s.cfg.AuthFailureWindow)
	var blockedUntil time.Time
	for _, k := range keys {
		st, ok := s.authFailures[k]
		if !ok {
			st = &authFailureState{}
			s.authFailures[k] = st
		}
		kept := st.attempts[:0]
		for _, ts := range st.attempts {
			if !ts.Before(cutoff) {
				kept = append(kept, ts)
			}
		}
		st.attempts = append(kept, now)
		if len(st.attempts) >= s.cfg.MaxAuthFailures {
			until := now.Add(s.cfg.AuthBlockDuration)
			st.blockedUntil = until
			if until.After(blockedUntil) {
				blockedUntil = until
			}
		}
	}
	s.mu.Unlock()
	if s.cfg.OnAuthFailure != nil {
		s.cfg.OnAuthFailure(ctx, actor, code, reason, blockedUntil)
	}
	if !blockedUntil.IsZero() {
		sec := int(math.Ceil(blockedUntil.Sub(now).Seconds()))
		if sec < 1 {
			sec = 1
		}
		return true, sec, blockedUntil
	}
	return false, 0, time.Time{}
}

func (s *Server) clearAuthFailures(keys []string) {
	s.mu.Lock()
	for _, k := range keys {
		delete(s.authFailures, k)
	}
	s.mu.Unlock()
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/peer/v1/") {
		if reVersion.MatchString(path) {
			writeErr(w, http.StatusBadRequest, CodeUnsupportedVersion, "this node speaks peer API "+APIVersion)
			return
		}
		// Not a peer API path: 404 without revealing what exists.
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
		return
	}
	if path == "/peer/v1/health" && r.Method == http.MethodGet {
		// Unsigned liveness probe (RAD Table 60): node id and API version
		// only. Rate limited as one shared bucket so it cannot be used to
		// load the node.
		if !s.allow(common.Address{}, s.cfg.Now()) {
			w.Header().Set("Retry-After", "1")
			writeErr(w, http.StatusTooManyRequests, CodeRateLimited, "rate limit exceeded")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"nodeId": strings.ToLower(s.cfg.Self.Hex()), "apiVersion": APIVersion})
		return
	}
	select {
	case s.pool <- struct{}{}:
		defer func() { <-s.pool }()
	default:
		writeErr(w, http.StatusServiceUnavailable, CodeBusy, "peer API is busy; retry later")
		return
	}
	now := s.cfg.Now()
	clientIP := peerClientIP(r)
	claimedNode := strings.TrimSpace(r.Header.Get(HeaderNode))
	var preCheckKeys []string
	preCheckKeys = append(preCheckKeys, peerLockKeys(claimedNode, clientIP, nil)...)
	if common.IsHexAddress(claimedNode) {
		preCheckKeys = append(preCheckKeys, "node:"+strings.ToLower(common.HexToAddress(claimedNode).Hex()))
	}
	if blocked, retrySec, _ := s.isAuthBlocked(preCheckKeys, now); blocked {
		w.Header().Set("Retry-After", strconv.Itoa(retrySec))
		writeErr(w, http.StatusTooManyRequests, CodePeerBlocked, "peer temporarily blocked after repeated authentication failures")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, s.cfg.MaxBody+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, CodeBadRequest, "unreadable body")
		return
	}
	if int64(len(body)) > s.cfg.MaxBody {
		writeErr(w, http.StatusRequestEntityTooLarge, CodeTooLarge, "body too large")
		return
	}
	actor := claimedNode
	if actor == "" {
		actor = clientIP
	}
	v, err := Verify(r.Method, path, r.Header.Get, body, now)
	switch {
	case errors.Is(err, ErrStale):
		if blocked, retrySec, _ := s.recordAuthFailure(r.Context(), actor, CodeStale, err.Error(), peerLockKeys(claimedNode, clientIP, nil), now); blocked {
			w.Header().Set("Retry-After", strconv.Itoa(retrySec))
			writeErr(w, http.StatusTooManyRequests, CodePeerBlocked, "peer temporarily blocked after repeated authentication failures")
			return
		}
		writeErr(w, http.StatusUnauthorized, CodeStale, err.Error())
		return
	case err != nil:
		if blocked, retrySec, _ := s.recordAuthFailure(r.Context(), actor, CodeUnsigned, err.Error(), peerLockKeys(claimedNode, clientIP, nil), now); blocked {
			w.Header().Set("Retry-After", strconv.Itoa(retrySec))
			writeErr(w, http.StatusTooManyRequests, CodePeerBlocked, "peer temporarily blocked after repeated authentication failures")
			return
		}
		writeErr(w, http.StatusUnauthorized, CodeUnsigned, err.Error())
		return
	}
	verifiedKeys := peerLockKeys(claimedNode, clientIP, &v.Node)
	if !s.allow(v.Node, now) {
		w.Header().Set("Retry-After", "1")
		writeErr(w, http.StatusTooManyRequests, CodeRateLimited, "peer rate limit exceeded")
		return
	}
	ok, err := s.registered(r.Context(), v.Node, now)
	if err != nil {
		log.Printf("embassyfed: registry lookup for %s failed: %v", v.Node.Hex(), err)
		writeErr(w, http.StatusServiceUnavailable, CodeBusy, "registry unavailable")
		return
	}
	if !ok {
		if blocked, retrySec, _ := s.recordAuthFailure(r.Context(), strings.ToLower(v.Node.Hex()), CodeUntrusted, "sender is not an active registered node", verifiedKeys, now); blocked {
			w.Header().Set("Retry-After", strconv.Itoa(retrySec))
			writeErr(w, http.StatusTooManyRequests, CodePeerBlocked, "peer temporarily blocked after repeated authentication failures")
			return
		}
		writeErr(w, http.StatusForbidden, CodeUntrusted, "sender is not an active registered node")
		return
	}
	if err := UseNonce(r.Context(), s.cfg.DB, v.Node.Hex(), v.Nonce, now); err != nil {
		if errors.Is(err, ErrReplay) {
			if blocked, retrySec, _ := s.recordAuthFailure(r.Context(), strings.ToLower(v.Node.Hex()), CodeReplay, "nonce already used", verifiedKeys, now); blocked {
				w.Header().Set("Retry-After", strconv.Itoa(retrySec))
				writeErr(w, http.StatusTooManyRequests, CodePeerBlocked, "peer temporarily blocked after repeated authentication failures")
				return
			}
			writeErr(w, http.StatusConflict, CodeReplay, "nonce already used")
			return
		}
		writeErr(w, http.StatusInternalServerError, CodeInternal, "nonce store failed")
		return
	}
	s.clearAuthFailures(verifiedKeys)
	switch {
	case path == "/peer/v1/link-capabilities" && r.Method == http.MethodGet && s.cfg.LinkCatalog != nil:
		tools, ok := s.cfg.LinkCatalog(r.Context(), v.Node)
		if !ok {
			writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"node": s.cfg.Self.Hex(), "link_scope_v2": true, "tools": tools})
	case path == "/peer/v1/ping" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"node": s.cfg.Self.Hex(), "from": v.Node.Hex(), "ts": now.UnixMilli()})
	case path == "/peer/v1/messages" && r.Method == http.MethodPost:
		s.message(w, r.Context(), v.Node, body, now)
	case strings.HasPrefix(path, "/peer/v1/links/") && strings.HasSuffix(path, "/scope") && r.Method == http.MethodGet:
		s.scope(w, r, v.Node)
	default:
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
	}
}

func (s *Server) message(w http.ResponseWriter, ctx context.Context, from common.Address, body []byte, now time.Time) {
	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil || env.MessageID == "" || env.Kind == "" || len(env.MessageID) > 128 {
		writeErr(w, http.StatusBadRequest, CodeBadRequest, "message needs message_id and kind")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if prev, ok, err := seenMessage(ctx, s.cfg.DB, from.Hex(), env.MessageID); err != nil {
		writeErr(w, http.StatusInternalServerError, CodeInternal, "message store failed")
		return
	} else if ok {
		writeAck(w, prev) // same message id: same answer
		return
	}
	ack, err := s.cfg.API.HandlePeerMessage(ctx, embassyports.PeerMessage{FromNode: strings.ToLower(from.Hex()),
		MessageID: env.MessageID, Kind: env.Kind, Body: env.Body})
	if err != nil {
		log.Printf("embassyfed: %s from %s failed: %v", env.Kind, from.Hex(), err)
		writeErr(w, http.StatusInternalServerError, CodeInternal, "message could not be processed")
		return
	}
	ack.MessageID = env.MessageID
	raw, _ := json.Marshal(ack)
	stored, _, err := rememberMessage(ctx, s.cfg.DB, from.Hex(), env.MessageID, env.Kind, now, string(raw))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, CodeInternal, "message store failed")
		return
	}
	writeAck(w, stored)
}

// scope serves one link scope list to a party of that link. Every miss
// (not a party, unknown link or hash, malformed path) is the same 404.
func (s *Server) scope(w http.ResponseWriter, r *http.Request, caller common.Address) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/peer/v1/links/"), "/")
	hash := strings.TrimPrefix(strings.ToLower(r.URL.Query().Get("hash")), "0x")
	if s.cfg.ScopeList == nil || len(parts) != 3 || !common.IsHexAddress(parts[0]) || !common.IsHexAddress(parts[1]) || len(hash) != 64 {
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
		return
	}
	from, to := common.HexToAddress(parts[0]), common.HexToAddress(parts[1])
	if (caller != from && caller != to) || (s.cfg.Self != from && s.cfg.Self != to) {
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
		return
	}
	if s.cfg.ScopeDocument != nil {
		if doc := s.cfg.ScopeDocument(r.Context(), from.Hex(), to.Hex(), hash); doc != nil {
			w.Header().Set("Content-Type", "application/json")
			// Preserve canonical strings including ampersands in tool names.
			enc := json.NewEncoder(w)
			enc.SetEscapeHTML(false)
			_ = enc.Encode(map[string]any{"from": from.Hex(), "to": to.Hex(), "scope_hash": "0x" + hash, "terms": doc})
			return
		}
	}
	tools, ok, err := s.cfg.ScopeList(r.Context(), from.Hex(), to.Hex(), hash)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, CodeInternal, "scope store failed")
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"from": from.Hex(), "to": to.Hex(), "scope_hash": "0x" + hash, "tools": tools})
}

// writeAck answers a stored ACK; a TERMS_MISMATCH refusal is a 409 so the
// requester sees the mismatch in the HTTP status too (plan §6.4).
func writeAck(w http.ResponseWriter, raw string) {
	var ack embassyports.PeerAck
	if json.Unmarshal([]byte(raw), &ack) == nil && ack.Code == CodeTermsMismatch {
		w.WriteHeader(http.StatusConflict)
	}
	_, _ = io.WriteString(w, raw)
}
