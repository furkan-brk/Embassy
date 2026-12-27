// Excerpts kept as evidence for a decision.

package models

import "time"

// LoreEvidence holds the selected, bounded excerpts for one decision.
// The holder still needs permission to every live source to read it.
type LoreEvidence struct {
	ID          uint   `gorm:"primaryKey"`
	OwnerWallet string `gorm:"not null;index"`
	Digest      string `gorm:"size:64;not null"`
	Sources     string `gorm:"type:text;not null"`
	CreatedAt   time.Time
}

func (LoreEvidence) TableName() string { return "lore_evidence" }
