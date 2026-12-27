// Link and job writes through the node's own queue, without Temporal.

package chaintq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/nodeupgrade"
	"github.com/ethereum/go-ethereum/common"
)

// EmbassyJobs writes on the node's single-signer queue (F-FED-12..15). The
// platform sends link and job writes through Temporal (LinkWorkflow, the
// chain worker's job activities); an on-prem node has no Temporal, so its
// link and job writes are tasks in embassy_chain_tasks next to its agreement
// writes and go out one at a time, oldest first, through the same
// dispatcher. The task's error text starts with the typed outcome
// (ErrTypeEmbassy*: …) so the caller can branch on it like a workflow does
// on the activity error type.

// Link and job operations queued with SubmitLinkOrJob.
const (
	JobsOpLinkPropose       = "link.propose"
	JobsOpLinkAccept        = "link.accept"
	JobsOpLinkCounter       = "link.counter"
	JobsOpLinkAcceptCounter = "link.accept_counter"
	JobsOpLinkGrant         = "link.grant"
	JobsOpLinkReject        = "link.reject"
	JobsOpLinkRevoke        = "link.revoke"
	JobsOpJobCreate         = "job.create"
	JobsOpJobAccept         = "job.accept"
	JobsOpJobReject         = "job.reject"
	JobsOpJobCancel         = "job.cancel"
	JobsOpJobComplete       = "job.complete"
)

