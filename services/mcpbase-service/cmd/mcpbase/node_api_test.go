package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/crypto"
)

const testNodeAddr = "0x1111111111111111111111111111111111111111"

// newTestDashboard builds the dashboard edge exactly as main does when
// EMBASSY_LISTEN_API is set.
func newTestDashboard(t *testing.T) (http.Handler, *nodeAPI) {
	t.Helper()
	node, err := newNodeAPI()
	if err != nil {
		t.Fatalf("newNodeAPI: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	router, err := node.dashboardRouter(ctx, nil, nil, embassy.Config{})
	if err != nil {
		t.Fatalf("dashboardRouter: %v", err)
	}
	return gateway.NewEdgeReverseProxy(router, node.edgeConfig(gateway.SurfaceDashboard)), node
}

func postJSON(t *testing.T, h http.Handler, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.RemoteAddr = "198.51.100.7:4000"
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, h http.Handler, path, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "198.51.100.7:4000"
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// The dashboard edge issues real wallet logins and enforces RBAC: an officer
// from EMBASSY_OFFICER_WALLETS signs the §7 message, gets a JWT, and reads an
// officer route; without a token the same route is 401 (F-GW-02/03 wiring).
func TestDashboardEdgeRealLoginAndRBAC(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	wallet := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	t.Setenv("EMBASSY_NODE_ADDR", testNodeAddr)
	t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
	t.Setenv("EMBASSY_OFFICER_WALLETS", wallet)

	h, node := newTestDashboard(t)

	if rec := get(t, h, "/api/v1/node", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/node without JWT = %d, want 401", rec.Code)
	}

	rec := postJSON(t, h, "/api/v1/auth/nonce", gateway.NonceRequest{WalletAddress: wallet}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("nonce = %d: %s", rec.Code, rec.Body)
	}
	var nonce gateway.NonceResponse
	if err := json.NewDecoder(rec.Body).Decode(&nonce); err != nil {
		t.Fatal(err)
	}
	if nonce.Nonce == "" || nonce.Nonce == "mock-nonce" {
		t.Fatalf("nonce = %q, want a real nonce (mock router still wired?)", nonce.Nonce)
	}
	if !strings.Contains(nonce.Message, "Node: "+testNodeAddr) {
		t.Fatalf("login message does not bind EMBASSY_NODE_ADDR: %q", nonce.Message)
	}

	sig, err := walletauth.SignPersonalMessage(priv, nonce.Message)
	if err != nil {
		t.Fatal(err)
	}
	rec = postJSON(t, h, "/api/v1/auth/verify", gateway.VerifyRequest{Wallet: wallet, Nonce: nonce.Nonce, Signature: sig}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("verify = %d: %s", rec.Code, rec.Body)
	}
	var verified gateway.VerifyResponse
	if err := json.NewDecoder(rec.Body).Decode(&verified); err != nil {
		t.Fatal(err)
	}
	if verified.Token == "" || verified.Token == "mock-jwt" {
		t.Fatalf("token = %q, want a signed JWT", verified.Token)
	}
	if !strings.Contains(verified.Role, string(gateway.RoleOfficer)) {
		t.Fatalf("role = %q, want officer from EMBASSY_OFFICER_WALLETS", verified.Role)
	}

	if rec := get(t, h, "/api/v1/node", verified.Token); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "node-mock") {
		t.Fatalf("GET /api/v1/node with officer JWT = %d: %s", rec.Code, rec.Body)
	}
	if rec := get(t, h, "/api/v1/officers", verified.Token); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /api/v1/officers without a live port = %d, want 503", rec.Code)
	}
	// Officers are not operators: settings stay forbidden.
	if rec := get(t, h, "/api/v1/settings", verified.Token); rec.Code != http.StatusForbidden {
		t.Fatalf("GET /api/v1/settings as officer = %d, want 403", rec.Code)
	}

	if len(node.audit.Events()) == 0 {
		t.Fatal("no audit events recorded by the wired edge/auth guards")
	}
}

// /api/v1/health reports the six components; subsystems the node does not have
// yet are "disabled", and a node without an LLM reports llm: disabled (K-12).
func TestDashboardEdgeHealthReportsDisabledSubsystems(t *testing.T) {
	t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
	h, _ := newTestDashboard(t)

	rec := get(t, h, "/api/v1/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health = %d: %s", rec.Code, rec.Body)
	}
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	for _, comp := range []string{"db", "rpc", "llm", "peers", "chain_worker", "listener_lag"} {
		if got := findStatus(body, comp); got != string(gateway.HealthStatusDisabled) {
			t.Errorf("%s = %q, want disabled (body %v)", comp, got, body)
		}
	}
}

