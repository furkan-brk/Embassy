// Shared data types of the experiment.

package models

import "time"

// TaskStatus represents the lifecycle of a guild task.
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusClaimed    TaskStatus = "claimed"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// ApprovalStatus represents the HITL approval state.
type ApprovalStatus string

const (
	ApprovalStatusAwaiting ApprovalStatus = "awaiting_approval"
	ApprovalStatusApproved ApprovalStatus = "approved"
	ApprovalStatusRejected ApprovalStatus = "rejected"
)

// Task represents an intra-guild asynchronous work item.
type Task struct {
	ID                   string         `json:"id"`
	Title                string         `json:"title"`
	Description          string         `json:"description,omitempty"`
	GuildID              string         `json:"guild_id"`
	CreatorID            string         `json:"creator_id"`
	AssigneeID           string         `json:"assignee_id,omitempty"`
	Status               TaskStatus     `json:"status"`
	RequiredCapabilities []string       `json:"required_capabilities,omitempty"`
	Payload              map[string]any `json:"payload,omitempty"`
	Result               map[string]any `json:"result,omitempty"`
	ErrorMessage         string         `json:"error_message,omitempty"`
	RevisionID           uint64         `json:"revision_id"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	CompletedAt          *time.Time     `json:"completed_at,omitempty"`
}

// GuildEvent represents an event or audit record on the guild channel.
type GuildEvent struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	GuildID   string         `json:"guild_id"`
	AgentID   string         `json:"agent_id,omitempty"`
	TaskID    string         `json:"task_id,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

// BorderRequest models a cross-company packet crossing the Embassy.
type BorderRequest struct {
	RequestID     string         `json:"request_id"`
	OriginCompany string         `json:"origin_company"`
	TargetCompany string         `json:"target_company"`
	CallerAgentID string         `json:"caller_agent_id"`
	TargetTool    string         `json:"target_tool"`
	Payload       map[string]any `json:"payload,omitempty"`
	RequiresHITL  bool           `json:"requires_hitl"`
	Timestamp     time.Time      `json:"timestamp"`
}

// BorderResponse models the response packet returned across the Embassy border.
type BorderResponse struct {
	RequestID string         `json:"request_id"`
	Success   bool           `json:"success"`
	Data      map[string]any `json:"data,omitempty"`
	Error     string         `json:"error,omitempty"`
}

// ApprovalTicket tracks an operation suspended for human approval (HITL).
type ApprovalTicket struct {
	ID             string         `json:"id"`
	OriginCompany  string         `json:"origin_company"`
	TargetCompany  string         `json:"target_company"`
	CallerAgentID  string         `json:"caller_agent_id"`
	TargetTool     string         `json:"target_tool"`
	Payload        map[string]any `json:"payload,omitempty"`
	SanitizedData  map[string]any `json:"sanitized_data,omitempty"`
	Status         ApprovalStatus `json:"status"`
	OperatorID     string         `json:"operator_id,omitempty"`
	DecisionReason string         `json:"decision_reason,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	DecidedAt      *time.Time     `json:"decided_at,omitempty"`
	ResumeChan     chan bool      `json:"-"`
}