// JobsWriteInput is one queued EmbassyJobs write.
type JobsWriteInput struct {
	Op string `json:"op"`
	// Link writes: Peer is the counterparty (propose / accept / counter /
	// accept_counter / grant); From/To name the link (reject / revoke).
	Peer      string `json:"peer,omitempty"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	ScopeHash string `json:"scope_hash,omitempty"` // 0x… ; "" clears a grant
	// Job writes.
	JobID         string `json:"job_id,omitempty"` // decimal
	ReasonCode    uint8  `json:"reason_code,omitempty"`
	ToKeyVersion  uint32 `json:"to_key_version,omitempty"`
	PayloadHash   string `json:"payload_hash,omitempty"`
	PayloadBlobID string `json:"payload_blob_id,omitempty"`
	PayloadSize   uint32 `json:"payload_size,omitempty"`
	ResultHash    string `json:"result_hash,omitempty"`
	ResultBlobID  string `json:"result_blob_id,omitempty"`
	ResultSize    uint32 `json:"result_size,omitempty"`
	OK            bool   `json:"ok,omitempty"`
}

// SetJobs sets the EmbassyJobs client after construction (the node learns
// its jobs contract after the agreement queue exists).
func (p *AnchorPort) SetJobs(f func() (*chain.EmbassyJobsClient, error)) {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	p.cfg.Jobs = f
	p.kick()
}

// JobsTaskKind is the embassy_chain_tasks kind of a queued op.
func JobsTaskKind(op string) string { return "jobs:" + op }

func isJobsOp(op string) bool { return strings.HasPrefix(op, "link.") || strings.HasPrefix(op, "job.") }

// SubmitLinkOrJob queues one EmbassyJobs write. refID makes it idempotent
// with the op (UNIQUE kind, ref_id): the same (op, refID) returns the same
// task, and a failed or reverted one is queued again.
func (p *AnchorPort) SubmitLinkOrJob(ctx context.Context, in JobsWriteInput, refID string) (string, error) {
	if !isJobsOp(in.Op) {
		return "", fmt.Errorf("unknown link/job op %q: %w", in.Op, errBadAgreementInput)
	}
	if strings.TrimSpace(refID) == "" {
		return "", fmt.Errorf("%s: ref id is required: %w", in.Op, errBadAgreementInput)
	}
	if p.cfg.Jobs == nil {
		return "", fmt.Errorf("%s: %w", in.Op, errNotConfigured)
	}
	return p.enqueue(ctx, JobsTaskKind(in.Op), refID, in)
}

// JobsTaskOutcome splits a finished task's error into its typed outcome
// (ErrTypeEmbassy*, "" when untyped) and message.
func JobsTaskOutcome(t embassyports.ChainTask) (typ, msg string) {
	if t.Error == "" {
		return "", ""
	}
	if i := strings.Index(t.Error, ": "); i > 0 && strings.HasPrefix(t.Error, "Embassy") {
		return t.Error[:i], t.Error[i+2:]
	}
	return "", t.Error
}

func addrOf(s string) (common.Address, error) {
	if !common.IsHexAddress(s) {
		return common.Address{}, fmt.Errorf("%q is not an address: %w", s, errBadAgreementInput)
	}
	return common.HexToAddress(s), nil
}

func optHash(s string) ([32]byte, error) {
	if strings.TrimSpace(s) == "" {
		return [32]byte{}, nil
	}
	return hex32(s)
}

// sendJobs performs one write and returns its tx hash.
func sendJobs(ctx context.Context, c *chain.EmbassyJobsClient, in JobsWriteInput) (string, error) {
	scope, err := optHash(in.ScopeHash)
	if err != nil {
		return "", err
	}
	id := new(big.Int)
	if strings.HasPrefix(in.Op, "job.") && in.Op != JobsOpJobCreate {
		if _, ok := id.SetString(in.JobID, 10); !ok {
			return "", fmt.Errorf("job id %q: %w", in.JobID, errBadAgreementInput)
		}
	}
	peer := func() (common.Address, error) { return addrOf(in.Peer) }
	switch in.Op {
	case JobsOpLinkPropose, JobsOpLinkAccept, JobsOpLinkCounter, JobsOpLinkAcceptCounter, JobsOpLinkGrant:
		p, err := peer()
		if err != nil {
			return "", err
		}
		switch in.Op {
		case JobsOpLinkPropose:
			return c.ProposeLink(ctx, p, scope)
		case JobsOpLinkAccept:
			return c.AcceptLink(ctx, p, scope)
		case JobsOpLinkCounter:
			return c.CounterLink(ctx, p, scope)
		case JobsOpLinkAcceptCounter:
			return c.AcceptCounter(ctx, p, scope)
		default:
			return c.SetGrant(ctx, p, scope)
		}
	case JobsOpLinkReject, JobsOpLinkRevoke:
		from, err := addrOf(in.From)
		if err != nil {
			return "", err
		}
		to, err := addrOf(in.To)
		if err != nil {
			return "", err
		}
		if in.Op == JobsOpLinkReject {
			return c.RejectLink(ctx, from, to)
		}
		return c.RevokeLink(ctx, from, to)
	case JobsOpJobCreate:
		to, err := peer()
		if err != nil {
			return "", err
		}
		ph, err := hex32(in.PayloadHash)
		if err != nil {
			return "", err
		}
		pb, err := hex32(in.PayloadBlobID)
		if err != nil {
			return "", err
		}
		// The job id is read back from the finalized JobCreated event
		// (matched by tx hash), not from this receipt.
		_, tx, err := c.CreateJob(ctx, to, in.ToKeyVersion, ph, pb, in.PayloadSize)
		if errors.Is(err, chain.ErrJobCreatedLogMissing) || errors.Is(err, chain.ErrJobCreatedLogMismatch) {
			return tx, nil
		}
		return tx, err
	case JobsOpJobAccept:
		return c.AcceptJob(ctx, id)
	case JobsOpJobReject:
		return c.RejectJob(ctx, id, chain.ReasonCode(in.ReasonCode))
	case JobsOpJobCancel:
		return c.CancelJob(ctx, id)
	case JobsOpJobComplete:
		rh, err := hex32(in.ResultHash)
		if err != nil {
			return "", err
		}
		rb, err := hex32(in.ResultBlobID)
		if err != nil {
			return "", err
		}
		return c.CompleteJob(ctx, id, rh, rb, in.ResultSize, in.OK)
	}
	return "", fmt.Errorf("unknown link/job op %q: %w", in.Op, errBadAgreementInput)
}

// executeJobsTask sends one queued link/job write and records its outcome.
func (p *AnchorPort) executeJobsTask(ctx context.Context, task embassyports.ChainTask, in JobsWriteInput) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var (
		txHash  string
		execErr error
	)
	if p.cfg.Jobs == nil {
		execErr = errNotConfigured
	} else if c, err := p.cfg.Jobs(); err != nil {
		execErr = err
	} else if c == nil {
		execErr = errors.New("chaintq: jobs client is nil")
	} else {
		if !strings.HasPrefix(in.Op, "job.") {
			txHash, execErr = sendJobs(ctx, c, in)
		} else {
			txHash, execErr = dispatchJob("embassy/node-chain/"+task.Kind+"/"+task.RefID, func() (string, error) {
				return sendJobs(ctx, c, in)
			})
			if execErr != nil && nodeupgrade.FromEnv().Dir != "" {
				return execErr // leave the queued operation for receipt reconciliation
			}
		}
	}
	attempts := task.Attempts + 1
	status, errMsg := "confirmed", ""
	if execErr != nil {
		typ := EmbassyErrorType(execErr)
		if typ == "" {
			typ = LinkErrorType(execErr)
		}
		errMsg = execErr.Error()
		if typ != "" {
			errMsg = typ + ": " + errMsg
		}
		if txHash == "" {
			txHash = task.TxHash
		}
		switch {
		case isAmbiguousOrTimeout(execErr) && txHash != "":
			status = "sent"
		case typ != "" || isRevertOutcome(execErr):
			status = "reverted"
		default:
			status = "failed"
		}
	}
	_, err := p.store.Transition(ctx, task.TaskID, task.Version, embassydb.ChainTaskUpdate{
		Status: status, TxHash: &txHash, Attempts: &attempts, Error: &errMsg,
	})
	return err
}

// ChainRegistryPort is embassyports.IChainRegistry on a node: the reads of
// chain.RegistryPort, with SubmitLinkOrJob queued on the node's single
// signer. LinkOrJobOp.Op is a JobsOp* value (link.propose, job.create, …);
// Payload is the JobsWriteInput JSON; LinkID or JobID is the idempotency
// reference. Agreement and registry writes stay on IChainAnchorService
// (SubmitAgreement) and the setup wizard: their EIP-712 deadline and owner
// signature have no field in the SDD's DTOs (ADR-K19).
type ChainRegistryPort struct {
	chain.RegistryPort
	Queue *AnchorPort
}

var _ embassyports.IChainRegistry = ChainRegistryPort{}

// SubmitLinkOrJob implements IChainRegistry (FR-F2–F5).
func (p ChainRegistryPort) SubmitLinkOrJob(ctx context.Context, op embassyports.LinkOrJobOp) (embassyports.TxTicket, error) {
	if p.Queue == nil {
		return embassyports.TxTicket{}, errNotConfigured
	}
	var in JobsWriteInput
	if len(op.Payload) > 0 {
		if err := json.Unmarshal(op.Payload, &in); err != nil {
			return embassyports.TxTicket{}, fmt.Errorf("link/job payload: %w", errBadAgreementInput)
		}
	}
	in.Op = op.Op
	if in.JobID == "" {
		in.JobID = op.JobID
	}
	ref := op.JobID
	if ref == "" {
		ref = op.LinkID
	}
	id, err := p.Queue.SubmitLinkOrJob(ctx, in, ref)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	t, err := p.Queue.TaskStatus(ctx, id)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	return embassyports.TxTicket{TaskID: id, Kind: t.Kind, Status: t.Status, TxHash: t.TxHash}, nil
}
