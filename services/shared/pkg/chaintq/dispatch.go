// Passes finalized job events to the workflow that waits for them.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/temporalclient"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

// JobEventSignal is the Temporal signal name an Embassy job workflow receives
// for every on-chain transition of its job (E9 #17 waits on it).
const JobEventSignal = "embassy-job-event"

// Job event kinds carried in JobEvent.Kind.
const (
	JobEventCreated   = "created"
	JobEventAccepted  = "accepted"
	JobEventRejected  = "rejected"
	JobEventCancelled = "cancelled"
	JobEventCompleted = "completed"
)

// JobEvent is the signal payload: a plain, history-readable copy of one
// finalized EmbassyJobs log. Decimal/hex strings, not big.Int / [32]byte.
type JobEvent struct {
	Kind         string `json:"kind"`
	JobID        string `json:"job_id"` // decimal uint256
	From         string `json:"from"`
	To           string `json:"to"`
	ReasonCode   uint8  `json:"reason_code,omitempty"`
	ResultHash   string `json:"result_hash,omitempty"` // 32-byte hex, no 0x
	ResultBlobID string `json:"result_blob_id,omitempty"`
	ResultSize   uint32 `json:"result_size,omitempty"`
	OK           bool   `json:"ok,omitempty"`
	TxHash       string `json:"tx_hash"`
	Block        uint64 `json:"block"`
	// JobCreated fields (E9 #17: the inbound workflow needs them for the
	// cheap checks and the AAD; they are public on-chain data).
	LinkVersion   uint32 `json:"link_version,omitempty"`
	ToKeyVersion  uint32 `json:"to_key_version,omitempty"`
	PayloadHash   string `json:"payload_hash,omitempty"` // 32-byte hex, no 0x
	PayloadBlobID string `json:"payload_blob_id,omitempty"`
	PayloadSize   uint32 `json:"payload_size,omitempty"`
	LogIndex      uint   `json:"log_index,omitempty"`
}

// OutboundJobWorkflowID / InboundJobWorkflowID are the deterministic IDs of the
// workflow that drives a job from the sender's / receiver's side. Deterministic
// so a replayed log reaches the same workflow, and start is REJECT_DUPLICATE.
func OutboundJobWorkflowID(jobID string) string { return "embassy-job-out-" + jobID }

// InboundJobWorkflowID names the workflow on the receiver's side.
func InboundJobWorkflowID(jobID string) string { return "embassy-job-in-" + jobID }

// InboundJobWorkflowName is the registered type name of the receiver's job
// workflow (embassy-service/embassyjobs). The chain worker starts it by NAME
// so aipipeline-service does not import embassy-service (bridge rule).
const InboundJobWorkflowName = "EmbassyInboundJob"

// temporalAPI is the slice of client.Client the dispatcher uses (fakeable).
type temporalAPI interface {
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
	SignalWorkflow(ctx context.Context, workflowID, runID, signalName string, arg interface{}) error
}

// Dispatcher routes the node's own EmbassyJobs / EmbassyRegistry logs into
// Temporal. It only acts on jobs that involve this node (From or To == Self):
// the contract is public, so every other pair's traffic is ignored here.
//
//   - JobCreated, To == Self      → start InboundWorkflow (id embassy-job-in-<id>)
//   - JobAccepted/Rejected/Completed, From == Self → signal embassy-job-out-<id>
//   - JobCancelled, To == Self    → signal embassy-job-in-<id>
//
// E9 #17 adds, additively: the receiver also gets its OWN finalized
// JobAccepted/Rejected/Completed (To == Self → embassy-job-in-<id>; B runs the
// tool only after its finalized JobAccepted), the sender gets JobCancelled
// (From == Self), and every job event involving Self is first handed to Record
// (the node's event index, from which a workflow that missed a signal catches up).
//
// Signals to a workflow that does not exist (job from before this node's
// workflows, already finished) are dropped, not retried: the chain is the
// source of truth and a missing workflow has nothing left to wake.
type Dispatcher struct {
	// Temporal starts and signals the job workflows. Nil on an on-prem node:
	// events are only recorded (Record, OnLink) and the node's job engine
	// polls that index.
	Temporal temporalAPI
	Self     common.Address
	// InboundWorkflow is started for every JobCreated addressed to Self. Nil
	// until #17 registers it: inbound jobs are then logged and skipped.
	InboundWorkflow interface{}
	// Queue the workflows run on; empty = embassy-jobs-tq.
	Queue string
	// OnLink receives link/registry events involving Self (#18 link management).
	// Optional; an error is returned to the listener, which retries the log.
	OnLink func(ctx context.Context, l types.Log) error
	// Record, when set, receives every job event involving Self (JobCreated
	// in both directions included) BEFORE any start/signal. An error is
	// returned to the listener, which retries the log. Must be idempotent
	// (key: TxHash + LogIndex). See RecordJobEvents.
	Record func(ctx context.Context, e JobEvent) error
}

