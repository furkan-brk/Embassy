// Serves encrypted blobs to the partner the job names.

package embassyblob

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// DefaultWindow is the |now − ts| tolerance of a signed fetch (ADR §6.2).
const DefaultWindow = 300 * time.Second

// JobInfo is what the handler needs from the node's local listener index
// (built from finalized JobCreated/JobCompleted/… events, ADR §7). No chain
// read happens per request.
type JobInfo struct {
	From, To      common.Address
	State         chain.JobState
	PayloadBlobID [32]byte // JobCreated.payloadBlobId
	ResultBlobID  [32]byte // JobCompleted.resultBlobId (zero until Completed)
	// TerminalAt is the time of the finalized terminal event (zero = open).
	TerminalAt time.Time
}

// JobLookup resolves a job id in the local listener index. found=false for a
// job this node has not indexed.
type JobLookup interface {
	LookupJob(ctx context.Context, jobID *big.Int) (info JobInfo, found bool, err error)
}

// ReplayGuard makes a signature single-use within its validity window.
// MemReplayGuard is per-process; a multi-replica deployment needs a shared
// implementation (e.g. Redis SET NX with expiry).
type ReplayGuard interface {
	// Use records sig and reports whether it was unused. expiresAt is when
	// the signature leaves the ts window and can be forgotten.
	Use(sig [32]byte, expiresAt, now time.Time) bool
}

// RateLimiter bounds fetches per verified wallet. It runs only after the
// signature verified (addresses are free to mint, ADR §6.2); per-IP limits
// belong to APISIX in front.
type RateLimiter interface {
	Allow(wallet common.Address, now time.Time) bool
}

// HandlerConfig configures NewHandler.
type HandlerConfig struct {
	Store  *Store
	Jobs   JobLookup
	Domain Domain
	// Self is this node's wallet: it serves payload blobs only of jobs it
	// sent (job.from == Self) and result blobs only of jobs it executed
	// (job.to == Self).
	Self        common.Address
	Window      time.Duration    // default DefaultWindow
	Now         func() time.Time // default time.Now
	Replay      ReplayGuard      // default NewMemReplayGuard()
	RateLimiter RateLimiter      // default NewMemRateLimiter(120, time.Minute)
}

// Handler serves GET {prefix}/v1/blobs/{blobId}?job={jobId} (ADR §6.2). It is
// a plain http.Handler (mount with gin.WrapH or a ServeMux). Every failure is
// the same 404; nothing in the response says which check failed.
type Handler struct{ cfg HandlerConfig }

// NewHandler validates cfg and fills defaults.
func NewHandler(cfg HandlerConfig) (*Handler, error) {
	if cfg.Store == nil || cfg.Jobs == nil {
		return nil, errors.New("embassyblob: handler needs a store and a job lookup")
	}
	if cfg.Self == (common.Address{}) {
		return nil, errors.New("embassyblob: handler needs the node wallet address")
	}
	if _, err := cfg.Domain.Separator(); err != nil {
		return nil, err
	}
	if cfg.Window <= 0 {
		cfg.Window = DefaultWindow
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Replay == nil {
		cfg.Replay = NewMemReplayGuard()
	}
	if cfg.RateLimiter == nil {
		cfg.RateLimiter = NewMemRateLimiter(120, time.Minute)
	}
	return &Handler{cfg: cfg}, nil
}

var notFoundBody = []byte("not found\n")

func writeHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
}

func notFound(w http.ResponseWriter) {
	writeHeaders(w)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(notFoundBody)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	env, ok := h.authorize(r)
	if !ok {
		notFound(w)
		return
	}
	writeHeaders(w)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(env)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(env)
}

