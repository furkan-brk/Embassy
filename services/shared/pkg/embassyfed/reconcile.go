// Brings local agreements in line with the chain.

package embassyfed

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// F-FED-06 / F-FED-10: the agreement status of this node is derived from
// the FINALIZED chain projection (embassy_chain_agreements, written by the
// chaintq Projector from EmbassyAgreements events). Local writes only record
// what was sent (tx hashes); Reconcile turns finalized facts into status.
// Reconcile is idempotent and rebuilds the same table from the projection.

type chainAgreementRow struct {
	AgreementID   string `gorm:"column:agreement_id"`
	RequesterAddr string `gorm:"column:requester_addr"`
	ProviderAddr  string `gorm:"column:provider_addr"`
	TemplateHash  string `gorm:"column:template_hash"`
	TermsHash     string `gorm:"column:terms_hash"`
	ValidUntil    int64  `gorm:"column:valid_until"` // unix seconds
	MaxRuns       int    `gorm:"column:max_runs"`
	Confirmed     int    `gorm:"column:confirmed"`
	Status        string `gorm:"column:status"`
	ProposeTx     string `gorm:"column:propose_tx"`
	DecisionTx    string `gorm:"column:decision_tx"`
	CancelTx      string `gorm:"column:cancel_tx"`
}

func (chainAgreementRow) TableName() string { return "embassy_chain_agreements" }

type pendingRow struct {
	AgreementID string `gorm:"column:agreement_id;primaryKey"`
	FromPeer    string `gorm:"column:from_peer"`
	Terms       string `gorm:"column:terms"`
	TermsHash   string `gorm:"column:terms_hash"`
	Template    string `gorm:"column:template"`
	State       string `gorm:"column:state"`
	Reason      string `gorm:"column:reason"`
	ReceivedAt  int64  `gorm:"column:received_at"`
}

func (pendingRow) TableName() string { return "embassy_pending_terms" }

// localStatus maps the finalized chain status to report_agreements.status.
// Fulfilled (maxRuns confirmed) ends the agreement: no new runs, shown as
// expired with chain_status "fulfilled".
func localStatus(chainStatus string, validUntilMs, nowMs int64) string {
	switch chainStatus {
	case "active":
		if validUntilMs > 0 && nowMs >= validUntilMs {
			return string(embassyports.AgreementExpired)
		}
		return string(embassyports.AgreementActive)
	case "rejected", "cancelled":
		return chainStatus
	case "fulfilled":
		return string(embassyports.AgreementExpired)
	}
	return string(embassyports.AgreementProposed)
}

// CancelWindow is the contract's CANCEL_WINDOW: a cancellation request
// lapses unless the other party also asks within it (ADR-K16 §2.5).
const CancelWindow = 14 * 24 * time.Hour

// chainNowMs is the clock agreement expiry is judged on: the timestamp of
// the last finalized block the listener processed, as the contract judges
// it (F-FED-08). Before the listener has recorded one, the node clock.
func (s *Service) chainNowMs(ctx context.Context) int64 {
	var ts int64
	s.cfg.DB.WithContext(ctx).Raw(`SELECT COALESCE(MAX(finalized_block_time), 0) FROM embassy_chain_checkpoint`).Scan(&ts)
	if ts <= 0 {
		return s.now().UnixMilli()
	}
	return ts * 1000
}

// cancelRequests reads the finalized cancellation requests of one agreement:
// parties (sorted, comma separated) and when the window of the first one
// ends (unix ms; 0 = none).
func (s *Service) cancelRequests(ctx context.Context, id string) (string, int64) {
	var reqs []struct {
		ByAddr      string `gorm:"column:by_addr"`
		RequestedAt int64  `gorm:"column:requested_at"`
	}
	s.cfg.DB.WithContext(ctx).Raw(`SELECT by_addr, requested_at FROM embassy_chain_cancel_requests WHERE agreement_id = ?
		ORDER BY by_addr`, id).Scan(&reqs)
	if len(reqs) == 0 {
		return "", 0
	}
	by := make([]string, 0, len(reqs))
	first := int64(0)
	for _, r := range reqs {
		by = append(by, r.ByAddr)
		if r.RequestedAt > 0 && (first == 0 || r.RequestedAt < first) {
			first = r.RequestedAt
		}
	}
	ends := int64(0)
	if first > 0 {
		ends = first*1000 + CancelWindow.Milliseconds()
	}
	return strings.Join(by, ","), ends
}

