package embassyjobs

import (
	"errors"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/models"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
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
	createResolveDeadline = 30 * time.Minute
	createResolvePoll     = 15 * time.Second
	fetchAttempts         = 6
	fetchBackoff          = 20 * time.Second
	// finalizeRecheck: how often a waiting workflow re-reads the event index
	// in case a signal was lost (listener crash between index and signal).
	finalizeRecheck = 10 * time.Minute
)

func localCtx(ctx workflow.Context) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: time.Second, BackoffCoefficient: 2,
			MaximumInterval: time.Minute, MaximumAttempts: 8},
	})
}

// onceCtx: activities with side effects that must not repeat behind the
// workflow's back (tool run, fetch with a single-use signature).
func onceCtx(ctx workflow.Context, timeout time.Duration) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: timeout,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
}

func appType(err error) string {
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		return app.Type()
	}
	return ""
}

func appHash(err error) string {
	var app *temporal.ApplicationError
	if errors.As(err, &app) && app.HasDetails() {
		var h string
		if app.Details(&h) == nil {
			return h
		}
	}
	return ""
}

func loadSettings(ctx workflow.Context) (Settings, error) {
	var a *Activities
	var s Settings
	err := workflow.ExecuteActivity(localCtx(ctx), a.JobSettings).Get(ctx, &s)
	return s, err
}

func setState(ctx workflow.Context, in StateInput) error {
	var a *Activities
	return workflow.ExecuteActivity(localCtx(ctx), a.SetJobState, in).Get(ctx, nil)
}

func readNode(ctx workflow.Context, s Settings, node string) (chaintq.NodeInfo, error) {
	var ca *chaintq.Activities
	var n chaintq.NodeInfo
	err := workflow.ExecuteActivity(chaintq.EmbassyReadCtx(ctx, s.ChainQueue), ca.EmbassyNode,
		chaintq.NodeInput{Node: node, ChainQueue: s.ChainQueue}).Get(ctx, &n)
	return n, err
}

func signFetch(ctx workflow.Context, s Settings, jobID, blobID string, kind embassyblob.Kind) (string, uint64, error) {
	var ca *chaintq.Activities
	ts := uint64(workflow.Now(ctx).Unix())
	var sig chaintq.SignBlobFetchResult
	err := workflow.ExecuteActivity(chaintq.EmbassyReadCtx(ctx, s.ChainQueue), ca.SignBlobFetch,
		chaintq.SignBlobFetchInput{JobID: jobID, BlobID: blobID, Kind: uint8(kind), Ts: ts, ChainQueue: s.ChainQueue}).Get(ctx, &sig)
	return sig.Signature, ts, err
}

// ── Outbound ───────────────────────────────────────────────────────────────

