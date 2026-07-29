package models

import (
	"time"

	"gorm.io/gorm"
)

// ToolSet is an external HTTP API "learned" by the MCP bridge and surfaced as a
// Model Context Protocol toolset. One ToolSet maps to one upstream API (a base
// URL + auth) and owns N ToolDef rows (one per operation).
//
// Ownership mirrors the Agent model: a ToolSet belongs to OwnerWallet, starts
// private, and can be published to the store so other users add it to their
// library. When a non-owner invokes a tool, the call goes out with the owner's
// (encrypted) credential but the *spend* is charged to the caller on-chain
// (see services/mcpbridge/executor.go).
type ToolSet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Slug        string `gorm:"column:slug;uniqueIndex;size:80;not null" json:"slug"` // lower-kebab, /mcp/:slug
	Name        string `gorm:"column:name;not null" json:"name"`
	Description string `gorm:"column:description;type:text" json:"description"`
	OwnerWallet string `gorm:"column:owner_wallet;index;size:64;not null" json:"owner_wallet"`

	BaseURL string `gorm:"column:base_url;not null" json:"base_url"` // upstream API root
	SpecURL string `gorm:"column:spec_url" json:"spec_url"`          // OpenAPI source, if any
	// SpecJSON caches the normalised spec so re-imports/diffs don't re-fetch.
	SpecJSON string `gorm:"column:spec_json;type:text" json:"-"`

	// Auth applied to every upstream call. CredentialEnc is AES-GCM ciphertext
	// (pkg/crypto) — never serialised to JSON.
	AuthType      string `gorm:"column:auth_type;default:'none'" json:"auth_type"`           // none|bearer|api_key|basic
	AuthLocation  string `gorm:"column:auth_location;default:'header'" json:"auth_location"` // header|query
	AuthParamName string `gorm:"column:auth_param_name" json:"auth_param_name"`              // e.g. Authorization, x-api-key
	CredentialEnc string `gorm:"column:credential_enc;type:text" json:"-"`

	Visibility string `gorm:"column:visibility;default:'private'" json:"visibility"` // private|published
	// SpendCost is the on-chain credit cost charged per tool call to non-owners.
	SpendCost int64 `gorm:"column:spend_cost;default:1" json:"spend_cost"`

	// DailyCreditQuota / MonthlyCreditQuota cap how many credits may be charged
	// through this toolset within the current UTC day / month (0 = unlimited).
	// This is a per-toolset budget ceiling, distinct from the spend gate (which
	// checks the *caller's* wallet balance): the quota is enforced BEFORE any
	// spend so a saturated toolset is rejected without charging. Owner calls are
	// free and never consume the budget. See services/mcpbridge/quota.go.
	DailyCreditQuota   int64 `gorm:"column:daily_credit_quota;default:0" json:"daily_credit_quota"`
	MonthlyCreditQuota int64 `gorm:"column:monthly_credit_quota;default:0" json:"monthly_credit_quota"`

	Status string `gorm:"column:status;default:'active'" json:"status"` // active|degraded|broken

	// RevisionID supports optimistic concurrency control via If-Match header.
	RevisionID uint64    `gorm:"column:revision_id;not null;default:1" json:"revision_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// BeforeUpdate increments the revision id on every update so optimistic-locking
// callers can detect concurrent writes. Uses Statement.SetColumn so the bump
// applies to both struct-based and map-based GORM updates.
func (ts *ToolSet) BeforeUpdate(tx *gorm.DB) error {
	ts.RevisionID++
	tx.Statement.SetColumn("revision_id", ts.RevisionID)
	return nil
}
