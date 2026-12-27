// Moves cross-organisation jobs forward on a node without Temporal, one
// step at a time.

package embassyjobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/ethereum/go-ethereum/common"
)

// NodeEngine drives remote jobs on an on-prem node, which has no Temporal
// (F-FED-14/15, ADR-K19). It runs the same steps as OutboundJobWorkflow /
// OutboundWatchWorkflow / InboundJobWorkflow with the same Activities, but
// the state lives only in the job row:
//
//   - chain writes are tasks on the node's single-signer queue (NodeChain);
//     the row's WorkflowID names the task it waits for ("node-task:…");
//   - finalized job events come from the event index the node's listener
//     records (Dispatcher with no Temporal + RecordJobEvents);
//   - Step advances every open row by at most one step, so a crash or
//     restart resumes from the row. A tool run is the one step that is not
//     repeated: a row found "running" without its completeJob task was
//     interrupted and fails (F-EXE-11 rule).
type NodeEngine struct {
	// Serialize submission with cancellation until the create task is durable.
	outbound  sync.Mutex
	Preflight func(context.Context, uint64) error
	JobState  func(context.Context, *big.Int) (chain.EmbassyJob, error)
	OnChange  func(context.Context, uint)

	A     *Activities
	Chain NodeChain
	Reads NodeReads
	// Signer signs BlobFetch requests with the node wallet (vault).
	Signer embassyblob.Signer
	Now    func() time.Time
	// FetchWindow bounds how long an inbound payload fetch is retried before
	// the job is rejected with reason 7 (default 10 min).
	FetchWindow time.Duration
}

// NodeChain is the node's chain task queue (*chaintq.AnchorPort).
type NodeChain interface {
	SubmitLinkOrJob(ctx context.Context, in chaintq.JobsWriteInput, refID string) (string, error)
	TaskStatus(ctx context.Context, taskID string) (embassyports.ChainTask, error)
}

// NodeReads are the chain reads the steps need.
type NodeReads interface {
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
	Link(ctx context.Context, from, to common.Address) (chain.EmbassyLink, error)
	RevokedAtVersion(ctx context.Context, from, to common.Address) (uint32, error)
}

const nodeTaskPrefix = "node-task:"

func (e *NodeEngine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *NodeEngine) settings() Settings { return e.A.Settings }

func (e *NodeEngine) fetchWindow() time.Duration {
	if e.FetchWindow > 0 {
		return e.FetchWindow
	}
	return 10 * time.Minute
}

// pending reads "node-task:<op>:<attempt>:<taskID>" from a row.
func pending(row *models.EmbassyJob) (op string, attempt int, taskID string) {
	rest, ok := strings.CutPrefix(strings.TrimPrefix(row.WorkflowID, cancelIntent), nodeTaskPrefix)
	if !ok {
		return "", 0, ""
	}
	parts := strings.SplitN(rest, ":", 3)
	if len(parts) != 3 {
		return "", 0, ""
	}
	n, _ := strconv.Atoi(parts[1])
	return parts[0], n, parts[2]
}

func (e *NodeEngine) setState(ctx context.Context, row *models.EmbassyJob, in StateInput) error {
	in.RowID = row.ID
	return e.A.SetJobState(ctx, in)
}

// queue submits a chain write and records it on the row.
func (e *NodeEngine) queue(ctx context.Context, row *models.EmbassyJob, in chaintq.JobsWriteInput, attempt int, fields map[string]any) error {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return err
	}
	ref := fmt.Sprintf("%s-%d-%d", row.Direction, row.ID, attempt)
	id, err := e.Chain.SubmitLinkOrJob(ctx, in, ref)
	if err != nil {
		return err
	}
	if fields == nil {
		fields = map[string]any{}
	}
	fields["workflow_id"] = fmt.Sprintf("%s%s:%d:%s", nodeTaskPrefix, in.Op, attempt, id)
	return e.A.update(ctx, row, fields)
}