// findStatus looks a component up at the top level or under "components".
func findStatus(body map[string]any, comp string) string {
	if v, ok := body[comp].(string); ok {
		return v
	}
	if c, ok := body["components"].(map[string]any); ok {
		if v, ok := c[comp].(string); ok {
			return v
		}
	}
	return ""
}

func TestRateLimiterFromEnv(t *testing.T) {
	t.Setenv("EMBASSY_RATE_PER_SEC", "1")
	t.Setenv("EMBASSY_RATE_BURST", "2")
	lim, err := rateLimiterFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	allowed := 0
	for i := 0; i < 5; i++ {
		if ok, _ := lim.Allow("203.0.113.9"); ok {
			allowed++
		}
	}
	if allowed != 2 {
		t.Fatalf("allowed %d requests in a burst, want 2 (EMBASSY_RATE_BURST)", allowed)
	}

	for _, bad := range [][2]string{{"0", "5"}, {"x", "5"}, {"5", "-1"}, {"5", "y"}} {
		t.Setenv("EMBASSY_RATE_PER_SEC", bad[0])
		t.Setenv("EMBASSY_RATE_BURST", bad[1])
		if _, err := rateLimiterFromEnv(); err == nil {
			t.Errorf("rate=%q burst=%q accepted, want an error", bad[0], bad[1])
		}
	}
}

func TestJWTSecretFromEnvRejectsShortKey(t *testing.T) {
	t.Setenv("EMBASSY_JWT_SECRET", "short")
	if _, err := jwtSecretFromEnv(); err == nil {
		t.Fatal("a short EMBASSY_JWT_SECRET was accepted")
	}
	t.Setenv("EMBASSY_JWT_SECRET", "")
	s, err := jwtSecretFromEnv()
	if err != nil || len(s) != minJWTSecretBytes {
		t.Fatalf("random fallback = %d bytes, %v", len(s), err)
	}
}

// The token-guarded AI route answers in the catalogue format, like the edge.
func TestServeWithTokenUsesCatalogueError(t *testing.T) {
	h := serveWithToken(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }, "secret")
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/ai/structured", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body["code"] != gateway.ErrCodeAuthFailed || body["next_step"] == nil {
		t.Fatalf("body = %v, want catalogue {code: AUTH_FAILED, next_step}", body)
	}
}

// loginOfficer runs the real nonce → personal_sign → verify flow and returns
// the JWT for a wallet listed in EMBASSY_OFFICER_WALLETS.
func loginOfficer(t *testing.T, h http.Handler, priv *ecdsa.PrivateKey, wallet string) string {
	t.Helper()
	rec := postJSON(t, h, "/api/v1/auth/nonce", gateway.NonceRequest{WalletAddress: wallet}, "")
	var nonce gateway.NonceResponse
	if err := json.NewDecoder(rec.Body).Decode(&nonce); err != nil {
		t.Fatalf("nonce: %v (%d)", err, rec.Code)
	}
	sig, err := walletauth.SignPersonalMessage(priv, nonce.Message)
	if err != nil {
		t.Fatal(err)
	}
	rec = postJSON(t, h, "/api/v1/auth/verify", gateway.VerifyRequest{Wallet: wallet, Nonce: nonce.Nonce, Signature: sig}, "")
	var v gateway.VerifyResponse
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil || v.Token == "" {
		t.Fatalf("verify: %v (%d %s)", err, rec.Code, rec.Body)
	}
	return v.Token
}

