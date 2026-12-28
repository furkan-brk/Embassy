package embassyfed

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// testDB is an empty migrated database: sqlite, or a fresh Postgres schema
// when EMBASSY_PG_DSN is set (the same tests then run on Postgres 16).
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	var db *gorm.DB
	var err error
	if dsn := os.Getenv("EMBASSY_PG_DSN"); dsn != "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		schema := "fed_test_" + hex.EncodeToString(b)
		admin, err := gorm.Open(postgres.Open(dsn), cfg)
		if err != nil {
			t.Fatal(err)
		}
		admin.Exec("CREATE SCHEMA " + schema)
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		if db, err = gorm.Open(postgres.Open(dsn+sep+"search_path="+schema), cfg); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if d, err := db.DB(); err == nil {
				d.Close()
			}
			admin.Exec("DROP SCHEMA " + schema + " CASCADE")
			if d, err := admin.DB(); err == nil {
				d.Close()
			}
		})
	} else {
		if db, err = gorm.Open(sqlite.Open("file::memory:?_pragma=foreign_keys(1)"), cfg); err != nil {
			t.Fatal(err)
		}
		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(1)
		t.Cleanup(func() { sqlDB.Close() })
	}
	if _, err := embassydb.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.OutboxEvent{}); err != nil {
		t.Fatal(err)
	}
	return db
}

type fakeRegistry struct {
	mu     sync.Mutex
	nodes  map[common.Address]chain.EmbassyNode
	frozen map[common.Address]bool
}

func newRegistry(addrs ...common.Address) *fakeRegistry {
	r := &fakeRegistry{nodes: map[common.Address]chain.EmbassyNode{}, frozen: map[common.Address]bool{}}
	for i, a := range addrs {
		var k [32]byte
		k[0] = byte(i + 1)
		r.nodes[a] = chain.EmbassyNode{EncPubKey: k, KeyVersion: 1, Active: true, BlobEndpoint: "https://n" + strconv.Itoa(i) + ".invalid/blobs", DisplayName: "Node " + strconv.Itoa(i)}
	}
	return r
}

func (r *fakeRegistry) Node(_ context.Context, a common.Address) (chain.EmbassyNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.nodes[a], nil
}

func (r *fakeRegistry) FrozenFinalized(_ context.Context, a common.Address) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.frozen[a], nil
}

type keyNode struct {
	key  *ecdsa.PrivateKey
	addr common.Address
}

func newKey(t *testing.T) keyNode {
	k, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	return keyNode{key: k, addr: crypto.PubkeyToAddress(k.PublicKey)}
}

func (k keyNode) sign(d [32]byte) ([]byte, error) { return crypto.Sign(d[:], k.key) }

type echoAPI struct{ calls atomic.Int32 }

func (e *echoAPI) HandlePeerMessage(_ context.Context, m embassyports.PeerMessage) (embassyports.PeerAck, error) {
	e.calls.Add(1)
	return embassyports.PeerAck{Accepted: m.Kind != "refuse", Reason: m.FromNode}, nil
}

func signedReq(t *testing.T, k keyNode, method, path string, body []byte, ts time.Time, nonce string) *http.Request {
	t.Helper()
	sig, err := Sign(k.sign, method, path, ts.UnixMilli(), nonce, body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(string(body)))
	r.Header.Set(HeaderNode, k.addr.Hex())
	r.Header.Set(HeaderTs, strconv.FormatInt(ts.UnixMilli(), 10))
	r.Header.Set(HeaderNonce, nonce)
	r.Header.Set(HeaderSig, sig)
	return r
}

