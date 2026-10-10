package mcpbridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/pkg/models"
)

// fakeMCPServer stands in for an upstream native MCP server: it answers the
// initialize + tools/list handshake and echoes tools/call arguments back. calls
// counts tools/call requests; lastAuth records the last Authorization-style
// header value seen so tests can assert the credential reached the upstream.
type fakeMCPServer struct {
	calls    int32
	lastAuth string
	authName string // header the token is expected on (default Authorization)
	failTool bool   // make tools/call return an MCP isError result
}

func newFakeMCPServer(t *testing.T, f *fakeMCPServer) *httptest.Server {
	t.Helper()
	if f.authName == "" {
		f.authName = "Authorization"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		f.lastAuth = r.Header.Get(f.authName)

		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": "2024-11-05", "serverInfo": map[string]any{"name": "Fake Miro"}}
		case "tools/list":
			result = map[string]any{"tools": []map[string]any{
				{
					"name":        "board_create",
					"description": "Create a board",
					"inputSchema": map[string]any{
						"type":       "object",
						"properties": map[string]any{"title": map[string]any{"type": "string"}},
						"required":   []string{"title"},
					},
				},
				{"name": "board_list", "description": "List boards"},
			}}
		case "tools/call":
			atomic.AddInt32(&f.calls, 1)
			args, _ := json.Marshal(req.Params.Arguments)
			result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": req.Params.Name + ":" + string(args)}},
				"isError": f.failTool,
			}
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
			return
		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0", "id": req.ID, "result": result,
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// importNativeToolSet imports the fake server as a native_mcp toolset and
// returns it with its stored tool defs.
func importNativeToolSet(t *testing.T, svc *Service, url string, enabled []string) (*models.ToolSet, []models.ToolDef) {
	t.Helper()
	ts, err := svc.ImportFromMCP(context.Background(), "0xowner", "Miro", "", url, "", "Bearer sekret", enabled, nil)
	if err != nil {
		t.Fatalf("ImportFromMCP: %v", err)
	}
	_, defs, err := svc.GetBySlug(ts.Slug)
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	return ts, defs
}

func TestImportFromMCP(t *testing.T) {
	svc, _ := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)

	ts, defs := importNativeToolSet(t, svc, srv.URL, []string{"board_create"})

	if ts.Kind != KindNativeMCP {
		t.Errorf("kind = %q, want %q", ts.Kind, KindNativeMCP)
	}
	if ts.McpURL != srv.URL || ts.BaseURL != srv.URL {
		t.Errorf("mcp_url = %q base_url = %q, want %q", ts.McpURL, ts.BaseURL, srv.URL)
	}
	if ts.Slug != "miro" || ts.Visibility != "private" || ts.Status != "active" {
		t.Errorf("toolset = %+v", ts)
	}
	if ts.Description != "Fake Miro" {
		t.Errorf("description = %q, want the upstream server name", ts.Description)
	}
	if ts.AuthType != "api_key" || ts.AuthParamName != "Authorization" {
		t.Errorf("auth = %q/%q", ts.AuthType, ts.AuthParamName)
	}
	if ts.CredentialEnc == "" || strings.Contains(ts.CredentialEnc, "sekret") {
		t.Errorf("credential must be stored encrypted, got %q", ts.CredentialEnc)
	}
	if string(ts.EnabledTools) != `["board_create"]` {
		t.Errorf("enabled_tools = %s", ts.EnabledTools)
	}

	if len(defs) != 2 {
		t.Fatalf("got %d tool defs, want 2", len(defs))
	}
	byName := map[string]models.ToolDef{}
	for _, d := range defs {
		byName[d.Name] = d
	}
	create, ok := byName["board_create"]
	if !ok {
		t.Fatalf("board_create missing from %+v", defs)
	}
	if create.Status != "active" || create.Description != "Create a board" {
		t.Errorf("board_create = %+v", create)
	}
	if create.HTTPMethod != "" || create.PathTemplate != "" {
		t.Errorf("native_mcp tools carry no REST shape, got %q %q", create.HTTPMethod, create.PathTemplate)
	}
	// The upstream JSON Schema is stored verbatim, not re-derived.
	var schema struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	}
	if err := json.Unmarshal([]byte(create.InputSchema), &schema); err != nil {
		t.Fatalf("input schema not valid JSON: %v", err)
	}
	if _, ok := schema.Properties["title"]; !ok || len(schema.Required) != 1 {
		t.Errorf("input schema lost detail: %s", create.InputSchema)
	}
	// A tool without an inputSchema still gets a callable empty object schema.
	if got := byName["board_list"].InputSchema; got != emptyInputSchema {
		t.Errorf("board_list schema = %q, want %q", got, emptyInputSchema)
	}
}

