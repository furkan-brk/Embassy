// Log of tool calls.

package models

import "time"

// ToolCallLog is the audit trail for every MCP tool invocation. Because tool
// calls let an agent (or external MCP client) reach arbitrary upstream APIs
// using a toolset owner's credential, every call is recorded: who called it,
// which tool, the upstream status, and how many credits were spent.
//
// This is append-only; it backs both the admin audit UI and any abuse triage.
type ToolCallLog struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	ToolSetID   uint   `gorm:"column:tool_set_id;index" json:"tool_set_id"`
	ToolSetSlug string `gorm:"column:tool_set_slug;index;size:80" json:"tool_set_slug"`
	ToolName    string `gorm:"column:tool_name;size:80" json:"tool_name"`
	// CallerWallet is the invoking identity (JWT/API-key wallet), which may
	// differ from the toolset owner.
	CallerWallet string `gorm:"column:caller_wallet;index;size:64" json:"caller_wallet"`

	// Source distinguishes an external MCP client from an internal Legend node.
	Source     string `gorm:"column:source;size:24" json:"source"` // mcp|legend
	HTTPStatus int    `gorm:"column:http_status" json:"http_status"`
	Status     string `gorm:"column:status;size:16" json:"status"` // ok|error|denied
	CreditCost int64  `gorm:"column:credit_cost;default:0" json:"credit_cost"`
	SpendTxRef string `gorm:"column:spend_tx_ref" json:"spend_tx_ref,omitempty"` // on-chain hash or "local"
	Error      string `gorm:"column:error;type:text" json:"error,omitempty"`
	DurationMs int64  `gorm:"column:duration_ms" json:"duration_ms"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;index" json:"created_at"`
}
