// Connector tokens.

package models

import "time"

// Connector is a wallet-scoped, lightweight registration for an external
// service a developer wants Agent Tale to reach. This is the v3.31 successor
// to the retired connector hub/tunnel stack (v3.30): registration + token
// management only — no outbound WebSocket tunnel.
//
// TokenHash is bcrypt of the one-time plaintext token, mirroring APIKey. The
// plaintext is returned only from the create/rotate responses and never
// persisted. Prefix is the display token shown on list endpoints. TargetsCSV
// is a comma-separated list surfaced as a JSON array via toConnectorResponse.
type Connector struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet     string     `gorm:"column:wallet;not null;index;size:64" json:"wallet"`
	Name       string     `gorm:"column:name;size:100" json:"name"`
	BaseURL    string     `gorm:"column:base_url;size:500" json:"base_url"`
	TargetsCSV string     `gorm:"column:targets;type:text" json:"-"`
	TokenHash  string     `gorm:"column:token_hash;not null;size:200" json:"-"` // bcrypt — never serialise
	Prefix     string     `gorm:"column:prefix;size:32;index:idx_connector_prefix" json:"prefix"`
	LastUsedAt *time.Time `gorm:"column:last_used_at" json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
