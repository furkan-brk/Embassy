// Officer decision on a report: the message to sign, signature check,
// approve or reject with a rerun.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Officer approval and delivery of agreement reports (EPIC 7, F-DLV-01..06).
// Platform (non-agreement) reports keep the admin approval path.

// ReportFederation is the node's agreement service for reports
// (*embassyfed.Service satisfies it).
type ReportFederation interface {
	ApprovalDigest(ctx context.Context, agreementID, uid, contentHash string, deadline int64) (string, int64, error)
	RejectDigest(ctx context.Context, agreementID, uid, contentHash string, rerun bool, reason string, deadline int64) (string, int64, error)
	VerifyOfficer(ctx context.Context, digestHex, sigHex string, deadline int64) (string, error)
	// AnchorReport queues (ticket.TaskID) or sends (ticket.TxHash) the anchor.
	AnchorReport(ctx context.Context, actor, agreementID, uid, contentHash string, deadline int64, sigHex string) (embassyports.TxTicket, error)
	// AnchorTaskStatus follows a queued anchor; ReleaseRun gives back the run
	// of an anchor whose send failed (K-05).
	AnchorTaskStatus(ctx context.Context, taskID string) (embassyports.ChainTask, error)
	ReleaseRun(ctx context.Context, agreementID string)
	AnchorState(ctx context.Context, agreementID, uid string) (state, contentHash string, err error)
}

// Decisions (F-DLV-03).
const (
	DecisionApprove     = "approve"
	DecisionReject      = "reject"
	DecisionRejectRerun = "reject_rerun"
)

var (
	// ErrNotAgreementReport: the Officer flow is for agreement reports.
	ErrNotAgreementReport = errors.New("embassy: report does not belong to an agreement")
	// ErrDecisionState: the report is not waiting for a decision.
	ErrDecisionState = errors.New("embassy: report is not pending approval")
	// ErrReasonRequired: reject and reject_rerun need a reason.
	ErrReasonRequired = errors.New("embassy: a reason is required")
	// ErrTamper: stored content no longer matches the approved / anchored
	// hash, or the template / size changed (catalogue TAMPER_DETECTED).
	ErrTamper = errors.New("embassy: report content does not match its approved hash")
)

// DefaultApprovalWindow voids a draft nobody decided on (F-DLV-01).
const DefaultApprovalWindow = 7 * 24 * time.Hour

// MaxPageSize bounds the approval queue page.
const MaxPageSize = 50

// Reminder thresholds (F-DLV-01): a panel notification at 24 h and at 72 h.
var reminderAt = []time.Duration{24 * time.Hour, 72 * time.Hour}

// PendingDrafts is the Officer's queue, oldest first (F-DLV-01).
func (r *Runner) PendingDrafts(page, size int) ([]Report, int, error) {
	if size <= 0 {
		size = 20
	}
	if size > MaxPageSize {
		size = MaxPageSize
	}
	if page < 1 {
		page = 1
	}
	all, err := r.store.ListReports(func(x Report) bool { return x.State == StateReportPendingApproval })
	if err != nil {
		return nil, 0, err
	}
	from := (page - 1) * size
	if from >= len(all) {
		return []Report{}, len(all), nil
	}
	to := from + size
	if to > len(all) {
		to = len(all)
	}
	return all[from:to], len(all), nil
}

// SigningRequest is what the client asks the Officer's wallet to sign.
type SigningRequest struct {
	ReportID    string         `json:"report_id"`
	AgreementID string         `json:"agreement_id"`
	ReportID32  string         `json:"onchain_report_id,omitempty"`
	ContentHash string         `json:"content_hash"`
	Decision    string         `json:"decision"`
	Reason      string         `json:"reason,omitempty"`
	Digest      string         `json:"digest"`
	Deadline    int64          `json:"deadline"`
	TypedData   map[string]any `json:"typed_data,omitempty"`
}