// Step advances every open job once. Errors of one job are logged and do
// not stop the others; the next Step retries.
func (e *NodeEngine) Step(ctx context.Context) error {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return err
	}
	if err := e.admitInbound(ctx); err != nil {
		return err
	}
	open := []string{models.EmbassyJobSubmitted, models.EmbassyJobCreating, models.EmbassyJobOpen, models.EmbassyJobReceived,
		models.EmbassyJobWaitingApproval, models.EmbassyJobAccepted, models.EmbassyJobRunning}
	rows, err := embassydb.NewJobs(e.A.DB).InStates(ctx, open...)
	if err != nil {
		return err
	}
	for i := range rows {
		row := &rows[i]
		var err error
		if row.Direction == models.EmbassyJobOut {
			e.outbound.Lock()
			fresh, loadErr := e.A.loadRow(ctx, row.ID, models.EmbassyJobOut)
			err = loadErr
			if err == nil {
				err = e.stepOut(ctx, fresh)
			}
			e.outbound.Unlock()
		} else {
			err = e.stepIn(ctx, row)
		}
		if e.OnChange != nil && err == nil {
			if fresh, loadErr := e.A.loadRow(ctx, row.ID, row.Direction); loadErr == nil && fresh.State != row.State {
				e.OnChange(ctx, row.ID)
			}
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("[embassy-node-jobs] job row %d (%s): %v", row.ID, row.State, err)
		}
	}
	return ctx.Err()
}

// ── outbound (A) ───────────────────────────────────────────────────────────

func (e *NodeEngine) failOut(ctx context.Context, row *models.EmbassyJob, reason uint8, msg string) error {
	return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Reason: reason, Error: msg})
}

func (e *NodeEngine) stepOut(ctx context.Context, row *models.EmbassyJob) error {
	switch row.State {
	case models.EmbassyJobSubmitted:
		return e.sendCreate(ctx, row, 0)
	case models.EmbassyJobCreating:
		return e.resolveCreate(ctx, row)
	case models.EmbassyJobOpen, models.EmbassyJobAccepted:
		return e.watchOut(ctx, row)
	}
	return nil
}

// sendCreate seals the call to the peer's current key and queues createJob.
func (e *NodeEngine) sendCreate(ctx context.Context, row *models.EmbassyJob, attempt int) error {
	peer := common.HexToAddress(row.Peer)
	node, err := e.Reads.Node(ctx, peer)
	if err != nil {
		return err // transient: retried on the next step
	}
	if !node.Active {
		return e.failOut(ctx, row, uint8(chain.ReasonLink), "peer node is not active in the registry")
	}
	ref, err := e.A.SealOutboundPayload(ctx, SealPayloadInput{RowID: row.ID, PeerPub: "0x" + common.Bytes2Hex(node.EncPubKey[:]),
		PeerKeyVersion: node.KeyVersion})
	if err != nil {
		return e.failOut(ctx, row, 0, "payload could not be sealed")
	}
	fresh, err := e.A.loadRow(ctx, row.ID, models.EmbassyJobOut)
	if err != nil {
		return err
	}
	return e.queue(ctx, fresh, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobCreate, Peer: peer.Hex(), ToKeyVersion: node.KeyVersion,
		PayloadHash: ref.Hash, PayloadBlobID: ref.BlobID, PayloadSize: ref.Size}, attempt, nil)
}

func (e *NodeEngine) resolveCreate(ctx context.Context, row *models.EmbassyJob) error {
	op, attempt, taskID := pending(row)
	if op != chaintq.JobsOpJobCreate {
		return e.failOut(ctx, row, 0, "createJob task lost")
	}
	t, err := e.Chain.TaskStatus(ctx, taskID)
	if err != nil {
		return err
	}
	switch t.Status {
	case "reverted", "failed":
		typ, _ := chaintq.JobsTaskOutcome(t)
		switch typ {
		case chaintq.ErrTypeEmbassyStaleKey:
			if attempt == 0 {
				if strings.HasPrefix(row.WorkflowID, cancelIntent) {
					return e.setState(ctx, row, StateInput{State: models.EmbassyJobCancelled})
				}
				return e.sendCreate(ctx, row, 1) // peer rotated between read and tx: re-seal once
			}
			return e.failOut(ctx, row, 0, "peer key version changed twice during send")
		case chaintq.ErrTypeEmbassyLinkNotActive:
			return e.failOut(ctx, row, uint8(chain.ReasonLink), "no active link to the peer")
		case chaintq.ErrTypeEmbassyNodeInactive:
			return e.failOut(ctx, row, uint8(chain.ReasonLink), "a party is not active in the registry")
		case chaintq.ErrTypeEmbassyPaused:
			return e.failOut(ctx, row, 0, "embassy contract is paused")
		}
		return e.failOut(ctx, row, 0, "createJob failed")
	}
	if t.TxHash == "" {
		return nil // still queued
	}
	jobID, err := e.A.LookupCreatedJob(ctx, t.TxHash)
	if err != nil || jobID == "" {
		if e.now().Sub(row.UpdatedAt) > CreateResolveDeadline {
			return e.failOut(ctx, row, 0, "createJob outcome unknown (tx "+t.TxHash+")")
		}
		return err // not finalized yet
	}
	wf := chaintq.OutboundJobWorkflowID(jobID)
	if strings.HasPrefix(row.WorkflowID, cancelIntent) {
		wf = cancelIntent
	}
	return e.A.BindOutboundJob(ctx, BindInput{RowID: row.ID, JobID: jobID, TxHash: t.TxHash,
		WorkflowID: wf})
}

