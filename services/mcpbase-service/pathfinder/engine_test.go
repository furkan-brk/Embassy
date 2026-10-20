package pathfinder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/netguard"
)

// loopbackGuard allows the 127.0.0.0/8 range httptest servers bind to.
func loopbackGuard() *netguard.Guard { return netguard.New([]string{"127.0.0.0/8"}) }

// openAPIServer serves a minimal OpenAPI 3 doc at /openapi.json.
func openAPIServer(t *testing.T) *httptest.Server {
	t.Helper()
	const spec = `{
      "openapi": "3.0.0",
      "info": {"title": "Widget API", "version": "1.0"},
      "paths": {
        "/widgets": {"get": {"operationId": "listWidgets", "description": "List widgets"}}
      }
    }`
	mux := http.NewServeMux()
	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(spec))
	})
	return httptest.NewServer(mux)
}

// mcpServer serves a tiny JSON-RPC MCP endpoint at /mcp.
func mcpServer(t *testing.T, name string, tools []string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{"protocolVersion": "2024-11-05", "serverInfo": map[string]any{"name": name}},
			})
		case "tools/list":
			list := make([]map[string]any, 0, len(tools))
			for _, tn := range tools {
				list = append(list, map[string]any{"name": tn, "description": tn + " tool", "inputSchema": map[string]any{}})
			}
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{"tools": list},
			})
		default:
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
		}
	})
	return httptest.NewServer(mux)
}

func TestProbe_MCP(t *testing.T) {
	srv := mcpServer(t, "Envoy One", []string{"describe_project", "search", "fetch"})
	defer srv.Close()
	eng := New(Config{}, loopbackGuard())

	cand, ok := eng.probe(context.Background(), "network", "", srv.URL)
	if !ok {
		t.Fatal("expected a candidate")
	}
	if cand.Kind != "mcp" {
		t.Fatalf("kind = %q, want mcp", cand.Kind)
	}
	if cand.Name != "Envoy One" {
		t.Fatalf("name = %q, want Envoy One", cand.Name)
	}
	if cand.ToolCount != 3 {
		t.Fatalf("tool_count = %d, want 3", cand.ToolCount)
	}
	// describe_project must not leak into the feature list.
	for _, f := range cand.Features {
		if strings.Contains(f, "describe_project") {
			t.Fatalf("describe_project leaked into features: %v", cand.Features)
		}
	}
	if cand.Suggested != "mcp_base" {
		t.Fatalf("suggested = %q, want mcp_base", cand.Suggested)
	}
}

func TestProbe_OpenAPI(t *testing.T) {
	srv := openAPIServer(t)
	defer srv.Close()
	eng := New(Config{}, loopbackGuard())

	cand, ok := eng.probe(context.Background(), "docker", "widget-svc", srv.URL)
	if !ok {
		t.Fatal("expected a candidate")
	}
	if cand.Kind != "openapi" {
		t.Fatalf("kind = %q, want openapi", cand.Kind)
	}
	if cand.Name != "Widget API" {
		t.Fatalf("name = %q, want Widget API", cand.Name)
	}
	if cand.ToolCount != 1 {
		t.Fatalf("tool_count = %d, want 1", cand.ToolCount)
	}
	if !strings.HasSuffix(cand.SpecURL, "/openapi.json") {
		t.Fatalf("spec_url = %q", cand.SpecURL)
	}
	if cand.Suggested != "toolset" {
		t.Fatalf("suggested = %q, want toolset", cand.Suggested)
	}
}

func TestProbe_SSRFBlocked(t *testing.T) {
	// A guard with no allow-list rejects the loopback httptest server.
	srv := openAPIServer(t)
	defer srv.Close()
	eng := New(Config{}, netguard.New(nil))

	if _, ok := eng.probe(context.Background(), "network", "", srv.URL); ok {
		t.Fatal("expected SSRF guard to block a loopback probe")
	}
}

func TestDedup_SameServiceFromTwoSources(t *testing.T) {
	// The same MCP endpoint found via a docker published port and again via the
	// network sweep must collapse to one candidate.
	got := dedup([]discovery.Candidate{
		{Source: "docker", Kind: "mcp", BaseURL: "http://host:1", McpURL: "http://host:1/mcp"},
		{Source: "network", Kind: "mcp", BaseURL: "http://host:1", McpURL: "http://host:1/mcp"},
	})
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1 (deduped by mcp_url)", len(got))
	}
}

func TestEnabled(t *testing.T) {
	if New(Config{}, loopbackGuard()).Enabled() {
		t.Fatal("empty config should be disabled")
	}
	if !New(Config{Docker: true}, loopbackGuard()).Enabled() {
		t.Fatal("docker source should enable")
	}
	if !New(Config{ProjectDir: "/tmp"}, loopbackGuard()).Enabled() {
		t.Fatal("project dir should enable")
	}
	if !New(Config{CIDRs: []string{"10.0.0.0/24"}}, loopbackGuard()).Enabled() {
		t.Fatal("cidrs should enable")
	}
}