// OutboundJobWorkflow sends one job (ADR §5.2 steps 1–3) and then hands the
// job to its watch workflow.
//
// Workflow ids — the design choice: the on-chain jobId is only certain once
// createJob's receipt is in (precomputing it from senderNonce races any other
// createJob of this wallet and breaks forever after one revert). So this
// workflow runs as embassy-job-sub-<row>-<nonce> and, once the id is known,
// starts the CHILD embassy-job-out-<jobId> — the id the chain worker's
// Dispatcher signals. An event that finalizes before the child exists (or
// while this worker is down) is not lost: the Dispatcher indexes every event
// before signalling, and the child catches up from that index first.
func OutboundJobWorkflow(ctx workflow.Context, in OutboundInput) (JobOutcome, error) {
	var a *Activities
	var ca *chaintq.Activities
	out := JobOutcome{RowID: in.RowID}
	s, err := loadSettings(ctx)
	if err != nil {
		return out, err
	}
	fail := func(state string, reason uint8, msg string) (JobOutcome, error) {
		out.State, out.Reason = state, reason
		return out, setState(ctx, StateInput{RowID: in.RowID, State: state, Reason: reason, Error: msg})
	}
	cancelCh := workflow.GetSignalChannel(ctx, SignalCancel)

	var created chaintq.CreateJobResult
	var createErr error
	for attempt := 0; attempt < 2; attempt++ {
		node, err := readNode(ctx, s, in.Peer)
		if err != nil {
			return fail(models.EmbassyJobFailed, 0, "peer registry read failed")
		}
		if !node.Active {
			return fail(models.EmbassyJobFailed, uint8(chain.ReasonLink), "peer node is not active in the registry")
		}
		var ref PayloadRef
		if err := workflow.ExecuteActivity(localCtx(ctx), a.SealOutboundPayload,
			SealPayloadInput{RowID: in.RowID, PeerPub: node.EncPubKey, PeerKeyVersion: node.KeyVersion}).Get(ctx, &ref); err != nil {
			return fail(models.EmbassyJobFailed, 0, "payload could not be sealed")
		}
		if cancelCh.ReceiveAsync(nil) {
			return fail(models.EmbassyJobCancelled, 0, "cancelled before createJob")
		}
		createErr = workflow.ExecuteActivity(chaintq.EmbassyWriteCtx(ctx, s.ChainQueue), ca.CreateJob, chaintq.CreateJobInput{
			To: in.Peer, ToKeyVersion: node.KeyVersion, PayloadHash: ref.Hash, PayloadBlobID: ref.BlobID,
			PayloadSize: ref.Size, ChainQueue: s.ChainQueue,
		}).Get(ctx, &created)
		// The peer rotated between our read and the tx: re-read, re-seal once.
		if appType(createErr) == chaintq.ErrTypeEmbassyStaleKey && attempt == 0 {
			continue
		}
		break
	}
	if createErr != nil {
		switch appType(createErr) {
		case chaintq.ErrTypeSendAmbiguous:
			created = chaintq.CreateJobResult{TxHash: appHash(createErr), Pending: true}
		case chaintq.ErrTypeEmbassyLinkNotActive:
			return fail(models.EmbassyJobFailed, uint8(chain.ReasonLink), "no active link to the peer")
		case chaintq.ErrTypeEmbassyNodeInactive:
			return fail(models.EmbassyJobFailed, uint8(chain.ReasonLink), "a party is not active in the registry")
		case chaintq.ErrTypeEmbassyStaleKey:
			return fail(models.EmbassyJobFailed, 0, "peer key version changed twice during send")
		case chaintq.ErrTypeEmbassyPaused:
			return fail(models.EmbassyJobFailed, 0, "embassy contract is paused")
		default:
			return fail(models.EmbassyJobFailed, 0, "createJob failed")
		}
	}
	if created.JobID == "" {
		id, err := resolveCreated(ctx, s, created.TxHash)
		if err != nil || id == "" {
			return fail(models.EmbassyJobFailed, 0, "createJob outcome unknown (tx "+created.TxHash+")")
		}
		created.JobID = id
	}
	out.JobID = created.JobID

	childID := chaintq.OutboundJobWorkflowID(created.JobID)
	if err := workflow.ExecuteActivity(localCtx(ctx), a.BindOutboundJob, BindInput{
		RowID: in.RowID, JobID: created.JobID, TxHash: created.TxHash, WorkflowID: childID,
	}).Get(ctx, nil); err != nil {
		return out, err
	}
	cctx := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{WorkflowID: childID})
	err = workflow.ExecuteChildWorkflow(cctx, OutboundWatchWorkflow,
		WatchInput{RowID: in.RowID, JobID: created.JobID, Peer: in.Peer, Settings: s}).Get(ctx, &out)
	return out, err
}

// resolveCreated finds the id of a createJob whose receipt we did not see:
// from the event index (finalized JobCreated with our tx hash), or gives up
// when the tx is known to have reverted or the deadline passes.
func resolveCreated(ctx workflow.Context, s Settings, txHash string) (string, error) {
	var a *Activities
	var ca *chaintq.Activities
	if txHash == "" {
		return "", errors.New("no tx hash")
	}
	deadline := workflow.Now(ctx).Add(createResolveDeadline)
	for workflow.Now(ctx).Before(deadline) {
		var id string
		if err := workflow.ExecuteActivity(localCtx(ctx), a.LookupCreatedJob, txHash).Get(ctx, &id); err != nil {
			return "", err
		}
		if id != "" {
			return id, nil
		}
		var chk chaintq.TxCheck
		if err := workflow.ExecuteActivity(chaintq.EmbassyReadCtx(ctx, s.ChainQueue), ca.CheckTx,
			chaintq.CheckTxInput{TxHash: txHash}).Get(ctx, &chk); err == nil && chk.State == chaintq.TxReverted {
			return "", errors.New("createJob reverted")
		}
		if err := workflow.Sleep(ctx, createResolvePoll); err != nil {
			return "", err
		}
	}
	return "", nil
}