// F-FED-01 negative tests: every rejection path answers before the API runs.
func TestServer_RejectsBadRequests(t *testing.T) {
	db := testDB(t)
	self, a, stranger := newKey(t), newKey(t), newKey(t)
	api := &echoAPI{}
	now := time.Now()
	srv := NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr, a.addr), API: api, Self: self.addr, Now: func() time.Time { return now }})
	call := func(r *http.Request) int {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		return rec.Code
	}
	body := []byte(`{"message_id":"m1","kind":"ping"}`)
	n := 0
	nonce := func() string { n++; return strings.Repeat("a", 30) + strconv.Itoa(10+n) }

	if c := call(httptest.NewRequest("POST", "/peer/v1/messages", strings.NewReader(string(body)))); c != 401 {
		t.Fatalf("unsigned = %d", c)
	}
	if c := call(signedReq(t, a, "POST", "/peer/v1/messages", body, now.Add(-3*time.Minute), nonce())); c != 401 {
		t.Fatalf("stale = %d", c)
	}
	// Signed by a, claims to be self.
	r := signedReq(t, a, "POST", "/peer/v1/messages", body, now, nonce())
	r.Header.Set(HeaderNode, self.addr.Hex())
	if c := call(r); c != 401 {
		t.Fatalf("wrong node = %d", c)
	}
	// Body changed after signing.
	r = signedReq(t, a, "POST", "/peer/v1/messages", body, now, nonce())
	r.Body = http.NoBody
	if c := call(r); c != 401 {
		t.Fatalf("tampered body = %d", c)
	}
	if c := call(signedReq(t, stranger, "POST", "/peer/v1/messages", body, now, nonce())); c != 403 {
		t.Fatalf("unregistered = %d", c)
	}
	same := nonce()
	if c := call(signedReq(t, a, "POST", "/peer/v1/messages", body, now, same)); c != 200 {
		t.Fatalf("valid = %d", c)
	}
	if c := call(signedReq(t, a, "POST", "/peer/v1/messages", []byte(`{"message_id":"m2","kind":"x"}`), now, same)); c != 409 {
		t.Fatalf("replayed nonce = %d", c)
	}
	if c := call(signedReq(t, a, "POST", "/peer/v2/messages", body, now, nonce())); c != 400 {
		t.Fatalf("v2 = %d, want 400 UNSUPPORTED_VERSION", c)
	}
	if c := call(signedReq(t, a, "POST", "/other/messages", body, now, nonce())); c != 404 {
		t.Fatalf("non-peer path = %d", c)
	}
	if api.calls.Load() != 1 {
		t.Fatalf("API reached %d times, want 1", api.calls.Load())
	}
}

// 20 rps per peer: the 21st request inside one second is 429.
func TestServer_RateLimitAndPool(t *testing.T) {
	db := testDB(t)
	self, a := newKey(t), newKey(t)
	now := time.Now()
	srv := NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr, a.addr), API: &echoAPI{}, Self: self.addr, Now: func() time.Time { return now }})
	for i := 1; i <= 21; i++ {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, signedReq(t, a, "GET", "/peer/v1/ping", nil, now, strings.Repeat("b", 30)+strconv.Itoa(100+i)))
		if want := map[bool]int{true: 200, false: 429}[i <= 20]; rec.Code != want {
			t.Fatalf("request %d = %d, want %d", i, rec.Code, want)
		}
	}
	// A full worker pool answers 503 instead of queueing.
	busy := NewServer(ServerConfig{DB: db, Registry: newRegistry(self.addr, a.addr), API: &echoAPI{}, Self: self.addr, MaxConcurrent: 1})
	busy.pool <- struct{}{}
	rec := httptest.NewRecorder()
	busy.ServeHTTP(rec, signedReq(t, a, "GET", "/peer/v1/ping", nil, time.Now(), strings.Repeat("c", 32)))
	if rec.Code != 503 {
		t.Fatalf("busy pool = %d", rec.Code)
	}
	// A frozen node is refused.
	reg := newRegistry(self.addr, a.addr)
	reg.frozen[a.addr] = true
	fr := NewServer(ServerConfig{DB: db, Registry: reg, API: &echoAPI{}, Self: self.addr})
	rec = httptest.NewRecorder()
	fr.ServeHTTP(rec, signedReq(t, a, "GET", "/peer/v1/ping", nil, time.Now(), strings.Repeat("d", 32)))
	if rec.Code != 403 {
		t.Fatalf("frozen node = %d", rec.Code)
	}
}

