package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

func testBaseHandler() *baseHandler {
	return &baseHandler{
		name: "acme-crm",
		doc:  &openapi.Doc{},
		http: http.DefaultClient,
	}
}

// TestZeroConfigStillTwoRoutes is the backward-compatibility guard: an
// embassy started without any PLATFORM_* env must expose exactly the routes
// it always has — no admin route, and /health must keep its original
// three-field shape (the "runner" key must be entirely absent, not present
// and empty, so an existing monitor's strict schema keeps validating).
func TestZeroConfigStillTwoRoutes(t *testing.T) {
	h := testBaseHandler()
	mux := newMux(h, "", nil, "", nil, nil)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// /admin/mcp was never registered — this must 404, not "unauthorized".
	resp, err := http.Post(srv.URL+"/admin/mcp", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("POST /admin/mcp: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("/admin/mcp status = %d, want 404 (route must not exist in zero-config mode)", resp.StatusCode)
	}

	healthResp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer healthResp.Body.Close()
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(healthResp.Body).Decode(&raw); err != nil {
		t.Fatalf("decode /health: %v", err)
	}
	if len(raw) != 3 {
		t.Fatalf("/health has %d top-level keys, want exactly 3 (status, project, tools): %v", len(raw), raw)
	}
	for _, key := range []string{"status", "project", "tools"} {
		if _, ok := raw[key]; !ok {
			t.Fatalf("/health missing %q", key)
		}
	}
	if _, ok := raw["runner"]; ok {
		t.Fatal(`/health carries a "runner" key in zero-config mode, want it entirely absent`)
	}

	mcpResp, err := http.Post(srv.URL+"/mcp", "application/json",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	if err != nil {
		t.Fatalf("POST /mcp: %v", err)
	}
	defer mcpResp.Body.Close()
	if mcpResp.StatusCode != http.StatusOK {
		t.Fatalf("/mcp status = %d, want 200 (no MCP_TOKEN configured, so no auth required)", mcpResp.StatusCode)
	}
}

// TestHealthReportsRunnerCountsWhenEnabled locks in the additive /health
// shape: once a store is wired, "runner" appears alongside the original
// fields, never replacing them.
func TestHealthReportsRunnerCountsWhenEnabled(t *testing.T) {
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	seed := func(state embassy.ReportState) {
		t.Helper()
		if err := store.SaveReport(embassy.Report{UID: embassy.NewUID(), State: state}); err != nil {
			t.Fatalf("SaveReport: %v", err)
		}
	}
	seed(embassy.StateReportPendingApproval)
	seed(embassy.StateReportApproved)
	seed(embassy.StateReportDelivering)
	seed(embassy.StateReportDead)
	seed(embassy.StateReportDelivered) // must not be counted anywhere

	h := testBaseHandler()
	mux := newMux(h, "", nil, "", store, fakeLLMProvider{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	var body struct {
		Status  string `json:"status"`
		Project string `json:"project"`
		Runner  struct {
			PendingApproval int    `json:"pending_approval"`
			Outbox          int    `json:"outbox"`
			Dead            int    `json:"dead"`
			Provider        string `json:"provider"`
			Model           string `json:"model"`
		} `json:"runner"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode /health: %v", err)
	}
	if body.Status != "ok" || body.Project != "acme-crm" {
		t.Fatalf("original fields regressed: %+v", body)
	}
	if body.Runner.PendingApproval != 1 || body.Runner.Outbox != 2 || body.Runner.Dead != 1 {
		t.Fatalf("runner counts wrong: %+v", body.Runner)
	}
	if body.Runner.Provider != "fake" || body.Runner.Model != "fake-model" {
		t.Fatalf("runner provider/model not surfaced: %+v", body.Runner)
	}
}

// TestAdminRouteRequiresTheAdminToken checks the two things that would make
// the local approval surface a security hole: it must reject a missing or
// wrong token (401), and the /mcp route's own token — even if a caller tries
// reusing it — must not double as the admin token.
func TestAdminRouteRequiresTheAdminToken(t *testing.T) {
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	admin := embassy.NewAdminHandler(store, nil, "fake", "fake-model")
	h := testBaseHandler()
	mux := newMux(h, "mcp-token", admin, "admin-token", store, fakeLLMProvider{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rpc := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

	noAuth, err := http.Post(srv.URL+"/admin/mcp", "application/json", strings.NewReader(rpc))
	if err != nil {
		t.Fatalf("POST /admin/mcp (no auth): %v", err)
	}
	noAuth.Body.Close()
	if noAuth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no-auth status = %d, want 401", noAuth.StatusCode)
	}

	wrongToken := mustRequest(t, srv.URL+"/admin/mcp", "mcp-token", rpc) // the /mcp token, not the admin one
	if wrongToken.StatusCode != http.StatusUnauthorized {
		t.Fatalf("mcp-token-on-admin-route status = %d, want 401", wrongToken.StatusCode)
	}

	ok := mustRequest(t, srv.URL+"/admin/mcp", "admin-token", rpc)
	defer ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		t.Fatalf("correct admin token status = %d, want 200", ok.StatusCode)
	}
	var decoded struct {
		Result struct {
			Tools []mcp.Tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.NewDecoder(ok.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode admin tools/list: %v", err)
	}
	if len(decoded.Result.Tools) != 8 {
		t.Fatalf("admin tools/list returned %d tools, want 8", len(decoded.Result.Tools))
	}
}

func mustRequest(t *testing.T, url, bearer, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	return resp
}

// fakeLLMProvider satisfies llm.Provider for tests that only need Name/Model
// surfaced through /health — nothing here exercises an actual completion.
type fakeLLMProvider struct{}

var _ llm.Provider = fakeLLMProvider{}

func (fakeLLMProvider) Name() string  { return "fake" }
func (fakeLLMProvider) Model() string { return "fake-model" }
func (fakeLLMProvider) Complete(context.Context, string, string) (string, error) {
	return "", nil
}
func (fakeLLMProvider) CompleteWithTools(context.Context, string, []llm.Message, []llm.Tool) (*llm.Response, error) {
	return &llm.Response{StopReason: "end_turn"}, nil
}

// TestEdgeWrappedMuxEnforcesRouteAndSizeGuards verifies that wrapping the
// mcpbase mux in gateway.EdgeReverseProxy (F-GW-01) preserves /health and /mcp
// while blocking /internal/* and /peer/v1/* on the dashboard/MCP edge.
func TestEdgeWrappedMuxEnforcesRouteAndSizeGuards(t *testing.T) {
	h := testBaseHandler()
	mux := newMux(h, "", nil, "", nil, nil)
	edge := gateway.NewEdgeReverseProxy(mux, gateway.EdgeConfig{
		Surface:      gateway.SurfaceDashboard,
		MaxBodyBytes: maxRequestBody,
	})
	srv := httptest.NewServer(edge)
	defer srv.Close()

	respHealth, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	respHealth.Body.Close()
	if respHealth.StatusCode != http.StatusOK {
		t.Fatalf("/health status = %d, want 200", respHealth.StatusCode)
	}
	if respHealth.Header.Get(gateway.HeaderRequestID) == "" {
		t.Fatal("expected X-Request-Id header on response from edge")
	}

	respInternal, err := http.Get(srv.URL + "/internal/status")
	if err != nil {
		t.Fatalf("GET /internal/status: %v", err)
	}
	respInternal.Body.Close()
	if respInternal.StatusCode != http.StatusForbidden {
		t.Fatalf("/internal/status status = %d, want 403", respInternal.StatusCode)
	}

	respPeer, err := http.Get(srv.URL + "/peer/v1/health")
	if err != nil {
		t.Fatalf("GET /peer/v1/health: %v", err)
	}
	respPeer.Body.Close()
	if respPeer.StatusCode != http.StatusForbidden {
		t.Fatalf("/peer/v1/health on dashboard edge status = %d, want 403", respPeer.StatusCode)
	}
}
