package toolgate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// gateHandler is the minimal mcp.Handler over a Gate (cmd/mcpbase adds
// describe_project / pathfinder on top).
type gateHandler struct{ g *Gate }

func (h gateHandler) ServerName() string { return "wms-test" }
func (h gateHandler) ListTools(context.Context) ([]mcp.Tool, error) {
	return h.g.AgentTools(), nil
}
func (h gateHandler) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	return h.g.Call(ctx, name, args)
}

func newTestGate(t *testing.T) (*Gate, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `","sku":"` + r.URL.Query().Get("sku") + `"}`))
	}))
	t.Cleanup(upstream.Close)
	c, _, _ := newCatalog(t)
	g := &Gate{ServiceID: "wms", Catalog: c, Guard: netguard.New([]string{"127.0.0.1/32"}),
		Exec: &Executor{BaseURL: upstream.URL, Guard: netguard.New([]string{"127.0.0.1/32"})}}
	if _, _, err := g.Bootstrap(ctx, wmsSpec(t), "op"); err != nil {
		t.Fatal(err)
	}
	return g, upstream
}

func TestMCPServer_SDKClient_2025_06_18(t *testing.T) {
	g, _ := newTestGate(t)
	srv := httptest.NewServer(NewMCPHandler(gateHandler{g}, 1<<20))
	defer srv.Close()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "inspector-like", Version: "1"}, nil)
	sess, err := client.Connect(ctx, &sdkmcp.StreamableClientTransport{Endpoint: srv.URL},
		&sdkmcp.ClientSessionOptions{ProtocolVersion: "2025-06-18"})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	if v := sess.InitializeResult().ProtocolVersion; v != "2025-06-18" {
		t.Fatalf("negotiated %q, want 2025-06-18", v)
	}
	if err := sess.Ping(ctx, nil); err != nil {
		t.Fatalf("ping: %v", err)
	}
	list, err := sess.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range list.Tools {
		names = append(names, tl.Name)
	}
	// Only agent-enabled, non-confidential tools are listed (consignee tools are Confidential).
	sort.Strings(names)
	if strings.Join(names, ",") != "get_low_stock,get_stock" {
		t.Fatalf("tools/list = %v", names)
	}
	res, err := sess.CallTool(ctx, &sdkmcp.CallToolParams{Name: "get_stock", Arguments: map[string]any{"sku": "A-1"}})
	if err != nil || res.IsError {
		t.Fatalf("call: %+v %v", res, err)
	}
	if txt := res.Content[0].(*sdkmcp.TextContent).Text; !strings.Contains(txt, `"sku":"A-1"`) {
		t.Fatalf("result: %s", txt)
	}
	// A confidential tool is not callable, even by name.
	res, err = sess.CallTool(ctx, &sdkmcp.CallToolParams{Name: "list_consignees", Arguments: map[string]any{}})
	if err == nil && !res.IsError {
		t.Fatal("confidential tool callable over MCP")
	}
}

// An older client asking for 2024-11-05 still works; so does a plain JSON-RPC
// POST (the platform proxies and existing node tests send one).
func TestMCPServer_OlderRevisionAndPlainJSON(t *testing.T) {
	g, _ := newTestGate(t)
	srv := httptest.NewServer(NewMCPHandler(gateHandler{g}, 1<<20))
	defer srv.Close()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "old", Version: "1"}, nil)
	sess, err := client.Connect(ctx, &sdkmcp.StreamableClientTransport{Endpoint: srv.URL},
		&sdkmcp.ClientSessionOptions{ProtocolVersion: "2024-11-05"})
	if err != nil {
		t.Fatal(err)
	}
	if v := sess.InitializeResult().ProtocolVersion; v != "2024-11-05" {
		t.Fatalf("negotiated %q", v)
	}
	sess.Close()

	post := func(body string) (int, string) {
		req, _ := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	code, body := post(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}`)
	if code != 200 || !strings.Contains(body, `"protocolVersion":"2025-06-18"`) {
		t.Fatalf("initialize: %d %s", code, body)
	}
	code, body = post(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if code != 200 || !strings.Contains(body, "get_stock") || strings.Contains(body, "list_consignees") {
		t.Fatalf("tools/list: %d %s", code, body)
	}
}

func TestGate_AdminPort(t *testing.T) {
	g, _ := newTestGate(t)
	res, err := g.ListTools(ctx, "confidential", "")
	if err != nil || len(res["tools"].([]map[string]any)) != 2 {
		t.Fatalf("confidential list: %v %v", res, err)
	}
	if _, err := g.ListTools(ctx, "secret", ""); !errors.Is(err, ErrBadClass) {
		t.Fatalf("bad class: %v", err)
	}
	if _, err := g.UpdateTool(ctx, "op", "list_consignees", map[string]any{"agent_enabled": true}); !errors.Is(err, ErrConfidentialAgent) {
		t.Fatalf("enable confidential via API: %v", err)
	}
	out, err := g.UpdateTool(ctx, "op", "get_stock", map[string]any{"data_class": "public"})
	if err != nil || out["data_class"] != ClassPublic {
		t.Fatalf("update: %v %v", out, err)
	}
	p, err := g.TestTool(ctx, "op", "get_stock", map[string]any{"args": map[string]any{"sku": "B-2"}})
	if err != nil || p["ok"] != true || !strings.Contains(p["preview"].(string), "B-2") {
		t.Fatalf("test: %v %v", p, err)
	}

	// Import preview → pending diff → confirm.
	var spec map[string]any
	_ = json.Unmarshal(wmsSpec(t), &spec)
	spec["paths"].(map[string]any)["/health"] = map[string]any{"get": map[string]any{"operationId": "health",
		"responses": map[string]any{"200": map[string]any{"description": "ok"}}}}
	raw, _ := json.Marshal(spec)
	imp, err := g.ImportService(ctx, "op", map[string]any{"spec": string(raw)})
	if err != nil {
		t.Fatal(err)
	}
	d := imp["pending"].(*Diff)
	if d == nil || len(d.Changes) != 1 || d.Changes[0].Name != "health" {
		t.Fatalf("pending: %+v", d)
	}
	if _, err := g.ConfirmImport(ctx, "op", map[string]any{"diff_id": d.ID}); err != nil {
		t.Fatal(err)
	}
	if _, ok := g.Catalog.Get("health"); !ok {
		t.Fatal("confirmed tool missing")
	}
	if _, err := g.ImportService(ctx, "op", map[string]any{}); err == nil {
		t.Fatal("empty import accepted")
	}
	if _, err := g.ResyncService(ctx, "op", "wms"); err == nil {
		t.Fatal("resync without a source should fail")
	}
	g.SpecSource = func(context.Context) ([]byte, error) { return wmsSpec(t), nil }
	rs, err := g.ResyncService(ctx, "op", "wms")
	if err != nil || rs["pending"].(*Diff) == nil {
		t.Fatalf("resync: %v %v", rs, err)
	}
	if _, err := g.DiscoverServices(ctx, "op", nil); err == nil {
		t.Fatal("discovery without engine should fail")
	}
	// Unknown / disabled tools over Call.
	r, _ := g.Call(ctx, "nope", nil)
	if !r.IsError {
		t.Fatal("unknown tool call succeeded")
	}
	var _ = openapi.Tool{}
}