// reportTypedDataProvider is the optional eth_signTypedData_v4 payload
// extension implemented by *embassyfed.Service (F-DLV-02, F-UI-13).
type reportTypedDataProvider interface {
	ApprovalTypedData(ctx context.Context, agreementID, uid, contentHash string, deadline int64) (map[string]any, error)
	RejectTypedData(ctx context.Context, agreementID, uid, contentHash string, rerun bool, reason string, deadline int64) (map[string]any, error)
}

func (r *Runner) agreementReport(uid string) (Report, error) {
	rep, ok, err := r.store.LoadReport(uid)
	if err != nil {
		return Report{}, err
	}
	if !ok {
		return Report{}, ErrReportNotFound
	}
	if rep.AgreementID == "" {
		return Report{}, ErrNotAgreementReport
	}
	return rep, nil
}

// contentCheck recomputes the content hash of the stored report.
func contentCheck(rep Report) error {
	format := rep.Format
	if format == "" {
		format = "text"
	}
	h, err := canon.ReportContentHash(format, []byte(rep.Summary))
	if err != nil || !strings.EqualFold(h, rep.ContentHash) {
		return fmt.Errorf("%w: stored content hashes to %s, report says %s", ErrTamper, h, rep.ContentHash)
	}
	return nil
}

func (r *Runner) digestFor(ctx context.Context, fed ReportFederation, rep Report, decision, reason string, deadline int64) (string, int64, error) {
	switch decision {
	case DecisionApprove:
		return fed.ApprovalDigest(ctx, rep.AgreementID, rep.UID, rep.ContentHash, deadline)
	case DecisionReject, DecisionRejectRerun:
		if strings.TrimSpace(reason) == "" {
			return "", 0, ErrReasonRequired
		}
		return fed.RejectDigest(ctx, rep.AgreementID, rep.UID, rep.ContentHash, decision == DecisionRejectRerun, oneLine(reason, MaxRerunNote), deadline)
	}
	return "", 0, fmt.Errorf("%w: decision must be approve, reject or reject_rerun", ErrInvalidBinding)
}

// DecisionRequest builds the message to sign (F-DLV-02: built on the node,
// never taken from the client).
func (r *Runner) DecisionRequest(ctx context.Context, fed ReportFederation, uid, decision, reason string) (SigningRequest, error) {
	rep, err := r.agreementReport(uid)
	if err != nil {
		return SigningRequest{}, err
	}
	if rep.State != StateReportPendingApproval {
		return SigningRequest{}, ErrDecisionState
	}
	dg, dl, err := r.digestFor(ctx, fed, rep, decision, reason, 0)
	if err != nil {
		return SigningRequest{}, err
	}
	cleanReason := oneLine(reason, MaxRerunNote)
	sr := SigningRequest{ReportID: uid, AgreementID: rep.AgreementID, ContentHash: rep.ContentHash, Decision: decision,
		Reason: cleanReason, Digest: dg, Deadline: dl}
	if tdp, ok := fed.(reportTypedDataProvider); ok {
		var td map[string]any
		switch decision {
		case DecisionApprove:
			td, err = tdp.ApprovalTypedData(ctx, rep.AgreementID, rep.UID, rep.ContentHash, dl)
		case DecisionReject, DecisionRejectRerun:
			td, err = tdp.RejectTypedData(ctx, rep.AgreementID, rep.UID, rep.ContentHash, decision == DecisionRejectRerun, cleanReason, dl)
		}
		if err != nil {
			return SigningRequest{}, err
		}
		sr.TypedData = td
		if msg, ok := td["message"].(map[string]any); ok {
			if rid, ok := msg["reportId"].(string); ok && rid != "" {
				sr.ReportID32 = rid
			}
		}
	}
	return sr, nil
}

// Decision is the signed Officer decision.
type Decision struct {
	Decision  string `json:"decision"`
	Reason    string `json:"reason"`
	Deadline  int64  `json:"deadline"`
	Signature string `json:"signature"`
}

