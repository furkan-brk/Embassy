// Submits, lists, approves and cancels cross-organisation jobs.

package embassyjobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/embassydb"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"gorm.io/gorm"
)

// TopicJobSubmit is the outbox topic Submit emits; its relay handler starts
// OutboundJobWorkflow. The payload carries ids only (no call content).
const TopicJobSubmit = "embassy.job.submit"

// SubmitPayload is the outbox body.
type SubmitPayload struct {
	RowID      uint   `json:"row_id"`
	Peer       string `json:"peer"`
	WorkflowID string `json:"workflow_id"`
}

// MaxCallBytes caps a submitted call's JSON (the envelope adds overhead and is
// bounded again by EMBASSY_MAX_BLOB_BYTES when sealed).
const MaxCallBytes = 1 << 20

// Service errors (mapped to HTTP statuses by the handler).
var (
	ErrNotFound    = errors.New("embassyjobs: job not found")
	ErrBadRequest  = errors.New("embassyjobs: invalid request")
	ErrConflict    = errors.New("embassyjobs: job is not in a state that allows this")
	ErrUnavailable = errors.New("embassyjobs: workflow engine unavailable")
)

// Signaler is the slice of client.Client the service uses to reach workflows.
type Signaler interface {
	SignalWorkflow(ctx context.Context, workflowID, runID, signalName string, arg interface{}) error
}

// JobsService is the entry point for local callers: the HTTP API, and
// agent/Legend/assistant through CallRemote (via a bridge interface in their
// own module — they never import this package).
type JobsService struct {
	DB       *gorm.DB
	KEK      string
	Self     common.Address
	Temporal Signaler
	// Notify wakes the in-process outbox relay after a commit (optional).
	Notify func()
	// PollEvery is CallRemote's row poll interval (default 500ms).
	PollEvery time.Duration
	// Peers names the peer of listed/fetched jobs (optional; nil = address only).
	Peers *PeerDirectory
}

// JobView is the API shape of a job. Result is present only for the
// requester of a completed outbound job whose content was not shredded yet.
type JobView struct {
	models.EmbassyJob
	// PeerName is the peer's registry displayName when it could be resolved.
	PeerName string  `json:"peer_name,omitempty"`
	Result   *Result `json:"result,omitempty"`
	// Call is the decrypted inbound call, shown to operators only while the
	// job waits for approval. Decrypted per request from the sealed row —
	// never cached, never logged.
	Call *CallView `json:"call,omitempty"`
}

// CallView is what the operator reviews (ADR §5.2 step 7).
type CallView struct {
	Tool string         `json:"tool"`
	Args map[string]any `json:"args"`
}

// withCall decrypts the call of an inbound waiting_approval row for an admin.
func (s *JobsService) withCall(v *JobView, admin bool) {
	if !admin || v.Direction != models.EmbassyJobIn || v.State != models.EmbassyJobWaitingApproval {
		return
	}
	plain, err := openContent(s.KEK, v.ContentEnc, v.ContentKeyEnc)
	if err != nil {
		return
	}
	defer clear(plain)
	var c Call
	if json.Unmarshal(plain, &c) == nil {
		v.Call = &CallView{Tool: c.Tool, Args: c.Args}
	}
}

