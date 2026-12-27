// Daily and monthly call and credit limits, reserved before a call runs.

package embassy

import (
	"context"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// quotaUsed returns the credits charged through a toolset since the start of
// the current UTC day and month. The predicate is "was this call actually
// charged" (credit_cost > 0), NOT status="ok": a 4xx upstream response is
// logged as status="error" but is still charged (executor.go charges every
// completed exchange below 500), so filtering on status let charged 4xx calls
// escape the budget cap entirely.
//
// Dialect-agnostic (COALESCE+SUM over a >= timestamp predicate) so the SQLite
// test path and the Postgres prod path agree — see CLAUDE.md Established
// Patterns. Day/month boundaries are computed in Go (UTC) rather than via
// strftime so the same query works on both engines.
func quotaUsed(ctx context.Context, db *gorm.DB, toolSetID uint, now time.Time) (day, month int64, err error) {
	if db == nil {
		return 0, 0, nil
	}
	now = now.UTC()
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	sum := func(since time.Time) (int64, error) {
		var total int64
		e := db.WithContext(ctx).Model(&models.ToolCallLog{}).
			Where("tool_set_id = ? AND credit_cost > 0 AND created_at >= ?", toolSetID, since).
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
func quotaExceeded(ctx context.Context, db *gorm.DB, ts *models.ToolSet, cost int64, now time.Time) (exceeded bool, period string, err error) {
	if ts.DailyCreditQuota <= 0 && ts.MonthlyCreditQuota <= 0 {
		return false, "", nil
	}
	day, month, err := quotaUsed(ctx, db, ts.ID, now)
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

// reserveQuota atomically checks the budget cap and books the spend.
//
// The check and the charge row must be one serialized unit or N concurrent
// calls all read the same pre-charge SUM and all pass a cap that only has room
// for one (TOCTOU). Serialization point: a row lock on the toolset itself
// (clause.Locking — the GORM v2 API; the v1 "gorm:query_option" knob is a
// silent no-op in v2), so every charged call through a given toolset queues
// behind the same row while it reads the SUM and writes its reservation.
//
// The reservation is a real ToolCallLog row with credit_cost already set, so a
// concurrent caller's SUM sees it. The upstream HTTP call deliberately happens
// OUTSIDE this transaction; finalizeLog then rewrites the row with the true
// outcome, zeroing credit_cost when nothing was actually spent.
//
// Returns the reservation row id (0 when there is no DB, i.e. nothing to book).
func reserveQuota(ctx context.Context, ts *models.ToolSet, cost int64, tool, wallet, source string) (logID uint, exceeded bool, period string, err error) {
	if database.DB == nil {
		return 0, false, "", nil
	}
	row := models.ToolCallLog{
		ToolSetID:    ts.ID,
		ToolSetSlug:  ts.Slug,
		ToolName:     tool,
		CallerWallet: wallet,
		Source:       source,
		Status:       "pending",
		CreditCost:   cost,
	}
	err = database.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked models.ToolSet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&locked, ts.ID).Error; err != nil {
			return err
		}
		// Quota caps come from the locked row, not the caller's possibly stale
		// copy — an owner lowering the cap takes effect on the next call.
		ex, p, err := quotaExceeded(ctx, tx, &locked, cost, time.Now())
		if err != nil {
			return err
		}
		if ex {
			exceeded, period = true, p
			return nil
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		return 0, false, "", err
	}
	return row.ID, exceeded, period, nil
}
