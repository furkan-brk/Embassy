package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/shared/testutil"
)

// authCapturingMCPServer is fakeMCPServer plus a hook that records the
// Authorization header on every request — proving the proxy actually
// forwarded the base's credential upstream, which is the whole point of it.
func authCapturingMCPServer(t *testing.T, tools []map[string]any, seenAuth *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seenAuth = r.Header.Get("Authorization")
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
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
			write(map[string]any{"protocolVersion": "2024-11-05", "serverInfo": map[string]any{"name": "erp"}})
		case "tools/list":
			write(map[string]any{"tools": tools})
		case "tools/call":
			write(map[string]any{"content": []map[string]any{{"type": "text", "text": "42 orders"}}, "isError": false})
		}
	}))
}

func TestProxyListToolsAndCallToolForwardTheCredentialButNeverReturnIt(t *testing.T) {
	var seenAuth string
	srv := authCapturingMCPServer(t, []map[string]any{
		{"name": "list_orders", "description": "List orders", "inputSchema": map[string]any{"type": "object"}},
	}, &seenAuth)
	defer srv.Close()

	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	base, err := svc.CreateBase(context.Background(), testWallet, BaseInput{
		Name: "erp", McpURL: srv.URL, AuthHeader: "Authorization", AuthToken: "secret-tok",
	})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}

	tools, err := svc.ProxyListTools(context.Background(), testWallet, base.ID)
	if err != nil {
		t.Fatalf("ProxyListTools: %v", err)
	}
	if len(tools) != 1 || tools[0].Name != "list_orders" {
		t.Fatalf("tools = %+v, want 1 tool named list_orders", tools)
	}
	if seenAuth != "secret-tok" {
		t.Fatalf("upstream saw Authorization %q, want the decrypted token", seenAuth)
	}

	// The decrypted token must never appear in what ProxyListTools returns to
	// the caller — it is a []mcp.Tool, which structurally cannot carry it, but
	// this pins that invariant against a future field addition.
	raw, _ := json.Marshal(tools)
	if strings.Contains(string(raw), "secret-tok") {
		t.Fatalf("proxy response leaked the credential: %s", raw)
	}

	seenAuth = "" // isolate the next call's assertion
	result, err := svc.ProxyCallTool(context.Background(), testWallet, base.ID, "list_orders", map[string]any{})
	if err != nil {
		t.Fatalf("ProxyCallTool: %v", err)
	}
	if result == nil || len(result.Content) == 0 || result.Content[0].Text != "42 orders" {
		t.Fatalf("ProxyCallTool result = %+v", result)
	}
	if seenAuth != "secret-tok" {
		t.Fatalf("tools/call upstream saw Authorization %q, want the decrypted token", seenAuth)
	}
}

func TestProxyForeignWalletIsNotFoundNotForbidden(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	base := seedBase(t, svc, "erp", "http://127.0.0.1:1/mcp")

	if _, err := svc.ProxyListTools(context.Background(), "0xother", base.ID); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("ProxyListTools foreign wallet err = %v, want ErrBaseNotFound", err)
	}
	if _, err := svc.ProxyCallTool(context.Background(), "0xother", base.ID, "x", nil); !errors.Is(err, ErrBaseNotFound) {
		t.Errorf("ProxyCallTool foreign wallet err = %v, want ErrBaseNotFound", err)
	}
}

func TestProxyWithoutIntrospectorIsNotConfigured(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key") // no SetIntrospector
	base := seedBase(t, svc, "erp", "http://127.0.0.1:1/mcp")

	if _, err := svc.ProxyListTools(context.Background(), testWallet, base.ID); !errors.Is(err, ErrProxyNotConfigured) {
		t.Errorf("err = %v, want ErrProxyNotConfigured", err)
	}
}

func TestProxyRejectsABaseWithNoMcpURL(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))
	// A discovery-only embassy (no upstream) is a valid McpBase row but has
	// nothing to proxy tool calls to.
	base, err := svc.CreateBase(context.Background(), testWallet, BaseInput{Name: "discovery-only", McpURL: "-"})
	if err != nil {
		t.Fatalf("CreateBase: %v", err)
	}
	// McpURL is required by BaseInput's binding in the HTTP layer, but the
	// service itself doesn't re-validate it — model it directly to exercise
	// ListMCPTools'/CallMCPTool's own empty-URL guard.
	base.McpURL = ""
	if err := db.Save(base).Error; err != nil {
		t.Fatalf("clear mcp_url: %v", err)
	}

	if _, err := svc.ProxyListTools(context.Background(), testWallet, base.ID); err == nil {
		t.Error("expected an error for a base with no mcp_url")
	}
}
