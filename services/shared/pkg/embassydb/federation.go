// Jobs and links with partner nodes.

package embassydb

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Federation aggregates (F-STO-03): the cross-node Job and the Link mirror.
// They keep their existing tables (0003 baseline) and GORM models, gain an
// optimistic-concurrency counter (0004) and are only written through here:
// every update is WHERE id = ? AND version = ?, 0 rows → ErrConflict.
// Stores are cheap values bound to one *gorm.DB; In(tx) rebinds them inside
// a caller's transaction (the outbox pattern needs that).

// ErrConflict is embassyports.ErrConflict: a stale version was written.
var ErrConflict = embassyports.ErrConflict

// ErrNotFound is embassyports.ErrNotFound.
var ErrNotFound = embassyports.ErrNotFound

// Jobs is the Job aggregate store.
type Jobs struct{ db *gorm.DB }

// NewJobs binds the store to db.
func NewJobs(db *gorm.DB) Jobs { return Jobs{db: db} }

// In returns the store bound to tx.
func (s Jobs) In(tx *gorm.DB) Jobs { return Jobs{db: tx} }

func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

// Create inserts a new job at version 1.
func (s Jobs) Create(ctx context.Context, row *models.EmbassyJob) error {
	if row.ID != 0 {
		return fmt.Errorf("embassydb: job already has id %d", row.ID)
	}
	row.Version = 1
	return s.db.WithContext(ctx).Create(row).Error
}

