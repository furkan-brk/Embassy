// Model settings per slot.

package models

import "time"

// AIConfig is the platform-wide admin-editable AI provider configuration
// (v3.80) — the generalized successor to the Lore-only LoreAIConfig (v3.77).
// One row per (Slot, IsActive) pair: a Slot names one AI usage point across
// the platform (e.g. "assistant.chat", "lore.embed", "aipipeline.text");
// Capability ("chat" | "embed") decides which provider set is valid and how
// shared/pkg/aiconfig builds a client from the row.
//
// Modelled on referans sistemin system_ai_configurations, generalized from
// LoreAIConfig's two hardcoded slots (Distill/Embed) to an open slot registry
// (shared/pkg/aiconfig/catalog.go) so any service can register one. Multi-row
// with IsActive (history is kept), API keys stored as shared/pkg/crypto
// envelope blobs (never returned to the UI, only a masked preview), 30s TTL
// read cache so a save takes effect with no restart.
//
// An empty Provider means "fall back to this slot's native default" — Claude
// for assistant/legend/embassy/mcpbase, Gemini/Vertex for aipipeline, the
// heuristic/hashing fallback for lore. Provider == "disabled" (chat slots
// only) forces that native default off entirely, same semantics as
// LoreAIConfig's DistillProvider=="disabled".
type AIConfig struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	// Slot names the AI usage point this row configures (see
	// shared/pkg/aiconfig/catalog.go for the registry), e.g. "lore.distill",
	// "assistant.chat", "aipipeline.embed". Not unique alone — IsActive rows
	// are what SLOT resolution reads; older rows are kept as history.
	Slot string `gorm:"column:slot;size:64;index" json:"slot"`
	// Capability: "chat" (completion / tool-use) | "embed" (text→vector).
	Capability string `gorm:"column:capability;size:16" json:"capability"`

	// Provider: "" (native default) | anthropic | openai_compat | disabled
	// for chat slots; "" (native) | gemini | openai_compat | local for embed
	// slots.
	Provider  string `gorm:"column:provider;size:32" json:"provider"`
	EncKey    string `gorm:"column:enc_key;type:text" json:"-"`
	KeyMasked string `gorm:"column:key_masked;size:64" json:"key_masked"`
	BaseURL   string `gorm:"column:base_url;type:text" json:"base_url"`
	Model     string `gorm:"column:model;size:128" json:"model"`

	// AvailableModels is a JSON array (string) of model names the UI offers
	// as a quick pick. Stored as text for dialect-agnostic parity with the
	// rest of the schema (no gorm.io/datatypes dependency).
	AvailableModels string `gorm:"column:available_models;type:text;default:'[]'" json:"available_models"`

	IsActive  bool      `gorm:"column:is_active;index;default:true" json:"is_active"`
	UpdatedBy string    `gorm:"column:updated_by;size:64" json:"updated_by"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table (GORM would otherwise pluralize awkwardly).
func (AIConfig) TableName() string { return "ai_configurations" }