// watchOut applies the finalized events of a sent job; on completion it
// fetches, checks and opens the result.
func (e *NodeEngine) watchOut(ctx context.Context, row *models.EmbassyJob) error {
	if row.JobID == nil {
		return e.failOut(ctx, row, 0, "open job without id")
	}
	evs, err := e.A.JobEvents(ctx, *row.JobID)
	if err != nil {
		return err
	}
	for _, ev := range evs {
		switch ev.Kind {
		case chaintq.JobEventRejected:
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobRejected, ChainState: chain.JobStateRejected.String(),
				Reason: ev.ReasonCode})
		case chaintq.JobEventCancelled:
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
		case chaintq.JobEventCompleted:
			return e.fetchResult(ctx, row, ev)
		case chaintq.JobEventAccepted:
			if row.State != models.EmbassyJobAccepted {
				if err := e.setState(ctx, row, StateInput{State: models.EmbassyJobAccepted, ChainState: chain.JobStateAccepted.String()}); err != nil {
					return err
				}
				row.State = models.EmbassyJobAccepted
			}
		}
	}
	s := e.settings()
	age := e.now().Sub(row.CreatedAt)
	if s.JobTimeout > 0 && age > s.JobTimeout {
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobExpired, Error: "no result within EMBASSY_JOB_TIMEOUT"})
	}
	// Still Open after OpenTimeout: try to cancel once (B may win the race).
	if op, _, _ := pending(row); row.State == models.EmbassyJobOpen && (row.WorkflowID == cancelIntent || s.OpenTimeout > 0 && age > s.OpenTimeout) &&
		op != chaintq.JobsOpJobCancel {
		return e.queue(ctx, row, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobCancel, JobID: *row.JobID}, 0, nil)
	}
	return nil
}

func (e *NodeEngine) signFetch(ctx context.Context, jobID, blobID string, kind embassyblob.Kind) (string, uint64, error) {
	id, ok := new(big.Int).SetString(jobID, 10)
	blob, err := hex32(blobID)
	if !ok || err != nil {
		return "", 0, errors.New("bad job or blob id")
	}
	ts := uint64(e.now().Unix())
	sig, err := embassyblob.SignBlobFetch(ctx, e.Signer, e.A.domain(), id, blob, kind, ts)
	return sig, ts, err
}

func (e *NodeEngine) fetchResult(ctx context.Context, row *models.EmbassyJob, ev chaintq.JobEvent) error {
	node, err := e.Reads.Node(ctx, common.HexToAddress(row.Peer))
	if err != nil {
		return err
	}
	sig, ts, err := e.signFetch(ctx, ev.JobID, ev.ResultBlobID, embassyblob.KindResult)
	if err != nil {
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, ChainState: chain.JobStateCompleted.String(),
			Error: "blob fetch could not be signed"})
	}
	res, err := e.A.FetchOutboundResult(ctx, FetchInput{RowID: row.ID, Event: ev, Endpoint: node.BlobEndpoint, Signature: sig, Ts: ts})
	if err != nil || res.Retry {
		if s := e.settings(); s.JobTimeout > 0 && e.now().Sub(row.CreatedAt) > s.JobTimeout {
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, ChainState: chain.JobStateCompleted.String(),
				Error: "result blob was not served"})
		}
		return err // retried on the next step
	}
	if res.Failed != "" {
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, ChainState: chain.JobStateCompleted.String(),
			Error: res.Failed})
	}
	return nil // FetchOutboundResult stored the result and set completed
}

// ── inbound (B) ────────────────────────────────────────────────────────────

