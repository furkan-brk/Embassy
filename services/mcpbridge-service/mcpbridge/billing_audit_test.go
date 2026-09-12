package mcpbridge

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
)

// failingSpendGate passes the balance check but fails the actual charge — the
// shape of an on-chain gate whose tx submission fails after HasEnough said yes.
type failingSpendGate struct{ spends int32 }

func (g *failingSpendGate) HasEnough(context.Context, string, int64) (bool, error) {
	return true, nil
}

func (g *failingSpendGate) Spend(context.Context, string, int64, string) (string, error) {
	atomic.AddInt32(&g.spends, 1)
	return "", errors.New("chain unavailable")
}

// TestChargedErrorResponseCountsTowardQuota locks the audit finding that a 4xx
// upstream response is charged (executor charges everything below 500) and so
// must also consume the toolset's budget. Filtering quotaUsed on status="ok"
// let those calls bill the caller while counting as zero against the cap.
func TestChargedErrorResponseCountsTowardQuota(t *testing.T) {
	svc, db := newTestService(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"no such item"}`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}, 0)
	if err != nil || !res.IsError {
		t.Fatalf("404 should surface as an error result: res=%+v err=%v", res, err)
	}

	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 49 {
		t.Fatalf("credits = %d, want 49 — the 4xx call is charged", user.Credits)
	}

	day, month, err := quotaUsed(context.Background(), db, ts.ID, time.Now())
	if err != nil {
		t.Fatalf("quotaUsed: %v", err)
	}
	if day != 1 || month != 1 {
		t.Errorf("quotaUsed = (%d, %d), want (1, 1) — a charged 4xx must consume budget", day, month)
	}
}

// TestFailedSpendDoesNotConsumeQuota locks the audit finding that a spend the
// gate refused must not be billed against the toolset budget: no credits left
// the wallet, so no budget was used.
func TestFailedSpendDoesNotConsumeQuota(t *testing.T) {
	svc, db := newTestService(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`ok`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	gate := &failingSpendGate{}
	exec := NewExecutor(svc, gate)

	if _, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}, 0); err != nil {
		t.Fatalf("call: %v", err)
	}
	if got := atomic.LoadInt32(&gate.spends); got != 1 {
		t.Fatalf("gate.Spend called %d times, want 1", got)
	}

	day, _, err := quotaUsed(context.Background(), db, ts.ID, time.Now())
	if err != nil {
		t.Fatalf("quotaUsed: %v", err)
	}
	if day != 0 {
		t.Errorf("quotaUsed day = %d, want 0 — a failed spend must not consume budget", day)
	}

	var row models.ToolCallLog
	if err := db.Where("tool_set_id = ?", ts.ID).First(&row).Error; err != nil {
		t.Fatalf("audit row missing: %v", err)
	}
	if row.CreditCost != 0 || row.SpendTxRef != "spend-failed" {
		t.Errorf("audit row = cost %d ref %q, want cost 0 ref \"spend-failed\"", row.CreditCost, row.SpendTxRef)
	}
}

// TestRequiredParamsValidatedBeforeUpstream locks the rule that a schema-required
// argument missing from the call is refused here, not forwarded to the third
// party as a malformed request.
func TestRequiredParamsValidatedBeforeUpstream(t *testing.T) {
	svc, _ := newTestService(t)
	var hits int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`ok`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	// createItem declares a required "body"; omit it.
	res, err := callAsOwner(t, svc, ts, defs, "createItem", map[string]any{})
	if err != nil || !res.IsError {
		t.Fatalf("missing required body should be an error result: res=%+v err=%v", res, err)
	}
	if !strings.Contains(res.Content[0].Text, "body") {
		t.Errorf("error text should name the missing parameter, got %q", res.Content[0].Text)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Errorf("upstream hit %d times, want 0 — validation happens before the call", got)
	}

	// With the body present the call goes through.
	if res, err := callAsOwner(t, svc, ts, defs, "createItem", map[string]any{"body": map[string]any{"name": "x"}}); err != nil || res.IsError {
		t.Fatalf("valid call: res=%+v err=%v", res, err)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("upstream hit %d times, want 1", got)
	}
}

func callAsOwner(t *testing.T, svc *Service, ts *models.ToolSet, defs []models.ToolDef, tool string, args map[string]any) (*mcp.CallResult, error) {
	t.Helper()
	// Owner wallet → no charge, so this exercises the validation path only.
	return NewExecutor(svc, LocalSpendGate{}).Call(context.Background(), ts, defs, "0xowner", "mcp", tool, args, 0)
}
