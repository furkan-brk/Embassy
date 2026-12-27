// Missions, Legend workflows, their versions, checkpoints and executions.

package models

import (
	"time"

	"gorm.io/gorm"
)

// UserMission is a reusable prompt a user can run or schedule.
type UserMission struct {
	InstanceID       uint   `gorm:"not null;default:0" json:"instance_id,omitempty"`
	InstanceRevision uint64 `gorm:"not null;default:0" json:"instance_revision,omitempty"`
	// PK is exposed as `pk` (read-only) because the per-mission endpoints —
	// /missions/:id/runs, /missions/:id/schedule, /missions/:id/run — key off
	// this numeric id, while `id` in this payload is the *client* id. Without
	// it no client could address those routes at all; they were unreachable.
	// Writers still address missions by ClientID, so this is read-only sugar.
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"pk"`
	UserWallet string `gorm:"column:user_wallet;not null;index;uniqueIndex:idx_user_mission_client;uniqueIndex:idx_user_mission_wallet_slug,priority:1" json:"-"`
	ClientID   string `gorm:"column:client_id;not null;uniqueIndex:idx_user_mission_client" json:"id"`
	Title      string `gorm:"column:title;not null" json:"title"`
	// Slug is unique per wallet — composite index idx_user_mission_wallet_slug
	// enforces this at DB level so the candidate-suffix loop in
	// ensureUniqueSlug can rely on insert-and-retry instead of TOCTOU
	// SELECT-then-Create. See v3.12 P1-3.
	Slug     string `gorm:"column:slug;not null;index;uniqueIndex:idx_user_mission_wallet_slug,priority:2" json:"slug"`
	Prompt   string `gorm:"column:prompt;type:text;not null" json:"prompt"`
	UseCount int64  `gorm:"column:use_count;default:0" json:"use_count"`
	// AgentID is the agent a run of this mission is sent to (the agent's chat
	// tool-use loop answers the expanded prompt). Nil = none chosen yet; a run
	// is then recorded as failed without calling any model.
	AgentID *uint `gorm:"column:agent_id;index" json:"agent_id"`
	// Public enables opt-in sharing to the mission marketplace.
	Public bool `gorm:"column:public;default:false" json:"public"`
	// RevisionID supports optimistic concurrency control via If-Match header.
	// Bumped on every successful update by the BeforeUpdate hook.
	RevisionID uint64    `gorm:"column:revision_id;not null;default:1" json:"revision_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// BeforeUpdate increments the revision id on every update so optimistic-locking
// PATCH callers can detect concurrent writes. Uses Statement.SetColumn so the
// bump is applied for both struct-based and map-based GORM updates.
func (m *UserMission) BeforeUpdate(tx *gorm.DB) error {
	m.RevisionID++
	tx.Statement.SetColumn("revision_id", m.RevisionID)
	return nil
}

// UserLegendWorkflow is a Legend workflow with its graph.
type UserLegendWorkflow struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"-"`
	UserWallet string `gorm:"column:user_wallet;not null;index;uniqueIndex:idx_user_workflow_client" json:"-"`
	ClientID   string `gorm:"column:client_id;not null;uniqueIndex:idx_user_workflow_client" json:"id"`
	Name       string `gorm:"column:name;not null" json:"name"`
	// Graph is the whole workflow document (legendgraph.Graph: schema_version,
	// nodes, edges, variables). It replaced the nodes_json/edges_json pair in
	// the Eino engine cutover (Legend RFC rev 4, F1); legend.PurgeLegacy drops
	// the old columns together with the rows that used them.
	Graph string `gorm:"column:graph;type:jsonb" json:"-"`
	// v3.23 — Workflow marketplace. Public enables opt-in sharing to the
	// workflow marketplace; Description is the listing blurb; ForkCount tracks
	// how many times the public workflow was imported by other users.
	Public      bool   `gorm:"column:public;default:false" json:"public"`
	Description string `gorm:"column:description;type:text" json:"description"`
	ForkCount   int64  `gorm:"column:fork_count;default:0" json:"fork_count"`
	// RevisionID supports optimistic concurrency control via If-Match header.
	// Bumped on every successful update by the BeforeUpdate hook.
	RevisionID uint64    `gorm:"column:revision_id;not null;default:1" json:"revision_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// BeforeUpdate increments the revision id on every update so optimistic-locking
// PATCH callers can detect concurrent writes. Uses Statement.SetColumn so the
// bump is applied for both struct-based and map-based GORM updates.
func (w *UserLegendWorkflow) BeforeUpdate(tx *gorm.DB) error {
	w.RevisionID++
	tx.Statement.SetColumn("revision_id", w.RevisionID)
	return nil
}

// LegendWorkflowVersion is a point-in-time snapshot of a workflow, stored on every save.
// This enables version history and diff comparisons.
type LegendWorkflowVersion struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserWallet string    `gorm:"column:user_wallet;not null;index:idx_wfv_wallet_client" json:"-"`
	WorkflowID string    `gorm:"column:workflow_id;not null;index:idx_wfv_wallet_client" json:"workflow_id"`
	Version    uint64    `gorm:"column:version;not null" json:"version"` // mirrors RevisionID at save time
	Name       string    `gorm:"column:name;not null" json:"name"`
	Graph      string    `gorm:"column:graph;type:text" json:"-"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// LegendCheckpoint is the Eino checkpoint of an interrupted Legend run (an
// approval gate or an isolated side-effect node). ID is
// "legend-exec-<execution id>@<graph revision>"; Data is Eino's serialized
// graph state, which holds node outputs only. Deleted when the run finishes.
type LegendCheckpoint struct {
	ID        string    `gorm:"column:id;primaryKey;size:191"`
	Data      []byte    `gorm:"column:data"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// WorkflowExecution records a single run of a legend workflow.
//
// NodeStates (v3.11.3) is a JSON-encoded map keyed by node id:
//
//	{"<node_id>": {"status": "completed"|"failed", "output": "...", "error": "...", "duration_ms": 123}, ...}
//
// It is populated incrementally as the executor runs. ResumeExecution reads it
// to skip already-completed nodes (reusing their cached output) and re-run any
// node that was pending or failed. Empty string means "no per-node checkpoint" —
// older executions remain compatible and just cannot be resumed.
type WorkflowExecution struct {
	InstanceExecution   bool   `gorm:"not null;default:false" json:"-"`
	InstanceWorkspaceID string `gorm:"not null;default:''" json:"-"`
	ID                  uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	UserWallet          string `gorm:"column:user_wallet;not null;index" json:"user_wallet"`
	WorkflowID          string `gorm:"column:workflow_id;not null;index" json:"workflow_id"`
	WorkflowName        string `gorm:"column:workflow_name;not null" json:"workflow_name"`
	Status              string `gorm:"column:status;not null;default:'running'" json:"status"`
	InputMessage        string `gorm:"column:input_message;type:text" json:"input_message"`
	FinalOutput         string `gorm:"column:final_output;type:text" json:"final_output"`
	NodeResults         string `gorm:"column:node_results;type:jsonb;not null;default:'[]'" json:"-"`
	NodeStates          string `gorm:"column:node_states;type:text" json:"-"`
	TotalNodes          int    `gorm:"column:total_nodes;default:0" json:"total_nodes"`
	CompletedNodes      int    `gorm:"column:completed_nodes;default:0" json:"completed_nodes"`
	CreditsUsed         int64  `gorm:"column:credits_used;default:0" json:"credits_used"`
	ErrorMessage        string `gorm:"column:error_message;type:text" json:"error_message,omitempty"`
	// ResumeAttempts (v3.12 P1-5) caps how many times a single failed
	// execution can be resumed. After MaxResumeAttempts, ResumeExecution
	// returns ErrResumeAttemptsExceeded — closes the partial-spend exploit
	// where a user could resume an opus-heavy workflow indefinitely.
	ResumeAttempts int `gorm:"column:resume_attempts;not null;default:0" json:"resume_attempts"`
	// v3.23 HITL: when Status == "awaiting_approval", PendingNodeID is the node
	// the run paused before. ApprovedNodes is a JSON array of node ids that have
	// been human-approved, so the resumed walk runs them instead of pausing again.
	PendingNodeID string `gorm:"column:pending_node_id" json:"pending_node_id,omitempty"`
	ApprovedNodes string `gorm:"column:approved_nodes;type:text" json:"-"`
	// ApprovalRequestedAt stamps when the run paused at an approval gate, so a
	// sweeper can fail runs nobody ever answered. Cleared implicitly by the
	// approve/reject transition (the row leaves awaiting_approval).
	ApprovalRequestedAt *time.Time `gorm:"column:approval_requested_at" json:"approval_requested_at,omitempty"`
	// Engine records which global engine started the run ("claude", "gemini",
	// ""). Resume and approval-continuation must recompute credits with the
	// SAME engine the run was priced with, otherwise a claude run is re-priced
	// at the gemini flat rate.
	Engine     string     `gorm:"column:engine" json:"engine,omitempty"`
	StartedAt  time.Time  `gorm:"column:started_at;autoCreateTime" json:"started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at" json:"finished_at,omitempty"`
}
