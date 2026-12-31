// Dispute an Officer raises on a received report.

package embassyfed

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
)

var manualDisputeType = eip712.ManualDisputeType

// FinalizedManualDispute reads the transaction hash recorded by the chain projector.
func (s *Service) FinalizedManualDispute(ctx context.Context, agreementID, reportID string) (string, error) {
	var dispute struct{ TxHash string }
	err := s.cfg.DB.WithContext(ctx).Table("embassy_manual_disputes").Select("tx_hash").
		Where("agreement_id = ? AND report_id = ?", agreementID, reportID).Scan(&dispute).Error
	return dispute.TxHash, err
}

// ManualDispute prepares or submits an Officer dispute for a confirmed receipt
// (F-DLV-09). Any report the requester accepted can be contested with a
// reason: verified or verified_with_violations. A disputed report already
// carries an automatic on-chain dispute and cannot be disputed again here.
func (s *Service) ManualDispute(ctx context.Context, actor, id, reason string, deadline int64, signature string) (map[string]any, error) {
	report, err := s.Inbound(ctx, id)
	if err != nil {
		return nil, err
	}
	agreement, err := s.getRow(ctx, s.cfg.DB, report.AgreementID)
	if err != nil {
		return nil, err
	}
	if agreement.LocalRole != roleRequester || !manuallyDisputable(report.Status) {
		return nil, embassyports.ErrInvalidState
	}
	txHash, err := s.FinalizedManualDispute(ctx, report.AgreementID, report.ReportID)
	if err != nil {
		return nil, err
	}
	if txHash != "" {
		return map[string]any{"status": "confirmed", "txHash": txHash}, nil
	}
	var anchor struct{ State string }
	if err := s.cfg.DB.WithContext(ctx).Table("embassy_chain_anchors").Select("state").
		Where("agreement_id = ? AND report_id = ?", report.AgreementID, report.ReportID).Scan(&anchor).Error; err != nil {
		return nil, err
	}
	if anchor.State != "confirmed" {
		return nil, embassyports.ErrInvalidState
	}
	queue, ok := s.cfg.Anchor.(interface {
		ManuallyDisputeReport(context.Context, string, string, string, string, string) (string, error)
	})
	if !ok {
		return nil, ErrNoChain
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > 1024 {
		return nil, ErrBadInput
	}
	reasonHash := ReasonHash(reason)
	aid, err := h32(report.AgreementID)
	if err != nil {
		return nil, err
	}
	rid, err := h32(report.ReportID)
	if err != nil {
		return nil, err
	}
	domain, err := s.domain()
	if err != nil {
		return nil, err
	}
	now := s.now()
	if signature == "" {
		deadline = now.Add(15 * time.Minute).Unix()
	}
	if deadline <= now.Unix() || deadline > now.Add(15*time.Minute).Unix() {
		return nil, ErrSignatureExpired
	}
	digest, err := eip712.Digest(domain, manualDisputeType, aid, rid, reasonHash, big.NewInt(deadline))
	if err != nil {
		return nil, err
	}
	aidHex, ridHex, reasonHex := "0x"+report.AgreementID, "0x"+report.ReportID, "0x"+hexNo0x(reasonHash)
	if signature == "" {
		return map[string]any{"needsSignature": true, "digest": digest.Hex(), "deadline": deadline,
			"typedData": map[string]any{"primaryType": manualDisputeType.Name,
				"domain":  map[string]any{"name": domain.Name, "version": domain.Version, "chainId": domain.ChainID.String(), "verifyingContract": domain.VerifyingContract.Hex()},
				"types":   map[string]any{"EIP712Domain": typedFields([]eip712.Field{{Name: "name", Type: "string"}, {Name: "version", Type: "string"}, {Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"}}), manualDisputeType.Name: typedFields(manualDisputeType.Fields)},
				"message": map[string]string{"agreementId": aidHex, "reportId": ridHex, "reasonHash": reasonHex, "deadline": strconv.FormatInt(deadline, 10)}}}, nil
	}
	signer, err := s.VerifyOfficer(ctx, digest.Hex(), signature, deadline)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(signer, actor) {
		return nil, ErrNotOfficer
	}
	taskID, err := queue.ManuallyDisputeReport(ctx, aidHex, ridHex, reasonHex, strconv.FormatInt(deadline, 10), signature)
	if err != nil {
		return nil, err
	}
	s.audit(ctx, "REPORT_MANUAL_DISPUTE_SUBMITTED", actor, map[string]string{"agreement_id": aidHex, "report_id": ridHex, "reason_hash": reasonHex, "task_id": taskID})
	return map[string]any{"status": "pending", "taskId": taskID}, nil
}

// manuallyDisputable: the inbound outcomes an Officer may contest by hand.
func manuallyDisputable(status string) bool {
	return status == InboundVerified || status == InboundVerifiedViolations
}

func typedFields(fields []eip712.Field) []map[string]string {
	out := make([]map[string]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, map[string]string{"name": f.Name, "type": f.Type})
	}
	return out
}
