// Runs of an approved agent team.

package models

import "time"

// PartyRun stores an immutable approved definition apart from the public
// journal. A proposed application must be moved to queued by its owner.
type PartyRun struct {
	EvidenceID  uint   `gorm:"index"`
	ID          uint   `gorm:"primaryKey"`
	OwnerWallet string `gorm:"not null;index"`
	Scope       string `gorm:"size:64;not null;index:idx_party_queue,priority:2"`
	Kind        string `gorm:"size:16;not null"`
	Status      string `gorm:"size:24;not null;index:idx_party_queue,priority:1"`
	Snapshot    string `gorm:"type:text;not null"`
	Digest      string `gorm:"size:64;not null"`
	RequestKey  string `gorm:"size:64;uniqueIndex;not null"`
	Result      string `gorm:"type:text"`
	ApprovedAt  *time.Time
	StartedAt   *time.Time
	FinishedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
