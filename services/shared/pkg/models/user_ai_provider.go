// A user's own model key.

package models

import "time"

// UserAIProvider is a signed-in user's own ("bring your own key") AI chat
// provider. When a wallet has an Enabled row, every agent chat that wallet
// runs (POST /agents/:id/chat) goes to this provider/model instead of the
// platform's (admin aiconfig slot "agent.chat" → LLM_* env → aipipeline).
//
// One row per wallet (Wallet is stored lowercase and unique). Provider uses
// the chat provider ids of shared/pkg/aiconfig/catalog.go ("anthropic" |
// "gemini" | "openai_compat"). The API key is stored as a shared/pkg/crypto
// envelope (TOOLSET_ENCRYPTION_KEY) and never returned — only KeyMasked.
type UserAIProvider struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	Wallet    string `gorm:"column:wallet;size:64;uniqueIndex" json:"wallet"`
	Provider  string `gorm:"column:provider;size:32" json:"provider"`
	BaseURL   string `gorm:"column:base_url;type:text" json:"base_url"`
	EncKey    string `gorm:"column:enc_key;type:text" json:"-"`
	KeyMasked string `gorm:"column:key_masked;size:64" json:"key_masked"`
	Model     string `gorm:"column:model;size:128" json:"model"`

	// AvailableModels is a JSON array (string) of model names the UI offers
	// as a quick pick — text for dialect-agnostic parity with AIConfig.
	AvailableModels string `gorm:"column:available_models;type:text;default:'[]'" json:"available_models"`

	Enabled   bool      `gorm:"column:enabled" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table name.
func (UserAIProvider) TableName() string { return "user_ai_providers" }