// Client and server share the signing function: signed ping both ways and an
// idempotent message.
func TestClientServer_SignedPingAndIdempotentMessage(t *testing.T) {
	dbB := testDB(t)
	a, b := newKey(t), newKey(t)
	api := &echoAPI{}
	ts := httptest.NewServer(NewServer(ServerConfig{DB: dbB, Registry: newRegistry(a.addr, b.addr), API: api, Self: b.addr}))
	defer ts.Close()
	cl := &Client{Self: a.addr, Sign: a.sign}
	got, err := cl.Ping(context.Background(), ts.URL)
	if err != nil || got != b.addr {
		t.Fatalf("ping: %s %v", got.Hex(), err)
	}
	env := Envelope{MessageID: "msg-1", Kind: "hello", Body: []byte(`{}`)}
	ack1, err := cl.Send(context.Background(), ts.URL, env)
	if err != nil || !ack1.Accepted || ack1.Reason != strings.ToLower(a.addr.Hex()) {
		t.Fatalf("send: %+v %v", ack1, err)
	}
	ack2, err := cl.Send(context.Background(), ts.URL, env)
	if err != nil || ack2 != ack1 || api.calls.Load() != 1 {
		t.Fatalf("resend: %+v (calls %d) %v", ack2, api.calls.Load(), err)
	}
	// A client signing with another key is refused.
	bad := &Client{Self: b.addr, Sign: a.sign}
	if _, err := bad.Send(context.Background(), ts.URL, Envelope{MessageID: "m", Kind: "k"}); !errors.Is(err, ErrPeerRefused) {
		t.Fatalf("forged client: %v", err)
	}
}