// Submit records an outbound job and its outbox event in ONE transaction; the
// relay then starts OutboundJobWorkflow. The call is sealed into the row
// (KEK + per-row key), never put in the outbox payload or workflow input.
func (s *JobsService) Submit(ctx context.Context, wallet, peer, tool string, args map[string]any) (*models.EmbassyJob, error) {
	wallet = strings.ToLower(strings.TrimSpace(wallet))
	if wallet == "" {
		return nil, fmt.Errorf("%w: wallet required", ErrBadRequest)
	}
	if !common.IsHexAddress(peer) {
		return nil, fmt.Errorf("%w: peer must be a node address", ErrBadRequest)
	}
	peerAddr := common.HexToAddress(peer)
	if peerAddr == s.Self || peerAddr == (common.Address{}) {
		return nil, fmt.Errorf("%w: peer must be another node", ErrBadRequest)
	}
	if _, _, ok := SplitTool(tool); !ok {
		return nil, fmt.Errorf("%w: tool must be \"<toolset>/<tool>\"", ErrBadRequest)
	}
	var active models.EmbassyLink
	res := s.DB.WithContext(ctx).Where("from_node = ? AND to_node = ? AND state = ?", s.Self.Hex(), peerAddr.Hex(), "active").Limit(1).Find(&active)
	if res.Error != nil {
		return nil, res.Error
	}
	if active.AgreedScopeHash != "" {
		var doc models.EmbassyScopeList
		result := s.DB.WithContext(ctx).Where("from_node=? AND to_node=? AND scope_hash=?", s.Self.Hex(), peerAddr.Hex(), active.AgreedScopeHash).Limit(1).Find(&doc)
		if result.Error != nil {
			return nil, result.Error
		}
		if result.RowsAffected != 0 {
			_, terms, err := DecodeScope(doc.ToolsJSON, active.AgreedScopeHash)
			if err != nil {
				return nil, err
			}
			if terms != nil && time.Now().Unix() >= terms.ValidUntil {
				return nil, fmt.Errorf("%w: link_expired", ErrBadRequest)
			}
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	nonce, err := newNonce()
	if err != nil {
		return nil, err
	}
	plain, err := json.Marshal(Call{V: callVersion, Tool: tool, Args: args, RequestNonce: nonce})
	if err != nil {
		return nil, fmt.Errorf("%w: args are not JSON-encodable", ErrBadRequest)
	}
	defer clear(plain)
	if len(plain) > MaxCallBytes {
		return nil, fmt.Errorf("%w: call exceeds %d bytes", ErrBadRequest, MaxCallBytes)
	}
	if _, err := embassycrypto.BucketSize(len(plain)); err != nil {
		return nil, fmt.Errorf("%w: call too large", ErrBadRequest)
	}
	content, key, err := sealContent(s.KEK, plain)
	if err != nil {
		return nil, err
	}
	row := &models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerAddr.Hex(), State: models.EmbassyJobSubmitted,
		Tool: tool, RequestNonce: nonce, RequesterWallet: wallet, ContentEnc: content, ContentKeyEnc: key}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		jobs := embassydb.NewJobs(tx)
		if err := jobs.Create(ctx, row); err != nil {
			return err
		}
		wf := SubmitWorkflowPrefix + strconv.FormatUint(uint64(row.ID), 10) + "-" + nonce[:8]
		if err := jobs.Update(ctx, row, map[string]any{"workflow_id": wf}); err != nil {
			return err
		}
		row.WorkflowID = wf
		return outbox.Emit(tx, TopicJobSubmit, strconv.FormatUint(uint64(row.ID), 10),
			SubmitPayload{RowID: row.ID, Peer: row.Peer, WorkflowID: row.WorkflowID})
	})
	if err != nil {
		return nil, err
	}
	if s.Notify != nil {
		s.Notify()
	}
	return row, nil
}

// List returns jobs visible to wallet: its own outbound jobs; admins (node
// operators) also see every inbound job. direction "" = both.
func (s *JobsService) List(ctx context.Context, wallet, direction string, admin bool, limit int) ([]models.EmbassyJob, error) {
	return s.ListState(ctx, wallet, direction, "", admin, limit)
}

// ListViews is List with an optional state filter and, for admins, the
// decrypted call of inbound jobs that wait for approval.
func (s *JobsService) ListViews(ctx context.Context, wallet, direction, state string, admin bool, limit int) ([]JobView, error) {
	page, err := s.ListViewsPage(ctx, wallet, direction, state, admin, 0, limit)
	return page.Jobs, err
}

// JobsPage is one page of jobs, newest first.
type JobsPage struct {
	Jobs       []JobView
	NextBefore uint // pass as before= for the next page; 0 = last page
}

// ListViewsPage pages ListViews by id cursor (before=0 → newest), the same
// shape as the audit trail's.
func (s *JobsService) ListViewsPage(ctx context.Context, wallet, direction, state string, admin bool, before uint, limit int) (JobsPage, error) {
	limit = clampListLimit(limit)
	rows, err := s.listRows(ctx, wallet, direction, state, admin, before, limit+1)
	if err != nil {
		return JobsPage{Jobs: []JobView{}}, err
	}
	return s.jobViews(ctx, rows, admin, limit), nil
}

