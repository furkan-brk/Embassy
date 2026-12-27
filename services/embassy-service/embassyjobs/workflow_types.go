// Names, signals and inputs of the job workflows, shared with jobwf.

package embassyjobs

// Types and names shared by the platform workflows (package jobwf) and the
// node's Temporal-free engine (NodeEngine).

import (
	"context"
	"time"
)

// Workflow / signal names. The inbound workflow is started by the chain
// worker's Dispatcher BY NAME (chaintq.InboundJobWorkflowName).
const (
	// SignalCancel asks an outbound workflow to cancel its job (honoured only
	// while the job is Open, ADR §5.3).
	SignalCancel = "embassy-cancel"
	// SignalApprove carries the operator's ApproveSignal to an inbound
	// workflow parked in waiting_approval.
	SignalApprove = "embassy-approve"

	// SubmitWorkflowPrefix + "<rowID>-<nonce8>" is the outbound workflow id
	// before the on-chain id exists (see OutboundJobWorkflow).
	SubmitWorkflowPrefix = "embassy-job-sub-"
)

// Settings is the per-node configuration the workflows read once, through
// the JobSettings activity, so it is recorded in history (determinism).
type Settings struct {
	Self            string // node wallet, checksummed hex
	ChainQueue      string // chain-tq
	OpenTimeout     time.Duration
	JobTimeout      time.Duration
	ApprovalTimeout time.Duration
}

// ApproveSignal is the operator's decision on an inbound job.
type ApproveSignal struct {
	Approve  bool   `json:"approve"`
	Reason   uint8  `json:"reason,omitempty"` // reject reason; 0 → operator (5)
	Operator string `json:"operator,omitempty"`
}

// JobOutcome is what every job workflow returns: a reference, never content.
// The result itself is read from the row (JobsService.Get / CallRemote).
type JobOutcome struct {
	RowID  uint   `json:"row_id"`
	JobID  string `json:"job_id,omitempty"`
	State  string `json:"state"`
	Reason uint8  `json:"reason,omitempty"`
}

// OutboundInput starts OutboundJobWorkflow (from the outbox relay).
type OutboundInput struct {
	RowID uint
	Peer  string
}

// WatchInput starts the per-job child workflow.
type WatchInput struct {
	RowID    uint
	JobID    string
	Peer     string
	Settings Settings
}

// Retry cadence. Variables only so tests can shorten them; production never
// changes them at runtime (a change between deploys only affects timers that
// have not been scheduled yet, which replay tolerates).
var (
	CreateResolveDeadline = 30 * time.Minute
	CreateResolvePoll     = 15 * time.Second
	FetchAttempts         = 6
	FetchBackoff          = 20 * time.Second
	// FinalizeRecheck: how often a waiting workflow re-reads the event index
	// in case a signal was lost (listener crash between index and signal).
	FinalizeRecheck = 10 * time.Minute
)

// JobSettings returns this node's job settings (an activity, so the
// workflows record them in history).
func (a *Activities) JobSettings(context.Context) (Settings, error) { return a.Settings, nil }
