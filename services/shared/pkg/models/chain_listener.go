// The chain listener's position, and the events it has seen.

package models

import "time"

// ChainCheckpoint is a log listener's persistent cursor (shared/pkg/chaintq
// Listener): NextBlock is the first block it has not fully processed yet. It
// only ever advances past blocks that are finalized, so a restart resumes
// exactly where the last batch ended and a gap in downtime is replayed.
type ChainCheckpoint struct {
	// Name identifies the listener (one row per listener).
	Name      string    `gorm:"primaryKey;size:64" json:"name"`
	NextBlock uint64    `gorm:"not null" json:"next_block"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChainEventSeen records that a log was handed to its handler. The unique
// (listener, tx_hash, log_index) key is what makes delivery idempotent across a
// crash between "handler returned" and "checkpoint advanced": the replayed log
// is skipped instead of being processed twice.
type ChainEventSeen struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Listener    string    `gorm:"size:64;not null;uniqueIndex:uq_chain_event_seen,priority:1" json:"listener"`
	TxHash      string    `gorm:"size:66;not null;uniqueIndex:uq_chain_event_seen,priority:2" json:"tx_hash"`
	LogIndex    uint      `gorm:"not null;uniqueIndex:uq_chain_event_seen,priority:3" json:"log_index"`
	BlockNumber uint64    `gorm:"not null;index" json:"block_number"`
	CreatedAt   time.Time `json:"created_at"`
}
