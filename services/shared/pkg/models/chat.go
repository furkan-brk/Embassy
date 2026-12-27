// Conversations that feed Lore memory.

package models

import "time"

// ChatSession is the raw L0 conversation layer of agent memory (E8, Track B):
// the full transcript of one chat/Legend thread, persisted so the async
// distillation pipeline (L0→L1→L2→L3) can refine it and so recall can fall
// back to exact wording. Modelled on DungeonMasterSession.MessagesJSON but
// agent-scoped and written by the backend (the /api/v1/lore/memory/append
// endpoint), not the frontend.
type ChatSession struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID string `gorm:"column:session_id;uniqueIndex;size:80;not null" json:"session_id"`
	Wallet    string `gorm:"column:wallet;index;size:64;not null" json:"wallet"`
	AgentID   uint   `gorm:"column:agent_id;index" json:"agent_id"`
	Surface   string `gorm:"column:surface;size:16" json:"surface"` // assistant | agent | legend
	Title     string `gorm:"column:title" json:"title"`

	// LoreID (E8b #7) is the memory Lore this session distills into, so the
	// idle-flush sweeper and the close endpoint can resolve it for scoped
	// (agent-less) sessions too. 0 on rows written before E8b.
	LoreID uint `gorm:"column:lore_id;index" json:"lore_id,omitempty"`
	// ClosedAt (E8b #7) is set when the session is explicitly closed/flushed.
	ClosedAt *time.Time `gorm:"column:closed_at" json:"closed_at,omitempty"`

	// MessagesJSON is a JSON array of {sender, text, ts}. Capped in code — the
	// oldest turns are distilled to L1 and dropped from the blob once
	// DistilledThrough advances past them.
	MessagesJSON     string `gorm:"column:messages_json;type:text;default:'[]'" json:"-"`
	MessageCount     int    `gorm:"column:message_count;default:0" json:"message_count"`
	DistilledThrough int    `gorm:"column:distilled_through;default:0" json:"distilled_through"`

	LastActiveAt time.Time `gorm:"column:last_active_at" json:"last_active_at"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// MemoryGenLog records one run of the distillation pipeline for
// observability (TencentDB's /v3/memory-generation-log analogue): which layer
// was produced, over which L0 range, with which model, how many units, and any
// error.
type MemoryGenLog struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID     uint      `gorm:"column:lore_id;index" json:"lore_id"`
	SessionID  string    `gorm:"column:session_id;index;size:80" json:"session_id"`
	Layer      string    `gorm:"column:layer;size:8" json:"layer"` // l1 | l2 | l3
	FromMsg    int       `gorm:"column:from_msg" json:"from_msg"`
	ToMsg      int       `gorm:"column:to_msg" json:"to_msg"`
	Model      string    `gorm:"column:model;size:128" json:"model"`
	PromptSHA  string    `gorm:"column:prompt_sha;size:64" json:"prompt_sha,omitempty"`
	UnitsOut   int       `gorm:"column:units_out" json:"units_out"`
	FellBack   bool      `gorm:"column:fell_back" json:"fell_back"` // LLM failed → heuristic used
	ErrorMsg   string    `gorm:"column:error_msg;type:text" json:"error_msg,omitempty"`
	DurationMs int64     `gorm:"column:duration_ms" json:"duration_ms"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TableName pins the table (GORM would pluralize to "memory_gen_logs" which is
// fine, but be explicit).
func (MemoryGenLog) TableName() string { return "memory_gen_logs" }