// TestImportFromMCPNoEnabledTools: omitting the allow-list leaves it nil, which
// means "every tool", matching openapi toolsets.
func TestImportFromMCPNoEnabledTools(t *testing.T) {
	svc, _ := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{})
	ts, _ := importNativeToolSet(t, svc, srv.URL, nil)
	if len(ts.EnabledTools) != 0 {
		t.Errorf("enabled_tools = %s, want empty", ts.EnabledTools)
	}
	if !toolEnabled(ts, "anything") {
		t.Error("an empty allow-list must enable every tool")
	}
}

// TestImportFromMCPSSRFGuard: the import handshake is behind the same SSRF
// guard as every other outbound call — a link-local metadata endpoint is
// refused before any request is made.
func TestImportFromMCPSSRFGuard(t *testing.T) {
	svc, _ := newTestService(t)
	for _, target := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/mcp",
	} {
		_, err := svc.ImportFromMCP(context.Background(), "0xowner", "Evil", "", target, "", "", nil, nil)
		if err == nil {
			t.Fatalf("ImportFromMCP(%s) must be rejected by the SSRF guard", target)
		}
		if !strings.Contains(err.Error(), "rejected") {
			t.Errorf("ImportFromMCP(%s) error = %v, want an SSRF rejection", target, err)
		}
	}
}

func TestExecutorNativeMCPCall(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, defs := importNativeToolSet(t, svc, srv.URL, nil)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_create",
		map[string]any{"title": "Sprint"}, 0)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if res.IsError {
		t.Fatalf("call failed: %+v", res)
	}
	if got := res.Content[0].Text; !strings.Contains(got, `board_create:{"title":"Sprint"}`) {
		t.Errorf("result text = %q", got)
	}
	if fake.lastAuth != "Bearer sekret" {
		t.Errorf("upstream saw auth header %q, want the decrypted credential", fake.lastAuth)
	}

	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 49 {
		t.Errorf("credits = %d, want 49 (one charged call)", user.Credits)
	}
	var logRow models.ToolCallLog
	if err := db.Where("tool_name = ?", "board_create").First(&logRow).Error; err != nil {
		t.Fatalf("audit row missing: %v", err)
	}
	if logRow.Status != "ok" || logRow.CreditCost != 1 {
		t.Errorf("audit row = %+v", logRow)
	}
}

// TestExecutorNativeMCPToolError: an upstream isError result is a served call —
// it is charged and logged as an error, but not dressed up as an HTTP status.
func TestExecutorNativeMCPToolError(t *testing.T) {
	svc, db := newTestService(t)
	srv := newFakeMCPServer(t, &fakeMCPServer{failTool: true})
	ts, defs := importNativeToolSet(t, svc, srv.URL, nil)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 0)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !res.IsError {
		t.Fatal("upstream isError must surface as an error result")
	}
	if strings.HasPrefix(res.Content[0].Text, "HTTP ") {
		t.Errorf("native_mcp errors must not be labelled with a synthetic HTTP status: %q", res.Content[0].Text)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 49 {
		t.Errorf("credits = %d, want 49 (a served call is charged)", user.Credits)
	}
}

