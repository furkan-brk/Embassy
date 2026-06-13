package mcpbridge

import (
	"context"
	"time"

	"github.com/agentstore/backend/pkg/database"
	"github.com/agentstore/backend/pkg/models"
)

// quotaUsed returns the credits charged through a toolset since the start of
// the current UTC day and month. Only status="ok" rows (a completed, charged
// call) count — denied/error calls never spent, so they don't consume budget.
//
// Dialect-agnostic (COALESCE+SUM over a >= timestamp predicate) so the SQLite
// test path and the Postgres prod path agree — see CLAUDE.md Established
// Patterns. Day/month boundaries are computed in Go (UTC) rather than via
// strftime so the same query works on both engines.
func quotaUsed(ctx context.Context, toolSetID uint, now time.Time) (day, month int64, err error) {
	if database.DB == nil {
		return 0, 0, nil
	}
	now = now.UTC()
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	sum := func(since time.Time) (int64, error) {
		var total int64
		e := database.DB.WithContext(ctx).Model(&models.ToolCallLog{}).
			Where("tool_set_id = ? AND status = ? AND created_at >= ?", toolSetID, "ok", since).
			Select("COALESCE(SUM(credit_cost), 0)").Scan(&total).Error
		return total, e
	}
	if day, err = sum(startDay); err != nil {
		return 0, 0, err
	}
	if month, err = sum(startMonth); err != nil {
		return 0, 0, err
	}
	return day, month, nil
}

// quotaExceeded reports whether charging `cost` more credits would push the
// toolset past its per-period budget cap. A zero quota means unlimited; when
// both are zero this is a cheap no-op (no DB hit). `period` is "daily" or
// "monthly" identifying which cap was hit, for the audit log + client message.
func quotaExceeded(ctx context.Context, ts *models.ToolSet, cost int64, now time.Time) (exceeded bool, period string, err error) {
	if ts.DailyCreditQuota <= 0 && ts.MonthlyCreditQuota <= 0 {
		return false, "", nil
	}
	day, month, err := quotaUsed(ctx, ts.ID, now)
	if err != nil {
		return false, "", err
	}
	if ts.DailyCreditQuota > 0 && day+cost > ts.DailyCreditQuota {
		return true, "daily", nil
	}
	if ts.MonthlyCreditQuota > 0 && month+cost > ts.MonthlyCreditQuota {
		return true, "monthly", nil
	}
	return false, "", nil
}
