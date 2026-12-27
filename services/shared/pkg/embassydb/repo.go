// Stores for agreements, reports, envelopes, runs, chain tasks and
// Officers.

package embassydb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// Repository implements embassyports.IRepository over GORM (F-STO-03).
type Repository struct {
	db *gorm.DB
}

var _ embassyports.IRepository = (*Repository)(nil)

// NewRepository wraps db. The schema must already be migrated (Migrate).
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// WithTx runs fn in one database transaction; any error (or panic) rolls
// everything back. Nested calls are not supported: fn receives the only
// handle it should use.
func (r *Repository) WithTx(ctx context.Context, fn func(tx embassyports.RepoTx) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(repoTx{tx: tx})
	})
}

type repoTx struct{ tx *gorm.DB }

func (t repoTx) Agreements() embassyports.AggregateRepo[embassyports.Agreement] {
	return aggRepo[embassyports.Agreement, agreementRow]{tx: t.tx, idCol: "agreement_id", conv: agreementConv}
}
func (t repoTx) Reports() embassyports.AggregateRepo[embassyports.Report] {
	return aggRepo[embassyports.Report, reportRow]{tx: t.tx, idCol: "report_id", conv: reportConv}
}
func (t repoTx) Envelopes() embassyports.AggregateRepo[embassyports.Envelope] {
	return aggRepo[embassyports.Envelope, envelopeRow]{tx: t.tx, idCol: "envelope_id", conv: envelopeConv}
}
func (t repoTx) Runs() embassyports.AggregateRepo[embassyports.Run] {
	return aggRepo[embassyports.Run, runRow]{tx: t.tx, idCol: "run_id", conv: runConv}
}
func (t repoTx) ChainTasks() embassyports.AggregateRepo[embassyports.ChainTask] {
	return aggRepo[embassyports.ChainTask, chainTaskRow]{tx: t.tx, idCol: "task_id", conv: chainTaskConv}
}
func (t repoTx) Officers() embassyports.AggregateRepo[embassyports.Officer] {
	return aggRepo[embassyports.Officer, officerRow]{tx: t.tx, idCol: "wallet_addr", conv: officerConv}
}

// row is a GORM row struct with an optimistic version column.
type row interface {
	TableName() string
	id() string
	version() int64
	setVersion(int64)
}

type converter[T any, R any] struct {
	toRow   func(T) (R, error)
	fromRow func(R) (T, error)
}

// aggRepo is the generic Get/Save/List. R must be a struct whose pointer
// implements row.
type aggRepo[T any, R any] struct {
	tx    *gorm.DB
	idCol string
	conv  converter[T, R]
}

func asRow[R any](r *R) row { return any(r).(row) }

func (a aggRepo[T, R]) Get(ctx context.Context, id string) (T, error) {
	var zero T
	var r R
	err := a.tx.WithContext(ctx).Where(a.idCol+" = ?", id).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return zero, embassyports.ErrNotFound
	}
	if err != nil {
		return zero, err
	}
	return a.conv.fromRow(r)
}

// Save inserts when the value's Version is 0 (stored as version 1) and
// otherwise updates the row WHERE version matches, bumping it by one. A
// stale or missing row yields embassyports.ErrConflict.
func (a aggRepo[T, R]) Save(ctx context.Context, v T) (T, error) {
	var zero T
	r, err := a.conv.toRow(v)
	if err != nil {
		return zero, err
	}
	rp := asRow(&r)
	db := a.tx.WithContext(ctx)
	if rp.version() == 0 {
		rp.setVersion(1)
		if err := db.Create(&r).Error; err != nil {
			return zero, err
		}
		return a.conv.fromRow(r)
	}
	prev := rp.version()
	rp.setVersion(prev + 1)
	res := db.Model(new(R)).
		Where(a.idCol+" = ? AND version = ?", rp.id(), prev).
		Select("*").Updates(&r)
	if res.Error != nil {
		return zero, res.Error
	}
	if res.RowsAffected == 0 {
		return zero, fmt.Errorf("%w: %s %s at version %d", embassyports.ErrConflict, rp.TableName(), rp.id(), prev)
	}
	return a.conv.fromRow(r)
}

func (a aggRepo[T, R]) List(ctx context.Context, limit int) ([]T, error) {
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	var rows []R
	if err := a.tx.WithContext(ctx).Order(a.idCol).Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]T, 0, len(rows))
	for _, r := range rows {
		v, err := a.conv.fromRow(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// jsonText turns raw JSON into a column value; empty means SQL NULL-free
// "null" so Postgres JSONB never receives "" (SQLSTATE 22P02).
func jsonText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "null", nil
	}
	if !json.Valid(raw) {
		return "", errors.New("embassydb: invalid JSON value")
	}
	return string(raw), nil
}

func jsonRaw(s string) json.RawMessage {
	if s == "" || s == "null" {
		return nil
	}
	return json.RawMessage(s)
}

