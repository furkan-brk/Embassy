package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenttale/shared/testutil"
)

// fakeDiscoveryEmbassy serves an MCP endpoint whose discover_services tool
// returns a fixed candidate list.
func fakeDiscoveryEmbassy(t *testing.T, candidatesJSON string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		write := func(result any) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		switch req.Method {
		case "initialize":
			write(map[string]any{"protocolVersion": "2024-11-05", "serverInfo": map[string]any{"name": "embassy"}})
		case "tools/list":
			write(map[string]any{"tools": []map[string]any{{"name": "discover_services", "inputSchema": map[string]any{}}}})
		case "tools/call":
			if req.Params.Name != "discover_services" {
				write(map[string]any{"content": []map[string]any{{"type": "text", "text": "unknown"}}, "isError": true})
				return
			}
			write(map[string]any{"content": []map[string]any{{"type": "text", "text": candidatesJSON}}})
		default:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]any{"code": -32601, "message": "not found"}})
		}
	}))
}

func TestDiscover_ReturnsCandidates(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	const candidates = `[
      {"source":"docker","name":"orders","mcp_url":"http://orders:8090/mcp","kind":"mcp","tool_count":4,"suggested":"mcp_base"},
      {"source":"project","name":"Billing API","spec_url":"/app/openapi.json","kind":"spec_file","tool_count":7,"suggested":"toolset"}
    ]`
	embassy := fakeDiscoveryEmbassy(t, candidates)
	defer embassy.Close()

	base := seedBase(t, svc, "Envoy", embassy.URL)

	got, err := svc.Discover(context.Background(), base.ID, testWallet)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("candidates = %d, want 2: %+v", len(got), got)
	}
	if got[0].Kind != "mcp" || got[0].Suggested != "mcp_base" {
		t.Errorf("candidate[0] = %+v", got[0])
	}
	if got[1].Kind != "spec_file" || got[1].ToolCount != 7 {
		t.Errorf("candidate[1] = %+v", got[1])
	}
}

func TestDiscover_ForeignWalletNotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	base := seedBase(t, svc, "Envoy", "http://127.0.0.1:1/mcp")

	if _, err := svc.Discover(context.Background(), base.ID, "0xother"); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("foreign Discover err = %v, want ErrBaseNotFound", err)
	}
}