// Handle is the LogHandler to give to a Listener.
func (d *Dispatcher) Handle(ctx context.Context, l types.Log) error {
	if len(l.Topics) == 0 {
		return nil
	}
	switch l.Topics[0] {
	case chain.TopicJobCreated:
		ev, err := chain.ParseJobCreated(l)
		if err != nil {
			return dropMalformed(err)
		}
		if ev.To != d.Self && ev.From != d.Self {
			return nil
		}
		e := d.event(JobEvent{
			Kind: JobEventCreated, LinkVersion: ev.LinkVersion, ToKeyVersion: ev.ToKeyVersion,
			PayloadHash: hex.EncodeToString(ev.PayloadHash[:]), PayloadBlobID: hex.EncodeToString(ev.PayloadBlobID[:]),
			PayloadSize: ev.PayloadSize,
		}, ev.JobID, ev.From, ev.To, l)
		if err := d.record(ctx, e); err != nil {
			return err
		}
		if ev.To != d.Self {
			return nil // our own outbound job: indexed only
		}
		return d.startInbound(ctx, e)
	case chain.TopicJobAccepted:
		ev, err := chain.ParseJobAccepted(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.route(ctx, d.event(JobEvent{Kind: JobEventAccepted}, ev.JobID, ev.From, ev.To, l), true, true)
	case chain.TopicJobRejected:
		ev, err := chain.ParseJobRejected(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.route(ctx, d.event(JobEvent{Kind: JobEventRejected, ReasonCode: ev.ReasonCode}, ev.JobID, ev.From, ev.To, l), true, true)
	case chain.TopicJobCancelled:
		ev, err := chain.ParseJobCancelled(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.route(ctx, d.event(JobEvent{Kind: JobEventCancelled}, ev.JobID, ev.From, ev.To, l), true, true)
	case chain.TopicJobCompleted:
		ev, err := chain.ParseJobCompleted(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.route(ctx, d.event(JobEvent{
			Kind: JobEventCompleted, OK: ev.OK, ResultSize: ev.ResultSize,
			ResultHash: hex.EncodeToString(ev.ResultHash[:]), ResultBlobID: hex.EncodeToString(ev.ResultBlobID[:]),
		}, ev.JobID, ev.From, ev.To, l), true, true)
	default:
		if d.OnLink != nil {
			return d.OnLink(ctx, l)
		}
		return nil
	}
}

// route records a job transition and signals the workflow(s) of this node
// that drive the job: embassy-job-out-<id> when we sent it, embassy-job-in-<id>
// when we received it.
func (d *Dispatcher) route(ctx context.Context, e JobEvent, toOut, toIn bool) error {
	self := d.Self.Hex()
	mine := e.From == self || e.To == self
	if !mine {
		return nil
	}
	if err := d.record(ctx, e); err != nil {
		return err
	}
	if toOut && e.From == self {
		if err := d.signal(ctx, OutboundJobWorkflowID(e.JobID), e); err != nil {
			return err
		}
	}
	if toIn && e.To == self {
		return d.signal(ctx, InboundJobWorkflowID(e.JobID), e)
	}
	return nil
}

func (d *Dispatcher) record(ctx context.Context, e JobEvent) error {
	if d.Record == nil {
		return nil
	}
	if err := d.Record(ctx, e); err != nil {
		return fmt.Errorf("record job %s %s: %w", e.JobID, e.Kind, err)
	}
	return nil
}

// dropMalformed: a log that does not decode can never succeed on retry, and
// stalling the cursor on it would block every later event. Log and move on.
func dropMalformed(err error) error {
	log.Printf("[chain-dispatch] dropping undecodable log: %v", err)
	return nil
}

func (d *Dispatcher) queue() string {
	if d.Queue == "" {
		return temporalclient.QueueEmbassyJobs
	}
	return d.Queue
}

func (d *Dispatcher) event(e JobEvent, id *big.Int, from, to common.Address, l types.Log) JobEvent {
	e.JobID, e.From, e.To = id.String(), from.Hex(), to.Hex()
	e.TxHash, e.Block, e.LogIndex = l.TxHash.Hex(), l.BlockNumber, l.Index
	return e
}

func (d *Dispatcher) startInbound(ctx context.Context, payload JobEvent) error {
	if d.Temporal == nil {
		return nil // on-prem node: its job engine reads the recorded index
	}
	if d.InboundWorkflow == nil {
		log.Printf("[chain-dispatch] job %s addressed to this node but no inbound workflow is registered — skipped", payload.JobID)
		return nil
	}
	_, err := d.Temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:                                       InboundJobWorkflowID(payload.JobID),
		TaskQueue:                                d.queue(),
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, d.InboundWorkflow, payload)
	var already *serviceerror.WorkflowExecutionAlreadyStarted
	if errors.As(err, &already) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("start inbound job %s: %w", payload.JobID, err)
	}
	return nil
}

func (d *Dispatcher) signal(ctx context.Context, workflowID string, e JobEvent) error {
	if d.Temporal == nil {
		return nil // on-prem node: its job engine reads the recorded index
	}
	err := d.Temporal.SignalWorkflow(ctx, workflowID, "", JobEventSignal, e)
	var nf *serviceerror.NotFound
	if errors.As(err, &nf) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("signal %s: %w", workflowID, err)
	}
	return nil
}