// admitInbound registers every finalized JobCreated addressed to this node
// that has no row yet and runs the cheap checks (link first).
func (e *NodeEngine) admitInbound(ctx context.Context) error {
	var evs []models.EmbassyJobEvent
	err := e.A.DB.WithContext(ctx).Where(`kind = ? AND to_node = ? AND NOT EXISTS (SELECT 1 FROM embassy_jobs j
		WHERE j.direction = ? AND j.job_id = embassy_job_events.job_id)`, chaintq.JobEventCreated, e.A.Self.Hex(), models.EmbassyJobIn).
		Order("id").Find(&evs).Error
	if err != nil {
		return err
	}
	for _, r := range evs {
		ev := chaintq.JobEventFromRow(r)
		from := common.HexToAddress(ev.From)
		l, err := e.Reads.Link(ctx, from, e.A.Self)
		if err != nil {
			return err // transient chain read: do not reject on it
		}
		revoked, err := e.Reads.RevokedAtVersion(ctx, from, e.A.Self)
		if err != nil {
			return err
		}
		reg, err := e.A.RegisterInboundJob(ctx, RegisterInput{Event: ev,
			LinkOK: l.State == chain.LinkStateActive && ev.LinkVersion >= revoked})
		if err != nil {
			return err
		}
		if reg.Reject != 0 {
			row, err := e.A.loadRow(ctx, reg.RowID, models.EmbassyJobIn)
			if err != nil {
				return err
			}
			if err := e.reject(ctx, row, reg.Reject, ""); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *NodeEngine) reject(ctx context.Context, row *models.EmbassyJob, reason uint8, operator string) error {
	return e.queue(ctx, row, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobReject, JobID: *row.JobID, ReasonCode: reason}, 0,
		map[string]any{"reason_code": reason, "decided_by": operator})
}

func (e *NodeEngine) stepIn(ctx context.Context, row *models.EmbassyJob) error {
	if row.JobID == nil {
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Error: "inbound job without id"})
	}
	evs, err := e.A.JobEvents(ctx, *row.JobID)
	if err != nil {
		return err
	}
	var accepted, completed bool
	for _, ev := range evs {
		switch ev.Kind {
		case chaintq.JobEventCancelled:
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
		case chaintq.JobEventRejected:
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobRejected, ChainState: chain.JobStateRejected.String(),
				Reason: ev.ReasonCode})
		case chaintq.JobEventAccepted:
			accepted = true
		case chaintq.JobEventCompleted:
			completed = true
		}
	}
	op, _, taskID := pending(row)
	if taskID != "" {
		t, err := e.Chain.TaskStatus(ctx, taskID)
		if err != nil {
			return err
		}
		if t.Status == "reverted" || t.Status == "failed" {
			return e.taskFailedIn(ctx, row, op, t)
		}
	}
	switch row.State {
	case models.EmbassyJobReceived:
		if op == chaintq.JobsOpJobReject {
			return nil // waiting for the finalized JobRejected
		}
		return e.fetchPayload(ctx, row, evs)
	case models.EmbassyJobWaitingApproval:
		if row.QuotaAt == nil && op == "" {
			t, err := e.A.jobTerms(ctx, row)
			if err != nil {
				return err
			}
			if t != nil && e.now().Unix() >= t.ValidUntil {
				return e.reject(ctx, row, uint8(chain.ReasonLink), row.DecidedBy)
			}
		}
		if row.WorkflowID == acceptIntent {
			return e.accept(ctx, row, row.DecidedBy)
		}
		if row.WorkflowID == rejectIntent {
			return e.reject(ctx, row, row.ReasonCode, row.DecidedBy)
		}
		if s := e.settings(); s.ApprovalTimeout > 0 && e.now().Sub(row.UpdatedAt) > s.ApprovalTimeout && op == "" {
			return e.claimDecision(ctx, row, "", false, uint8(chain.ReasonOperator))
		}
		return nil // Decide moves it on
	case models.EmbassyJobAccepted:
		if !accepted {
			return nil // waiting for the finalized JobAccepted
		}
		return e.run(ctx, row)
	case models.EmbassyJobRunning:
		if op != chaintq.JobsOpJobComplete {
			// Crash between the state change and the completeJob task: the
			// tool may have run; it is not run again.
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Error: "interrupted while running"})
		}
		if completed {
			return e.setState(ctx, row, StateInput{State: models.EmbassyJobCompleted, ChainState: chain.JobStateCompleted.String()})
		}
	}
	return nil
}

