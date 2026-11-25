package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/elog"
)

// syncBuffer is a goroutine-safe log sink (OnUnlock hooks log from goroutines).
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// F-FND-04 / F-TST-03 (log scan): the node's key paths — dev start-up unlock,
// /setup/init, a wrong and a right /setup/unlock, /setup/keys, sealing the env
// upstream credential, JWT derivation — run with sentinel secrets while every
// log line (elog JSON handler and the std log bridge) is captured. No
// sentinel, and no vault-derived key, may appear in the output.
func TestLogScan_NoSecretsInNodeKeyPaths(t *testing.T) {
	const (
		sentinelPass   = "SENTINEL-passphrase-9f2c41"
		sentinelWrong  = "SENTINEL-wrongpass-77a1d0"
		sentinelBearer = "SENTINEL-upstream-token-c03e"
		sentinelJWT    = "SENTINEL-jwt-secret-0123456789abcdef0123"
	)
	sink := &syncBuffer{}
	prevDefault, prevFlags := slog.Default(), log.Flags()
	// The node's real wiring: elog JSON handler as slog default, which also
	// carries every log.Printf line (elog.Setup does the same with stderr).
	slog.SetDefault(elog.New(sink, elog.Options{Subsystem: "logscan"}))
	log.SetFlags(0)
	t.Cleanup(func() { slog.SetDefault(prevDefault); log.SetFlags(prevFlags) })

	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", sentinelPass)
	t.Setenv("EMBASSY_UPSTREAM_BEARER", sentinelBearer)
	dir := t.TempDir()

	// 1. Dev start-up: vault created from the env passphrase, env credential sealed.
	n, _ := newNodeAPI()
	if err := n.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	// 2. Static env JWT secret on a dev node (warning path).
	t.Setenv("EMBASSY_JWT_SECRET", sentinelJWT)
	if _, _, err := n.jwtKeys(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EMBASSY_JWT_SECRET", "")
	_, prov, _ := n.jwtKeys()
	jwtKey, err := prov()
	if err != nil {
		t.Fatal(err)
	}

	// 3. A restarted node driven over HTTP: wrong and right unlock, keys.
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", "")
	n2, _ := newNodeAPI()
	if err := n2.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	router, err := n2.dashboardRouter(ctx, nil, nil, embassy.Config{})
	if err != nil {
		t.Fatal(err)
	}
	post := func(path string, body any) int {
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw)))
		return rec.Code
	}
	if c := post("/setup/unlock", map[string]any{"passphrase": sentinelWrong}); c != http.StatusConflict && c != http.StatusUnauthorized {
		t.Fatalf("wrong unlock = %d", c)
	}
	if c := post("/setup/init", map[string]any{"passphrase": sentinelWrong}); c != http.StatusUnauthorized {
		t.Fatalf("init with wrong passphrase = %d", c)
	}
	if c := post("/setup/init", map[string]any{"passphrase": sentinelPass}); c != http.StatusOK {
		t.Fatalf("init = %d", c)
	}
	if c := post("/setup/keys", map[string]any{}); c != http.StatusOK {
		t.Fatalf("keys = %d", c)
	}
	time.Sleep(100 * time.Millisecond) // let the OnUnlock goroutine log

	out := sink.String()
	if !strings.Contains(out, "keyring") {
		t.Fatalf("capture is empty or not wired (%d bytes) — the scan would be vacuous", len(out))
	}
	for _, s := range []string{sentinelPass, sentinelWrong, sentinelBearer, sentinelJWT,
		hex.EncodeToString(jwtKey), string(jwtKey)} {
		if strings.Contains(out, s) {
			t.Errorf("log output contains a secret (%.12s…)", s)
		}
	}
	if t.Failed() {
		t.Logf("captured log:\n%s", out)
	}
}