// With the runner on, a finished run lands in the officer's approval list
// (F-GW-04 Step 2) and the registered device gets the content-free
// {type:"approval_pending", count} push (F-GW-10).
func TestDashboardEdgeApprovalsAndPushFromRealRunner(t *testing.T) {
	type push struct {
		body  string
		count string
	}
	pushes := make(chan push, 4)
	fcm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		pushes <- push{body: string(raw), count: r.Header.Get("X-Embassy-Pending-Count")}
		w.WriteHeader(http.StatusOK)
	}))
	defer fcm.Close()

	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	wallet := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	t.Setenv("EMBASSY_NODE_ADDR", testNodeAddr)
	t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
	t.Setenv("EMBASSY_OFFICER_WALLETS", wallet)
	t.Setenv("EMBASSY_FCM_ENDPOINT", fcm.URL)
	t.Setenv("EMBASSY_FCM_SERVER_KEY", "test-server-key")

	node, err := newNodeAPI()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := embassy.NewRunner(llm.NewStub(""), testBaseHandler(), store, 3, false)
	node.attachRunner(ctx, store, runner)
	router, err := node.dashboardRouter(ctx, nil, nil, embassy.Config{})
	if err != nil {
		t.Fatal(err)
	}
	h := gateway.NewEdgeReverseProxy(router, node.edgeConfig(gateway.SurfaceDashboard))

	token := loginOfficer(t, h, priv, wallet)
	if rec := postJSON(t, h, "/api/v1/devices/register", map[string]string{"device_id": "phone-1", "fcm_token": "tok-1"}, token); rec.Code != http.StatusOK {
		t.Fatalf("register device = %d: %s", rec.Code, rec.Body)
	}

	report, err := runner.RunAssignment(ctx, embassy.Assignment{ID: 1, Prompt: "p"})
	if err != nil {
		t.Fatalf("RunAssignment: %v", err)
	}

	select {
	case p := <-pushes:
		if p.count != "1" {
			t.Fatalf("pending count header = %q, want 1", p.count)
		}
		var body map[string]any
		if err := json.Unmarshal([]byte(p.body), &body); err != nil {
			t.Fatalf("push body not JSON: %q", p.body)
		}
		if len(body) != 2 || body["type"] != "approval_pending" || body["count"] != float64(1) {
			t.Fatalf("push body = %v, want exactly {type: approval_pending, count: 1}", body)
		}
		if strings.Contains(p.body, report.UID) {
			t.Fatal("push leaked the report id")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no approval push was sent")
	}

	rec := get(t, h, "/api/v1/approvals", token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), report.UID) {
		t.Fatalf("GET /api/v1/approvals = %d %s, want the new report %s", rec.Code, rec.Body, report.UID)
	}
}

// Transport-level errors on the JSON-RPC routes use the catalogue too (F-GW-07).
func TestServeMCPTransportErrorsUseCatalogue(t *testing.T) {
	h := serveMCP(testBaseHandler(), "secret")
	cases := []struct {
		name, method, auth string
		status             int
		code               string
	}{
		{"wrong method", http.MethodGet, "Bearer secret", http.StatusMethodNotAllowed, gateway.ErrCodeMethodNotAllowed},
		{"bad token", http.MethodPost, "Bearer nope", http.StatusUnauthorized, gateway.ErrCodeAuthFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/mcp", strings.NewReader(`{}`))
			req.Header.Set("Authorization", tc.auth)
			rec := httptest.NewRecorder()
			h(rec, req)
			var body map[string]any
			_ = json.NewDecoder(rec.Body).Decode(&body)
			if rec.Code != tc.status || body["code"] != tc.code || body["next_step"] == nil {
				t.Fatalf("got %d %v, want %d {code: %s, next_step}", rec.Code, body, tc.status, tc.code)
			}
		})
	}
}

func TestResolveWebUIDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EMBASSY_WEB_DIR", "")
	if got, ok := resolveWebUIDir(dir); !ok || got != dir {
		t.Fatalf("auto-detect = (%q, %v), want (%q, true)", got, ok, dir)
	}
	if got, ok := resolveWebUIDir(filepath.Join(dir, "missing")); ok || got != "" {
		t.Fatalf("missing default = (%q, %v), want (\"\", false)", got, ok)
	}

	t.Setenv("EMBASSY_WEB_DIR", "none")
	if got, ok := resolveWebUIDir(dir); ok || got != "" {
		t.Fatalf("EMBASSY_WEB_DIR=none = (%q, %v), want (\"\", false)", got, ok)
	}

	t.Setenv("EMBASSY_WEB_DIR", dir)
	if got, ok := resolveWebUIDir(""); !ok || got != dir {
		t.Fatalf("explicit EMBASSY_WEB_DIR = (%q, %v), want (%q, true)", got, ok, dir)
	}
}

