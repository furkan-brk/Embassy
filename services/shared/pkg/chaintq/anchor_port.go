// Queue of agreement and anchor writes that survives a restart.

package chaintq

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/agenttale/shared/pkg/nodeupgrade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgreementsAnchorReader reads anchored report state from EmbassyAgreements
// (*chain.EmbassyAgreementsClient satisfies it).
type AgreementsAnchorReader interface {
	Anchor(ctx context.Context, agreementID, reportID [32]byte) (chain.OnchainAnchor, error)
}

// AgreementTemporalWriter dispatches EmbassyAgreements writes via Temporal
// (*chaintq.Client satisfies it).
type AgreementTemporalWriter interface {
	AgreementWrite(ctx context.Context, in AgreementWriteInput) (TxResult, error)
}

// AnchorPortConfig wires AnchorPort (embassyports.IChainAnchorService).
type AnchorPortConfig struct {
	DB       *gorm.DB
	Reader   AgreementsAnchorReader
	Temporal AgreementTemporalWriter
	Direct   func() (*chain.EmbassyAgreementsClient, error)
	// Jobs, when set, is the vault-signed EmbassyJobs client for link and
	// job writes queued with SubmitLinkOrJob (on-prem node, no Temporal).
	Jobs     func() (*chain.EmbassyJobsClient, error)
	Rotation func() (RotationWriter, error)
	Checker  TxChecker
	Now      func() time.Time
}

// AnchorPort implements embassyports.IChainAnchorService backed by persistent
// tasks in embassy_chain_tasks and either Temporal (chain-tq) or direct
// vault-signed EmbassyAgreementsClient execution (F-CHN-02, F-CHN-05).
//
// Single signer: calls only persist a task and wake one dispatcher goroutine,
// which sends queued tasks oldest first, one at a time (sendMu). A task is
// re-read under the lock and sent only while still "queued", so the
// dispatcher and RecoverPending never send the same task twice.
type AnchorPort struct {
	cfg   AnchorPortConfig
	store *embassydb.ChainTaskStore

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	sendMu sync.Mutex
	wake   chan struct{}
}

// dispatchPoll is how often an idle dispatcher looks for queued tasks it was
// not woken for (another process sharing the database, a lost wake-up).
var dispatchPoll = time.Second

var _ embassyports.IChainAnchorService = (*AnchorPort)(nil)

// NewAnchorPort creates an AnchorPort. Call Close() on shutdown to wait for
// in-flight background submissions to finish.
func NewAnchorPort(cfg AnchorPortConfig) (*AnchorPort, error) {
	if cfg.DB == nil {
		return nil, errors.New("chaintq: AnchorPort requires DB")
	}
	if cfg.Reader == nil && cfg.Temporal == nil && cfg.Direct == nil && cfg.Jobs == nil && cfg.Rotation == nil {
		return nil, errors.New("chaintq: AnchorPort requires Reader, Temporal, or Direct")
	}
	ctx, cancel := context.WithCancel(context.Background())
	store := embassydb.NewChainTaskStore(cfg.DB)
	store.Now = cfg.Now
	p := &AnchorPort{
		cfg:    cfg,
		store:  store,
		ctx:    ctx,
		cancel: cancel,
		wake:   make(chan struct{}, 1),
	}
	p.wg.Add(1)
	go p.dispatch()
	return p, nil
}

func (p *AnchorPort) kick() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// dispatch is the single sender: it drains queued tasks in FIFO order, then
// waits for a wake-up or the poll interval.
func (p *AnchorPort) dispatch() {
	defer p.wg.Done()
	t := time.NewTicker(dispatchPoll)
	defer t.Stop()
	for {
		p.drain(p.ctx)
		select {
		case <-p.ctx.Done():
			return
		case <-p.wake:
		case <-t.C:
		}
	}
}

// drain sends every queued task, oldest first.
func (p *AnchorPort) drain(ctx context.Context) {
	for ctx.Err() == nil {
		pending, err := p.store.ListPending(ctx, 100)
		if err != nil {
			return
		}
		sent := 0
		for _, item := range pending {
			if ctx.Err() != nil {
				return
			}
			if item.Status != "queued" {
				continue
			}
			if p.sendQueued(ctx, item.TaskID) {
				sent++
			}
		}
		if sent == 0 {
			return
		}
	}
}