// taskFailedIn maps a failed inbound chain write like the workflow does.
func (e *NodeEngine) taskFailedIn(ctx context.Context, row *models.EmbassyJob, op string, t embassyports.ChainTask) error {
	typ, _ := chaintq.JobsTaskOutcome(t)
	if typ == chaintq.ErrTypeEmbassyJobNotOpen {
		// The sender's cancel landed first: never run.
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
	}
	switch op {
	case chaintq.JobsOpJobAccept:
		if typ == chaintq.ErrTypeEmbassyLinkNotActive || typ == chaintq.ErrTypeEmbassyNodeInactive {
			return e.reject(ctx, row, uint8(chain.ReasonLink), row.DecidedBy)
		}
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Error: "acceptJob failed"})
	case chaintq.JobsOpJobReject:
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Reason: row.ReasonCode, Error: "rejectJob failed"})
	case chaintq.JobsOpJobComplete:
		return e.setState(ctx, row, StateInput{State: models.EmbassyJobFailed, Error: "completeJob failed"})
	}
	return nil
}

func (e *NodeEngine) fetchPayload(ctx context.Context, row *models.EmbassyJob, evs []chaintq.JobEvent) error {
	var created *chaintq.JobEvent
	for i := range evs {
		if evs[i].Kind == chaintq.JobEventCreated {
			created = &evs[i]
		}
	}
	if created == nil {
		return nil
	}
	node, err := e.Reads.Node(ctx, common.HexToAddress(created.From))
	if err != nil {
		return err
	}
	if !node.Active {
		return e.reject(ctx, row, uint8(chain.ReasonBlobFetch), "") // sender deregistered: no blob endpoint
	}
	sig, ts, err := e.signFetch(ctx, created.JobID, created.PayloadBlobID, embassyblob.KindPayload)
	if err != nil {
		return err
	}
	chk, err := e.A.FetchInboundPayload(ctx, FetchInput{RowID: row.ID, Event: *created, Endpoint: node.BlobEndpoint, Signature: sig, Ts: ts})
	if err != nil || chk.Retry {
		if since := row.CreatedAt; e.now().Sub(since) > e.fetchWindow() {
			return e.reject(ctx, row, uint8(chain.ReasonBlobFetch), "")
		}
		return err
	}
	if chk.Reject != 0 {
		return e.reject(ctx, row, chk.Reject, "")
	}
	// A node always requires an Officer, even with a legacy auto policy.
	return e.setState(ctx, row, StateInput{State: models.EmbassyJobWaitingApproval})
}

func (e *NodeEngine) accept(ctx context.Context, row *models.EmbassyJob, operator string) error {
	reason, err := e.A.reserve(ctx, row, e.now)
	if err != nil {
		return err
	}
	if reason != 0 {
		return e.reject(ctx, row, reason, operator)
	}
	return e.queue(ctx, row, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobAccept, JobID: *row.JobID}, 0,
		map[string]any{"state": models.EmbassyJobAccepted, "decided_by": operator})
}

// run executes the tool once the acceptance is FINALIZED and queues
// completeJob. The row moves to running first (version-checked), so two
// steps can never run the same tool.
func (e *NodeEngine) run(ctx context.Context, row *models.EmbassyJob) error {
	sender, err := e.Reads.Node(ctx, common.HexToAddress(row.Peer))
	if err != nil {
		return err
	}
	if err := embassydb.NewJobs(e.A.DB).Update(ctx, row, map[string]any{"state": models.EmbassyJobRunning,
		"chain_state": chain.JobStateAccepted.String(), "workflow_id": ""}); err != nil {
		return err // a concurrent step won; it runs the tool
	}
	ref, err := e.A.RunInboundTool(ctx, RunToolInput{RowID: row.ID, PeerPub: "0x" + common.Bytes2Hex(sender.EncPubKey[:]),
		PeerKeyVersion: sender.KeyVersion})
	fresh, lerr := e.A.loadRow(ctx, row.ID, models.EmbassyJobIn)
	if lerr != nil {
		return lerr
	}
	if err != nil {
		return e.setState(ctx, fresh, StateInput{State: models.EmbassyJobFailed, Error: "tool run failed"})
	}
	return e.queue(ctx, fresh, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobComplete, JobID: *fresh.JobID, ResultHash: ref.Hash,
		ResultBlobID: ref.BlobID, ResultSize: ref.Size, OK: ref.OK}, 0, nil)
}

// Decide is the operator's answer to an inbound job waiting for approval
// (the node's counterpart of JobsService.DecideNote).
func (e *NodeEngine) Decide(ctx context.Context, operator string, rowID uint, approve bool, reason uint8) (*models.EmbassyJob, error) {
	return e.DecideNote(ctx, operator, rowID, approve, reason, "")
}