// F-FED-02: the message waits in the outbox while the peer is down and goes
// out when it comes back — also from a new relay after a restart.
func TestOutbox_RetriesUntilPeerUp(t *testing.T) {
	dbA, dbB := testDB(t), testDB(t)
	a, b := newKey(t), newKey(t)
	var up atomic.Bool
	api := &echoAPI{}
	inner := NewServer(ServerConfig{DB: dbB, Registry: newRegistry(a.addr, b.addr), API: api, Self: b.addr})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	defer ts.Close()
	if err := dbA.Transaction(func(tx *gorm.DB) error {
		_, err := Enqueue(tx, b.addr.Hex(), ts.URL, "hello", map[string]string{"x": "y"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	cl := &Client{Self: a.addr, Sign: a.sign}
	var acks atomic.Int32
	handlers := map[string]outbox.Handler{TopicPeerSend: OutboxHandler(cl, func(context.Context, string, Envelope, embassyports.PeerAck) { acks.Add(1) })}
	opts := OutboxOptions
	opts.BaseBackoff, opts.MaxBackoff = time.Millisecond, 2*time.Millisecond
	r1 := outbox.NewRelay(dbA, handlers, opts)
	if _, err := r1.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	var ev models.OutboxEvent
	dbA.Take(&ev)
	if ev.State != models.OutboxStatePending || ev.Attempts != 1 || api.calls.Load() != 0 {
		t.Fatalf("while down: %+v", ev)
	}
	// "Restart": a new relay on the same table delivers once the peer is up.
	up.Store(true)
	time.Sleep(10 * time.Millisecond)
	r2 := outbox.NewRelay(dbA, handlers, opts)
	if _, err := r2.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	dbA.Take(&ev)
	if ev.State != models.OutboxStateDelivered || api.calls.Load() != 1 || acks.Load() != 1 {
		t.Fatalf("after peer up: state=%s calls=%d acks=%d", ev.State, api.calls.Load(), acks.Load())
	}
	if OutboxOptions.MaxAttempts != 12 || OutboxOptions.BaseBackoff != 30*time.Second || OutboxOptions.MaxBackoff != 30*time.Minute {
		t.Fatalf("peer schedule: %+v", OutboxOptions)
	}
}

// NFR-X8: 5 failed peer auth attempts within 10 minutes trigger a 15-minute lockout,
// while preserving per-peer rate limiting and isolating spoofed IPs.
func TestServer_AuthFailureLockoutNFRX8(t *testing.T) {
	db := testDB(t)
	self, a, stranger := newKey(t), newKey(t), newKey(t)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	var auditEvents int
	var lastBlocked time.Time
	srv := NewServer(ServerConfig{
		DB:       db,
		Registry: newRegistry(self.addr, a.addr),
		API:      &echoAPI{},
		Self:     self.addr,
		Now:      func() time.Time { return now },
		OnAuthFailure: func(_ context.Context, _, _, _ string, blockedUntil time.Time) {
			auditEvents++
			if !blockedUntil.IsZero() {
				lastBlocked = blockedUntil
			}
		},
	})
	nonceSeq := 0
	nextNonce := func() string {
		nonceSeq++
		return strings.Repeat("f", 28) + strconv.Itoa(1000+nonceSeq)
	}
	body := []byte(`{"message_id":"m1","kind":"ping"}`)
	badReq := func(ip string) *http.Request {
		r := signedReq(t, stranger, "POST", "/peer/v1/messages", body, now, nextNonce())
		r.Header.Set(HeaderNode, a.addr.Hex()) // bad signature for claimed node a
		r.RemoteAddr = ip + ":5555"
		return r
	}
	goodReq := func(ip string) *http.Request {
		r := signedReq(t, a, "GET", "/peer/v1/ping", nil, now, nextNonce())
		r.RemoteAddr = ip + ":5555"
		return r
	}

	// 4 failures from attacker IP -> 401; 5th failure triggers 15m lockout (429 + Retry-After).
	for i := 1; i <= 4; i++ {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, badReq("10.0.0.99"))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401", i, rec.Code)
		}
		now = now.Add(time.Minute)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, badReq("10.0.0.99"))
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), CodePeerBlocked) {
		t.Fatalf("5th failure = %d %s, want 429 %s", rec.Code, rec.Body.String(), CodePeerBlocked)
	}
	if rec.Header().Get("Retry-After") != "900" {
		t.Fatalf("Retry-After = %q, want 900", rec.Header().Get("Retry-After"))
	}
	if auditEvents != 5 || !lastBlocked.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("audit callback: count=%d blockedUntil=%v", auditEvents, lastBlocked)
	}

	// Even a valid request from the locked-out IP+peer is blocked during the 15-minute window.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, goodReq("10.0.0.99"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("during lockout = %d, want 429", rec.Code)
	}

	// Legitimate peer at its own IP is NOT locked out by the spoofed attacker IP.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, goodReq("10.0.0.10"))
	if rec.Code != http.StatusOK {
		t.Fatalf("legitimate peer IP = %d, want 200", rec.Code)
	}

	// After 15 minutes, lockout expires and valid auth succeeds.
	now = now.Add(15*time.Minute + time.Second)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, goodReq("10.0.0.99"))
	if rec.Code != http.StatusOK {
		t.Fatalf("after lockout expiry = %d, want 200", rec.Code)
	}

	// Sliding window check: 4 failures, wait >10m, 4 more failures -> still not locked.
	for i := 0; i < 4; i++ {
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, badReq("10.0.0.88"))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("window1 attempt %d = %d, want 401", i+1, rec.Code)
		}
	}
	now = now.Add(10*time.Minute + time.Second)
	for i := 0; i < 4; i++ {
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, badReq("10.0.0.88"))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("window2 attempt %d = %d, want 401", i+1, rec.Code)
		}
	}
	// Successful auth clears prior failures.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, goodReq("10.0.0.88"))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid after 4 failures = %d, want 200", rec.Code)
	}
}
