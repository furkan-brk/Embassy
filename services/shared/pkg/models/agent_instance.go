// A buyer's private copy of an agent, tied to a published revision.

package models

import "time"

// AgentInstance binds the private instructions to a published revision.
// The original prompt is never serialized back to the buyer or the journal.
type AgentInstance struct {
	LoreIDs           []uint    `gorm:"serializer:json;type:text;not null;default:'[]'" json:"lore_ids,omitempty"`
	WorkspaceID       string    `gorm:"not null;default:'';uniqueIndex:idx_instance_owner_version" json:"workspace_id,omitempty"`
	PublishedRevision *uint64   `json:"-"`
	ID                uint      `gorm:"primaryKey" json:"id"`
	OwnerWallet       string    `gorm:"not null;uniqueIndex:idx_instance_owner_version" json:"-"`
	AgentID           uint      `gorm:"not null;uniqueIndex:idx_instance_owner_version" json:"agent_id"`
	OriginalRevision  uint64    `gorm:"not null;uniqueIndex:idx_instance_owner_version" json:"original_revision"`
	OriginalPrompt    string    `gorm:"type:text;not null" json:"-"`
	Instructions      string    `gorm:"type:text" json:"instructions"`
	RevisionID        uint64    `gorm:"not null;default:1" json:"revision_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// AgentPublishedRevision stores the immutable prompt used by pinned runs.
// Draft editor snapshots have a different sequence and retention policy.
type AgentPublishedRevision struct {
	AgentID     uint     `gorm:"primaryKey;autoIncrement:false"`
	Revision    uint64   `gorm:"primaryKey;autoIncrement:false"`
	Prompt      string   `gorm:"type:text;not null"`
	Title       string   `gorm:"type:text;not null;default:''"`
	Description string   `gorm:"type:text;not null;default:''"`
	Tools       []string `gorm:"serializer:json;type:text;not null;default:'[]'"`
}