// Reconcile applies the finalized projection to every agreement of this
// node, verifies pending terms first, and audits each status change.
func (s *Service) Reconcile(ctx context.Context) error {
	if err := s.ExpirePairings(ctx); err != nil {
		return err
	}
	if err := s.VerifyPending(ctx); err != nil {
		return err
	}
	var rows []agreementRow
	if err := s.cfg.DB.WithContext(ctx).Find(&rows).Error; err != nil {
		return err
	}
	nowMs := s.chainNowMs(ctx)
	for _, r := range rows {
		var c chainAgreementRow
		found := s.cfg.DB.WithContext(ctx).Where("agreement_id = ?", r.AgreementID).Limit(1).Find(&c).RowsAffected == 1
		next := agreementRow(r)
		if found {
			next.ChainStatus = c.Status
			next.RunsConfirmed = c.Confirmed
			if c.DecisionTx != "" {
				next.DecisionTx = c.DecisionTx
			}
			if c.CancelTx != "" {
				next.CancelTx = c.CancelTx
			}
			if next.ProposeTx == "" {
				next.ProposeTx = c.ProposeTx
			}
		} else {
			next.ChainStatus = ""
		}
		next.CancelRequestedBy, next.CancelWindowEndsAt = s.cancelRequests(ctx, r.AgreementID)
		next.Status = localStatus(next.ChainStatus, next.ValidUntil, nowMs)
		if next.RunsConfirmed > next.RunsApproved {
			next.RunsApproved = next.RunsConfirmed // CHECK runs_confirmed <= runs_approved
		}
		if next.Status == r.Status && next.ChainStatus == r.ChainStatus && next.RunsConfirmed == r.RunsConfirmed &&
			next.DecisionTx == r.DecisionTx && next.CancelTx == r.CancelTx && next.ProposeTx == r.ProposeTx &&
			next.CancelRequestedBy == r.CancelRequestedBy && next.CancelWindowEndsAt == r.CancelWindowEndsAt {
			continue
		}
		res := s.cfg.DB.WithContext(ctx).Model(&agreementRow{}).Where("agreement_id = ? AND version = ?", r.AgreementID, r.Version).
			Updates(map[string]any{"status": next.Status, "chain_status": next.ChainStatus, "runs_confirmed": next.RunsConfirmed,
				"runs_approved": next.RunsApproved, "decision_tx": next.DecisionTx, "cancel_tx": next.CancelTx,
				"propose_tx": next.ProposeTx, "cancel_requested_by": next.CancelRequestedBy,
				"cancel_window_ends_at": next.CancelWindowEndsAt, "version": r.Version + 1})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue // changed concurrently; the next pass picks it up
		}
		if next.Status != r.Status {
			s.audit(ctx, statusEvent(next.Status, next.ChainStatus), "chain", map[string]string{"agreement": "0x" + r.AgreementID,
				"from": r.Status, "to": next.Status, "chain_status": next.ChainStatus})
		}
		if s.cfg.OnStatus != nil && (next.Status != r.Status || next.ChainStatus != r.ChainStatus ||
			next.CancelRequestedBy != r.CancelRequestedBy) {
			next.Version = r.Version + 1
			s.cfg.OnStatus(ctx, next.view())
		}
	}
	return nil
}

func statusEvent(status, chainStatus string) string {
	switch {
	case status == "active":
		return EvAgreementActivated
	case status == "rejected":
		return EvAgreementRejected
	case status == "cancelled":
		return EvAgreementCancelled
	case status == "expired" && chainStatus != "fulfilled":
		return EvAgreementExpired
	}
	return EvAgreementStateChange
}