// When EMBASSY_WEB_DIR points at a built Flutter web directory, the dashboard
// edge (:8443) serves "/" and SPA routes with strict CSP + cache headers while
// keeping /api/v1/* RBAC, /setup/* endpoints, and /internal/* edge blocks intact
// (F-UI-19, NFR-K4).
func TestDashboardEdgeServesWebUIWithCSPAndPreservesAPI(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<!DOCTYPE html><html><body>embassy-ui</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "main.deadbeef0123.dart.js"), []byte("console.log('ok');"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(webDir, "canvaskit"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "canvaskit", "canvaskit.wasm"), []byte("\x00asm\x01\x00\x00\x00"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
	t.Setenv("EMBASSY_WEB_DIR", webDir)
	t.Setenv("MONAD_RPC_URL", "https://testnet-rpc.monad.xyz/v2/secret-key")
	t.Setenv("EMBASSY_CSP_CONNECT_SRC", "wss://rpc-ws.monad.xyz")

	node, err := newNodeAPI()
	if err != nil {
		t.Fatalf("newNodeAPI: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h, err := node.dashboardEdgeHandler(ctx, nil, nil, embassy.Config{})
	if err != nil {
		t.Fatalf("dashboardEdgeHandler: %v", err)
	}

	// 1. "/" serves index.html with strict CSP (RPC origin allowed, API key stripped).
	rootRec := get(t, h, "/", "")
	if rootRec.Code != http.StatusOK || !strings.Contains(rootRec.Body.String(), "embassy-ui") {
		t.Fatalf("GET / = %d %q", rootRec.Code, rootRec.Body.String())
	}
	csp := rootRec.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self' 'wasm-unsafe-eval'",
		"frame-ancestors 'none'",
		"connect-src 'self' https://testnet-rpc.monad.xyz wss://rpc-ws.monad.xyz",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP missing %q: %q", want, csp)
		}
	}
	if strings.Contains(csp, "secret-key") {
		t.Errorf("CSP leaked RPC path secret: %q", csp)
	}
	if rootRec.Header().Get("Cache-Control") != gateway.CacheControlNoCache {
		t.Errorf("GET / Cache-Control = %q, want %q", rootRec.Header().Get("Cache-Control"), gateway.CacheControlNoCache)
	}

	// 2. Fingerprinted JS & local CanvasKit WASM get 1-year immutable caching and exact MIME.
	jsRec := get(t, h, "/main.deadbeef0123.dart.js", "")
	if jsRec.Code != http.StatusOK || jsRec.Header().Get("Cache-Control") != gateway.CacheControlImmutable {
		t.Fatalf("GET /main.deadbeef0123.dart.js = %d cache=%q", jsRec.Code, jsRec.Header().Get("Cache-Control"))
	}
	wasmRec := get(t, h, "/canvaskit/canvaskit.wasm", "")
	if wasmRec.Code != http.StatusOK || wasmRec.Header().Get("Content-Type") != "application/wasm" || wasmRec.Header().Get("Cache-Control") != gateway.CacheControlImmutable {
		t.Fatalf("GET /canvaskit/canvaskit.wasm = %d ct=%q cache=%q", wasmRec.Code, wasmRec.Header().Get("Content-Type"), wasmRec.Header().Get("Cache-Control"))
	}

	// 3. SPA /setup renders HTML while /setup/status still hits the backend SetupWizard API.
	if rec := get(t, h, "/setup", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "embassy-ui") {
		t.Fatalf("GET /setup = %d %q, want SPA HTML", rec.Code, rec.Body.String())
	}
	if rec := get(t, h, "/setup/status", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("GET /setup/status = %d ct=%q, want backend JSON", rec.Code, rec.Header().Get("Content-Type"))
	}

	// 4. API RBAC & Edge route isolation remain strictly enforced.
	if rec := get(t, h, "/api/v1/health", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("GET /api/v1/health = %d ct=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := get(t, h, "/api/v1/node", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/node without JWT = %d, want 401", rec.Code)
	}
	if rec := get(t, h, "/internal/secret", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("GET /internal/secret = %d, want 403", rec.Code)
	}
}
