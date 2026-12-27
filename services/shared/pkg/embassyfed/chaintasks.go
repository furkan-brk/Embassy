// Queues agreement writes and applies their result to the local row.

package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Chain writes through the node's single-signer queue (F-CHN-02/05, SDD §4.6).
//
// With Config.Anchor set, every EmbassyAgreements write of this service is a
// task in embassy_chain_tasks, sent by the AnchorPort's one dispatcher:
//   - proposals and decisions wait for the send (the stored propose/decision
//     tx and the peer message need it), bounded by Config.AnchorWait;
//   - report anchors return a task id at once; ReconcileAnchors on the
//     approval side follows the task;
//   - receipts and disputes are queued and SettlePending records their tx.
//
// Without Anchor the writer is called directly, as before.

// ErrChainWrite wraps a queued write that ended failed or reverted.
var ErrChainWrite = errors.New("embassyfed: chain write failed")

const defaultAnchorWait = 2 * time.Minute

// taskPoll is how often a waiting call reads its task. Var for tests.
var taskPoll = 100 * time.Millisecond

// SetAnchor wires the chain task queue after construction (the node builds
// the AnchorPort after the service).
func (s *Service) SetAnchor(a embassyports.IChainAnchorService) { s.cfg.Anchor = a }

func hex0x(b [32]byte) string { return "0x" + hexNo0x(b) }

