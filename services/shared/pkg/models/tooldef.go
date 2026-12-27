// One tool of a toolset.

package models

import "time"

// ToolDef is one callable operation within a ToolSet — the MCP-facing unit
// returned by tools/list and invoked by tools/call. It is derived from an
// OpenAPI operation (or LLM-inferred in a later phase) and carries everything
// the executor needs to build the upstream HTTP request.
//
// Status starts "active"; the health-check scheduler flips it to "broken" when
// a validation call fails. Draft tools produced by LLM inference are "pending"
// until an admin approves them.
type ToolDef struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	ToolSetID   uint   `gorm:"column:tool_set_id;index;not null" json:"tool_set_id"`
	Name        string `gorm:"column:name;size:80;not null" json:"name"` // MCP tool name (operationId)
	Description string `gorm:"column:description;type:text" json:"description"`

	HTTPMethod   string `gorm:"column:http_method;not null" json:"http_method"`     // GET|POST|...
	PathTemplate string `gorm:"column:path_template;not null" json:"path_template"` // /users/{id}
	// InputSchema is the JSON Schema returned as the MCP tool's inputSchema.
	InputSchema string `gorm:"column:input_schema;type:text" json:"input_schema"`

	Status string     `gorm:"column:status;default:'active'" json:"status"` // active|pending|broken
	LastOK *time.Time `gorm:"column:last_ok" json:"last_ok,omitempty"`      // last successful health-check

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}
