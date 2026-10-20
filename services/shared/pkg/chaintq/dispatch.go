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
}

// OutboundJobWorkflowID / InboundJobWorkflowID are the deterministic IDs of the
// workflow that drives a job from the sender's / receiver's side. Deterministic
// so a replayed log reaches the same workflow, and start is REJECT_DUPLICATE.
func OutboundJobWorkflowID(jobID string) string { return "embassy-job-out-" + jobID }
func InboundJobWorkflowID(jobID string) string  { return "embassy-job-in-" + jobID }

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
// Signals to a workflow that does not exist (job from before this node's
// workflows, already finished) are dropped, not retried: the chain is the
// source of truth and a missing workflow has nothing left to wake.
type Dispatcher struct {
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
		if ev.To != d.Self {
			return nil
		}
		return d.startInbound(ctx, ev)
	case chain.TopicJobAccepted:
		ev, err := chain.ParseJobAccepted(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.signalOut(ctx, JobEvent{Kind: JobEventAccepted}, ev.JobID, ev.From, ev.To, l)
	case chain.TopicJobRejected:
		ev, err := chain.ParseJobRejected(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.signalOut(ctx, JobEvent{Kind: JobEventRejected, ReasonCode: ev.ReasonCode}, ev.JobID, ev.From, ev.To, l)
	case chain.TopicJobCancelled:
		ev, err := chain.ParseJobCancelled(l)
		if err != nil {
			return dropMalformed(err)
		}
		if ev.To != d.Self {
			return nil
		}
		return d.signal(ctx, InboundJobWorkflowID(ev.JobID.String()), d.event(JobEvent{Kind: JobEventCancelled}, ev.JobID, ev.From, ev.To, l))
	case chain.TopicJobCompleted:
		ev, err := chain.ParseJobCompleted(l)
		if err != nil {
			return dropMalformed(err)
		}
		return d.signalOut(ctx, JobEvent{
			Kind: JobEventCompleted, OK: ev.OK, ResultSize: ev.ResultSize,
			ResultHash: hex.EncodeToString(ev.ResultHash[:]), ResultBlobID: hex.EncodeToString(ev.ResultBlobID[:]),
		}, ev.JobID, ev.From, ev.To, l)
	default:
		if d.OnLink != nil {
			return d.OnLink(ctx, l)
		}
		return nil
	}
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
	e.TxHash, e.Block = l.TxHash.Hex(), l.BlockNumber
	return e
}

func (d *Dispatcher) signalOut(ctx context.Context, e JobEvent, id *big.Int, from, to common.Address, l types.Log) error {
	if from != d.Self {
		return nil
	}
	return d.signal(ctx, OutboundJobWorkflowID(id.String()), d.event(e, id, from, to, l))
}

func (d *Dispatcher) startInbound(ctx context.Context, ev *chain.JobCreatedEvent) error {
	if d.InboundWorkflow == nil {
		log.Printf("[chain-dispatch] job %s addressed to this node but no inbound workflow is registered — skipped", ev.JobID)
		return nil
	}
	payload := d.event(JobEvent{
		Kind: JobEventCreated,
	}, ev.JobID, ev.From, ev.To, ev.Raw)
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