func (s *JobsService) jobViews(ctx context.Context, rows []models.EmbassyJob, admin bool, limit int) JobsPage {
	page := JobsPage{}
	if len(rows) > limit {
		rows = rows[:limit]
		page.NextBefore = rows[limit-1].ID
	}
	page.Jobs = make([]JobView, len(rows))
	peers := make([]string, len(rows))
	for i := range rows {
		page.Jobs[i] = JobView{EmbassyJob: rows[i]}
		s.withCall(&page.Jobs[i], admin)
		peers[i] = rows[i].Peer
	}
	names := s.Peers.Names(ctx, peers)
	for i := range page.Jobs {
		page.Jobs[i].PeerName = names[strings.ToLower(page.Jobs[i].Peer)]
	}
	return page
}

// PendingNodeApprovals is for the role-checked node dashboard only. Rejections
// and timeout decisions can stay in waiting_approval until chain finality.
// Filter the engine's reserved intents and tasks before counting or paging.
func (s *JobsService) PendingNodeApprovals(ctx context.Context, before uint, limit int, summary bool) (JobsPage, int64, error) {
	limit = clampListLimit(limit)
	f := embassydb.JobFilter{Direction: models.EmbassyJobIn, State: models.EmbassyJobWaitingApproval, Before: before, Limit: limit + 1,
		Where:     "job_id IS NOT NULL AND job_id <> '' AND COALESCE(decided_by, '') = '' AND COALESCE(workflow_id, '') NOT IN (?, ?) AND COALESCE(workflow_id, '') NOT LIKE ?",
		WhereArgs: []any{acceptIntent, rejectIntent, nodeTaskPrefix + "%"},
	}
	store := embassydb.NewJobs(s.DB)
	n, err := store.Count(ctx, f)
	if err != nil || summary {
		return JobsPage{}, n, err
	}
	rows, err := store.List(ctx, f)
	if err != nil {
		return JobsPage{}, 0, err
	}
	return s.jobViews(ctx, rows, true, limit), n, nil
}

func clampListLimit(limit int) int {
	if limit <= 0 || limit > 200 {
		return 50
	}
	return limit
}

// ListState is List with an optional exact state filter.
func (s *JobsService) ListState(ctx context.Context, wallet, direction, state string, admin bool, limit int) ([]models.EmbassyJob, error) {
	return s.listRows(ctx, wallet, direction, state, admin, 0, clampListLimit(limit))
}

// listRows runs the visibility-scoped job query; limit is used as given.
func (s *JobsService) listRows(ctx context.Context, wallet, direction, state string, admin bool, before uint, limit int) ([]models.EmbassyJob, error) {
	f := embassydb.JobFilter{Before: before, State: state, Limit: limit}
	own := "direction = ? AND requester_wallet = ?"
	switch {
	case direction == models.EmbassyJobOut:
		f.Where, f.WhereArgs = own, []any{models.EmbassyJobOut, strings.ToLower(wallet)}
	case direction == models.EmbassyJobIn && admin:
		f.Direction = models.EmbassyJobIn
	case direction == models.EmbassyJobIn:
		return []models.EmbassyJob{}, nil
	case admin:
		f.Where, f.WhereArgs = "("+own+") OR direction = ?", []any{models.EmbassyJobOut, strings.ToLower(wallet), models.EmbassyJobIn}
	default:
		f.Where, f.WhereArgs = own, []any{models.EmbassyJobOut, strings.ToLower(wallet)}
	}
	return embassydb.NewJobs(s.DB).List(ctx, f)
}

// Get returns one job if wallet may see it (owner of an outbound job, or an
// admin for inbound jobs). Anything else is ErrNotFound (no existence leak).
func (s *JobsService) Get(ctx context.Context, wallet string, id uint, admin bool) (*JobView, error) {
	row, err := s.visible(ctx, wallet, id, admin)
	if err != nil {
		return nil, err
	}
	v := &JobView{EmbassyJob: *row}
	v.PeerName = s.Peers.Names(ctx, []string{row.Peer})[strings.ToLower(row.Peer)]
	s.withCall(v, admin)
	if row.Direction == models.EmbassyJobOut && row.State == models.EmbassyJobCompleted &&
		row.RequesterWallet == strings.ToLower(wallet) {
		if plain, err := openContent(s.KEK, row.ContentEnc, row.ContentKeyEnc); err == nil {
			var res Result
			if json.Unmarshal(plain, &res) == nil {
				v.Result = &res
			}
			clear(plain)
		}
	}
	return v, nil
}

