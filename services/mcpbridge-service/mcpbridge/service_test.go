package mcpbridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

const testSpec = `{
  "openapi": "3.0.3",
  "info": {"title": "Test API"},
  "paths": {
    "/items/{id}": {
      "get": {
        "operationId": "getItem",
        "parameters": [
          {"name": "id", "in": "path", "required": true, "schema": {"type": "integer"}},
          {"name": "verbose", "in": "query", "schema": {"type": "boolean"}}
        ]
      }
    },
    "/items": {
      "post": {
        "operationId": "createItem",
        "requestBody": {
          "required": true,
          "content": {"application/json": {"schema": {
            "type": "object", "properties": {"name": {"type": "string"}}
          }}}
        }
      }
    }
  }
}`

// newTestService returns a Service whose SSRF guard allows loopback so
// httptest upstreams work, plus the per-test DB.
func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(cache.NewStore(), "unit-test-master-key", []string{"127.0.0.0/8", "::1/128"}), db
}

func importTestToolSet(t *testing.T, svc *Service, baseURL string) (*models.ToolSet, []models.ToolDef) {
	t.Helper()
	ts, defs, _, err := svc.ImportFromSpec("0xowner", ImportRequest{
		Name:          "Test API",
		BaseURL:       baseURL,
		SpecJSON:      testSpec,
		AuthType:      "api_key",
		AuthParamName: "X-Up-Key",
		Credential:    "sekret",
	})
	if err != nil {
		t.Fatalf("ImportFromSpec: %v", err)
	}
	return ts, defs
}

func TestImportFromSpec(t *testing.T) {
	svc, _ := newTestService(t)
	ts, defs, _, err := svc.ImportFromSpec("0xowner", ImportRequest{
		Name:     "My Cool API!",
		BaseURL:  "http://127.0.0.1:9",
		SpecJSON: testSpec,
	})
	if err != nil {
		t.Fatalf("ImportFromSpec: %v", err)
	}
	if ts.Slug != "my-cool-api" {
		t.Errorf("slug = %q", ts.Slug)
	}
	if ts.Visibility != "private" || ts.SpendCost != 1 {
		t.Errorf("defaults wrong: %+v", ts)
	}
	if len(defs) != 2 {
		t.Fatalf("defs = %d, want 2", len(defs))
	}

	// Slug collision → suffixed.
	ts2, _, _, err := svc.ImportFromSpec("0xowner", ImportRequest{
		Name: "My Cool API", BaseURL: "http://127.0.0.1:9", SpecJSON: testSpec,
	})
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if ts2.Slug != "my-cool-api-2" {
		t.Errorf("collision slug = %q", ts2.Slug)
	}
}

func TestImportValidation(t *testing.T) {
	svc, _ := newTestService(t)
	// neither spec source provided
	if _, _, _, err := svc.ImportFromSpec("0xo", ImportRequest{Name: "x", BaseURL: "http://127.0.0.1"}); err == nil {
		t.Error("missing spec must fail")
	}
	// private base_url without allowlist
	bare := NewService(cache.NewStore(), "k", nil)
	if _, _, _, err := bare.ImportFromSpec("0xo", ImportRequest{
		Name: "x", BaseURL: "http://192.168.1.5", SpecJSON: testSpec,
	}); err == nil || !strings.Contains(err.Error(), "base_url rejected") {
		t.Errorf("private base_url must be rejected, got %v", err)
	}
}

func TestPublishAndList(t *testing.T) {
	svc, _ := newTestService(t)
	ts, _ := importTestToolSet(t, svc, "http://127.0.0.1:9")

	// Anonymous sees nothing while private.
	sets, _ := svc.ListToolSets("")
	if len(sets) != 0 {
		t.Errorf("anonymous should see 0 private toolsets, saw %d", len(sets))
	}
	// Non-owner cannot publish.
	if _, err := svc.Publish("0xother", ts.Slug, false); err != ErrForbidden {
		t.Errorf("non-owner publish: want ErrForbidden, got %v", err)
	}
	if _, err := svc.Publish("0xowner", ts.Slug, false); err != nil {
		t.Fatalf("owner publish: %v", err)
	}
	sets, _ = svc.ListToolSets("")
	if len(sets) != 1 {
		t.Errorf("published toolset should be listed, saw %d", len(sets))
	}
}

