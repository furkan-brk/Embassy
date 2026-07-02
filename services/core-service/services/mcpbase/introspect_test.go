package mcpbase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/backend/pkg/models"
	"github.com/agenttale/backend/pkg/netguard"
)

// loopbackGuard allows 127.0.0.0/8 so tests can hit httptest servers.
func loopbackGuard() *netguard.Guard {
	return netguard.New([]string{"127.0.0.0/8", "::1/128"})
}

// fakeMCPServer serves a minimal MCP JSON-RPC surface for tests.
func fakeMCPServer(t *testing.T, serverName string, tools []map[string]any, describe map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		write := func(result any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		switch req.Method {
		case "initialize":
			write(map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": serverName},
			})
		case "tools/list":
			write(map[string]any{"tools": tools})
		case "tools/call":
			var params struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(req.Params, &params)
			if params.Name == "describe_project" && describe != nil {
				text, _ := json.Marshal(describe)
				write(map[string]any{"content": []map[string]any{{"type": "text", "text": string(text)}}})
				return
			}
			write(map[string]any{"content": []map[string]any{{"type": "text", "text": "ok"}}, "isError": false})
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]any{"code": -32601, "message": "not found"}})
		}
	}))
}

func TestIntrospectMCP(t *testing.T) {
	srv := fakeMCPServer(t, "erp-server", []map[string]any{
		{"name": "list_orders", "description": "List all orders", "inputSchema": map[string]any{"type": "object"}},
		{"name": "create_order", "description": "", "inputSchema": map[string]any{"type": "object"}},
		{"name": "describe_project", "description": "self", "inputSchema": map[string]any{"type": "object"}},
	}, map[string]any{"name": "ERP System", "features": []string{"Order management", "List all orders"}})
	defer srv.Close()

	in := NewIntrospector(loopbackGuard())
	base := &models.McpBase{Name: "fallback", McpURL: srv.URL}
	p, err := in.Introspect(context.Background(), base, "")
	if err != nil {
		t.Fatalf("Introspect: %v", err)
	}

	if p.Name != "ERP System" {
		t.Errorf("name = %q, want %q (describe_project should win)", p.Name, "ERP System")
	}
	if len(p.Endpoints) != 2 {
		t.Fatalf("endpoints = %d, want 2 (describe_project excluded)", len(p.Endpoints))
	}
	if p.Endpoints[0].Method != "MCP" || p.Endpoints[0].Path != "list_orders" {
		t.Errorf("endpoint[0] = %+v", p.Endpoints[0])
	}
	// Features: "List all orders" (tool desc), "create_order" (name fallback),
	// "Order management" (describe merge; "List all orders" deduped).
	joined := strings.Join(p.Features, "|")
	for _, want := range []string{"List all orders", "create_order", "Order management"} {
		if !strings.Contains(joined, want) {
			t.Errorf("features missing %q: %v", want, p.Features)
		}
	}
	if len(p.Features) != 3 {
		t.Errorf("features = %v, want 3 entries (dedup)", p.Features)
	}
}

func TestIntrospectOpenAPIFallback(t *testing.T) {
	spec := `{"openapi":"3.0.0","info":{"title":"Legacy CRM"},"paths":{
		"/v1/customers":{"get":{"operationId":"listCustomers","summary":"List customers"}}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/openapi.json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(spec))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	in := NewIntrospector(loopbackGuard())
	// McpURL points nowhere (connection refused) → OpenAPI fallback via BaseURL.
	base := &models.McpBase{Name: "crm", McpURL: "http://127.0.0.1:1/mcp", BaseURL: srv.URL}
	p, err := in.Introspect(context.Background(), base, "")
	if err != nil {
		t.Fatalf("Introspect fallback: %v", err)
	}
	if p.Name != "Legacy CRM" {
		t.Errorf("name = %q, want Legacy CRM", p.Name)
	}
	if len(p.Endpoints) != 1 || p.Endpoints[0].Method != "GET" {
		t.Errorf("endpoints = %+v", p.Endpoints)
	}
}

func TestIntrospectBothUnreachable(t *testing.T) {
	in := NewIntrospector(loopbackGuard())
	base := &models.McpBase{McpURL: "http://127.0.0.1:1/mcp"}
	if _, err := in.Introspect(context.Background(), base, ""); err == nil {
		t.Fatal("expected error when MCP is down and no BaseURL fallback exists")
	}
}

func TestBuildCaseInputs(t *testing.T) {
	t.Parallel()

	profiles := []*ProjectProfile{
		{Name: "A", BaseURL: "http://a", Features: []string{"f1"},
			Endpoints: []ProfileEndpoint{{Method: "GET", Path: "/x"}}},
		{Name: "B", BaseURL: "http://b", Features: []string{"f2"},
			Endpoints: []ProfileEndpoint{{Method: "POST", Path: "/y"}}},
		{Name: "C", BaseURL: "http://c", Features: []string{"f3"}},
	}

	c1, err := buildCase1Input(profiles)
	if err != nil {
		t.Fatalf("case1: %v", err)
	}
	var parsed1 struct {
		Projects []struct {
			Name     string   `json:"name"`
			Features []string `json:"features"`
		} `json:"projects"`
	}
	if err := json.Unmarshal([]byte(c1), &parsed1); err != nil {
		t.Fatalf("case1 unmarshal: %v", err)
	}
	if len(parsed1.Projects) != 3 || parsed1.Projects[2].Name != "C" {
		t.Errorf("case1 projects = %+v", parsed1.Projects)
	}

	c2, err := buildCase2Input(profiles)
	if err != nil {
		t.Fatalf("case2: %v", err)
	}
	merged, err := mergeEndpoints(c2)
	if err != nil {
		t.Fatalf("case2 input must satisfy mergeEndpoints: %v", err)
	}
	if len(merged) != 2 {
		t.Errorf("merged = %+v, want 2", merged)
	}
}
