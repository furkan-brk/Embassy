// Package embassy holds the on-prem runner surface of the mcpbase ("elçilik")
// binary: the synced assignment snapshot, the reports its local LLM runs
// produce, the operator approval state machine, and the file-backed store that
// survives restarts. It is deliberately DB-less — the binary stays a single
// static executable whose whole state an operator can read with `cat` and back
// up with `tar`.
package embassy

import (
	"encoding/json"
	"time"
)

// ReportSchemaVersion is stamped into every report written to disk. Bump it
// when a stored field changes meaning; readers may then migrate per record.
const ReportSchemaVersion = 1

// ReportState is the operator-facing lifecycle of a local run:
//
//	pending_approval ──approve──► approved ──pump──► delivering ──► delivered
//	       └──reject──► rejected                          └──retries exhausted──► dead
type ReportState string

const (
	StateReportPendingApproval ReportState = "pending_approval"
	StateReportRejected        ReportState = "rejected"
	StateReportApproved        ReportState = "approved"
	StateReportDelivering      ReportState = "delivering"
	StateReportDelivered       ReportState = "delivered"
	StateReportDead            ReportState = "dead"
)

// Run outcomes carried in Report.Status (distinct from ReportState, which
// tracks approval/delivery rather than whether the run itself worked).
const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

// Assignment is a platform-side agent prompt snapshotted onto this embassy.
// The snapshot is deliberate: an agent owner editing the prompt upstream must
// not silently change what runs on-prem.
type Assignment struct {
	ID            uint            `json:"id"`
	AgentID       uint            `json:"agent_id"`
	AgentTitle    string          `json:"agent_title"`
	Prompt        string          `json:"prompt"`
	PromptVersion int             `json:"prompt_version"`
	MaxTurns      int             `json:"max_turns"`
	Schedule      string          `json:"schedule"`
	Enabled       bool            `json:"enabled"`
	OutputSchema  json.RawMessage `json:"output_schema,omitempty"`
	UpdatedAt     time.Time       `json:"updated_at"`

	// NextRunAt and LastRunAt are embassy-local schedule bookkeeping: only
	// ScheduleLoop writes them, they are never sent to or received from the
	// platform, and mergeAssignments preserves them across a sync.
	NextRunAt *time.Time `json:"next_run_at,omitempty"`
	LastRunAt *time.Time `json:"last_run_at,omitempty"`
}

// ToolCall records one tool invocation of a run. Args and Result are kept raw
// and uncropped: showing the operator exactly what the model asked for and
// what came back is the core of the prompt-injection defence.
type ToolCall struct {
	Name    string `json:"name"`
	Args    string `json:"args"` // raw JSON as the model emitted it
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
}

// Report is one local run plus its approval and delivery bookkeeping. UID is
// generated here and doubles as the platform-side idempotency key.
type Report struct {
	SchemaVersion int         `json:"schema_version"`
	UID           string      `json:"uid"`
	AssignmentID  uint        `json:"assignment_id"`
	AgentID       uint        `json:"agent_id"`
	PromptVersion int         `json:"prompt_version"`
	Status        string      `json:"status"`
	State         ReportState `json:"state"`
	Summary       string      `json:"summary"`
	OutputJSON    string      `json:"output_json"`
	ToolCalls     []ToolCall  `json:"tool_calls"`
	Provider      string      `json:"provider"`
	Model         string      `json:"model"`
	StartedAt     time.Time   `json:"started_at"`
	FinishedAt    time.Time   `json:"finished_at"`
	ApprovedBy    string      `json:"approved_by,omitempty"`
	ApprovedAt    *time.Time  `json:"approved_at,omitempty"`
	Attempts      int         `json:"attempts"`
	NextAttemptAt time.Time   `json:"next_attempt_at"`
	LastError     string      `json:"last_error,omitempty"`
	DeliveredAt   *time.Time  `json:"delivered_at,omitempty"`
}
