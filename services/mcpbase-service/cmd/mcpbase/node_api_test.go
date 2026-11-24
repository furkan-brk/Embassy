package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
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

	if rec := get(t, h, "/api/v1/node", verified.Token); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/node with officer JWT = %d: %s", rec.Code, rec.Body)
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
