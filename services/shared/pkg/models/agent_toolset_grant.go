// Which toolsets an agent may use.

package models

import (
	"time"
)

// AgentToolSetGrant binds one Agent to one ToolSet, optionally narrowing the
// tool allow-list further than the ToolSet's own EnabledTools. A grant can
// only NARROW an already-visible toolset (owner or published) — it is never
// a way to reach a toolset the granting wallet couldn't already see; that
// check happens in embassy-service, not here.
//
// (agent_id, tool_set_id) is UNIQUE: one grant per pair, so re-granting
// updates rather than duplicates. OwnerWallet stays out of that index — an
// agent has exactly one owner, so adding it would not change uniqueness and
// would only let two wallets create colliding grants for the same agent.
type AgentToolSetGrant struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerWallet string `gorm:"column:owner_wallet;size:64;not null;index" json:"owner_wallet"`
	AgentID     uint   `gorm:"column:agent_id;not null;index:idx_agent_toolset_grant,unique" json:"agent_id"`
	ToolSetID   uint   `gorm:"column:tool_set_id;not null;index:idx_agent_toolset_grant,unique" json:"tool_set_id"`
	// ToolSetSlug is denormalized for fast lookup/display, mirroring
	// ToolCallLog.ToolSetSlug elsewhere in this package.
	ToolSetSlug string `gorm:"column:tool_set_slug;size:80;index" json:"tool_set_slug"`
	// EnabledTools further narrows which tools this agent may call within the
	// toolset; empty/nil means every tool the ToolSet itself allows. Never
	// widens beyond ToolSet.EnabledTools.
	EnabledTools EnabledToolsJSON `gorm:"column:enabled_tools;type:text" json:"enabled_tools,omitempty"`
	Enabled      bool             `gorm:"column:enabled;default:true" json:"enabled"`
	CreatedAt    time.Time        `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time        `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}