// outbound is the watch workflow's state.
type outbound struct {
	in        WatchInput
	accepted  bool
	done      bool
	result    JobOutcome
	seen      map[string]bool
	cancelTry bool
}

// OutboundWatchWorkflow (id embassy-job-out-<jobId>) follows one sent job to
// its end: catch up from the event index, then react to JobEventSignal.
//
//   - accepted  → no more cancelling (A cannot cancel an Accepted job, §5.3)
//   - rejected / cancelled → terminal
//   - completed → signed fetch of B's result, hash check, decrypt, sealed into the row
//   - OpenTimeout while still Open, or a user SignalCancel → cancelJob; if that
//     loses to B's accept (JobNotOpen) we keep waiting for the result
//   - JobTimeout → expired locally (K10: the chain has no deadline)
func OutboundWatchWorkflow(ctx workflow.Context, in WatchInput) (JobOutcome, error) {
	var a *Activities
	st := &outbound{in: in, seen: map[string]bool{}, result: JobOutcome{RowID: in.RowID, JobID: in.JobID}}
	evCh := workflow.GetSignalChannel(ctx, chaintq.JobEventSignal)
	cancelCh := workflow.GetSignalChannel(ctx, SignalCancel)

	var past []chaintq.JobEvent
	if err := workflow.ExecuteActivity(localCtx(ctx), a.JobEvents, in.JobID).Get(ctx, &past); err != nil {
		return st.result, err
	}
	for _, e := range past {
		if err := st.handle(ctx, e); err != nil || st.done {
			return st.result, err
		}
	}

	openTimer := workflow.NewTimer(ctx, in.Settings.OpenTimeout)
	jobTimer := workflow.NewTimer(ctx, in.Settings.JobTimeout)
	openFired := false
	for !st.done {
		var ev *chaintq.JobEvent
		wantCancel, expired, recheck := false, false, false
		rctx, stopRecheck := workflow.WithCancel(ctx)
		sel := workflow.NewSelector(ctx)
		sel.AddFuture(workflow.NewTimer(rctx, finalizeRecheck), func(workflow.Future) { recheck = true })
		sel.AddReceive(evCh, func(c workflow.ReceiveChannel, _ bool) {
			var e chaintq.JobEvent
			c.Receive(ctx, &e)
			ev = &e
		})
		sel.AddReceive(cancelCh, func(c workflow.ReceiveChannel, _ bool) {
			c.Receive(ctx, nil)
			wantCancel = true
		})
		if !openFired {
			sel.AddFuture(openTimer, func(workflow.Future) { openFired, wantCancel = true, true })
		}
		sel.AddFuture(jobTimer, func(workflow.Future) { expired = true })
		sel.Select(ctx)
		stopRecheck()

		switch {
		case recheck:
			// A lost signal must not strand the job: re-read the index.
			var past []chaintq.JobEvent
			if err := workflow.ExecuteActivity(localCtx(ctx), a.JobEvents, in.JobID).Get(ctx, &past); err != nil {
				return st.result, err
			}
			for _, e := range past {
				if err := st.handle(ctx, e); err != nil || st.done {
					return st.result, err
				}
			}
		case ev != nil:
			if err := st.handle(ctx, *ev); err != nil {
				return st.result, err
			}
		case wantCancel:
			if err := st.tryCancel(ctx); err != nil {
				return st.result, err
			}
		case expired:
			st.finish(models.EmbassyJobExpired, 0)
			return st.result, setState(ctx, StateInput{RowID: in.RowID, State: models.EmbassyJobExpired,
				Error: "no result within EMBASSY_JOB_TIMEOUT"})
		}
	}
	return st.result, nil
}

