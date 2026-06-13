package mcpbridge

import (
	"context"
	"testing"
	"time"

	"github.com/agentstore/backend/pkg/models"
)

func TestComputeMetrics(t *testing.T) {
	_, db := newTestService(t)
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)

	rows := []models.ToolCallLog{
		{ToolSetID: 1, Status: "ok", CreditCost: 2, SpendTxRef: "local", CreatedAt: now},
		{ToolSetID: 1, Status: "ok", CreditCost: 3, SpendTxRef: "spend-failed", CreatedAt: now}, // served, charge missed
		{ToolSetID: 1, Status: "error", CreditCost: 0, CreatedAt: now},
		{ToolSetID: 1, Status: "denied", CreditCost: 0, CreatedAt: now},
		{ToolSetID: 1, Status: "ok", CreditCost: 4, SpendTxRef: "local", CreatedAt: now.AddDate(0, 0, -10)}, // this month, not today
		{ToolSetID: 1, Status: "error", CreditCost: 0, CreatedAt: now.Add(-48 * time.Hour)},                // outside 24h window
		{ToolSetID: 2, Status: "ok", CreditCost: 99, CreatedAt: now},                                       // other toolset
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	ts := &models.ToolSet{ID: 1, DailyCreditQuota: 10, MonthlyCreditQuota: 100}
	m, err := computeMetrics(context.Background(), ts, now)
	if err != nil {
		t.Fatalf("computeMetrics: %v", err)
	}

	if m.TotalCalls != 6 { // all toolset-1 rows
		t.Errorf("total_calls = %d, want 6", m.TotalCalls)
	}
	if m.TotalSpend != 9 { // ok rows: 2 + 3 + 4
		t.Errorf("total_spend = %d, want 9", m.TotalSpend)
	}
	if m.SpendFailedCount != 1 {
		t.Errorf("spend_failed_count = %d, want 1", m.SpendFailedCount)
	}
	// 24h window: 4 toolset-1 rows at `now`, 1 is error → 1/4 = 0.25.
	if m.ErrorRate24h != 0.25 {
		t.Errorf("error_rate_24h = %v, want 0.25", m.ErrorRate24h)
	}
	if m.DailyCreditUsed != 5 { // today ok rows: 2 + 3
		t.Errorf("daily_credit_used = %d, want 5", m.DailyCreditUsed)
	}
	if m.MonthlyCreditUsed != 9 { // this month ok rows: 2 + 3 + 4
		t.Errorf("monthly_credit_used = %d, want 9", m.MonthlyCreditUsed)
	}
	if m.DailyCreditQuota != 10 || m.MonthlyCreditQuota != 100 {
		t.Errorf("quota passthrough = (%d,%d)", m.DailyCreditQuota, m.MonthlyCreditQuota)
	}
}
