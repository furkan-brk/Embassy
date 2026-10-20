package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

// fakeDiscoveryEmbassy serves an MCP endpoint whose Pathfinder tool returns a
// fixed candidate list. toolNames are the tool names it answers to (a
// pre-rename embassy answers only discover_services); any other tools/call
// gets cmd/mcpbase's "unknown tool: <name>" error. It records every called
// tool name.
func fakeDiscoveryEmbassy(t *testing.T, candidatesJSON string, toolNames ...string) (*httptest.Server, func() []string) {
	t.Helper()
	if len(toolNames) == 0 {
		toolNames = []string{pathfinderToolName}
	}
	var (
		mu     sync.Mutex
		called []string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			list := make([]map[string]any, 0, len(toolNames))
			for _, n := range toolNames {
				list = append(list, map[string]any{"name": n, "inputSchema": map[string]any{}})
			}
			write(map[string]any{"tools": list})
		case "tools/call":
			mu.Lock()
			called = append(called, req.Params.Name)
			mu.Unlock()
			for _, n := range toolNames {
				if req.Params.Name == n {
					write(map[string]any{"content": []map[string]any{{"type": "text", "text": candidatesJSON}}})
					return
				}
			}
			write(map[string]any{"content": []map[string]any{{"type": "text", "text": "unknown tool: " + req.Params.Name}}, "isError": true})
		default:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID,
				"error": map[string]any{"code": -32601, "message": "not found"}})
		}
	}))
	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), called...)
	}
}

const twoCandidates = `[
  {"source":"docker","name":"orders","mcp_url":"http://orders:8090/mcp","kind":"mcp","tool_count":4,"suggested":"mcp_base"},
  {"source":"project","name":"Billing API","spec_url":"/app/openapi.json","kind":"spec_file","tool_count":7,"suggested":"toolset"}
]`

func TestDiscover_ReturnsCandidates(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	embassy, called := fakeDiscoveryEmbassy(t, twoCandidates)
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
	if c := called(); len(c) != 1 || c[0] != pathfinderToolName {
		t.Errorf("tools called = %v, want only %s", c, pathfinderToolName)
	}
}

func TestDiscover_FallsBackToLegacyToolOnPreRenameEmbassy(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	embassy, called := fakeDiscoveryEmbassy(t, twoCandidates, legacyDiscoverToolName)
	defer embassy.Close()
	base := seedBase(t, svc, "Old Envoy", embassy.URL)

	got, err := svc.Discover(context.Background(), base.ID, testWallet)
	if err != nil {
		t.Fatalf("Discover against a pre-rename embassy: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("candidates = %d, want 2", len(got))
	}
	want := []string{pathfinderToolName, legacyDiscoverToolName}
	if c := called(); strings.Join(c, ",") != strings.Join(want, ",") {
		t.Errorf("tools called = %v, want %v", c, want)
	}
}

func TestDiscover_NoFallbackOnOtherToolErrors(t *testing.T) {
	// "discovery is not enabled" is a real answer from a post-rename embassy;
	// it must surface as-is, not trigger a second call to the legacy name.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		var result any = map[string]any{}
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": "2024-11-05", "serverInfo": map[string]any{"name": "embassy"}}
		case "tools/call":
			if req.Params.Name != pathfinderToolName {
				t.Errorf("unexpected fallback call to %q", req.Params.Name)
			}
			result = map[string]any{"content": []map[string]any{{"type": "text", "text": "discovery is not enabled on this embassy"}}, "isError": true}
		}
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer srv.Close()

	in := NewIntrospector(loopbackGuard())
	_, err := in.DiscoverServices(context.Background(), &models.McpBase{McpURL: srv.URL}, "")
	if err == nil || !strings.Contains(err.Error(), "not enabled") {
		t.Fatalf("err = %v, want the embassy's 'not enabled' error", err)
	}
}

// TestDiscover_NeverWritesToDB locks the invariant that discovery only returns
// candidates: even when the embassy suggests registering one as a McpBase,
// Discover issues no INSERT/UPDATE/DELETE/raw statement, and CreateBase stays
// the only registration path.
func TestDiscover_NeverWritesToDB(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	svc.SetIntrospector(NewIntrospector(loopbackGuard()))

	embassy, _ := fakeDiscoveryEmbassy(t, twoCandidates)
	defer embassy.Close()
	base := seedBase(t, svc, "Envoy", embassy.URL)

	var before int64
	if err := db.Model(&models.McpBase{}).Count(&before).Error; err != nil {
		t.Fatal(err)
	}

	// Registered after seeding: from here on any write statement on this DB
	// handle is recorded.
	var (
		mu     sync.Mutex
		writes []string
	)
	record := func(kind string) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			mu.Lock()
			writes = append(writes, kind+" "+tx.Statement.Table)
			mu.Unlock()
		}
	}
	cb := db.Callback()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(cb.Create().Before("gorm:create").Register("test:no-write-create", record("create")))
	must(cb.Update().Before("gorm:update").Register("test:no-write-update", record("update")))
	must(cb.Delete().Before("gorm:delete").Register("test:no-write-delete", record("delete")))
	must(cb.Raw().Before("gorm:raw").Register("test:no-write-raw", record("raw")))
	t.Cleanup(func() {
		_ = cb.Create().Remove("test:no-write-create")
		_ = cb.Update().Remove("test:no-write-update")
		_ = cb.Delete().Remove("test:no-write-delete")
		_ = cb.Raw().Remove("test:no-write-raw")
	})

	got, err := svc.Discover(context.Background(), base.ID, testWallet)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("candidates = %d, want 2", len(got))
	}

	mu.Lock()
	defer mu.Unlock()
	if len(writes) != 0 {
		t.Fatalf("Discover wrote to the DB: %v", writes)
	}
	var after int64
	if err := db.Model(&models.McpBase{}).Count(&after).Error; err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("mcp_bases rows %d → %d; Discover must never register a base", before, after)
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