// DecideNote records an approval or a rejection with a note; the engine
// sends it to the chain.
func (e *NodeEngine) DecideNote(ctx context.Context, operator string, rowID uint, approve bool, reason uint8, note string) (*models.EmbassyJob, error) {
	row, err := embassydb.NewJobs(e.A.DB).Get(ctx, rowID, models.EmbassyJobIn)
	if err != nil {
		return nil, err
	}
	if row.State != models.EmbassyJobWaitingApproval {
		return nil, fmt.Errorf("%w: job is %s", ErrConflict, row.State)
	}
	if op, _, _ := pending(row); op != "" || row.WorkflowID == acceptIntent || row.WorkflowID == rejectIntent {
		return nil, fmt.Errorf("%w: a decision is already being sent", ErrConflict)
	}
	operator = strings.ToLower(operator)
	if operator == "" {
		return nil, ErrOfficerRequired
	}
	err = e.claimDecision(ctx, row, operator, approve, reason)
	if err != nil {
		return nil, err
	}
	action := AuditJobReject
	if approve {
		action = AuditJobApprove
	}
	writeAudit(ctx, e.A.DB, models.EmbassyAudit{Actor: operator, Action: action, JobRow: row.ID, JobID: *row.JobID,
		Peer: row.Peer, Result: "queued", Detail: truncate(strings.TrimSpace(note), 500)})
	return embassydb.NewJobs(e.A.DB).Get(ctx, rowID, models.EmbassyJobIn)
}

const (
	cancelIntent = "node-cancel:"
	acceptIntent = "node-approve"
	rejectIntent = "node-reject"
)

// Reserve the decision before contacting the queue. Step resumes an interrupted
// enqueue with the same (operation, row, attempt) idempotency key.
func (e *NodeEngine) claimDecision(ctx context.Context, row *models.EmbassyJob, actor string, approve bool, reason uint8) error {
	intent := rejectIntent
	if approve {
		intent = acceptIntent
		reason = 0
	} else if reason == 0 {
		reason = uint8(chain.ReasonOperator)
	}
	err := embassydb.NewJobs(e.A.DB).Update(ctx, row, map[string]any{"workflow_id": intent, "decided_by": actor, "reason_code": reason})
	if errors.Is(err, embassydb.ErrConflict) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if approve {
		return e.accept(ctx, row, actor)
	}
	return e.reject(ctx, row, reason, actor)
}

// Cancel cancels an outgoing job that has not finished.
func (e *NodeEngine) Cancel(ctx context.Context, actor string, id uint) (*models.EmbassyJob, error) {
	e.outbound.Lock()
	defer e.outbound.Unlock()
	row, err := embassydb.NewJobs(e.A.DB).Get(ctx, id, models.EmbassyJobOut)
	if err != nil {
		return nil, err
	}
	if actor == "" || !strings.EqualFold(row.RequesterWallet, actor) {
		return nil, ErrNotFound
	}
	op, _, _ := pending(row)
	switch row.State {
	case models.EmbassyJobCancelled:
		return row, nil
	case models.EmbassyJobSubmitted:
		err = e.setState(ctx, row, StateInput{State: models.EmbassyJobCancelled})
	case models.EmbassyJobCreating:
		if strings.HasPrefix(row.WorkflowID, cancelIntent) {
			return row, nil
		}
		err = embassydb.NewJobs(e.A.DB).Update(ctx, row, map[string]any{"workflow_id": cancelIntent + row.WorkflowID})
	case models.EmbassyJobOpen:
		if row.JobID == nil {
			return nil, ErrConflict
		}
		jobID, ok := new(big.Int).SetString(*row.JobID, 10)
		if !ok || e.JobState == nil {
			return nil, ErrUnavailable
		}
		job, readErr := e.JobState(ctx, jobID)
		if readErr != nil {
			return nil, ErrUnavailable
		}
		if job.State != chain.JobStateOpen && job.State != chain.JobStateCancelled {
			return nil, ErrConflict
		}
		if op == chaintq.JobsOpJobCancel || job.State == chain.JobStateCancelled {
			return row, nil
		}
		if e.Preflight != nil {
			if err := e.Preflight(ctx, chain.EmbassyGasLimitCancelJob); err != nil {
				return nil, err
			}
		}
		err = e.queue(ctx, row, chaintq.JobsWriteInput{Op: chaintq.JobsOpJobCancel, JobID: *row.JobID}, 0, nil)
	default:
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	return e.A.loadRow(ctx, id, models.EmbassyJobOut)
}