// Decide applies a signed Officer decision (F-DLV-03): approve anchors the
// report (anchoring until finalized), reject closes it, reject_rerun closes
// it and runs again. Exactly one decision wins (CAS on the report).
func (r *Runner) Decide(ctx context.Context, fed ReportFederation, uid string, d Decision) (Report, error) {
	if fed == nil {
		return Report{}, ErrNoBindSource
	}
	rep, err := r.agreementReport(uid)
	if err != nil {
		return Report{}, err
	}
	if rep.State != StateReportPendingApproval {
		return Report{}, ErrDecisionState
	}
	if err := contentCheck(rep); err != nil {
		r.markTampered(ctx, uid, err)
		return Report{}, err
	}
	dg, _, err := r.digestFor(ctx, fed, rep, d.Decision, d.Reason, d.Deadline)
	if err != nil {
		return Report{}, err
	}
	officer, err := fed.VerifyOfficer(ctx, dg, d.Signature, d.Deadline)
	if err != nil {
		return Report{}, err
	}
	reason := oneLine(d.Reason, MaxRerunNote)
	switch d.Decision {
	case DecisionRejectRerun:
		next, err := r.RejectRerun(ctx, uid, reason, officer)
		if err == nil {
			_ = r.store.UpdateReport(uid, func(x *Report) error { x.DecisionBy = officer; return nil })
		}
		return next, err
	case DecisionReject:
		err := r.store.UpdateReport(uid, func(x *Report) error {
			if x.State != StateReportPendingApproval {
				return ErrDecisionState
			}
			x.State, x.LastError, x.DecisionBy = StateReportRejected, reason, officer
			return nil
		})
		if err != nil {
			return Report{}, err
		}
		r.audit(ctx, "REPORT_REJECTED", map[string]string{"report_uid": uid, "agreement_id": rep.AgreementID, "officer": officer})
		out, _, err := r.store.LoadReport(uid)
		return out, err
	}
	// approve: claim the report first, then anchor; a failed chain call (now,
	// or later for a queued anchor — ReconcileAnchors) puts it back in the
	// approval queue.
	now := r.now()
	err = r.store.UpdateReport(uid, func(x *Report) error {
		if x.State != StateReportPendingApproval {
			return ErrDecisionState
		}
		x.State, x.DecisionBy, x.ApprovedHash, x.ApprovedBy, x.ApprovedAt = StateReportAnchoring, officer, x.ContentHash, officer, &now
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	ticket, err := fed.AnchorReport(ctx, officer, rep.AgreementID, uid, rep.ContentHash, d.Deadline, d.Signature)
	if err != nil {
		r.unclaim(uid, err.Error())
		return Report{}, err
	}
	_ = r.store.UpdateReport(uid, func(x *Report) error { x.AnchorTx, x.AnchorTask = ticket.TxHash, ticket.TaskID; return nil })
	r.audit(ctx, "REPORT_APPROVED", map[string]string{"report_uid": uid, "agreement_id": rep.AgreementID, "officer": officer,
		"content_hash": rep.ContentHash, "anchor_tx": ticket.TxHash, "anchor_task": ticket.TaskID})
	out, _, err := r.store.LoadReport(uid)
	return out, err
}

// unclaim puts an anchoring report back in the approval queue.
func (r *Runner) unclaim(uid, cause string) {
	_ = r.store.UpdateReport(uid, func(x *Report) error {
		x.State, x.DecisionBy, x.ApprovedHash, x.ApprovedBy, x.ApprovedAt = StateReportPendingApproval, "", "", "", nil
		x.AnchorTx, x.AnchorTask = "", ""
		x.LastError = "anchor failed: " + cause
		return nil
	})
}

func (r *Runner) markTampered(ctx context.Context, uid string, cause error) {
	_ = r.store.UpdateReport(uid, func(x *Report) error {
		x.State, x.LastError = StateReportTampered, cause.Error()
		return nil
	})
	r.audit(ctx, "TAMPER_DETECTED", map[string]string{"report_uid": uid})
	if r.OnTamper != nil {
		r.OnTamper(context.Background(), uid)
	}
}

// ReconcileAnchors moves anchoring reports to approved (deliverable) once
// their anchor is finalized with the approved hash (F-DLV-03: no delivery
// before a finalized anchor).
func (r *Runner) ReconcileAnchors(ctx context.Context, fed ReportFederation) error {
	if fed == nil {
		return nil
	}
	list, err := r.store.ListReports(func(x Report) bool { return x.State == StateReportAnchoring })
	if err != nil {
		return err
	}
	for _, rep := range list {
		// A queued anchor: record its tx once sent; a failed send goes back
		// to the approval queue and gives the run back.
		if rep.AnchorTask != "" && rep.AnchorTx == "" {
			t, err := fed.AnchorTaskStatus(ctx, rep.AnchorTask)
			if err == nil && (t.Status == "failed" || t.Status == "reverted") {
				fed.ReleaseRun(ctx, rep.AgreementID)
				r.unclaim(rep.UID, t.Status+": "+t.Error)
				r.audit(ctx, "REPORT_ANCHOR_FAILED", map[string]string{"report_uid": rep.UID, "agreement_id": rep.AgreementID,
					"anchor_task": rep.AnchorTask})
				continue
			}
			if err == nil && t.TxHash != "" {
				_ = r.store.UpdateReport(rep.UID, func(x *Report) error { x.AnchorTx = t.TxHash; return nil })
			}
		}
		state, hash, err := fed.AnchorState(ctx, rep.AgreementID, rep.UID)
		if err != nil || state == "" {
			continue
		}
		if !strings.EqualFold(hash, rep.ApprovedHash) {
			r.markTampered(ctx, rep.UID, fmt.Errorf("%w: anchored %s, approved %s", ErrTamper, hash, rep.ApprovedHash))
			continue
		}
		now := r.now()
		_ = r.store.UpdateReport(rep.UID, func(x *Report) error {
			if x.State == StateReportAnchoring {
				x.State, x.AnchoredAt, x.NextAttemptAt = StateReportApproved, &now, time.Time{}
			}
			return nil
		})
		r.audit(ctx, "REPORT_ANCHORED", map[string]string{"report_uid": rep.UID, "agreement_id": rep.AgreementID, "content_hash": hash})
	}
	return nil
}

// VoidExpired voids drafts older than window or whose agreement no longer
// allows delivery (F-DLV-01). open reports whether the agreement is still
// usable; nil skips that check.
func (r *Runner) VoidExpired(ctx context.Context, window time.Duration, open func(ctx context.Context, agreementID string, now time.Time) bool) (int, error) {
	if window <= 0 {
		window = DefaultApprovalWindow
	}
	now := r.now()
	list, err := r.store.ListReports(func(x Report) bool { return x.State == StateReportPendingApproval })
	if err != nil {
		return 0, err
	}
	n := 0
	for _, rep := range list {
		reason := ""
		switch {
		case now.Sub(rep.FinishedAt) > window:
			reason = "approval window passed"
		case rep.AgreementID != "" && open != nil && !open(ctx, rep.AgreementID, now):
			reason = "agreement no longer allows delivery"
		}
		if reason == "" {
			continue
		}
		err := r.store.UpdateReport(rep.UID, func(x *Report) error {
			if x.State != StateReportPendingApproval {
				return ErrDecisionState
			}
			x.State, x.VoidReason = StateReportVoid, reason
			return nil
		})
		if err != nil {
			continue
		}
		n++
		r.audit(ctx, "REPORT_VOIDED", map[string]string{"report_uid": rep.UID, "agreement_id": rep.AgreementID, "reason": reason})
	}
	return n, nil
}

// RemindPending records a reminder for each draft waiting 24 h and again at
// 72 h (F-DLV-01, FR-H4). The event reaches the Officers through the panel's
// notifications and live stream. It returns how many reminders were due.
func (r *Runner) RemindPending(ctx context.Context) (int, error) {
	now := r.now()
	list, err := r.store.ListReports(func(x Report) bool { return x.State == StateReportPendingApproval })
	if err != nil {
		return 0, err
	}
	due := 0
	for _, rep := range list {
		if rep.RemindersSent >= len(reminderAt) || now.Sub(rep.FinishedAt) < reminderAt[rep.RemindersSent] {
			continue
		}
		if err := r.store.UpdateReport(rep.UID, func(x *Report) error { x.RemindersSent++; return nil }); err == nil {
			due++
			r.audit(ctx, "APPROVAL_REMINDER", map[string]string{"report_uid": rep.UID, "agreement_id": rep.AgreementID,
				"waiting_hours": fmt.Sprint(int(reminderAt[rep.RemindersSent].Hours()))})
		}
	}
	return due, nil
}

// ApprovalLoop runs reminders, voiding and anchor reconciliation every tick.
func (r *Runner) ApprovalLoop(ctx context.Context, tick time.Duration, fed func() ReportFederation,
	open func(ctx context.Context, agreementID string, now time.Time) bool) {
	if tick <= 0 {
		tick = time.Minute
	}
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		if f := fed(); f != nil {
			if err := r.ReconcileAnchors(ctx, f); err != nil {
				log.Printf("embassy: anchor reconcile: %v", err)
			}
		}
		if _, err := r.VoidExpired(ctx, DefaultApprovalWindow, open); err != nil {
			log.Printf("embassy: void expired: %v", err)
		}
		if _, err := r.RemindPending(ctx); err != nil {
			log.Printf("embassy: approval reminders: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// GuardFederation is what the pre-delivery check reads.
type GuardFederation interface {
	AnchorState(ctx context.Context, agreementID, uid string) (state, contentHash string, err error)
	CheckDeliveryAllowed(ctx context.Context, agreementID string, now time.Time) error
}

// AgreementFacts are the agreement values the pre-delivery check compares.
type AgreementFacts struct {
	TemplateHash string
	MaxBytes     int
}

// DeliveryGuard is the last check before every delivery attempt (F-DLV-05):
// stored hash == approved hash == finalized anchored hash, same template,
// within the size limit, and the agreement still allows delivery. A
// mismatch wraps ErrTamper.
func DeliveryGuard(fed GuardFederation, facts func(ctx context.Context, agreementID string) (AgreementFacts, error)) func(ctx context.Context, rep Report) error {
	return func(ctx context.Context, rep Report) error {
		if rep.AgreementID == "" {
			return nil
		}
		if err := contentCheck(rep); err != nil {
			return err
		}
		if !strings.EqualFold(rep.ContentHash, rep.ApprovedHash) {
			return fmt.Errorf("%w: content %s, approved %s", ErrTamper, rep.ContentHash, rep.ApprovedHash)
		}
		state, anchored, err := fed.AnchorState(ctx, rep.AgreementID, rep.UID)
		if err != nil {
			return err
		}
		if state == "" {
			return errors.New("anchor is not finalized yet")
		}
		if !strings.EqualFold(anchored, rep.ApprovedHash) {
			return fmt.Errorf("%w: anchored %s, approved %s", ErrTamper, anchored, rep.ApprovedHash)
		}
		if facts != nil {
			f, err := facts(ctx, rep.AgreementID)
			if err != nil {
				return err
			}
			if rep.TemplateHash != "" && !strings.EqualFold(strings.TrimPrefix(f.TemplateHash, "0x"), strings.TrimPrefix(rep.TemplateHash, "0x")) {
				return fmt.Errorf("%w: template changed", ErrTamper)
			}
			if f.MaxBytes > 0 && len(rep.Summary) > f.MaxBytes {
				return fmt.Errorf("%w: %d bytes over the %d-byte limit", ErrTamper, len(rep.Summary), f.MaxBytes)
			}
		}
		return fed.CheckDeliveryAllowed(ctx, rep.AgreementID, time.Now())
	}
}