// ─── rows (column sets are a subset of migrations/0001_init.sql; the rest
// keep their defaults until the owning feature writes them)

type agreementRow struct {
	AgreementID        string `gorm:"column:agreement_id;primaryKey"`
	LocalRole          string
	CounterpartyWallet string
	RequesterWallet    string
	ProviderWallet     string
	TemplateHash       string
	Terms              string
	TermsHash          string
	ValidFrom          int64
	ValidUntil         int64
	MaxRuns            int
	RunsApproved       int
	RunsConfirmed      int
	Status             string
	Version            int64
}

func (agreementRow) TableName() string     { return "embassy_report_agreements" }
func (r *agreementRow) id() string         { return r.AgreementID }
func (r *agreementRow) version() int64     { return r.Version }
func (r *agreementRow) setVersion(v int64) { r.Version = v }

var agreementConv = converter[embassyports.Agreement, agreementRow]{
	toRow: func(a embassyports.Agreement) (agreementRow, error) {
		terms, err := jsonText(a.Terms)
		if err != nil {
			return agreementRow{}, err
		}
		return agreementRow{a.AgreementID, a.LocalRole, a.CounterpartyWallet, a.RequesterWallet, a.ProviderWallet,
			a.TemplateHash, terms, a.TermsHash, a.ValidFrom, a.ValidUntil, a.MaxRuns, a.RunsApproved,
			a.RunsConfirmed, string(a.Status), a.Version}, nil
	},
	fromRow: func(r agreementRow) (embassyports.Agreement, error) {
		return embassyports.Agreement{AgreementID: r.AgreementID, LocalRole: r.LocalRole,
			CounterpartyWallet: r.CounterpartyWallet, RequesterWallet: r.RequesterWallet,
			ProviderWallet: r.ProviderWallet, TemplateHash: r.TemplateHash, Terms: jsonRaw(r.Terms),
			TermsHash: r.TermsHash, ValidFrom: r.ValidFrom, ValidUntil: r.ValidUntil, MaxRuns: r.MaxRuns,
			RunsApproved: r.RunsApproved, RunsConfirmed: r.RunsConfirmed,
			Status: embassyports.AgreementStatus(r.Status), Version: r.Version}, nil
	},
}

type reportRow struct {
	ReportID      string `gorm:"column:report_id;primaryKey"`
	AgreementID   string
	RunID         string
	BodyCanonical []byte
	ContentHash   string
	Validation    string
	Status        string
	CreatedAt     int64 `gorm:"autoCreateTime:false"`
	Version       int64
}

func (reportRow) TableName() string     { return "embassy_reports" }
func (r *reportRow) id() string         { return r.ReportID }
func (r *reportRow) version() int64     { return r.Version }
func (r *reportRow) setVersion(v int64) { r.Version = v }

var reportConv = converter[embassyports.Report, reportRow]{
	toRow: func(p embassyports.Report) (reportRow, error) {
		val, err := jsonText(p.Validation)
		if err != nil {
			return reportRow{}, err
		}
		body := p.BodyCanonical
		if body == nil {
			body = []byte{}
		}
		return reportRow{p.ReportID, p.AgreementID, p.RunID, body, p.ContentHash, val, p.Status, p.CreatedAt, p.Version}, nil
	},
	fromRow: func(r reportRow) (embassyports.Report, error) {
		return embassyports.Report{ReportID: r.ReportID, AgreementID: r.AgreementID, RunID: r.RunID,
			BodyCanonical: r.BodyCanonical, ContentHash: r.ContentHash, Validation: jsonRaw(r.Validation),
			Status: r.Status, CreatedAt: r.CreatedAt, Version: r.Version}, nil
	},
}

type envelopeRow struct {
	EnvelopeID     string `gorm:"column:envelope_id;primaryKey"`
	ReportID       string
	IdempotencyKey string
	BlobPath       string
	Attempts       int
	NextAttemptAt  int64
	LastError      string
	Status         string
	ExpiresAt      int64
	Version        int64
}

func (envelopeRow) TableName() string     { return "embassy_outbox_envelopes" }
func (r *envelopeRow) id() string         { return r.EnvelopeID }
func (r *envelopeRow) version() int64     { return r.Version }
func (r *envelopeRow) setVersion(v int64) { r.Version = v }

var envelopeConv = converter[embassyports.Envelope, envelopeRow]{
	toRow: func(e embassyports.Envelope) (envelopeRow, error) {
		return envelopeRow{EnvelopeID: e.EnvelopeID, ReportID: e.ReportID, IdempotencyKey: e.IdempotencyKey,
			BlobPath: e.BlobPath, Attempts: e.Attempts, NextAttemptAt: e.NextAttemptAt,
			LastError: e.LastError, Status: e.Status, ExpiresAt: e.ExpiresAt, Version: e.Version}, nil
	},
	fromRow: func(r envelopeRow) (embassyports.Envelope, error) {
		return embassyports.Envelope{EnvelopeID: r.EnvelopeID, ReportID: r.ReportID,
			IdempotencyKey: r.IdempotencyKey, BlobPath: r.BlobPath, ExpiresAt: r.ExpiresAt, Attempts: r.Attempts, NextAttemptAt: r.NextAttemptAt,
			LastError: r.LastError, Status: r.Status, Version: r.Version}, nil
	},
}

