// Dungeon Master projects and sessions.

package models

import "time"

// DungeonMasterProject represents a workspace folder grouping for Dungeon Master sessions.
// It carries custom instructions and context that can be injected into agent prompts.
type DungeonMasterProject struct {
	ID                 uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet             string    `gorm:"column:wallet;not null;index:idx_gm_project_wallet,priority:1" json:"wallet,omitempty"`
	Name               string    `gorm:"column:name;not null" json:"name"`
	Description        string    `gorm:"column:description;type:text" json:"description"`
	CustomInstructions string    `gorm:"column:custom_instructions;type:text" json:"custom_instructions"`
	LoreID             *uint     `gorm:"column:lore_id;index" json:"lore_id,omitempty"`
	ToolsetSlugs       string    `gorm:"column:toolset_slugs;type:text" json:"toolset_slugs,omitempty"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// DungeonMasterSession persists a Dungeon Master conversation so it survives
// page reloads and follows the user across devices. Pre-v3.8 sessions
// were SharedPreferences-only; this model is the authoritative store.
//
// MessagesJSON holds an opaque list of {role, agent_id?, agent_title?,
// content, sent_at} envelopes. The frontend produces and consumes the
// payload, so the backend treats it as a string blob — no need to
// version per-message schema in Go.
//
// SuggestionJSON is the most recent SuggestGuild output for the session.
// The action-bridge endpoints (to-mission, to-legend) read it to derive
// Mission / Legend drafts without re-running the AI.
type DungeonMasterSession struct {
	ID           uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet       string `gorm:"column:wallet;not null;index" json:"-"`
	Title        string `gorm:"column:title;not null;default:'Untitled session'" json:"title"`
	Problem      string `gorm:"column:problem;type:text" json:"problem"`
	Pinned       bool   `gorm:"column:pinned;not null;default:false;index" json:"pinned"`
	ProjectID    *uint  `gorm:"column:project_id;index" json:"project_id"`
	MessagesJSON string `gorm:"column:messages_json;type:jsonb;not null;default:'[]'" json:"-"`
	// SuggestionJSON MUST carry a `default:` tag: without one GORM inserts
	// the Go zero value ("") verbatim on create, and Postgres rejects an
	// empty string as invalid jsonb (SQLSTATE 22P02) — sqlite's testutil
	// backend is lenient about this and does NOT catch it, so this class of
	// bug only surfaces against real Postgres. See rowToDetail in
	// sessions.go, which treats the "null" sentinel the same as "".
	SuggestionJSON string    `gorm:"column:suggestion_json;type:jsonb;not null;default:'null'" json:"-"`
	MessageCount   int       `gorm:"column:message_count;not null;default:0" json:"message_count"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
