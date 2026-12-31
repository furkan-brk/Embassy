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

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
)

// ReportSchemaVersion is stamped into every report written to disk. Bump it
// when a stored field changes meaning; readers may then migrate per record.
const ReportSchemaVersion = 1

// ReportState is the operator-facing lifecycle of a local run:
//
//	pending_approval ──approve──► approved ──pump──► delivering ──► delivered
//	       └──reject──► rejected                          └──retries exhausted──► dead
//
// A run that did not produce a valid, policy-clean report ends in failed and
// never enters the approval list (F-EXE-07). A dry run ends in dry_run and is
// never delivered (F-EXE-02).
type ReportState string

const (
	StateReportRunning         ReportState = "running"
	StateReportPendingApproval ReportState = "pending_approval"
	StateReportRejected        ReportState = "rejected"
	StateReportApproved        ReportState = "approved"
	StateReportDelivering      ReportState = "delivering"
	StateReportDelivered       ReportState = "delivered"
	StateReportDead            ReportState = "dead"
	StateReportFailed          ReportState = "failed"
	StateReportDryRun          ReportState = "dry_run"
	// Agreement reports (EPIC 7): approved by a signed Officer decision →
	// anchoring until the anchor is finalized → approved (deliverable).
	StateReportAnchoring ReportState = "anchoring"
	// void: the approval window or the agreement ran out (F-DLV-01).
	StateReportVoid ReportState = "void"
	// tampered: the stored content no longer matches the approved and
	// anchored hash; delivery stopped (F-DLV-05).
	StateReportTampered ReportState = "tampered"
)

// Failure reasons carried in Report.FailureReason.
const (
	FailInterrupted  = "interrupted"   // the node restarted during the run (F-EXE-11)
	FailToolErrors   = "tool_errors"   // 3 consecutive tool errors (F-EXE-03)
	FailTurnTimeout  = "turn_timeout"  // a model turn timed out twice (F-EXE-03)
	FailModelError   = "model_error"   // the model call failed
	FailOutputSchema = "output_schema" // output broke the template after repair (F-EXE-07)
	FailEgress       = "egress"        // output broke the egress policy after repair (F-EXE-06/07)
	FailTools        = "tools"         // the tool list could not be read
	// FailNoToolCall: an agreement run with an allow-list ended without a
	// single tool call — a local model that cannot use tools answers from
	// nothing, and that answer must not be delivered (ADR-K15).
	FailNoToolCall = "no_tool_call"
	// FailSandbox: the document could not be written in the sandbox, or came
	// back changed. The run never falls back to the node process.
	FailSandbox = "sandbox"
)

// MaxRunTurns is the hard cap on tool turns per run (F-EXE-03, plan §8).
const MaxRunTurns = 5

// Run outcomes carried in Report.Status (distinct from ReportState, which
// tracks approval/delivery rather than whether the run itself worked).
const (
	StatusRunning = "running"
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

	// Agreement binding (F-EXE-02). Local assignments are created on this
	// node by BindAgent, are never sent by the platform and survive a sync.
	Local       bool     `json:"local,omitempty"`
	AgreementID string   `json:"agreement_id,omitempty"`
	AllowList   []string `json:"allow_list,omitempty"`
	PromptHash  string   `json:"prompt_hash,omitempty"`
	// Output template (from the agreement): "json" uses OutputSchema, "csv"
	// uses CSV. Empty = free text.
	Format string       `json:"format,omitempty"`
	CSV    *llm.CSVSpec `json:"csv,omitempty"`
	// Egress policy (from the agreement conditions and the template).
	Egress EgressRules `json:"egress,omitempty"`
	// TemplateHash of the agreement template (F-DLV-05 compares it).
	TemplateHash string `json:"template_hash,omitempty"`
	// CloudLLM: the agreement terms allow a cloud model (F-EXE-01).
	CloudLLM bool `json:"cloud_llm,omitempty"`
	// DryRunUID is the passed dry run that enabled this assignment.
	DryRunUID string `json:"dry_run_uid,omitempty"`
}