type runRow struct {
	RunID        string `gorm:"column:run_id;primaryKey"`
	AssignmentID string
	Mode         string
	Model        string
	Status       string
	Reason       string
	Turns        int
	Repairs      int
	StartedAt    int64
	EndedAt      int64
	LatencyMs    int64
	ToolTrace    string
	Version      int64
}

func (runRow) TableName() string     { return "embassy_agent_runs" }
func (r *runRow) id() string         { return r.RunID }
func (r *runRow) version() int64     { return r.Version }
func (r *runRow) setVersion(v int64) { r.Version = v }

var runConv = converter[embassyports.Run, runRow]{
	toRow: func(x embassyports.Run) (runRow, error) {
		trace := x.ToolTrace
		if trace == nil {
			trace = []embassyports.ToolTrace{}
		}
		b, err := json.Marshal(trace)
		if err != nil {
			return runRow{}, err
		}
		var lat int64
		if x.EndedAt > x.StartedAt {
			lat = x.EndedAt - x.StartedAt
		}
		return runRow{x.RunID, x.AssignmentID, string(x.Mode), x.Model, x.Status, x.Reason, x.Turns, x.Repairs,
			x.StartedAt, x.EndedAt, lat, string(b), x.Version}, nil
	},
	fromRow: func(r runRow) (embassyports.Run, error) {
		var trace []embassyports.ToolTrace
		if r.ToolTrace != "" {
			if err := json.Unmarshal([]byte(r.ToolTrace), &trace); err != nil {
				return embassyports.Run{}, fmt.Errorf("embassydb: run %s tool_trace: %w", r.RunID, err)
			}
		}
		return embassyports.Run{RunID: r.RunID, AssignmentID: r.AssignmentID, Mode: embassyports.RunMode(r.Mode),
			Model: r.Model, Status: r.Status, Reason: r.Reason, Turns: r.Turns, Repairs: r.Repairs,
			StartedAt: r.StartedAt, EndedAt: r.EndedAt, ToolTrace: trace, Version: r.Version}, nil
	},
}

type chainTaskRow struct {
	TaskID    string `gorm:"column:task_id;primaryKey"`
	Kind      string
	RefID     string
	TxHash    string
	Attempts  int
	Status    string
	Error     string
	CreatedAt int64 `gorm:"autoCreateTime:false"`
	Version   int64
}

func (chainTaskRow) TableName() string     { return "embassy_chain_tasks" }
func (r *chainTaskRow) id() string         { return r.TaskID }
func (r *chainTaskRow) version() int64     { return r.Version }
func (r *chainTaskRow) setVersion(v int64) { r.Version = v }

var chainTaskConv = converter[embassyports.ChainTask, chainTaskRow]{
	toRow: func(c embassyports.ChainTask) (chainTaskRow, error) {
		return chainTaskRow{c.TaskID, c.Kind, c.RefID, c.TxHash, c.Attempts, c.Status, c.Error, c.CreatedAt, c.Version}, nil
	},
	fromRow: func(r chainTaskRow) (embassyports.ChainTask, error) {
		return embassyports.ChainTask{TaskID: r.TaskID, Kind: r.Kind, RefID: r.RefID, TxHash: r.TxHash,
			Attempts: r.Attempts, Status: r.Status, Error: r.Error, CreatedAt: r.CreatedAt, Version: r.Version}, nil
	},
}

type officerRow struct {
	WalletAddr   string `gorm:"column:wallet_addr;primaryKey"`
	Role         string
	DisplayName  string
	FailedCount  int
	BlockedUntil int64
	CreatedAt    int64 `gorm:"autoCreateTime:false"`
	Version      int64
}

func (officerRow) TableName() string     { return "embassy_officers_and_roles" }
func (r *officerRow) id() string         { return r.WalletAddr }
func (r *officerRow) version() int64     { return r.Version }
func (r *officerRow) setVersion(v int64) { r.Version = v }

var officerConv = converter[embassyports.Officer, officerRow]{
	toRow: func(o embassyports.Officer) (officerRow, error) {
		return officerRow{o.WalletAddr, o.Role, o.DisplayName, o.FailedCount, o.BlockedUntil, o.CreatedAt, o.Version}, nil
	},
	fromRow: func(r officerRow) (embassyports.Officer, error) {
		return embassyports.Officer{WalletAddr: r.WalletAddr, Role: r.Role, DisplayName: r.DisplayName,
			FailedCount: r.FailedCount, BlockedUntil: r.BlockedUntil, CreatedAt: r.CreatedAt, Version: r.Version}, nil
	},
}