// Get returns one job; direction "" matches either.
func (s Jobs) Get(ctx context.Context, id uint, direction string) (*models.EmbassyJob, error) {
	q := s.db.WithContext(ctx).Where("id = ?", id)
	if direction != "" {
		q = q.Where("direction = ?", direction)
	}
	var row models.EmbassyJob
	if err := q.Take(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

// ByChainID returns the job with the on-chain id in a direction.
func (s Jobs) ByChainID(ctx context.Context, direction, jobID string) (*models.EmbassyJob, error) {
	var row models.EmbassyJob
	err := s.db.WithContext(ctx).Where("direction = ? AND job_id = ?", direction, jobID).Take(&row).Error
	if err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

// FirstByChainID returns the oldest row (either direction) for an on-chain
// job id: the blob endpoint's lookup (a node that is both sides of a job in a
// test setup has two rows; the first one is the outbound sender).
func (s Jobs) FirstByChainID(ctx context.Context, jobID string) (*models.EmbassyJob, error) {
	var row models.EmbassyJob
	if err := s.db.WithContext(ctx).Where("job_id = ?", jobID).Order("id").Take(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

// CountInboundBlobKey counts inbound rows already using key (reuse = reason 8).
func (s Jobs) CountInboundBlobKey(ctx context.Context, key string) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&models.EmbassyJob{}).Where("inbound_blob_key = ?", key).Count(&n).Error
	return n, err
}

// Update applies fields to row if nobody changed it since row was read
// (WHERE version = row.Version). On success row.Version advances, so the
// caller may update the same row again. fields must not contain "version".
func (s Jobs) Update(ctx context.Context, row *models.EmbassyJob, fields map[string]any) error {
	if _, ok := fields["version"]; ok {
		return errors.New("embassydb: version is managed by the store")
	}
	next := map[string]any{"version": row.Version + 1}
	for k, v := range fields {
		next[k] = v
	}
	res := s.db.WithContext(ctx).Model(&models.EmbassyJob{}).
		Where("id = ? AND version = ?", row.ID, row.Version).Updates(next)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: job %d at version %d", ErrConflict, row.ID, row.Version)
	}
	row.Version++
	return nil
}

// JobFilter narrows List. Zero values mean "any".
type JobFilter struct {
	Direction string
	State     string
	Before    uint // id < Before
	// Where adds a raw condition (visibility scoping); args follow it.
	Where     string
	WhereArgs []any
	Limit     int
}

func (s Jobs) filteredJobs(ctx context.Context, f JobFilter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&models.EmbassyJob{})
	if f.Direction != "" {
		q = q.Where("direction = ?", f.Direction)
	}
	if f.State != "" {
		q = q.Where("state = ?", f.State)
	}
	if strings.TrimSpace(f.Where) != "" {
		q = q.Where(f.Where, f.WhereArgs...)
	}
	return q
}

// Count returns the total across pages, ignoring Before and Limit.
func (s Jobs) Count(ctx context.Context, f JobFilter) (int64, error) {
	var n int64
	err := s.filteredJobs(ctx, f).Count(&n).Error
	return n, err
}

// List returns jobs newest first.
func (s Jobs) List(ctx context.Context, f JobFilter) ([]models.EmbassyJob, error) {
	q := s.filteredJobs(ctx, f).Order("id DESC")
	if f.Limit > 0 {
		q = q.Limit(f.Limit)
	}
	if f.Before > 0 {
		q = q.Where("id < ?", f.Before)
	}
	var rows []models.EmbassyJob
	return rows, q.Find(&rows).Error
}

// InStates returns every job in one of states, oldest first (the node's job
// engine walks open jobs in order).
func (s Jobs) InStates(ctx context.Context, states ...string) ([]models.EmbassyJob, error) {
	var rows []models.EmbassyJob
	err := s.db.WithContext(ctx).Where("state IN ?", states).Order("id").Find(&rows).Error
	return rows, err
}

// ShredExpired clears the sealed content of every job whose content TTL
// passed (EMBASSY_INBOUND_TTL) and bumps each row's version, so a writer that
// read the row before the shred gets ErrConflict instead of resurrecting it.
func (s Jobs) ShredExpired(ctx context.Context, now any) (int64, error) {
	res := s.db.WithContext(ctx).Model(&models.EmbassyJob{}).
		Where("content_expires_at IS NOT NULL AND content_expires_at <= ? AND shredded_at IS NULL", now).
		Updates(map[string]any{"content_enc": "", "content_key_enc": "", "shredded_at": now,
			"version": gorm.Expr("version + 1")})
	return res.RowsAffected, res.Error
}

// Query exposes a read-only scoped query over embassy_jobs for aggregate
// statistics (open-job caps, byte budgets). Writes must use Update/Create.
func (s Jobs) Query(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Model(&models.EmbassyJob{})
}

// Links is the Link aggregate store (the finalized mirror of EmbassyJobs.links).
type Links struct{ db *gorm.DB }

// NewLinks binds the store to db.
func NewLinks(db *gorm.DB) Links { return Links{db: db} }

// In returns the store bound to tx.
func (s Links) In(tx *gorm.DB) Links { return Links{db: tx} }

// Get returns the link from → to.
func (s Links) Get(ctx context.Context, from, to string) (*models.EmbassyLink, error) {
	var l models.EmbassyLink
	if err := s.db.WithContext(ctx).Where("from_node = ? AND to_node = ?", from, to).Take(&l).Error; err != nil {
		return nil, notFound(err)
	}
	return &l, nil
}

// GetForUpdate is Get with a row lock where the dialect has one (Postgres),
// for read-modify-write inside a transaction.
func (s Links) GetForUpdate(ctx context.Context, from, to string) (*models.EmbassyLink, error) {
	q := s.db.WithContext(ctx)
	if q.Dialector.Name() == "postgres" {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var l models.EmbassyLink
	if err := q.Where("from_node = ? AND to_node = ?", from, to).Take(&l).Error; err != nil {
		return nil, notFound(err)
	}
	return &l, nil
}

// Involving lists every link with self on either side, oldest first.
func (s Links) Involving(ctx context.Context, self string) ([]models.EmbassyLink, error) {
	var rows []models.EmbassyLink
	err := s.db.WithContext(ctx).Where("from_node = ? OR to_node = ?", self, self).Order("id").Find(&rows).Error
	return rows, err
}

// ActiveInvolving lists the active links with self (any letter case) on
// either side; the mirror keeps checksummed addresses.
func (s Links) ActiveInvolving(ctx context.Context, self string) ([]models.EmbassyLink, error) {
	self = strings.ToLower(self)
	var rows []models.EmbassyLink
	err := s.db.WithContext(ctx).Where("state = ? AND (LOWER(from_node) = ? OR LOWER(to_node) = ?)", "active", self, self).
		Order("id").Find(&rows).Error
	return rows, err
}

// Save inserts a new link (ID 0) or writes an existing one at its row
// version; a concurrent change → ErrConflict.
func (s Links) Save(ctx context.Context, l *models.EmbassyLink) error {
	db := s.db.WithContext(ctx)
	if l.ID == 0 {
		l.RowVersion = 1
		return db.Create(l).Error
	}
	expected := l.RowVersion
	l.RowVersion = expected + 1
	res := db.Model(&models.EmbassyLink{}).Where("id = ? AND row_version = ?", l.ID, expected).
		Select("*").Omit("id", "created_at").Updates(l)
	if res.Error != nil {
		l.RowVersion = expected
		return res.Error
	}
	if res.RowsAffected == 0 {
		l.RowVersion = expected
		return fmt.Errorf("%w: link %s→%s at row version %d", ErrConflict, l.FromNode, l.ToNode, expected)
	}
	return nil
}