func (st *outbound) finish(state string, reason uint8) {
	st.done, st.result.State, st.result.Reason = true, state, reason
}

func (st *outbound) handle(ctx workflow.Context, e chaintq.JobEvent) error {
	key := e.TxHash + ":" + e.Kind
	if st.seen[key] || e.JobID != st.in.JobID {
		return nil // catch-up and signal can both deliver one event
	}
	st.seen[key] = true
	row := st.in.RowID
	switch e.Kind {
	case chaintq.JobEventAccepted:
		if st.accepted {
			return nil
		}
		st.accepted = true
		return setState(ctx, StateInput{RowID: row, State: models.EmbassyJobAccepted, ChainState: chain.JobStateAccepted.String()})
	case chaintq.JobEventRejected:
		st.finish(models.EmbassyJobRejected, e.ReasonCode)
		return setState(ctx, StateInput{RowID: row, State: models.EmbassyJobRejected,
			ChainState: chain.JobStateRejected.String(), Reason: e.ReasonCode})
	case chaintq.JobEventCancelled:
		st.finish(models.EmbassyJobCancelled, 0)
		return setState(ctx, StateInput{RowID: row, State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
	case chaintq.JobEventCompleted:
		return st.fetchResult(ctx, e)
	}
	return nil
}

func (st *outbound) fetchResult(ctx workflow.Context, e chaintq.JobEvent) error {
	var a *Activities
	s := st.in.Settings
	failed := func(msg string) error {
		st.finish(models.EmbassyJobFailed, 0)
		return setState(ctx, StateInput{RowID: st.in.RowID, State: models.EmbassyJobFailed,
			ChainState: chain.JobStateCompleted.String(), Error: msg})
	}
	node, err := readNode(ctx, s, st.in.Peer)
	if err != nil {
		return failed("peer registry read failed")
	}
	for i := 0; i < fetchAttempts; i++ {
		sig, ts, err := signFetch(ctx, s, e.JobID, e.ResultBlobID, embassyblob.KindResult)
		if err != nil {
			return failed("blob fetch could not be signed")
		}
		var res FetchOutcome
		if err := workflow.ExecuteActivity(onceCtx(ctx, 2*time.Minute), a.FetchOutboundResult,
			FetchInput{RowID: st.in.RowID, Event: e, Endpoint: node.BlobEndpoint, Signature: sig, Ts: ts}).Get(ctx, &res); err != nil {
			if appType(err) == errTypeBadRow {
				return failed("result could not be stored")
			}
			res.Retry = true
		}
		if !res.Retry {
			if res.Failed != "" {
				return failed(res.Failed)
			}
			st.finish(models.EmbassyJobCompleted, 0)
			return nil
		}
		if err := workflow.Sleep(ctx, fetchBackoff*time.Duration(i+1)); err != nil {
			return err
		}
	}
	return failed("result blob was not served")
}

func (st *outbound) tryCancel(ctx workflow.Context) error {
	var ca *chaintq.Activities
	if st.accepted || st.cancelTry {
		return nil
	}
	st.cancelTry = true
	s := st.in.Settings
	var res chaintq.TxResult
	err := workflow.ExecuteActivity(chaintq.EmbassyWriteCtx(ctx, s.ChainQueue), ca.CancelJob,
		chaintq.JobInput{JobID: st.in.JobID, ChainQueue: s.ChainQueue}).Get(ctx, &res)
	switch {
	case err == nil:
		st.finish(models.EmbassyJobCancelled, 0)
		return setState(ctx, StateInput{RowID: st.in.RowID, State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
	case appType(err) == chaintq.ErrTypeEmbassyJobNotOpen:
		// B accepted first (or the job already ended): an Accepted job cannot be
		// cancelled on-chain. Keep waiting for its result until JobTimeout.
		workflow.GetLogger(ctx).Info("embassy cancel lost the race; waiting for the result", "job", st.in.JobID)
		return nil
	default:
		workflow.GetLogger(ctx).Warn("embassy cancel failed; still waiting", "job", st.in.JobID, "type", appType(err))
		return nil
	}
}

// ── Inbound ────────────────────────────────────────────────────────────────

// InboundJobWorkflow (id embassy-job-in-<jobId>) is ADR §5.2 steps 4–9 on B:
// cheap chain checks → signed fetch → hash → decrypt → scope/policy/approval →
// acceptJob → wait for the FINALIZED JobAccepted → run → completeJob. A
// finalized JobCancelled at any point before the run ends it without running.
func InboundJobWorkflow(ctx workflow.Context, ev chaintq.JobEvent) (JobOutcome, error) {
	var a *Activities
	var ca *chaintq.Activities
	out := JobOutcome{JobID: ev.JobID}
	s, err := loadSettings(ctx)
	if err != nil {
		return out, err
	}
	evCh := workflow.GetSignalChannel(ctx, chaintq.JobEventSignal)
	approveCh := workflow.GetSignalChannel(ctx, SignalApprove)
	ib := &inbound{ev: ev, s: s, evCh: evCh, out: &out}

	// 1. Link (ADR §5.2 step 5, first check).
	var link chaintq.LinkInfo
	if err := workflow.ExecuteActivity(chaintq.EmbassyReadCtx(ctx, s.ChainQueue), ca.EmbassyLink,
		chaintq.LinkInput{From: ev.From, To: s.Self, ChainQueue: s.ChainQueue}).Get(ctx, &link); err != nil {
		return out, err // transient chain read failure: do not reject on it
	}
	linkOK := link.State == chain.LinkStateActive.String() && ev.LinkVersion >= link.RevokedAtVersion

	// 2. Row + the remaining cheap checks.
	var reg RegisterOutcome
	if err := workflow.ExecuteActivity(localCtx(ctx), a.RegisterInboundJob, RegisterInput{Event: ev, LinkOK: linkOK}).Get(ctx, &reg); err != nil {
		return out, err
	}
	out.RowID, ib.row = reg.RowID, reg.RowID
	if reg.Reject != 0 {
		return ib.reject(ctx, reg.Reject, "")
	}

	// 3. Fetch → verify → decrypt → scope → policy (one activity, no content out).
	node, err := readNode(ctx, s, ev.From)
	if err != nil {
		return out, err
	}
	if !node.Active {
		return ib.reject(ctx, uint8(chain.ReasonBlobFetch), "") // sender deregistered: no blob endpoint
	}
	var chk FetchOutcome
	fetched := false
	for i := 0; i < fetchAttempts && !fetched; i++ {
		sig, ts, err := signFetch(ctx, s, ev.JobID, ev.PayloadBlobID, embassyblob.KindPayload)
		if err != nil {
			return out, err
		}
		err = workflow.ExecuteActivity(onceCtx(ctx, 2*time.Minute), a.FetchInboundPayload,
			FetchInput{RowID: ib.row, Event: ev, Endpoint: node.BlobEndpoint, Signature: sig, Ts: ts}).Get(ctx, &chk)
		if err == nil && !chk.Retry {
			fetched = true
			break
		}
		if done, err := ib.drainCancel(ctx); done || err != nil {
			return out, err
		}
		if err := workflow.Sleep(ctx, fetchBackoff*time.Duration(i+1)); err != nil {
			return out, err
		}
	}
	if !fetched {
		return ib.reject(ctx, uint8(chain.ReasonBlobFetch), "")
	}
	if chk.Reject != 0 {
		return ib.reject(ctx, chk.Reject, "")
	}

	// 4. Operator approval when the policy asks for it (#18 builds the UI).
	if chk.NeedsApproval {
		if err := setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobWaitingApproval}); err != nil {
			return out, err
		}
		var decision *ApproveSignal
		timedOut, cancelled := false, false
		for decision == nil && !timedOut && !cancelled {
			tctx, stop := workflow.WithCancel(ctx)
			sel := workflow.NewSelector(ctx)
			sel.AddReceive(approveCh, func(c workflow.ReceiveChannel, _ bool) {
				var d ApproveSignal
				c.Receive(ctx, &d)
				decision = &d
			})
			sel.AddReceive(evCh, func(c workflow.ReceiveChannel, _ bool) {
				var e chaintq.JobEvent
				c.Receive(ctx, &e)
				cancelled = e.Kind == chaintq.JobEventCancelled && e.JobID == ev.JobID
			})
			sel.AddFuture(workflow.NewTimer(tctx, s.ApprovalTimeout), func(workflow.Future) { timedOut = true })
			sel.Select(ctx)
			stop()
		}
		switch {
		case cancelled:
			return ib.cancelled(ctx)
		case timedOut:
			return ib.reject(ctx, uint8(chain.ReasonOperator), "")
		case !decision.Approve:
			r := decision.Reason
			if r == 0 {
				r = uint8(chain.ReasonOperator)
			}
			return ib.reject(ctx, r, decision.Operator)
		}
		ib.decidedBy = decision.Operator
	}

	// 5. acceptJob. Loses to a cancel that landed first → never run.
	var acc chaintq.TxResult
	err = workflow.ExecuteActivity(chaintq.EmbassyWriteCtx(ctx, s.ChainQueue), ca.AcceptJob,
		chaintq.JobInput{JobID: ev.JobID, ChainQueue: s.ChainQueue}).Get(ctx, &acc)
	switch appType(err) {
	case "":
		if err != nil {
			return out, err
		}
	case chaintq.ErrTypeEmbassyJobNotOpen:
		return ib.cancelled(ctx)
	case chaintq.ErrTypeEmbassyLinkNotActive, chaintq.ErrTypeEmbassyNodeInactive:
		return ib.reject(ctx, uint8(chain.ReasonLink), ib.decidedBy)
	case chaintq.ErrTypeSendAmbiguous:
		// may still mine: the finalized event below is the verdict
	default:
		out.State = models.EmbassyJobFailed
		return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Error: "acceptJob failed"})
	}
	if err := setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobAccepted, DecidedBy: ib.decidedBy}); err != nil {
		return out, err
	}

	// 6. Execute ONLY on the finalized JobAccepted (ADR §5.3).
	accepted, err := ib.awaitFinal(ctx, chaintq.JobEventAccepted, s.JobTimeout)
	if err != nil || ib.done {
		return out, err
	}
	if !accepted {
		out.State = models.EmbassyJobFailed
		return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Error: "acceptance never finalized"})
	}
	if err := setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobAccepted, ChainState: chain.JobStateAccepted.String()}); err != nil {
		return out, err
	}

	// 7. Run and seal the result to A's CURRENT key.
	sender, err := readNode(ctx, s, ev.From)
	if err != nil {
		return out, err
	}
	var ref ResultRef
	if err := workflow.ExecuteActivity(onceCtx(ctx, 15*time.Minute), a.RunInboundTool,
		RunToolInput{RowID: ib.row, PeerPub: sender.EncPubKey, PeerKeyVersion: sender.KeyVersion}).Get(ctx, &ref); err != nil {
		out.State = models.EmbassyJobFailed
		return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Error: "tool run failed"})
	}

	// 8. completeJob.
	var done chaintq.TxResult
	err = workflow.ExecuteActivity(chaintq.EmbassyWriteCtx(ctx, s.ChainQueue), ca.CompleteJob, chaintq.CompleteJobInput{
		JobID: ev.JobID, ResultHash: ref.Hash, ResultBlobID: ref.BlobID, ResultSize: ref.Size, OK: ref.OK, ChainQueue: s.ChainQueue,
	}).Get(ctx, &done)
	if err != nil && appType(err) != chaintq.ErrTypeSendAmbiguous {
		out.State = models.EmbassyJobFailed
		return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Error: "completeJob failed"})
	}
	if err != nil {
		ok, werr := ib.awaitFinal(ctx, chaintq.JobEventCompleted, createResolveDeadline)
		if werr != nil || ib.done {
			return out, werr
		}
		if !ok {
			out.State = models.EmbassyJobFailed
			return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Error: "completeJob outcome unknown"})
		}
	}
	out.State = models.EmbassyJobCompleted
	return out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobCompleted, ChainState: chain.JobStateCompleted.String()})
}

