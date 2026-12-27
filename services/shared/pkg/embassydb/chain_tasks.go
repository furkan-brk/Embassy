// Chain writes waiting to be sent, with their state.

package embassydb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// ChainTaskUpdate describes fields to apply in an optimistic task transition.
type ChainTaskUpdate struct {
	Payload  []byte
	Status   string
	TxHash   *string
	Nonce    *int64
	GasLimit *int64
	MaxFee   *string
	Attempts *int
	Error    *string
}

// ChainTaskStore manages persistent single-signer transaction tasks in
// embassy_chain_tasks (F-CHN-02, F-CHN-05).
type ChainTaskStore struct {
	db  *gorm.DB
	Now func() time.Time
}

// NewChainTaskStore wraps db (must have embassydb migrations applied).
func NewChainTaskStore(db *gorm.DB) *ChainTaskStore {
	return &ChainTaskStore{db: db}
}

func (s *ChainTaskStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Get returns a task by taskID or embassyports.ErrNotFound.
func (s *ChainTaskStore) Get(ctx context.Context, taskID string) (embassyports.ChainTask, error) {
	if s == nil || s.db == nil {
		return embassyports.ChainTask{}, errors.New("embassydb: chain task store db is nil")
	}
	var r chainTaskRow
	err := s.db.WithContext(ctx).
		Select("task_id", "kind", "ref_id", "tx_hash", "attempts", "status", "error", "created_at", "version").
		Where("task_id = ?", taskID).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return embassyports.ChainTask{}, embassyports.ErrNotFound
	}
	if err != nil {
		return embassyports.ChainTask{}, err
	}
	return chainTaskConv.fromRow(r)
}

// FindByKindRef looks up a task by its unique (kind, ref_id) pair.
func (s *ChainTaskStore) FindByKindRef(ctx context.Context, kind, refID string) (embassyports.ChainTask, bool, error) {
	if s == nil || s.db == nil {
		return embassyports.ChainTask{}, false, errors.New("embassydb: chain task store db is nil")
	}
	var r chainTaskRow
	err := s.db.WithContext(ctx).
		Select("task_id", "kind", "ref_id", "tx_hash", "attempts", "status", "error", "created_at", "version").
		Where("kind = ? AND ref_id = ?", kind, refID).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return embassyports.ChainTask{}, false, nil
	}
	if err != nil {
		return embassyports.ChainTask{}, false, err
	}
	t, err := chainTaskConv.fromRow(r)
	if err != nil {
		return embassyports.ChainTask{}, false, err
	}
	return t, true, nil
}

// CreateOrGet idempotently creates a chain task keyed by UNIQUE (kind, ref_id)
// and persists payloadBytes in calldata. If a row for (kind, ref_id) already
// exists, it returns that row with created=false.
func (s *ChainTaskStore) CreateOrGet(ctx context.Context, task embassyports.ChainTask, payloadBytes []byte) (embassyports.ChainTask, bool, error) {
	if s == nil || s.db == nil {
		return embassyports.ChainTask{}, false, errors.New("embassydb: chain task store db is nil")
	}
	if task.TaskID == "" || task.Kind == "" || task.RefID == "" {
		return embassyports.ChainTask{}, false, errors.New("embassydb: task_id, kind and ref_id are required")
	}
	if task.Status == "" {
		task.Status = "queued"
	}
	if task.CreatedAt == 0 {
		task.CreatedAt = s.now().UTC().UnixMilli()
	}
	if task.Version <= 0 {
		task.Version = 1
	}
	res := s.db.WithContext(ctx).Exec(`
		INSERT INTO embassy_chain_tasks
			(task_id, kind, ref_id, calldata, tx_hash, attempts, status, error, created_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (kind, ref_id) DO NOTHING`,
		task.TaskID, task.Kind, task.RefID, payloadBytes, task.TxHash, task.Attempts, task.Status, task.Error, task.CreatedAt, task.Version,
	)
	if res.Error != nil {
		return embassyports.ChainTask{}, false, fmt.Errorf("embassydb: create chain task: %w", res.Error)
	}
	if res.RowsAffected == 1 {
		return task, true, nil
	}
	existing, ok, err := s.FindByKindRef(ctx, task.Kind, task.RefID)
	if err != nil {
		return embassyports.ChainTask{}, false, err
	}
	if !ok {
		return embassyports.ChainTask{}, false, errors.New("embassydb: chain task conflict without existing row")
	}
	// A write that ended failed or reverted is retried by asking for it
	// again: the row goes back to queued with the new payload (attempts
	// kept), and the caller wakes the sender as for a new task.
	if existing.Status == "failed" || existing.Status == "reverted" {
		requeuedAt := s.now().UTC().UnixMilli()
		res := s.db.WithContext(ctx).Exec(`UPDATE embassy_chain_tasks SET status = 'queued', calldata = ?, error = '', tx_hash = '',
			created_at = ?, version = version + 1 WHERE task_id = ? AND version = ?`,
			payloadBytes, requeuedAt, existing.TaskID, existing.Version)
		if res.Error != nil {
			return embassyports.ChainTask{}, false, fmt.Errorf("embassydb: requeue chain task: %w", res.Error)
		}
		if res.RowsAffected == 1 {
			existing.Status, existing.Error, existing.TxHash = "queued", "", ""
			existing.CreatedAt = requeuedAt
			existing.Version++
			return existing, true, nil
		}
	}
	return existing, false, nil
}

