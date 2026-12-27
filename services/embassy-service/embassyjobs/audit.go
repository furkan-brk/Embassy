// Writes and lists audit entries for links, jobs and policies, without
// arguments or results.

package embassyjobs

import (
	"context"
	"log"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Audit actions (models.EmbassyAudit.Action). Detail never carries call
// arguments or results — only reason codes, tool names, scope hashes and the
// operator's own note (ADR §8, §10).
const (
	AuditJobApprove   = "job.approve"
	AuditJobReject    = "job.reject"
	AuditJobPolicy    = "job.policy"       // automatic verdict of the tool policy / scope check
	AuditJobEarly     = "job.reject_early" // cheap-check rejection before any fetch
	AuditPolicySet    = "policy.set"
	AuditPolicyDelete = "policy.delete"
	AuditLinkPrefix   = "link." // + chaintq.LinkOp*, e.g. link.accept
	AuditScopeAttach  = "link.scope_attach"
)

// Audit actors that are not wallets.
const (
	ActorPolicy = "policy"
	ActorSystem = "system"
)

// writeAudit appends one row synchronously (async writes race test cleanup and
// lose rows on crash). A failed audit write is logged, never fatal to the
// action it describes.
func writeAudit(ctx context.Context, db *gorm.DB, e models.EmbassyAudit) {
	if db == nil {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	e.Detail = truncate(e.Detail, 600)
	e.Result = truncate(e.Result, 64)
	if err := db.WithContext(ctx).Create(&e).Error; err != nil {
		log.Printf("[embassyjobs] audit write (%s) failed: %v", e.Action, err)
	}
}

// AuditPage is one page of the audit trail, newest first.
type AuditPage struct {
	Entries    []models.EmbassyAudit `json:"entries"`
	NextBefore uint                  `json:"next_before,omitempty"` // pass as ?before= for the next page; 0 = end
}

// ListAudit pages the trail by id cursor (before=0 → newest). Filters are
// optional.
func ListAudit(ctx context.Context, db *gorm.DB, before uint, limit int, action, peer string) (AuditPage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := db.WithContext(ctx).Model(&models.EmbassyAudit{}).Order("id DESC").Limit(limit + 1)
	if before > 0 {
		q = q.Where("id < ?", before)
	}
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if peer != "" {
		q = q.Where("peer = ?", peer)
	}
	var rows []models.EmbassyAudit
	if err := q.Find(&rows).Error; err != nil {
		return AuditPage{}, err
	}
	page := AuditPage{Entries: rows}
	if len(rows) > limit {
		page.Entries = rows[:limit]
		page.NextBefore = rows[limit-1].ID
	}
	if page.Entries == nil {
		page.Entries = []models.EmbassyAudit{}
	}
	return page, nil
}