type inbound struct {
	ev        chaintq.JobEvent
	s         Settings
	row       uint
	evCh      workflow.ReceiveChannel
	out       *JobOutcome
	decidedBy string
	done      bool
}

// reject closes an Open job with an ADR reason. Losing to the sender's cancel
// (JobNotOpen) records the job as cancelled instead.
func (ib *inbound) reject(ctx workflow.Context, reason uint8, operator string) (JobOutcome, error) {
	var ca *chaintq.Activities
	var res chaintq.TxResult
	err := workflow.ExecuteActivity(chaintq.EmbassyWriteCtx(ctx, ib.s.ChainQueue), ca.RejectJob,
		chaintq.RejectJobInput{JobID: ib.ev.JobID, Reason: reason, ChainQueue: ib.s.ChainQueue}).Get(ctx, &res)
	switch {
	case err == nil || appType(err) == chaintq.ErrTypeSendAmbiguous:
		ib.out.State, ib.out.Reason = models.EmbassyJobRejected, reason
		return *ib.out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobRejected,
			ChainState: chain.JobStateRejected.String(), Reason: reason, DecidedBy: operator})
	case appType(err) == chaintq.ErrTypeEmbassyJobNotOpen:
		return ib.cancelled(ctx)
	default:
		ib.out.State, ib.out.Reason = models.EmbassyJobFailed, reason
		return *ib.out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobFailed, Reason: reason, Error: "rejectJob failed"})
	}
}