// sendQueued sends one task if it is still queued. It reports whether a send
// was attempted.
func (p *AnchorPort) sendQueued(ctx context.Context, taskID string) bool {
	release, err := nodeupgrade.FromEnv().Enter()
	if err != nil {
		return false
	}
	defer release()
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	task, payload, err := p.store.GetTaskPayload(ctx, taskID)
	if err != nil || task.Status != "queued" {
		return false
	}
	if task.Kind == rotationKind {
		return p.sendRotation(ctx, task, payload)
	}
	var head struct {
		Op string `json:"op"`
	}
	if json.Unmarshal(payload, &head) == nil && isJobsOp(head.Op) {
		module := nodelicense.EmbassyDelivery
		if strings.HasPrefix(head.Op, "link.") {
			module = nodelicense.EmbassyAgreement
		}
		if nodelicense.FromEnv(os.Getenv).Check(module, nodelicense.Change) != nil {
			return false // stay queued until the operator renews the module
		}
		// The node binds its jobs client after starting the dispatcher.
		if p.cfg.Rotation != nil && p.cfg.Jobs == nil {
			return false
		}
		var jin JobsWriteInput
		if err := json.Unmarshal(payload, &jin); err == nil {
			err := p.executeJobsTask(ctx, task, jin)
			return err == nil
		}
	}
	var in AgreementWriteInput
	if err := json.Unmarshal(payload, &in); err != nil {
		attempts := task.Attempts + 1
		msg := fmt.Sprintf("corrupt task payload: %v", err)
		_, _ = p.store.Transition(ctx, task.TaskID, task.Version, embassydb.ChainTaskUpdate{
			Status:   "failed",
			Attempts: &attempts,
			Error:    &msg,
		})
		return true
	}
	_ = p.executeTask(ctx, task, in)
	return true
}

func (p *AnchorPort) now() time.Time {
	if p.cfg.Now != nil {
		return p.cfg.Now()
	}
	return time.Now()
}

// Close cancels pending background task dispatches and waits for them to exit.
func (p *AnchorPort) Close() {
	p.cancel()
	p.wg.Wait()
}

func normHex32(b [32]byte) string {
	return hex.EncodeToString(b[:])
}

func prefixedHex32(b [32]byte) string {
	return "0x" + hex.EncodeToString(b[:])
}

func validateSig65(sig []byte) (string, error) {
	if len(sig) != 65 {
		return "", fmt.Errorf("chaintq: signature must be 65 bytes: %w", chain.ErrInvalidSignature)
	}
	return "0x" + hex.EncodeToString(sig), nil
}