// authorize runs the ADR §6.2 checks cheapest-first and returns the envelope.
func (h *Handler) authorize(r *http.Request) ([]byte, bool) {
	if r.Method != http.MethodGet {
		return nil, false
	}
	// 0. Parse.
	i := strings.LastIndex(r.URL.Path, PathPrefix)
	if i < 0 {
		return nil, false
	}
	blobID, ok := ParseBlobID(r.URL.Path[i+len(PathPrefix):])
	if !ok {
		return nil, false
	}
	q := r.URL.Query()
	if len(q) != 1 || len(q["job"]) != 1 {
		return nil, false
	}
	jobID, ok := new(big.Int).SetString(q.Get("job"), 10)
	if !ok || jobID.Sign() < 0 || jobID.BitLen() > 256 {
		return nil, false
	}
	ts, err := strconv.ParseUint(r.Header.Get(HeaderTs), 10, 64)
	if err != nil {
		return nil, false
	}
	sigHex := r.Header.Get(HeaderSig)
	if sigHex == "" {
		return nil, false
	}

	// 1. Timestamp window.
	now := h.cfg.Now()
	signedAt := time.Unix(int64(ts), 0)
	if ts > uint64(1<<62) || signedAt.Sub(now).Abs() > h.cfg.Window {
		return nil, false
	}

	// 2. Local index: the blob is this job's, the state fits, TTL not over.
	ctx := r.Context()
	job, found, err := h.cfg.Jobs.LookupJob(ctx, jobID)
	if err != nil {
		log.Printf("[embassyblob] job lookup failed: %v", err)
		return nil, false
	}
	if !found {
		return nil, false
	}
	var kind Kind
	var party common.Address
	switch {
	case blobID == job.PayloadBlobID && job.From == h.cfg.Self:
		if job.State != chain.JobStateOpen && job.State != chain.JobStateAccepted {
			return nil, false
		}
		kind, party = KindPayload, job.To
	case blobID == job.ResultBlobID && job.ResultBlobID != ([32]byte{}) && job.To == h.cfg.Self:
		if job.State != chain.JobStateCompleted {
			return nil, false
		}
		kind, party = KindResult, job.From
	default:
		return nil, false
	}
	ttl := h.cfg.Store.TTL()
	if !job.TerminalAt.IsZero() && !now.Before(job.TerminalAt.Add(ttl)) {
		return nil, false
	}

	// 3. Signature: only the counterparty of this blob.
	signer, err := RecoverBlobFetchSigner(h.cfg.Domain, jobID, blobID, kind, ts, sigHex)
	if err != nil || signer != party {
		return nil, false
	}
	// Replay key = r‖s: v has two encodings (0/1, 27/28) and high-s was
	// already rejected, so r‖s identifies the signature uniquely.
	rawSig, _ := hex.DecodeString(strings.TrimPrefix(sigHex, "0x"))
	if !h.cfg.Replay.Use(crypto.Keccak256Hash(rawSig[:64]), signedAt.Add(h.cfg.Window), now) {
		return nil, false
	}
	if !h.cfg.RateLimiter.Allow(signer, now) {
		return nil, false
	}

	env, rec, err := h.cfg.Store.Get(ctx, blobID)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			log.Printf("[embassyblob] blob read failed: %v", err)
		}
		return nil, false
	}
	if rec.Kind != kind {
		return nil, false
	}
	return env, true
}

// MemReplayGuard is an in-memory ReplayGuard.
type MemReplayGuard struct {
	mu   sync.Mutex
	used map[[32]byte]time.Time
}

// NewMemReplayGuard returns a replay guard kept in memory.
func NewMemReplayGuard() *MemReplayGuard { return &MemReplayGuard{used: map[[32]byte]time.Time{}} }

func (g *MemReplayGuard) Use(sig [32]byte, expiresAt, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for k, exp := range g.used {
		if now.After(exp) {
			delete(g.used, k)
		}
	}
	if _, seen := g.used[sig]; seen {
		return false
	}
	g.used[sig] = expiresAt
	return true
}

// MemRateLimiter is a fixed-window per-wallet counter.
type MemRateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	counts map[common.Address]*windowCount
}

type windowCount struct {
	start time.Time
	n     int
}

// NewMemRateLimiter allows limit fetches per wallet per window.
func NewMemRateLimiter(limit int, window time.Duration) *MemRateLimiter {
	return &MemRateLimiter{limit: limit, window: window, counts: map[common.Address]*windowCount{}}
}

func (l *MemRateLimiter) Allow(wallet common.Address, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.counts[wallet]
	if !ok || now.Sub(c.start) >= l.window {
		c = &windowCount{start: now}
		l.counts[wallet] = c
	}
	if c.n >= l.limit {
		return false
	}
	c.n++
	return true
}