// VerifyPending turns received terms into agreements once the finalized
// proposal exists: same termsHash, requester = sender, provider = this node,
// template hash recomputed from the received definition. Anything else is
// TERMS_MISMATCH and the agreement never becomes visible (F-FED-06).
func (s *Service) VerifyPending(ctx context.Context) error {
	var pend []pendingRow
	if err := s.cfg.DB.WithContext(ctx).Where("state = ?", "waiting").Find(&pend).Error; err != nil {
		return err
	}
	for _, p := range pend {
		var c chainAgreementRow
		if s.cfg.DB.WithContext(ctx).Where("agreement_id = ?", p.AgreementID).Limit(1).Find(&c).RowsAffected == 0 {
			continue // not finalized yet: keep waiting
		}
		var t canon.Terms
		var tpl TemplateDef
		reason := ""
		if json.Unmarshal([]byte(p.Terms), &t) != nil || json.Unmarshal([]byte(p.Template), &tpl) != nil {
			reason = "stored terms unreadable"
		}
		var th [32]byte
		if reason == "" {
			var err error
			if th, err = canon.TermsHash(t); err != nil {
				reason = "terms not canonicalizable"
			}
		}
		tplHash, _ := HashTemplate(tpl)
		switch {
		case reason != "":
		case hexNo0x(th) != c.TermsHash:
			reason = "terms hash differs from the finalized proposal"
		case c.RequesterAddr != addr(p.FromPeer) || c.ProviderAddr != s.self():
			reason = "parties differ from the finalized proposal"
		case tplHash != c.TemplateHash || "0x"+tplHash != strings.ToLower(t.TemplateHash):
			reason = "template differs from the finalized proposal"
		case t.ValidUntil != c.ValidUntil || int(t.MaxRuns) != c.MaxRuns:
			reason = "validUntil/maxRuns differ from the finalized proposal"
		}
		if reason != "" {
			// Tell the requester (UC-08 E1): the ACK of the terms message may
			// already have gone out before the proposal was finalized.
			err := s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				if err := tx.Model(&pendingRow{}).Where("agreement_id = ? AND state = ?", p.AgreementID, "waiting").
					Updates(map[string]any{"state": "mismatch", "reason": reason}).Error; err != nil {
					return err
				}
				peer, err := GetPeer(ctx, tx, p.FromPeer)
				if err != nil || peer == nil || peer.Endpoint == "" {
					return err
				}
				_, err = Enqueue(tx, p.FromPeer, peer.Endpoint, kindTermsMismatch,
					mismatchBody{AgreementID: "0x" + p.AgreementID, Reason: reason})
				return err
			})
			if err != nil {
				return err
			}
			s.notify()
			s.audit(ctx, EvAgreementMismatch, p.FromPeer, map[string]string{"agreement": "0x" + p.AgreementID,
				"peer": p.FromPeer, "reason": reason, "code": "TERMS_MISMATCH"})
			continue
		}
		warnings := s.feasibility(ctx, t, tpl)
		err := s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if _, err := storeTemplate(ctx, tx, tpl, s.now().UnixMilli()); err != nil {
				return err
			}
			row, err := rowFromTerms(t, th, roleProvider, p.FromPeer)
			if err != nil {
				return err
			}
			row.TermsDelivered = true
			if len(warnings) > 0 {
				raw, _ := json.Marshal(warnings)
				row.Feasibility = string(raw)
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			return tx.Model(&pendingRow{}).Where("agreement_id = ?", p.AgreementID).Update("state", "verified").Error
		})
		if err != nil {
			return err
		}
		s.audit(ctx, EvAgreementReceived, p.FromPeer, map[string]string{"agreement": "0x" + p.AgreementID, "peer": p.FromPeer,
			"terms_hash": c.TermsHash, "warnings": fmt.Sprint(len(warnings))})
	}
	return nil
}

// feasibility is the provider-side pre-check (advice for the Officer, F-FED-06).
func (s *Service) feasibility(ctx context.Context, t canon.Terms, tpl TemplateDef) []string {
	var out []string
	if t.Schedule != "" {
		if _, err := cron.ParseStandard(t.Schedule); err != nil {
			out = append(out, "schedule is not a valid cron expression")
		}
	}
	if b, ok := t.Conditions["cloudLlm"].(bool); ok && b {
		out = append(out, "the requester allows a cloud model: the provider Admin must opt in before any run (ADR-K09)")
	}
	if mb, ok := t.Conditions["maxBytes"].(float64); ok && mb > 0 && int(mb) < tpl.MaxBytes {
		out = append(out, "conditions.maxBytes is below the template's maxBytes")
	}
	if s.cfg.Feasibility != nil {
		out = append(out, s.cfg.Feasibility(ctx, t, tpl)...)
	}
	return out
}
