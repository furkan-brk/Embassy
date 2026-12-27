// Usage numbers of a toolset: calls, failures, spend and budget.

package embassy

import (
	"context"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// ToolSetMetrics is the JSON aggregate surfaced at GET /toolsets/:slug/metrics
// for the owner/admin dashboard (v3.20). It rolls up the ToolCallLog audit
// trail — call volume, recent failure rate, lifetime spend, and current
// budget usage against each cap.
type ToolSetMetrics struct {
	TotalCalls         int64   `json:"total_calls"`
	ErrorRate24h       float64 `json:"error_rate_24h"`     // 0..1 over the last 24h
	TotalSpend         int64   `json:"total_spend"`        // credits charged, lifetime
	SpendFailedCount   int64   `json:"spend_failed_count"` // served calls whose charge missed (reconciliation)
	DailyCreditUsed    int64   `json:"daily_credit_used"`
	DailyCreditQuota   int64   `json:"daily_credit_quota"` // 0 = unlimited
	MonthlyCreditUsed  int64   `json:"monthly_credit_used"`
	MonthlyCreditQuota int64   `json:"monthly_credit_quota"` // 0 = unlimited
}

// computeMetrics aggregates the ToolCallLog audit trail for one toolset.
// Dialect-agnostic (COUNT / COALESCE+SUM, Go-computed time boundaries) so the
// SQLite test path and the Postgres prod path agree.
func computeMetrics(ctx context.Context, ts *models.ToolSet, now time.Time) (*ToolSetMetrics, error) {
	m := &ToolSetMetrics{
		DailyCreditQuota:   ts.DailyCreditQuota,
		MonthlyCreditQuota: ts.MonthlyCreditQuota,
	}
	if database.DB == nil {
		return m, nil
	}
	// Fresh builder per terminal call — GORM mutates the chain in place.
	base := func() *gorm.DB {
		return database.DB.WithContext(ctx).Model(&models.ToolCallLog{}).Where("tool_set_id = ?", ts.ID)
	}

	if err := base().Count(&m.TotalCalls).Error; err != nil {
		return nil, err
	}
	if err := base().Where("status = ?", "ok").
		Select("COALESCE(SUM(credit_cost), 0)").Scan(&m.TotalSpend).Error; err != nil {
		return nil, err
	}
	if err := base().Where("spend_tx_ref = ?", "spend-failed").Count(&m.SpendFailedCount).Error; err != nil {
		return nil, err
	}

	// 24h error rate (errors / total calls in the window).
	since := now.UTC().Add(-24 * time.Hour)
	var calls24, errors24 int64
	if err := base().Where("created_at >= ?", since).Count(&calls24).Error; err != nil {
		return nil, err
	}
	if err := base().Where("created_at >= ? AND status = ?", since, "error").Count(&errors24).Error; err != nil {
		return nil, err
	}
	if calls24 > 0 {
		m.ErrorRate24h = float64(errors24) / float64(calls24)
	}

	day, month, err := quotaUsed(ctx, database.DB, ts.ID, now)
	if err != nil {
		return nil, err
	}
	m.DailyCreditUsed = day
	m.MonthlyCreditUsed = month
	return m, nil
}