// TestExecutorNativeMCPToolNotEnabled: a tool outside the allow-list is refused
// before the quota/spend gate — no upstream call, no credits, no audit row.
func TestExecutorNativeMCPToolNotEnabled(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, defs := importNativeToolSet(t, svc, srv.URL, []string{"board_create"})
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 0)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !res.IsError || !strings.Contains(res.Content[0].Text, "not enabled") {
		t.Fatalf("disabled tool should be refused, got %+v", res)
	}
	if got := atomic.LoadInt32(&fake.calls); got != 0 {
		t.Errorf("upstream called %d times, want 0", got)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 50 {
		t.Errorf("credits = %d, want 50 (a refused tool costs nothing)", user.Credits)
	}
	var logs int64
	db.Model(&models.ToolCallLog{}).Count(&logs)
	if logs != 0 {
		t.Errorf("%d audit rows written, want 0 (refused before the gate)", logs)
	}

	// The allow-listed tool still works.
	if res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_create",
		map[string]any{"title": "x"}, 0); err != nil || res.IsError {
		t.Fatalf("allow-listed tool: res=%+v err=%v", res, err)
	}
}

// TestExecutorNativeMCPQuota: the per-toolset budget cap is inherited by the
// native branch — it lives in the wrapper, not in the HTTP path.
func TestExecutorNativeMCPQuota(t *testing.T) {
	svc, db := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, defs := importNativeToolSet(t, svc, srv.URL, nil)
	db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("daily_credit_quota", 1)
	ts.DailyCreditQuota = 1
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	if res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 0); err != nil || res.IsError {
		t.Fatalf("first call: res=%+v err=%v", res, err)
	}
	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "board_list", nil, 0)
	if err != nil || !res.IsError {
		t.Fatalf("quota-exceeded call should be denied: res=%+v err=%v", res, err)
	}
	if got := atomic.LoadInt32(&fake.calls); got != 1 {
		t.Errorf("upstream called %d times, want 1 (quota denial must not call upstream)", got)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 49 {
		t.Errorf("credits = %d, want 49", user.Credits)
	}
}

// TestLegendRunnerNativeMCP is the regression test behind "legend_adapter.go is
// not touched": the adapter works off GetBySlug + ToolDef rows, so a native_mcp
// toolset flows through it unchanged.
func TestLegendRunnerNativeMCP(t *testing.T) {
	svc, _ := newTestService(t)
	fake := &fakeMCPServer{}
	srv := newFakeMCPServer(t, fake)
	ts, _ := importNativeToolSet(t, svc, srv.URL, nil)
	runner := NewLegendToolRunner(svc, NewExecutor(svc, LocalSpendGate{}))

	tools, err := runner.ListTools(context.Background(), "0xowner", 0, []string{ts.Slug})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 2 {
		t.Fatalf("got %d tools, want 2: %+v", len(tools), tools)
	}
	if tools[0].Name != ts.Slug+"__board_create" {
		t.Errorf("tool name = %q, want the slug__tool namespace", tools[0].Name)
	}
	if len(tools[0].InputSchema) == 0 {
		t.Error("tool schema must be carried through to Legend")
	}

	// Owner calls are free, so this also exercises the ungated path.
	text, isErr, err := runner.CallTool(context.Background(), "0xowner", 0,
		ts.Slug+"__board_create", map[string]any{"title": "Legend"})
	if err != nil || isErr {
		t.Fatalf("CallTool: text=%q isErr=%v err=%v", text, isErr, err)
	}
	if !strings.Contains(text, `board_create:{"title":"Legend"}`) {
		t.Errorf("CallTool text = %q", text)
	}
	if got := atomic.LoadInt32(&fake.calls); got != 1 {
		t.Errorf("upstream called %d times, want 1", got)
	}
}