func (s *JobsService) visible(ctx context.Context, wallet string, id uint, admin bool) (*models.EmbassyJob, error) {
	found, err := embassydb.NewJobs(s.DB).Get(ctx, id, "")
	if errors.Is(err, embassydb.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	row := *found
	switch {
	case row.Direction == models.EmbassyJobOut && row.RequesterWallet == strings.ToLower(wallet):
	case row.Direction == models.EmbassyJobIn && admin:
	default:
		return nil, ErrNotFound
	}
	return &row, nil
}

// Cancel asks the job's workflow to cancel. Only a not-yet-accepted outbound
// job can be cancelled (ADR §5.3; the workflow re-checks on-chain).
func (s *JobsService) Cancel(ctx context.Context, wallet string, id uint) (*models.EmbassyJob, error) {
	row, err := s.visible(ctx, wallet, id, false)
	if err != nil {
		return nil, err
	}
	switch row.State {
	case models.EmbassyJobSubmitted, models.EmbassyJobCreating, models.EmbassyJobOpen:
	default:
		return nil, ErrConflict
	}
	if err := s.signal(ctx, row.WorkflowID, SignalCancel, struct{}{}); err != nil {
		return nil, err
	}
	return row, nil
}

// Decide sends the operator's verdict to an inbound job waiting for approval.
func (s *JobsService) Decide(ctx context.Context, operator string, id uint, approve bool, reason uint8) (*models.EmbassyJob, error) {
	return s.DecideNote(ctx, operator, id, approve, reason, "")
}

// DecideNote is Decide with the operator's optional note (audit only; it
// never reaches the chain or the peer). A reject without a reason code uses 5.
func (s *JobsService) DecideNote(ctx context.Context, operator string, id uint, approve bool, reason uint8, note string) (*models.EmbassyJob, error) {
	return s.decideNote(ctx, operator, id, approve, reason, note, "")
}

// DecideSigned submits the signed Officer verdict through a durable workflow update.
func (s *JobsService) DecideSigned(ctx context.Context, operator string, id uint, approve bool, req OfficerDecisionRequest) (*models.EmbassyJob, error) {
	return s.decideNote(ctx, operator, id, approve, req.ReasonCode, req.Note, req.Signature)
}

func (s *JobsService) decideNote(ctx context.Context, operator string, id uint, approve bool, reason uint8, note, signature string) (*models.EmbassyJob, error) {
	row, err := s.visible(ctx, operator, id, true)
	if err != nil {
		return nil, err
	}
	if row.Direction != models.EmbassyJobIn || row.State != models.EmbassyJobWaitingApproval {
		return nil, ErrConflict
	}
	if !approve && reason > 8 {
		return nil, fmt.Errorf("%w: unknown reason code", ErrBadRequest)
	}
	if !approve && reason == 0 {
		reason = 5 // chain.ReasonOperator
	}
	if approve {
		reason = 0
	}
	op := strings.ToLower(operator)
	sig := ApproveSignal{Approve: approve, Reason: reason, Operator: op}
	if signature == "" {
		err = s.signal(ctx, row.WorkflowID, SignalApprove, sig)
	} else {
		err = s.submitOfficerUpdate(ctx, row.WorkflowID, signature, sig)
	}
	action, result := AuditJobApprove, "sent"
	if !approve {
		action, result = AuditJobReject, fmt.Sprintf("sent reject(%d)", reason)
	}
	if err != nil {
		result = "error"
	}
	jobID := ""
	if row.JobID != nil {
		jobID = *row.JobID
	}
	detail := "tool=" + row.Tool
	if n := strings.TrimSpace(note); n != "" {
		detail += " note=" + truncate(n, 500)
	}
	writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: op, Action: action, JobRow: row.ID, JobID: jobID, Peer: row.Peer,
		Result: result, Detail: detail})
	if err != nil {
		return nil, err
	}
	return row, nil
}

const OfficerDecisionUpdate = "embassy-officer-decision"
const OfficerDecisionConflict = "embassy-officer-decision-conflict"