func (ib *inbound) cancelled(ctx workflow.Context) (JobOutcome, error) {
	ib.done = true
	ib.out.State = models.EmbassyJobCancelled
	return *ib.out, setState(ctx, StateInput{RowID: ib.row, State: models.EmbassyJobCancelled, ChainState: chain.JobStateCancelled.String()})
}

// drainCancel consumes buffered job events; a finalized cancel ends the job.
func (ib *inbound) drainCancel(ctx workflow.Context) (bool, error) {
	for {
		var e chaintq.JobEvent
		if !ib.evCh.ReceiveAsync(&e) {
			return false, nil
		}
		if e.Kind == chaintq.JobEventCancelled && e.JobID == ib.ev.JobID {
			_, err := ib.cancelled(ctx)
			return true, err
		}
	}
}

// awaitFinal waits for this node's finalized `want` event (catch-up from the
// event index first, then signals, re-checking the index every
// finalizeRecheck). A finalized JobCancelled ends the job (ib.done).
func (ib *inbound) awaitFinal(ctx workflow.Context, want string, timeout time.Duration) (bool, error) {
	var a *Activities
	deadline := workflow.Now(ctx).Add(timeout)
	check := func(e chaintq.JobEvent) (bool, error) {
		if e.JobID != ib.ev.JobID {
			return false, nil
		}
		switch e.Kind {
		case want:
			return true, nil
		case chaintq.JobEventCancelled:
			_, err := ib.cancelled(ctx)
			return false, err
		}
		return false, nil
	}
	for workflow.Now(ctx).Before(deadline) {
		var past []chaintq.JobEvent
		if err := workflow.ExecuteActivity(localCtx(ctx), a.JobEvents, ib.ev.JobID).Get(ctx, &past); err != nil {
			return false, err
		}
		for _, e := range past {
			if ok, err := check(e); ok || err != nil || ib.done {
				return ok, err
			}
		}
		var got *chaintq.JobEvent
		tctx, stop := workflow.WithCancel(ctx)
		sel := workflow.NewSelector(ctx)
		sel.AddReceive(ib.evCh, func(c workflow.ReceiveChannel, _ bool) {
			var e chaintq.JobEvent
			c.Receive(ctx, &e)
			got = &e
		})
		sel.AddFuture(workflow.NewTimer(tctx, finalizeRecheck), func(workflow.Future) {})
		sel.Select(ctx)
		stop()
		if got != nil {
			if ok, err := check(*got); ok || err != nil || ib.done {
				return ok, err
			}
		}
	}
	return false, nil
}