// EgressRules mirrors egress.Rules with stable JSON names.
type EgressRules struct {
	ForbiddenFields []string `json:"forbidden_fields,omitempty"`
	MinGroupSize    int      `json:"min_group_size,omitempty"`
	MaxBytes        int      `json:"max_bytes,omitempty"`
}

// ToolCall records one tool invocation of a run by digest only (F-EXE-03):
// raw arguments and results never reach the disk or the platform. The
// SHA-256 and byte counts let an auditor match a call against the upstream
// log without the node keeping the data.
type ToolCall struct {
	Name         string `json:"name"`
	ArgsSHA256   string `json:"args_sha256"`
	ArgsBytes    int    `json:"args_bytes"`
	ResultSHA256 string `json:"result_sha256"`
	ResultBytes  int    `json:"result_bytes"`
	IsError      bool   `json:"is_error"`
	// Seq, Ms and Err complete the SDD trace record (FR-M7): call order,
	// latency and a value-free error kind ("denied", "timeout",
	// "ssrf_blocked", "http_404", …).
	Seq int    `json:"seq,omitempty"`
	Ms  int64  `json:"ms,omitempty"`
	Err string `json:"err,omitempty"`
}

// Trace is the call in the embassyports.ToolTrace shape (agent_runs.tool_trace).
func (c ToolCall) Trace() embassyports.ToolTrace {
	return embassyports.ToolTrace{Seq: c.Seq, Tool: c.Name, ArgHash: c.ArgsSHA256,
		ResultDigest: c.ResultSHA256, Bytes: c.ResultBytes, Err: c.Err, Ms: c.Ms}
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

	// FailureReason is one of the Fail* constants when State is failed.
	FailureReason string `json:"failure_reason,omitempty"`
	// Violations are the value-free template/egress findings of the last
	// output check (F-EXE-05/06).
	Violations []llm.Violation `json:"violations,omitempty"`
	// TraceDigest is SHA-256 over the JCS form of ToolCalls.
	TraceDigest string `json:"trace_digest,omitempty"`
	// ContentHash is canon.ReportContentHash of the output (F-EXE-08).
	ContentHash string `json:"content_hash,omitempty"`
	AgreementID string `json:"agreement_id,omitempty"`
	PromptHash  string `json:"prompt_hash,omitempty"`
	DryRun      bool   `json:"dry_run,omitempty"`
	// Reject-and-rerun chain (F-EXE-09).
	RerunOf    string `json:"rerun_of,omitempty"`
	RerunCount int    `json:"rerun_count,omitempty"`
	RerunNote  string `json:"rerun_note,omitempty"`
	// Format of the content hash ("json" | "csv" | "text").
	Format string `json:"format,omitempty"`
	// TemplateHash of the agreement template the report was built for.
	TemplateHash string `json:"template_hash,omitempty"`
	// Officer decision and anchoring (F-DLV-02/03).
	DecisionBy   string `json:"decision_by,omitempty"`
	ApprovedHash string `json:"approved_hash,omitempty"`
	AnchorTx     string `json:"anchor_tx,omitempty"`
	// AnchorTask is the chain task of a queued anchor (F-CHN-02/05).
	AnchorTask string     `json:"anchor_task,omitempty"`
	AnchoredAt *time.Time `json:"anchored_at,omitempty"`
	// RemindersSent counts the 24 h / 72 h approval reminders (F-DLV-01).
	RemindersSent int    `json:"reminders_sent,omitempty"`
	VoidReason    string `json:"void_reason,omitempty"`
	// Sealed holds Summary and OutputJSON encrypted at rest when the store
	// has a sealer (F-EXE-03); the store fills them back in on read.
	Sealed string `json:"sealed,omitempty"`
}