// awaitTask polls a task until it was sent or ended.
func (s *Service) awaitTask(ctx context.Context, taskID string) (string, error) {
	wait := s.cfg.AnchorWait
	if wait <= 0 {
		wait = defaultAnchorWait
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	t := time.NewTicker(taskPoll)
	defer t.Stop()
	for {
		st, err := s.cfg.Anchor.TaskStatus(ctx, taskID)
		if err == nil {
			switch st.Status {
			case "sent", "confirmed":
				return st.TxHash, nil
			case "failed", "reverted":
				return "", fmt.Errorf("%w (%s): %s", ErrChainWrite, st.Status, st.Error)
			}
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("embassyfed: chain task %s not sent yet: %w", taskID, ctx.Err())
		case <-t.C:
		}
	}
}

// submitAgreement queues one agreement write and waits for its tx.
func (s *Service) submitAgreement(ctx context.Context, op string, id [32]byte, p embassyports.AgreementTxPayload, auth chain.OfficerAuth) (string, error) {
	p.Op = op
	if auth.Deadline != nil {
		p.Deadline = auth.Deadline.Int64()
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	taskID, err := s.cfg.Anchor.SubmitAgreement(ctx, embassyports.AgreementTx{
		Kind: op, AgreementID: hex0x(id), Payload: raw, Signature: auth.Signature,
	})
	if err != nil {
		return "", err
	}
	return s.awaitTask(ctx, taskID)
}

func proposePayload(p eip712.Proposal) embassyports.AgreementTxPayload {
	return embassyports.AgreementTxPayload{Provider: p.Provider.Hex(), TemplateHash: hex0x(p.TemplateHash),
		TermsHash: hex0x(p.TermsHash), ValidUntil: p.ValidUntil, MaxRuns: p.MaxRuns}
}

// ReleaseRun gives back a run counted for an anchor that was never sent (K-05).
func (s *Service) ReleaseRun(ctx context.Context, agreementID string) {
	id := strings.TrimPrefix(strings.ToLower(agreementID), "0x")
	s.cfg.DB.WithContext(ctx).Exec(`UPDATE embassy_report_agreements SET runs_approved = runs_approved - 1
		WHERE agreement_id = ? AND runs_approved > runs_confirmed`, id)
}

// AnchorTaskStatus reads a queued anchor's task.
func (s *Service) AnchorTaskStatus(ctx context.Context, taskID string) (embassyports.ChainTask, error) {
	if s.cfg.Anchor == nil {
		return embassyports.ChainTask{}, embassyports.ErrNotFound
	}
	return s.cfg.Anchor.TaskStatus(ctx, taskID)
}

// SettlePending (re)queues the receipt or dispute of every verified or
// disputed inbound report without a recorded tx, and records the tx of those
// already sent. A failed write is retried by asking for it again (the queue
// requeues failed tasks). A report the chain projection already shows as
// confirmed or disputed is never queued again: its tx comes from the
// projection. The reconcile loop calls it.
func (s *Service) SettlePending(ctx context.Context) error {
	if s.cfg.Anchor == nil {
		return nil
	}
	var rows []InboundReport
	err := s.cfg.DB.WithContext(ctx).
		Where("(status IN ? AND receipt_tx = '') OR (status = ? AND dispute_tx = '')",
			[]string{InboundVerified, InboundVerifiedViolations}, InboundDisputed).
		Limit(200).Find(&rows).Error
	if err != nil {
		return err
	}
	for _, r := range rows {
		if s.settledOnChain(ctx, r) {
			continue
		}
		s.settleQueued(ctx, r.AgreementID, "", r.ReportID, r.Status, r.RecomputedHash)
	}
	return nil
}

// settledOnChain reports whether the finalized projection already holds the
// receipt or dispute of r, recording its tx when it is the one r wants. A
// report the chain closed the other way is left alone: the contract would
// revert a second write.
func (s *Service) settledOnChain(ctx context.Context, r InboundReport) bool {
	var row struct {
		State     string
		ReceiptTx string `gorm:"column:receipt_tx"`
		DisputeTx string `gorm:"column:dispute_tx"`
	}
	norm := func(v string) string { return strings.TrimPrefix(strings.ToLower(v), "0x") }
	err := s.cfg.DB.WithContext(ctx).Raw(`SELECT state, receipt_tx, dispute_tx FROM embassy_chain_anchors
		WHERE agreement_id = ? AND report_id = ?`, norm(r.AgreementID), norm(r.ReportID)).Scan(&row).Error
	if err != nil || (row.State != "confirmed" && row.State != "disputed") {
		return false
	}
	col, ev, tx := "receipt_tx", EvReceiptConfirmed, row.ReceiptTx
	if r.Status == InboundDisputed {
		col, ev, tx = "dispute_tx", EvReportDisputed, row.DisputeTx
	}
	want := "confirmed"
	if r.Status == InboundDisputed {
		want = "disputed"
	}
	if row.State != want {
		return true
	}
	if tx == "" {
		return false // projected before the tx column existed: the task records it
	}
	res := s.cfg.DB.WithContext(ctx).Model(&InboundReport{}).Where("report_id = ? AND "+col+" = ''", norm(r.ReportID)).Update(col, tx)
	if res.Error == nil && res.RowsAffected == 1 {
		s.audit(ctx, ev, s.self(), map[string]string{"agreement_id": r.AgreementID, "report_id": r.ReportID, "tx": tx, "source": "projection"})
	}
	return true
}

// settleQueued queues confirmReceipt / disputeReport for one inbound report
// (idempotent per report) and records the tx once the task was sent.
func (s *Service) settleQueued(ctx context.Context, agreementID, uid, rid, status, recomputed string) {
	aid := "0x" + strings.TrimPrefix(strings.ToLower(agreementID), "0x")
	rep := "0x" + strings.TrimPrefix(strings.ToLower(rid), "0x")
	var (
		taskID   string
		err      error
		col, ev  = "receipt_tx", EvReceiptConfirmed
		computed = ""
	)
	if status == InboundDisputed {
		col, ev = "dispute_tx", EvReportDisputed
		computed = "0x" + strings.TrimPrefix(strings.ToLower(recomputed), "0x")
		taskID, err = s.cfg.Anchor.DisputeReport(ctx, aid, rep, computed)
	} else {
		taskID, err = s.cfg.Anchor.ConfirmReceipt(ctx, aid, rep)
	}
	if err != nil {
		return
	}
	st, err := s.cfg.Anchor.TaskStatus(ctx, taskID)
	if err != nil || st.TxHash == "" || (st.Status != "sent" && st.Status != "confirmed") {
		return
	}
	res := s.cfg.DB.WithContext(ctx).Model(&InboundReport{}).Where("report_id = ? AND "+col+" = ''", strings.TrimPrefix(rep, "0x")).
		Update(col, st.TxHash)
	if res.Error == nil && res.RowsAffected == 1 {
		refs := map[string]string{"agreement_id": agreementID, "report_id": rid, "tx": st.TxHash, "task_id": taskID}
		if uid != "" {
			refs["report_uid"] = uid
		}
		if computed != "" {
			refs["computed_hash"] = recomputed
		}
		s.audit(ctx, ev, s.self(), refs)
	}
}