// SubmitAgreement validates tx, persists an idempotent task in embassy_chain_tasks,
// dispatches it asynchronously, and returns taskID immediately.
func (p *AnchorPort) SubmitAgreement(ctx context.Context, tx embassyports.AgreementTx) (string, error) {
	aid, err := hex32(strings.TrimSpace(tx.AgreementID))
	if err != nil {
		return "", fmt.Errorf("agreementId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	var payload embassyports.AgreementTxPayload
	if len(tx.Payload) > 0 {
		if err := json.Unmarshal(tx.Payload, &payload); err != nil {
			return "", fmt.Errorf("invalid agreement payload: %w", errBadAgreementInput)
		}
	}
	op := strings.TrimSpace(payload.Op)
	if op == "" {
		op = strings.TrimSpace(tx.Kind)
	}
	if op == "" || op == "decide" {
		return "", fmt.Errorf("agreement op is required: %w", errBadAgreementInput)
	}

	agrHex := prefixedHex32(aid)
	in := AgreementWriteInput{
		Op:          op,
		AgreementID: agrHex,
	}

	switch op {
	case AgreementOpPropose:
		if !common.IsHexAddress(payload.Provider) {
			return "", fmt.Errorf("propose: provider must be an address: %w", errBadAgreementInput)
		}
		tpl, err := hex32(strings.TrimSpace(payload.TemplateHash))
		if err != nil {
			return "", fmt.Errorf("propose: templateHash must be 32 bytes hex: %w", errBadAgreementInput)
		}
		terms, err := hex32(strings.TrimSpace(payload.TermsHash))
		if err != nil {
			return "", fmt.Errorf("propose: termsHash must be 32 bytes hex: %w", errBadAgreementInput)
		}
		if payload.ValidUntil == 0 {
			return "", fmt.Errorf("propose: validUntil must be positive: %w", chain.ErrInvalidValidity)
		}
		if payload.MaxRuns == 0 {
			return "", chain.ErrZeroMaxRuns
		}
		if payload.Deadline <= 0 {
			return "", fmt.Errorf("propose: deadline must be positive: %w", chain.ErrSignatureExpired)
		}
		sigHex, err := validateSig65(tx.Signature)
		if err != nil {
			return "", err
		}
		in.Provider = common.HexToAddress(payload.Provider).Hex()
		in.TemplateHash = prefixedHex32(tpl)
		in.TermsHash = prefixedHex32(terms)
		in.ValidUntil = payload.ValidUntil
		in.MaxRuns = payload.MaxRuns
		in.Deadline = strconv.FormatInt(payload.Deadline, 10)
		in.Signature = sigHex

	case AgreementOpAccept, AgreementOpCancel, AgreementOpRequestCancellation:
		if payload.Deadline <= 0 {
			return "", fmt.Errorf("%s: deadline must be positive: %w", op, chain.ErrSignatureExpired)
		}
		sigHex, err := validateSig65(tx.Signature)
		if err != nil {
			return "", err
		}
		in.Deadline = strconv.FormatInt(payload.Deadline, 10)
		in.Signature = sigHex

	case AgreementOpReject:
		if strings.TrimSpace(payload.ReasonHash) != "" {
			rh, err := hex32(strings.TrimSpace(payload.ReasonHash))
			if err != nil {
				return "", fmt.Errorf("reject: reasonHash must be 32 bytes hex: %w", errBadAgreementInput)
			}
			in.ReasonHash = prefixedHex32(rh)
		}
		if payload.Deadline <= 0 {
			return "", fmt.Errorf("reject: deadline must be positive: %w", chain.ErrSignatureExpired)
		}
		sigHex, err := validateSig65(tx.Signature)
		if err != nil {
			return "", err
		}
		in.Deadline = strconv.FormatInt(payload.Deadline, 10)
		in.Signature = sigHex

	default:
		return "", fmt.Errorf("unknown agreement op %q: %w", op, errBadAgreementInput)
	}

	return p.enqueue(ctx, "agreement:"+op, normHex32(aid), in)
}

// AnchorReport validates req, persists a task, and queues anchorReport.
func (p *AnchorPort) AnchorReport(ctx context.Context, req embassyports.AnchorRequest) (string, error) {
	aid, err := hex32(strings.TrimSpace(req.AgreementID))
	if err != nil {
		return "", fmt.Errorf("anchorReport: agreementId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	rid, err := hex32(strings.TrimSpace(req.ReportID))
	if err != nil {
		return "", fmt.Errorf("anchorReport: reportId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	ch, err := hex32(strings.TrimSpace(req.ContentHash))
	if err != nil {
		return "", fmt.Errorf("anchorReport: contentHash must be 32 bytes hex: %w", errBadAgreementInput)
	}
	if req.Deadline <= 0 {
		return "", fmt.Errorf("anchorReport: deadline must be positive: %w", chain.ErrSignatureExpired)
	}
	sigHex, err := validateSig65(req.ApprovalSignature)
	if err != nil {
		return "", err
	}
	in := AgreementWriteInput{
		Op:          AgreementOpAnchorReport,
		AgreementID: prefixedHex32(aid),
		ReportID:    prefixedHex32(rid),
		ContentHash: prefixedHex32(ch),
		Deadline:    strconv.FormatInt(req.Deadline, 10),
		Signature:   sigHex,
	}
	return p.enqueue(ctx, "anchor_report", normHex32(aid)+":"+normHex32(rid), in)
}

// ConfirmReceipt validates ids, persists a task, and queues confirmReceipt.
func (p *AnchorPort) ConfirmReceipt(ctx context.Context, agreementID, reportID string) (string, error) {
	aid, err := hex32(strings.TrimSpace(agreementID))
	if err != nil {
		return "", fmt.Errorf("confirmReceipt: agreementId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	rid, err := hex32(strings.TrimSpace(reportID))
	if err != nil {
		return "", fmt.Errorf("confirmReceipt: reportId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	in := AgreementWriteInput{
		Op:          AgreementOpConfirmReceipt,
		AgreementID: prefixedHex32(aid),
		ReportID:    prefixedHex32(rid),
	}
	return p.enqueue(ctx, "confirm_receipt", normHex32(aid)+":"+normHex32(rid), in)
}

// DisputeReport validates ids and computedHash, persists a task, and queues disputeReport.
func (p *AnchorPort) DisputeReport(ctx context.Context, agreementID, reportID, computedHash string) (string, error) {
	aid, err := hex32(strings.TrimSpace(agreementID))
	if err != nil {
		return "", fmt.Errorf("disputeReport: agreementId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	rid, err := hex32(strings.TrimSpace(reportID))
	if err != nil {
		return "", fmt.Errorf("disputeReport: reportId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	ch, err := hex32(strings.TrimSpace(computedHash))
	if err != nil {
		return "", fmt.Errorf("disputeReport: computedHash must be 32 bytes hex: %w", errBadAgreementInput)
	}
	in := AgreementWriteInput{
		Op:           AgreementOpDisputeReport,
		AgreementID:  prefixedHex32(aid),
		ReportID:     prefixedHex32(rid),
		ComputedHash: prefixedHex32(ch),
	}
	return p.enqueue(ctx, "dispute_report", normHex32(aid)+":"+normHex32(rid), in)
}

// ManuallyDisputeReport queues a signed Officer dispute idempotently per report.
func (p *AnchorPort) ManuallyDisputeReport(ctx context.Context, agreementID, reportID, reasonHash, deadline, signature string) (string, error) {
	in := AgreementWriteInput{Op: AgreementOpManualDispute, AgreementID: agreementID, ReportID: reportID,
		ReasonHash: reasonHash, Deadline: deadline, Signature: signature}
	aid, err := in.hash("agreementId", agreementID, false)
	if err != nil {
		return "", err
	}
	rid, err := in.hash("reportId", reportID, false)
	if err != nil {
		return "", err
	}
	return p.enqueue(ctx, "manual_dispute", normHex32(aid)+":"+normHex32(rid), in)
}

// TaskStatus returns the persisted ChainTask or embassyports.ErrNotFound.
func (p *AnchorPort) TaskStatus(ctx context.Context, taskID string) (embassyports.ChainTask, error) {
	return p.store.Get(ctx, taskID)
}

// GetAnchoredHash reads EmbassyAgreements.anchors(agreementID, reportID) via
// the key-less Reader, returning embassyports.ErrNotAnchored when absent/zero.
func (p *AnchorPort) GetAnchoredHash(ctx context.Context, agreementID, reportID string) (embassyports.AnchorRecord, error) {
	if p.cfg.Reader == nil {
		return embassyports.AnchorRecord{}, errors.New("chaintq: AnchorPort reader not configured")
	}
	aid, err := hex32(strings.TrimSpace(agreementID))
	if err != nil {
		return embassyports.AnchorRecord{}, fmt.Errorf("getAnchoredHash: agreementId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	rid, err := hex32(strings.TrimSpace(reportID))
	if err != nil {
		return embassyports.AnchorRecord{}, fmt.Errorf("getAnchoredHash: reportId must be 32 bytes hex: %w", errBadAgreementInput)
	}
	an, err := p.cfg.Reader.Anchor(ctx, aid, rid)
	if err != nil {
		return embassyports.AnchorRecord{}, err
	}
	if an.State == chain.AnchorNone || an.ContentHash == [32]byte{} {
		return embassyports.AnchorRecord{}, embassyports.ErrNotAnchored
	}
	return embassyports.AnchorRecord{
		ContentHash: prefixedHex32(an.ContentHash),
		BlockTime:   an.AnchoredAt,
	}, nil
}

func (p *AnchorPort) enqueue(ctx context.Context, kind, refID string, in any) (string, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	task := embassyports.ChainTask{
		TaskID:    uuid.NewString(),
		Kind:      kind,
		RefID:     refID,
		Status:    "queued",
		CreatedAt: p.now().UTC().UnixMilli(),
		Version:   1,
	}
	stored, created, err := p.store.CreateOrGet(ctx, task, raw)
	if err != nil {
		return "", err
	}
	if created {
		p.kick()
	}
	return stored.TaskID, nil
}

func (p *AnchorPort) executeTask(ctx context.Context, task embassyports.ChainTask, in AgreementWriteInput) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var (
		txHash  string
		pending bool
		execErr error
	)
	switch {
	case p.cfg.Temporal != nil:
		res, err := p.cfg.Temporal.AgreementWrite(ctx, in)
		if err == nil {
			txHash = res.TxHash
			pending = res.Pending
		} else {
			execErr = err
			var re *RegistryError
			if errors.As(err, &re) && re.TxHash != "" {
				txHash = re.TxHash
			}
		}
	case p.cfg.Direct != nil:
		c, err := p.cfg.Direct()
		if err != nil {
			execErr = err
		} else if c == nil {
			execErr = errors.New("chaintq: direct agreements client is nil")
		} else {
			txHash, execErr = (&Activities{Agreements: c}).agreementSend(ctx, in)
		}
	default:
		execErr = errNotConfigured
	}

	if execErr != nil && p.alreadyOnChain(ctx, in, execErr) {
		execErr, pending = nil, false
	}

	attempts := task.Attempts + 1
	var (
		status string
		errMsg string
	)
	if execErr == nil {
		if pending {
			status = "sent"
		} else {
			status = "confirmed"
		}
	} else {
		errMsg = execErr.Error()
		if txHash == "" {
			txHash = task.TxHash
		}
		switch {
		case isAmbiguousOrTimeout(execErr) && txHash != "":
			status = "sent"
		case isRevertOutcome(execErr):
			status = "reverted"
		default:
			status = "failed"
		}
	}

	upd := embassydb.ChainTaskUpdate{
		Status:   status,
		TxHash:   &txHash,
		Attempts: &attempts,
		Error:    &errMsg,
	}
	if _, err := p.store.Transition(ctx, task.TaskID, task.Version, upd); err != nil {
		return err
	}
	return nil
}

// alreadyOnChain reports whether a refused write is one this node had already
// made: it stopped, or lost the reply, after the transaction was mined and
// before the task was saved. Without this check an anchored report would go
// back to the approval queue, where every new approval is refused as well.
func (p *AnchorPort) alreadyOnChain(ctx context.Context, in AgreementWriteInput, refusal error) bool {
	if p.cfg.Reader == nil || (in.Op != AgreementOpAnchorReport && in.Op != AgreementOpConfirmReceipt) || !isRevertOutcome(refusal) {
		return false
	}
	aid, err := hex32(in.AgreementID)
	if err != nil {
		return false
	}
	rid, err := hex32(in.ReportID)
	if err != nil {
		return false
	}
	an, err := p.cfg.Reader.Anchor(ctx, aid, rid)
	if err != nil {
		return false
	}
	if in.Op == AgreementOpConfirmReceipt {
		return an.State == chain.AnchorConfirmed
	}
	want, err := hex32(in.ContentHash)
	return err == nil && an.State != chain.AnchorNone && an.ContentHash == want
}

func isAmbiguousOrTimeout(err error) bool {
	var amb *chain.ErrSendAmbiguous
	if errors.As(err, &amb) || errors.Is(err, chain.ErrReceiptTimeout) {
		return true
	}
	var re *RegistryError
	if errors.As(err, &re) {
		return re.Type == ErrTypeSendAmbiguous || (re.Type == "" && re.TxHash != "")
	}
	return false
}

func isRevertOutcome(err error) bool {
	if errors.Is(err, chain.ErrContractRevert) || errors.Is(err, chain.ErrTxReverted) {
		return true
	}
	var re *RegistryError
	if errors.As(err, &re) {
		switch re.Type {
		case ErrTypeEmbassyNotOfficer,
			ErrTypeEmbassyOfficerSignature,
			ErrTypeEmbassyWrongParty,
			ErrTypeEmbassyAgreementState,
			ErrTypeEmbassyAgreementBadInput,
			ErrTypeEmbassyNodeInactive,
			ErrTypeEmbassyPaused:
			return true
		}
	}
	return false
}

// RecoverPending inspects queued and sent tasks in embassy_chain_tasks on
// startup and settles them (NFR-R3: completes within <60s).
func (p *AnchorPort) RecoverPending(ctx context.Context) error {
	pending, err := p.store.ListPending(ctx, 1000)
	if err != nil {
		return err
	}
	for _, item := range pending {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		task, payload, err := p.store.GetTaskPayload(ctx, item.TaskID)
		if err != nil {
			if errors.Is(err, embassyports.ErrNotFound) {
				continue
			}
			return err
		}
		switch task.Status {
		case "queued":
			// the single dispatcher sends it, in order
			p.sendQueued(ctx, task.TaskID)

		case "sent":
			if task.Kind == rotationKind {
				p.replayRotation(ctx, task, payload)
			}
			if task.TxHash != "" && p.cfg.Checker != nil {
				r, err := p.cfg.Checker.Receipt(ctx, common.HexToHash(task.TxHash))
				if err == nil && r != nil {
					fin, finErr := p.cfg.Checker.FinalizedBlock(ctx)
					if finErr == nil && r.BlockNumber != nil && r.BlockNumber.Uint64() <= fin {
						status := "confirmed"
						if r.Status != types.ReceiptStatusSuccessful {
							status = "reverted"
						}
						errMsg := ""
						if status == "reverted" {
							errMsg = chain.ErrTxReverted.Error()
						}
						if _, err := p.store.Transition(ctx, task.TaskID, task.Version, embassydb.ChainTaskUpdate{
							Status: status,
							Error:  &errMsg,
						}); err != nil {
							return err
						}
						continue
					}
				}
			}
			if task.TxHash == "" || p.cfg.Temporal != nil {
				var in AgreementWriteInput
				if len(payload) > 0 && json.Unmarshal(payload, &in) == nil {
					p.sendMu.Lock()
					err := p.executeTask(ctx, task, in)
					p.sendMu.Unlock()
					if err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
