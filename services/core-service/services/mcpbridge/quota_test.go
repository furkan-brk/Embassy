package mcpbridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentstore/backend/pkg/models"
)

func TestQuotaUsed(t *testing.T) {
	_, db := newTestService(t)
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)

	rows := []models.ToolCallLog{
		{ToolSetID: 1, Status: "ok", CreditCost: 2, CreatedAt: now},                       // today + this month
		{ToolSetID: 1, Status: "ok", CreditCost: 3, CreatedAt: now.AddDate(0, 0, -2)},      // this month, not today
		{ToolSetID: 1, Status: "denied", CreditCost: 5, CreatedAt: now},                    // denied → ignored
		{ToolSetID: 1, Status: "error", CreditCost: 5, CreatedAt: now},                     // error → ignored
		{ToolSetID: 1, Status: "ok", CreditCost: 9, CreatedAt: now.AddDate(0, -1, 0)},      // last month → ignored
		{ToolSetID: 2, Status: "ok", CreditCost: 7, CreatedAt: now},                        // other toolset → ignored
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	day, month, err := quotaUsed(context.Background(), 1, now)
	if err != nil {
		t.Fatalf("quotaUsed: %v", err)
	}
	if day != 2 {
		t.Errorf("day used = %d, want 2", day)
	}
	if month != 5 {
		t.Errorf("month used = %d, want 5", month)
	}
}

func TestQuotaExceeded(t *testing.T) {
	_, db := newTestService(t)
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	db.Create(&models.ToolCallLog{ToolSetID: 1, Status: "ok", CreditCost: 4, CreatedAt: now})

	cases := []struct {
		name     string
		ts       models.ToolSet
		cost     int64
		want     bool
		wantWhen string
	}{
		{"unlimited", models.ToolSet{ID: 1}, 100, false, ""},
		{"daily ok", models.ToolSet{ID: 1, DailyCreditQuota: 10}, 5, false, ""},
		{"daily boundary ok", models.ToolSet{ID: 1, DailyCreditQuota: 10}, 6, false, ""}, // 4+6=10, not >10
		{"daily over", models.ToolSet{ID: 1, DailyCreditQuota: 10}, 7, true, "daily"},    // 4+7=11 > 10
		{"monthly over", models.ToolSet{ID: 1, MonthlyCreditQuota: 5}, 2, true, "monthly"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, when, err := quotaExceeded(context.Background(), &tc.ts, tc.cost, now)
			if err != nil {
				t.Fatalf("quotaExceeded: %v", err)
			}
			if got != tc.want || when != tc.wantWhen {
				t.Errorf("got (%v,%q), want (%v,%q)", got, when, tc.want, tc.wantWhen)
			}
		})
	}
}

// TestExecutorQuotaGate verifies the per-toolset budget cap rejects a call
// before any spend: the caller keeps their credits and the upstream is never
// hit on a quota denial.
func TestExecutorQuotaGate(t *testing.T) {
	svc, db := newTestService(t)
	var hits int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`ok`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	// Daily budget of 1 credit, SpendCost 1 → exactly one charged call allowed.
	db.Model(&models.ToolSet{}).Where("id = ?", ts.ID).Update("daily_credit_quota", 1)
	ts.DailyCreditQuota = 1
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	exec := NewExecutor(svc, LocalSpendGate{})

	// First non-owner call consumes the whole daily budget.
	if res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}); err != nil || res.IsError {
		t.Fatalf("first call: res=%+v err=%v", res, err)
	}
	// Second call is over quota → denied before spend.
	res, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 2})
	if err != nil || !res.IsError {
		t.Fatalf("quota-exceeded call should be a denied error result: res=%+v err=%v", res, err)
	}

	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("upstream hit %d times, want 1 (quota denial must not call upstream)", got)
	}
	var user models.User
	db.First(&user, "wallet_address = ?", "0xcaller")
	if user.Credits != 49 {
		t.Errorf("credits = %d, want 49 (only the first call charged)", user.Credits)
	}
	var denied models.ToolCallLog
	if err := db.Where("caller_wallet = ? AND status = ?", "0xcaller", "denied").First(&denied).Error; err != nil {
		t.Fatalf("denied audit row missing: %v", err)
	}
	if denied.Error != "daily credit quota exceeded" || denied.CreditCost != 0 {
		t.Errorf("denied row = %+v", denied)
	}
}
