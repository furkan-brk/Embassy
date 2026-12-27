// Events and receipts of runs.

package models

import "time"

// RunEvent is an append-only fact. Authorization always comes from the
// current owner of the resource, never from the event or its identifiers.
// No free-form inputs, outputs, prompts, URLs or error strings belong here.
type RunEvent struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"-"`
	SchemaVersion int       `gorm:"not null" json:"schema_version"`
	EventID       string    `gorm:"size:64;uniqueIndex;not null" json:"event_id"`
	RunID         string    `gorm:"size:96;index;not null" json:"run_id"`
	CallID        string    `gorm:"size:96" json:"call_id,omitempty"`
	ParentCallID  string    `gorm:"size:96" json:"parent_call_id,omitempty"`
	OperationID   string    `gorm:"size:64;index" json:"operation_id,omitempty"`
	ActorRef      string    `gorm:"size:80" json:"actor_ref,omitempty"`
	SourceRef     string    `gorm:"size:128" json:"source_ref,omitempty"`
	Kind          string    `gorm:"size:32;not null" json:"kind"`
	Status        string    `gorm:"size:32;not null" json:"status"`
	Attempt       int       `json:"attempt,omitempty"`
	DurationMs    int64     `json:"duration_ms,omitempty"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// OperationReceipt is inserted in the SAME transaction as the actual effect.
// The digest binds the key to the original request, including its owner.
type OperationReceipt struct {
	OperationID string `gorm:"size:64;primaryKey"`
	Digest      string `gorm:"size:64;not null"`
	CreatedAt   time.Time
}
