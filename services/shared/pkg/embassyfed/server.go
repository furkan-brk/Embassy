package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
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

// Server defaults (plan §6.4, NFR-P5).
const (
	DefaultRatePerSec    = 20
	DefaultMaxConcurrent = 32
	DefaultMaxBody       = 1 << 20
	registryCacheTTL     = time.Minute
)

// ServerConfig wires the /peer/v1 server.
type ServerConfig struct {
	DB            *gorm.DB
	Registry      Registry
	API           embassyports.IPeerAPI
	Self          common.Address
	RatePerSec    int // per peer; burst = rate
	MaxConcurrent int // bounded worker pool; a full pool answers 503
	MaxBody       int64
	Now           func() time.Time
}

// Server is the node's /peer/v1 handler (F-FED-01). It authenticates every
// request — signature from a registered, active, unfrozen node, inside the
// clock window, with a fresh nonce — before the message reaches the API.
type Server struct {
	cfg  ServerConfig
	pool chan struct{}

	mu      sync.Mutex
	buckets map[common.Address]*bucket
	reg     map[common.Address]regEntry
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
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Server{cfg: cfg, pool: make(chan struct{}, cfg.MaxConcurrent),
		buckets: map[common.Address]*bucket{}, reg: map[common.Address]regEntry{}}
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
	CodeRateLimited = "RATE_LIMITED"
	CodeBusy        = "SERVICE_UNAVAILABLE"
	CodeTooLarge    = "PAYLOAD_TOO_LARGE"
	CodeBadRequest  = "BAD_REQUEST"
	CodeNotFound    = "NOT_FOUND"
	CodeInternal    = "INTERNAL"
)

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

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/peer/v1/") {
		// Unknown version or path: 404 without revealing what exists.
		writeErr(w, http.StatusNotFound, CodeNotFound, "not found")
		return
	}
	select {
	case s.pool <- struct{}{}:
		defer func() { <-s.pool }()
	default:
		writeErr(w, http.StatusServiceUnavailable, CodeBusy, "peer API is busy; retry later")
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
	now := s.cfg.Now()
	v, err := Verify(r.Method, path, r.Header.Get, body, now)
	switch {
	case errors.Is(err, ErrStale):
		writeErr(w, http.StatusUnauthorized, CodeStale, err.Error())
		return
	case err != nil:
		writeErr(w, http.StatusUnauthorized, CodeUnsigned, err.Error())
		return
	}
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
		writeErr(w, http.StatusForbidden, CodeUntrusted, "sender is not an active registered node")
		return
	}
	if err := UseNonce(r.Context(), s.cfg.DB, v.Node.Hex(), v.Nonce, now); err != nil {
		if errors.Is(err, ErrReplay) {
			writeErr(w, http.StatusConflict, CodeReplay, "nonce already used")
			return
		}
		writeErr(w, http.StatusInternalServerError, CodeInternal, "nonce store failed")
		return
	}
	switch {
	case path == "/peer/v1/ping" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"node": s.cfg.Self.Hex(), "from": v.Node.Hex(), "ts": now.UnixMilli()})
	case path == "/peer/v1/messages" && r.Method == http.MethodPost:
		s.message(w, r.Context(), v.Node, body, now)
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
		_, _ = io.WriteString(w, prev) // same message id: same answer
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
	_, _ = io.WriteString(w, stored)
}