func TestExecutorCall(t *testing.T) {
	svc, db := newTestService(t)

	var gotPath, gotQuery, gotKey, gotBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotKey = r.Header.Get("X-Up-Key")
		buf := new(strings.Builder)
		b := make([]byte, 4096)
		for {
			n, err := r.Body.Read(b)
			buf.Write(b[:n])
			if err != nil {
				break
			}
		}
		gotBody = buf.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	exec := NewExecutor(svc, LocalSpendGate{})

	// Owner call: path + query routing, credential header, no charge.
	res, err := exec.Call(context.Background(), ts, defs, "0xowner", "mcp", "getItem",
		map[string]any{"id": 42, "verbose": true, "hax": "1"}, 0)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected error result: %+v", res)
	}
	if gotPath != "/items/42" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotQuery, "verbose=true") {
		t.Errorf("query = %q", gotQuery)
	}
	if strings.Contains(gotQuery, "hax") {
		t.Errorf("undeclared arg leaked into query: %q", gotQuery)
	}
	if gotKey != "sekret" {
		t.Errorf("credential header = %q", gotKey)
	}

	// Body routing.
	if _, err := exec.Call(context.Background(), ts, defs, "0xowner", "mcp", "createItem",
		map[string]any{"body": map[string]any{"name": "thing"}}, 0); err != nil {
		t.Fatalf("createItem: %v", err)
	}
	if !strings.Contains(gotBody, `"name":"thing"`) {
		t.Errorf("body = %q", gotBody)
	}

	// Unknown tool → IsError result, not Go error.
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "mcp", "nope", nil, 0)
	if err != nil || !res.IsError {
		t.Errorf("unknown tool: res=%+v err=%v", res, err)
	}

	// Owner calls are free.
	var logs []models.ToolCallLog
	db.Find(&logs)
	if len(logs) == 0 {
		t.Fatal("audit log empty")
	}
	for _, l := range logs {
		if l.CreditCost != 0 {
			t.Errorf("owner call charged: %+v", l)
		}
	}
}

func TestExecutorSpendGate(t *testing.T) {
	svc, db := newTestService(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`ok`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 3})
	exec := NewExecutor(svc, LocalSpendGate{})

	// Non-owner pays SpendCost (1).
	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}, 0)
	if err != nil || res.IsError {
		t.Fatalf("call: res=%+v err=%v", res, err)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 2 {
		t.Errorf("credits = %d, want 2", user.Credits)
	}

	var lg models.ToolCallLog
	db.Where("caller_wallet = ?", "0xcaller").Order("id DESC").First(&lg)
	if lg.CreditCost != 1 || lg.SpendTxRef != "local" || lg.Status != "ok" {
		t.Errorf("audit row = %+v", lg)
	}
	var ledger models.CreditLedgerEntry
	if err := db.Where("user_wallet = ?", "0xcaller").First(&ledger).Error; err != nil {
		t.Fatalf("ledger entry missing: %v", err)
	}
	if ledger.Delta != -1 || ledger.BalanceAfter != 2 {
		t.Errorf("ledger = %+v", ledger)
	}

	// Drain credits → denied, upstream untouched.
	db.Model(&models.User{}).Where("wallet_address = ?", "0xcaller").Update("credits", 0)
	res, err = exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}, 0)
	if err != nil || !res.IsError {
		t.Fatalf("broke wallet should be denied: res=%+v err=%v", res, err)
	}
	// Fresh struct: reusing lg (which has the ok row's primary key set) would
	// make GORM add `id = <ok row>` as a condition and never match the denied row.
	var denied models.ToolCallLog
	if err := db.Where("caller_wallet = ? AND status = ?", "0xcaller", "denied").First(&denied).Error; err != nil {
		t.Fatalf("denied audit row missing: %v", err)
	}
	if denied.Error != "insufficient credits" {
		t.Errorf("denied audit row = %+v", denied)
	}
}

func TestUpdateCredentialOwnerOnly(t *testing.T) {
	svc, _ := newTestService(t)
	ts, _ := importTestToolSet(t, svc, "http://127.0.0.1:9")
	if err := svc.UpdateCredential("0xother", ts.Slug, "new", "", "", ""); err != ErrForbidden {
		t.Errorf("non-owner credential update: want ErrForbidden, got %v", err)
	}
	if err := svc.UpdateCredential("0xowner", ts.Slug, "new", "bearer", "", ""); err != nil {
		t.Errorf("owner credential update: %v", err)
	}
	got, _, _ := svc.GetBySlug(ts.Slug)
	if got.AuthType != "bearer" {
		t.Errorf("auth type not updated: %+v", got.AuthType)
	}
	if got.CredentialEnc == ts.CredentialEnc {
		t.Error("credential ciphertext unchanged")
	}
}

func TestDeleteToolSet(t *testing.T) {
	svc, db := newTestService(t)
	ts, _ := importTestToolSet(t, svc, "http://127.0.0.1:9")
	if err := svc.DeleteToolSet("0xother", ts.Slug, false); err != ErrForbidden {
		t.Errorf("non-owner delete: want ErrForbidden, got %v", err)
	}
	// Admin may delete someone else's toolset.
	if err := svc.DeleteToolSet("0xadmin", ts.Slug, true); err != nil {
		t.Fatalf("admin delete: %v", err)
	}
	if _, _, err := svc.GetBySlug(ts.Slug); err != ErrNotFound {
		t.Errorf("toolset should be gone, got %v", err)
	}
	var defCount int64
	db.Model(&models.ToolDef{}).Count(&defCount)
	if defCount != 0 {
		t.Errorf("tool defs orphaned: %d", defCount)
	}
}