// GetTaskPayload reads both the ChainTask metadata and its persisted calldata bytes.
func (s *ChainTaskStore) GetTaskPayload(ctx context.Context, taskID string) (embassyports.ChainTask, []byte, error) {
	if s == nil || s.db == nil {
		return embassyports.ChainTask{}, nil, errors.New("embassydb: chain task store db is nil")
	}
	var row struct {
		TaskID    string `gorm:"column:task_id"`
		Kind      string `gorm:"column:kind"`
		RefID     string `gorm:"column:ref_id"`
		TxHash    string `gorm:"column:tx_hash"`
		Attempts  int    `gorm:"column:attempts"`
		Status    string `gorm:"column:status"`
		Error     string `gorm:"column:error"`
		CreatedAt int64  `gorm:"column:created_at"`
		Version   int64  `gorm:"column:version"`
		Calldata  []byte `gorm:"column:calldata"`
	}
	err := s.db.WithContext(ctx).Table("embassy_chain_tasks").
		Select("task_id", "kind", "ref_id", "calldata", "tx_hash", "attempts", "status", "error", "created_at", "version").
		Where("task_id = ?", taskID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return embassyports.ChainTask{}, nil, embassyports.ErrNotFound
	}
	if err != nil {
		return embassyports.ChainTask{}, nil, err
	}
	t := embassyports.ChainTask{
		TaskID:    row.TaskID,
		Kind:      row.Kind,
		RefID:     row.RefID,
		TxHash:    row.TxHash,
		Attempts:  row.Attempts,
		Status:    row.Status,
		Error:     row.Error,
		CreatedAt: row.CreatedAt,
		Version:   row.Version,
	}
	return t, row.Calldata, nil
}

// Transition performs an optimistic-concurrency update on taskID at expectedVersion.
func (s *ChainTaskStore) Transition(ctx context.Context, taskID string, expectedVersion int64, update ChainTaskUpdate) (embassyports.ChainTask, error) {
	if s == nil || s.db == nil {
		return embassyports.ChainTask{}, errors.New("embassydb: chain task store db is nil")
	}
	fields := map[string]any{
		"version": expectedVersion + 1,
	}
	if update.Payload != nil {
		fields["calldata"] = update.Payload
	}
	if update.Status != "" {
		fields["status"] = update.Status
	}
	if update.TxHash != nil {
		fields["tx_hash"] = *update.TxHash
	}
	if update.Nonce != nil {
		fields["nonce"] = *update.Nonce
	}
	if update.GasLimit != nil {
		fields["gas_limit"] = *update.GasLimit
	}
	if update.MaxFee != nil {
		fields["max_fee"] = *update.MaxFee
	}
	if update.Attempts != nil {
		fields["attempts"] = *update.Attempts
	}
	if update.Error != nil {
		fields["error"] = *update.Error
	}
	res := s.db.WithContext(ctx).Table("embassy_chain_tasks").
		Where("task_id = ? AND version = ?", taskID, expectedVersion).
		Updates(fields)
	if res.Error != nil {
		return embassyports.ChainTask{}, fmt.Errorf("embassydb: transition chain task: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		if _, err := s.Get(ctx, taskID); errors.Is(err, embassyports.ErrNotFound) {
			return embassyports.ChainTask{}, embassyports.ErrNotFound
		} else if err != nil {
			return embassyports.ChainTask{}, err
		}
		return embassyports.ChainTask{}, fmt.Errorf("%w: embassy_chain_tasks %s at version %d", embassyports.ErrConflict, taskID, expectedVersion)
	}
	return s.Get(ctx, taskID)
}

// ListPending returns tasks in 'queued' or 'sent' state ordered oldest first.
func (s *ChainTaskStore) ListPending(ctx context.Context, limit int) ([]embassyports.ChainTask, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("embassydb: chain task store db is nil")
	}
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	var rows []chainTaskRow
	err := s.db.WithContext(ctx).
		Select("task_id", "kind", "ref_id", "tx_hash", "attempts", "status", "error", "created_at", "version").
		Where("status IN ?", []string{"queued", "sent"}).
		Order("created_at ASC, task_id ASC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("embassydb: list pending chain tasks: %w", err)
	}
	out := make([]embassyports.ChainTask, 0, len(rows))
	for _, r := range rows {
		t, err := chainTaskConv.fromRow(r)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}