func (s *JobsService) submitOfficerUpdate(ctx context.Context, workflowID, signature string, decision ApproveSignal) error {
	temporalClient, ok := s.Temporal.(interface {
		UpdateWorkflow(context.Context, client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error)
	})
	if !ok || workflowID == "" {
		return ErrUnavailable
	}
	update, err := temporalClient.UpdateWorkflow(ctx, client.UpdateWorkflowOptions{
		WorkflowID: workflowID, UpdateName: OfficerDecisionUpdate,
		UpdateID:     strings.ToLower(strings.TrimPrefix(signature, "0x")),
		WaitForStage: client.WorkflowUpdateStageCompleted, Args: []interface{}{decision},
	})
	if err == nil {
		err = update.Get(ctx, nil)
	}
	var notFound *serviceerror.NotFound
	var application *temporal.ApplicationError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &notFound), errors.As(err, &application) && application.Type() == OfficerDecisionConflict:
		return ErrConflict
	default:
		log.Printf("[embassyjobs] Officer decision update failed for %s: %v", workflowID, err)
		return ErrUnavailable
	}
}

func (s *JobsService) signal(ctx context.Context, workflowID, name string, arg interface{}) error {
	if s.Temporal == nil || workflowID == "" {
		return ErrUnavailable
	}
	err := s.Temporal.SignalWorkflow(ctx, workflowID, "", name, arg)
	var nf *serviceerror.NotFound
	if errors.As(err, &nf) {
		return ErrConflict // workflow already finished (or not started yet)
	}
	if err != nil {
		log.Printf("[embassyjobs] signal %s to %s failed: %v", name, workflowID, err)
		return ErrUnavailable
	}
	return nil
}

// CallRemote submits a call to peer and waits up to wait for its end. It is
// the synchronous surface for agent / Legend / assistant (bridged into their
// modules by an interface). A job that is still running when wait passes is
// returned as is; the caller can poll Get later.
func (s *JobsService) CallRemote(ctx context.Context, wallet, peer, tool string, args map[string]any, wait time.Duration) (*JobView, error) {
	row, err := s.Submit(ctx, wallet, peer, tool, args)
	if err != nil {
		return nil, err
	}
	every := s.PollEvery
	if every <= 0 {
		every = 500 * time.Millisecond
	}
	deadline := time.Now().Add(wait)
	for {
		v, err := s.Get(ctx, wallet, row.ID, false)
		if err != nil {
			return nil, err
		}
		if models.EmbassyJobTerminal(v.State) || !time.Now().Before(deadline) {
			return v, nil
		}
		select {
		case <-ctx.Done():
			return v, ctx.Err()
		case <-time.After(every):
		}
	}
}

// ── TTL cleanup ────────────────────────────────────────────────────────────

// Sweeper deletes what the ADR says must not outlive its TTL (K5, §6.3, §10):
// decrypted row content (crypto-shred), sent blobs, and retired keys.
type Sweeper struct {
	DB       *gorm.DB
	Blobs    *embassyblob.Store
	Keyring  *embassycrypto.Keyring
	KeyStore *KeyringStore
}

// SweepResult counts what one pass removed.
type SweepResult struct {
	Shredded int64
	Blobs    int
	Keys     []uint32
}

// Sweep runs one pass at now.
func (w *Sweeper) Sweep(ctx context.Context, now time.Time) (SweepResult, error) {
	var res SweepResult
	var errs []error
	now = now.UTC()
	shredded, err := embassydb.NewJobs(w.DB).ShredExpired(ctx, now)
	if err != nil {
		errs = append(errs, err)
	}
	res.Shredded = shredded
	if w.Blobs != nil {
		n, err := w.Blobs.Sweep(ctx, now)
		res.Blobs = n
		if err != nil {
			errs = append(errs, err)
		}
	}
	if w.Keyring != nil {
		res.Keys = w.Keyring.Prune(now)
		if len(res.Keys) > 0 && w.KeyStore != nil {
			if err := w.KeyStore.Save(ctx, w.Keyring); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return res, errors.Join(errs...)
}

// Run sweeps every interval until ctx ends.
func (w *Sweeper) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if res, err := w.Sweep(ctx, time.Now()); err != nil {
			log.Printf("[embassyjobs] sweep: %v", err)
		} else if res.Shredded+int64(res.Blobs)+int64(len(res.Keys)) > 0 {
			log.Printf("[embassyjobs] sweep: shredded=%d blobs=%d keys=%v", res.Shredded, res.Blobs, res.Keys)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
