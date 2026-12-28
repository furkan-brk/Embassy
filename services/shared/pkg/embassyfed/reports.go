// A report's way to the partner: approval, anchor, envelope, check and
// receipt.

package embassyfed

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"gorm.io/gorm"
)

// Report approval, anchoring and delivery between nodes (EPIC 7).
//
// Provider: the Officer signs ReportApproval (EIP-712, checked again by
// EmbassyAgreements.anchorReport) or ReportDecision (reject, checked here);
// approve counts the run (K-05), anchors on chain, and only a finalized
// anchor lets the report go out. Delivery is a signed envelope v2 sent to
// the requester's /peer/v1.
//
// Requester: dup → decrypt (sender signature first) → CheckDeliveryAllowed →
// template → recomputed hash == finalized anchored hash; the outcome is
// verified, verified_with_violations or disputed, followed by
// confirmReceipt or disputeReport on chain.

// ReportChain is the on-chain part of the report flow
// (*chain.EmbassyAgreementsClient satisfies it).
type ReportChain interface {
	AnchorReport(ctx context.Context, agreementID, reportID, contentHash [32]byte, auth chain.OfficerAuth) (string, error)
	ConfirmReceipt(ctx context.Context, agreementID, reportID [32]byte) (string, error)
	DisputeReport(ctx context.Context, agreementID, reportID, computedHash [32]byte) (string, error)
}

// Report events (audit, plan §16.2).
const (
	EvReportApproved   = "REPORT_APPROVED"
	EvReportRejected   = "REPORT_REJECTED"
	EvReportAnchorSent = "REPORT_ANCHOR_SUBMITTED"
	EvReportReceived   = "REPORT_RECEIVED"
	EvReportVerified   = "REPORT_VERIFIED"
	EvReportDisputed   = "REPORT_DISPUTED"
	EvReceiptConfirmed = "REPORT_RECEIPT_CONFIRMED"
)

// Inbound outcomes (embassy_inbound_reports.status).
const (
	InboundVerified           = "verified"
	InboundVerifiedViolations = "verified_with_violations"
	InboundDisputed           = "disputed"
)

// RetryPrefix marks a peer refusal the sender should retry (e.g. the
// anchor is not finalized on the receiver yet).
const RetryPrefix = "retry: "

const kindReportDeliver = "report.deliver"

var (
	// ErrNotOfficer: the signature does not come from an active Officer of
	// this node (finalized on chain). Catalogue: NOT_OFFICER.
	ErrNotOfficer = errors.New("embassyfed: signer is not an active officer of this node")
	// ErrSignatureExpired: the decision deadline has passed.
	ErrSignatureExpired = errors.New("embassyfed: signature deadline has passed")
	// ErrAnchorPending: the anchor is not finalized yet.
	ErrAnchorPending = errors.New("embassyfed: report anchor is not finalized yet")
)

// ReportID32 is the on-chain report id of a node report uid.
func ReportID32(uid string) [32]byte {
	var out [32]byte
	copy(out[:], crypto.Keccak256([]byte("agenttale-report:"+uid)))
	return out
}

// ReasonHash is keccak256 of a rejection reason.
func ReasonHash(reason string) [32]byte {
	var out [32]byte
	copy(out[:], crypto.Keccak256([]byte(reason)))
	return out
}

func (s *Service) reportChain() (ReportChain, eip712.Domain, error) {
	c, err := s.chain()
	if err != nil {
		return nil, eip712.Domain{}, err
	}
	rc, ok := c.(ReportChain)
	if !ok {
		return nil, eip712.Domain{}, ErrNoChain
	}
	return rc, c.Domain(), nil
}

func (s *Service) domain() (eip712.Domain, error) {
	c, err := s.chain()
	if err != nil {
		return eip712.Domain{}, err
	}
	return c.Domain(), nil
}

func (s *Service) deadline(d int64) int64 {
	if d > 0 {
		return d
	}
	return s.now().Add(15 * time.Minute).Unix()
}

// ApprovalDigest is what the Officer signs to approve a report (built here,
// never taken from the client).
func (s *Service) ApprovalDigest(ctx context.Context, agreementID, uid, contentHash string, deadline int64) (string, int64, error) {
	if _, err := s.providerRow(ctx, agreementID); err != nil {
		return "", 0, err
	}
	d, err := s.domain()
	if err != nil {
		return "", 0, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return "", 0, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return "", 0, err
	}
	deadline = s.deadline(deadline)
	dg, err := eip712.ReportApprovalDigest(d, aid, ReportID32(uid), ch, big.NewInt(deadline))
	return dg.Hex(), deadline, err
}

// ApprovalTypedData returns the eth_signTypedData_v4 payload for ReportApproval
// at the given deadline so a browser wallet can sign and the dashboard can
// verify the digest locally (F-DLV-02, F-UI-13).
func (s *Service) ApprovalTypedData(ctx context.Context, agreementID, uid, contentHash string, deadline int64) (map[string]any, error) {
	if _, err := s.providerRow(ctx, agreementID); err != nil {
		return nil, err
	}
	d, err := s.domain()
	if err != nil {
		return nil, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return nil, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return nil, err
	}
	return eip712.TypedData(d, eip712.ReportApprovalType, aid, ReportID32(uid), ch, big.NewInt(s.deadline(deadline)))
}

// RejectDigest is what the Officer signs to reject (decision 2) or
// reject-and-rerun (3) a report.
func (s *Service) RejectDigest(ctx context.Context, agreementID, uid, contentHash string, rerun bool, reason string, deadline int64) (string, int64, error) {
	if _, err := s.providerRow(ctx, agreementID); err != nil {
		return "", 0, err
	}
	d, err := s.domain()
	if err != nil {
		return "", 0, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return "", 0, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return "", 0, err
	}
	dec := eip712.ReportDecisionReject
	if rerun {
		dec = eip712.ReportDecisionRejectRerun
	}
	deadline = s.deadline(deadline)
	dg, err := eip712.ReportDecisionDigest(d, aid, ReportID32(uid), ch, dec, ReasonHash(reason), big.NewInt(deadline))
	return dg.Hex(), deadline, err
}

// RejectTypedData returns the eth_signTypedData_v4 payload for ReportDecision
// (reject or reject_rerun) at the given deadline (F-DLV-02, F-UI-13).
func (s *Service) RejectTypedData(ctx context.Context, agreementID, uid, contentHash string, rerun bool, reason string, deadline int64) (map[string]any, error) {
	if _, err := s.providerRow(ctx, agreementID); err != nil {
		return nil, err
	}
	d, err := s.domain()
	if err != nil {
		return nil, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return nil, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return nil, err
	}
	dec := eip712.ReportDecisionReject
	if rerun {
		dec = eip712.ReportDecisionRejectRerun
	}
	return eip712.TypedData(d, eip712.ReportDecisionType, aid, ReportID32(uid), ch, dec, ReasonHash(reason), big.NewInt(s.deadline(deadline)))
}

type officerFinalizedReader interface {
	IsOfficerFinalized(ctx context.Context, node, account common.Address) (bool, error)
}

// VerifyOfficer recovers the signer of digest and checks it is an active
// Officer of this node in the finalized projection (F-DLV-02), falling back to
// Registry.IsOfficerFinalized when no projection row exists yet.
func (s *Service) VerifyOfficer(ctx context.Context, digestHex, sigHex string, deadline int64) (string, error) {
	if deadline > 0 && s.now().Unix() > deadline {
		return "", ErrSignatureExpired
	}
	sig, err := eip712.ParseSignature(sigHex)
	if err != nil {
		return "", fmt.Errorf("%w: signature: %v", ErrBadInput, err)
	}
	signer, err := eip712.Recover(common.HexToHash(digestHex), sig)
	if err != nil {
		return "", fmt.Errorf("%w: signature: %v", ErrBadInput, err)
	}
	var row struct {
		Active bool `gorm:"column:active"`
	}
	res := s.cfg.DB.WithContext(ctx).Raw(`SELECT active FROM embassy_chain_officers WHERE node_addr = ? AND officer_addr = ?`,
		s.self(), addr(signer.Hex())).Scan(&row)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected > 0 {
		if !row.Active {
			return "", fmt.Errorf("%w: %s", ErrNotOfficer, signer.Hex())
		}
		return addr(signer.Hex()), nil
	}
	if r, ok := s.cfg.Registry.(officerFinalizedReader); ok {
		active, err := r.IsOfficerFinalized(ctx, s.cfg.Self, signer)
		if err != nil {
			return "", err
		}
		if active {
			return addr(signer.Hex()), nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrNotOfficer, signer.Hex())
}

func (s *Service) providerRow(ctx context.Context, agreementID string) (*agreementRow, error) {
	r, err := s.getRow(ctx, s.cfg.DB, agreementID)
	if err != nil {
		return nil, err
	}
	if r.LocalRole != roleProvider {
		return nil, fmt.Errorf("%w: only the provider approves reports", ErrBadState)
	}
	return r, nil
}

// AnchorReport counts the approved run (K-05: runs_approved < max_runs) and
// anchors the report with the Officer's ReportApproval signature. With the
// chain task queue (Config.Anchor) the ticket carries the task id and the
// caller follows it (AnchorTaskStatus; a failed send is given back with
// ReleaseRun); without it the chain is called directly, the ticket carries
// the tx and a failed call gives the run back here.
func (s *Service) AnchorReport(ctx context.Context, actor, agreementID, uid, contentHash string, deadline int64, sigHex string) (embassyports.TxTicket, error) {
	var none embassyports.TxTicket
	if _, err := s.usable(ctx, agreementID, s.now()); err != nil {
		return none, err
	}
	rc, _, err := s.reportChain()
	if err != nil && s.cfg.Anchor == nil {
		return none, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return none, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return none, err
	}
	sig, err := eip712.ParseSignature(sigHex)
	if err != nil {
		return none, fmt.Errorf("%w: signature: %v", ErrBadInput, err)
	}
	id := strings.TrimPrefix(strings.ToLower(agreementID), "0x")
	res := s.cfg.DB.WithContext(ctx).Exec(`UPDATE embassy_report_agreements SET runs_approved = runs_approved + 1
		WHERE agreement_id = ? AND runs_approved < max_runs`, id)
	if res.Error != nil {
		return none, res.Error
	}
	if res.RowsAffected == 0 {
		return none, fmt.Errorf("%w: all runs of the agreement are approved", embassyports.ErrRunLimitReached)
	}
	refs := map[string]string{"agreement_id": agreementID, "report_uid": uid, "content_hash": contentHash}
	if s.cfg.Anchor != nil {
		taskID, err := s.cfg.Anchor.AnchorReport(ctx, embassyports.AnchorRequest{AgreementID: hex0x(aid),
			ReportID: hex0x(ReportID32(uid)), ContentHash: hex0x(ch), Deadline: deadline, ApprovalSignature: sig})
		if err != nil {
			s.ReleaseRun(ctx, agreementID)
			return none, err
		}
		refs["task_id"] = taskID
		s.audit(ctx, EvReportAnchorSent, actor, refs)
		return embassyports.TxTicket{TaskID: taskID, Kind: "anchor_report", Status: "queued"}, nil
	}
	tx, err := rc.AnchorReport(ctx, aid, ReportID32(uid), ch, chain.OfficerAuth{Deadline: big.NewInt(deadline), Signature: sig})
	if err != nil {
		s.ReleaseRun(ctx, agreementID)
		return none, err
	}
	refs["tx"] = tx
	s.audit(ctx, EvReportAnchorSent, actor, refs)
	return embassyports.TxTicket{Kind: "anchor_report", Status: "sent", TxHash: tx}, nil
}

// AnchorState reads the finalized anchor ("" when not seen yet).
func (s *Service) AnchorState(ctx context.Context, agreementID, uid string) (state, contentHash string, err error) {
	rid := ReportID32(uid)
	var row struct {
		State       string
		ContentHash string
	}
	err = s.cfg.DB.WithContext(ctx).Raw(`SELECT state, content_hash FROM embassy_chain_anchors WHERE agreement_id = ? AND report_id = ?`,
		strings.TrimPrefix(strings.ToLower(agreementID), "0x"), hexNo0x(rid)).Scan(&row).Error
	if err != nil {
		return "", "", err
	}
	if row.State == "" {
		return "", "", nil
	}
	return row.State, "0x" + row.ContentHash, nil
}

// DeliverRequest is one approved, anchored report the provider sends.
type DeliverRequest struct {
	AgreementID  string
	UID          string
	ContentHash  string
	TemplateHash string // optional; defaults to the agreement's templateHash
	Format       string // json | csv | text
	Body         []byte
}

type reportDeliverBody struct {
	AgreementID  string `json:"agreementId"`
	ReportUID    string `json:"reportUid"`
	ContentHash  string `json:"contentHash"`
	TemplateHash string `json:"templateHash,omitempty"`
	Format       string `json:"format"`
	Envelope     string `json:"envelope"` // base64 signed envelope v2
}

// DeliverReport seals the report to the requester and sends it over
// /peer/v1 (the caller's pump owns retries). The ACK tells the outcome.
func (s *Service) DeliverReport(ctx context.Context, req DeliverRequest) (embassyports.PeerAck, error) {
	r, err := s.providerRow(ctx, req.AgreementID)
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	if s.cfg.Peer == nil || s.cfg.Peer.Sign == nil {
		return embassyports.PeerAck{}, ErrNoChain
	}
	p, err := GetPeer(ctx, s.cfg.DB, r.CounterpartyWallet)
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	if p == nil || p.TrustState != TrustTrusted || p.Endpoint == "" {
		return embassyports.PeerAck{}, ErrPeerUntrusted
	}
	node, err := s.cfg.Registry.Node(ctx, common.HexToAddress(r.CounterpartyWallet))
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	aad, err := s.reportAAD(req.AgreementID, req.UID, req.ContentHash, node.KeyVersion)
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	env, err := embassycrypto.SealSigned(nil, embassycrypto.PublicKey(node.EncPubKey), aad, req.Body, embassycrypto.SignFunc(s.cfg.Peer.Sign))
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	tplHash := strings.TrimSpace(req.TemplateHash)
	if tplHash == "" {
		tplHash = r.TemplateHash
	}
	body, _ := json.Marshal(reportDeliverBody{AgreementID: "0x" + r.AgreementID, ReportUID: req.UID, ContentHash: req.ContentHash,
		TemplateHash: tplHash, Format: req.Format, Envelope: base64.StdEncoding.EncodeToString(env)})
	// Each attempt is its own message: the peer server caches the ACK per
	// message id, and a "retry" refusal must not be replayed to the next
	// attempt. The receiver deduplicates by report id.
	return s.cfg.Peer.Send(ctx, p.Endpoint, Envelope{MessageID: "report:" + req.UID + ":" + newNonce(), Kind: kindReportDeliver, Body: body})
}

func (s *Service) reportAAD(agreementID, uid, contentHash string, keyVersion uint32) (embassycrypto.ReportAAD, error) {
	return s.reportAADForID(agreementID, ReportID32(uid), contentHash, keyVersion)
}

func (s *Service) reportAADForID(agreementID string, reportID [32]byte, contentHash string, keyVersion uint32) (embassycrypto.ReportAAD, error) {
	d, err := s.domain()
	if err != nil {
		return embassycrypto.ReportAAD{}, err
	}
	aid, err := h32(agreementID)
	if err != nil {
		return embassycrypto.ReportAAD{}, err
	}
	ch, err := h32(contentHash)
	if err != nil {
		return embassycrypto.ReportAAD{}, err
	}
	return embassycrypto.ReportAAD{ChainID: d.ChainID, Agreements: d.VerifyingContract, AgreementID: aid,
		ReportID: reportID, ReportHash: ch, ToKeyVersion: keyVersion}, nil
}

// InboundReport is a received report (embassy_inbound_reports).
type InboundReport struct {
	ReportID       string `gorm:"column:report_id;primaryKey" json:"report_id"`
	AgreementID    string `gorm:"column:agreement_id" json:"agreement_id"`
	SenderNodeID   string `gorm:"column:sender_node_id" json:"sender_node_id"`
	IdempotencyKey string `gorm:"column:idempotency_key" json:"-"`
	BlobPath       string `gorm:"column:blob_path" json:"-"`
	ReceivedHash   string `gorm:"column:received_hash" json:"received_hash"`
	RecomputedHash string `gorm:"column:recomputed_hash" json:"recomputed_hash"`
	AnchoredHash   string `gorm:"column:anchored_hash" json:"anchored_hash"`
	SchemaOK       *bool  `gorm:"column:schema_ok" json:"schema_ok"`
	Status         string `gorm:"column:status" json:"status"`
	AckJSON        string `gorm:"column:ack_json" json:"-"`
	ReceiptTx      string `gorm:"column:receipt_tx" json:"receipt_tx"`
	DisputeTx      string `gorm:"column:dispute_tx" json:"dispute_tx"`
	LoreStatus     string `gorm:"column:lore_status" json:"-"`
	ReceivedAt     int64  `gorm:"column:received_at" json:"received_at"`
}

func (InboundReport) TableName() string { return "embassy_inbound_reports" }

// InboundAck is stored in ack_json: the outcome and the value-free
// violations.
type InboundAck struct {
	Status     string          `json:"status"`
	Violations []llm.Violation `json:"violations,omitempty"`
	Format     string          `json:"format"`
}

// onReportDeliver is the requester's validation chain (F-DLV-07). A
// refusal starting with RetryPrefix asks the sender to try again later.
func (s *Service) onReportDeliver(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	var b reportDeliverBody
	if err := decodeBody(m, &b); err != nil {
		return "malformed report", nil
	}
	if b.ReportUID == "" || len(b.ReportUID) > 128 {
		return "malformed report id", nil
	}
	rid := hexNo0x(ReportID32(b.ReportUID))
	// 1. Duplicate: the earlier outcome stands.
	var prev InboundReport
	if err := s.cfg.DB.WithContext(ctx).Where("report_id = ?", rid).Limit(1).Find(&prev).Error; err != nil {
		return "", err
	}
	if prev.ReportID != "" {
		return "", nil
	}
	r, err := s.getRow(ctx, s.cfg.DB, b.AgreementID)
	if errors.Is(err, embassyports.ErrNotFound) {
		return "unknown agreement", nil
	}
	if err != nil {
		return "", err
	}
	if r.LocalRole != roleRequester || addr(r.CounterpartyWallet) != addr(m.FromNode) {
		return "not the provider of this agreement", nil
	}
	// 2. Decrypt: sender signature, then AEAD.
	raw, err := base64.StdEncoding.DecodeString(b.Envelope)
	if err != nil {
		return "malformed envelope", nil
	}
	if s.cfg.ECDH == nil || s.cfg.EnvelopePub == nil {
		return "", ErrNoChain
	}
	if len(raw) < embassycrypto.HeaderSizeV2 {
		return "malformed envelope", nil
	}
	version := binary.BigEndian.Uint32(raw[1:5])
	ownPub, ecdh, err := s.envelopeKey(version)
	if err != nil {
		return "", err
	}
	self, err := s.cfg.Registry.Node(ctx, s.cfg.Self)
	if err != nil {
		return "", err
	}
	if version > self.KeyVersion || s.cfg.EnvelopeKey == nil && version != self.KeyVersion {
		return "invalid version", nil
	}
	aad, err := s.reportAAD(b.AgreementID, b.ReportUID, b.ContentHash, version)
	if err != nil {
		return "malformed report hash", nil
	}
	plain, err := embassycrypto.OpenSigned(raw, ecdh, ownPub, aad, common.HexToAddress(m.FromNode))
	if err != nil {
		return "envelope rejected: " + err.Error(), nil
	}
	// 3. The agreement still allows delivery (FR-D6).
	if err := s.CheckDeliveryAllowed(ctx, b.AgreementID, s.now()); err != nil {
		return "delivery not allowed: " + err.Error(), nil
	}
	// 4. Agreement-bound template, format, and size enforcement (FR-D6).
	if b.TemplateHash != "" && !strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(b.TemplateHash), "0x"), strings.TrimPrefix(r.TemplateHash, "0x")) {
		return "delivery not allowed: template hash does not match agreement", nil
	}
	tpl, err := s.TemplateByHash(ctx, r.TemplateHash)
	if errors.Is(err, ErrTemplateNotFound) {
		return "delivery not allowed: agreement template not found", nil
	}
	if err != nil {
		return "", err
	}
	agreedFormat := strings.ToLower(strings.TrimSpace(tpl.Format))
	if agreedFormat == "" {
		agreedFormat = "json"
	}
	if b.Format != "" && !strings.EqualFold(strings.TrimSpace(b.Format), agreedFormat) {
		return fmt.Sprintf("delivery not allowed: format %q does not match agreement format %q", b.Format, agreedFormat), nil
	}
	maxBytes := effectiveReportMaxBytes(r.CondMaxBytes, tpl.MaxBytes)
	if maxBytes > 0 && len(plain) > maxBytes {
		return fmt.Sprintf("delivery not allowed: report size %d bytes exceeds limit %d", len(plain), maxBytes), nil
	}
	var res llm.ValidationResult
	switch {
	case agreedFormat == "csv" && tpl.CSV != nil:
		res = llm.ValidateReportCSV(plain, *tpl.CSV)
	default:
		res = llm.ValidateReportJSON(plain, tpl.Schema)
	}
	// 5. Hash against the finalized anchor; until the receiver has seen the
	// anchor finalized, the sender is asked to retry.
	state, anchored, err := s.AnchorState(ctx, b.AgreementID, b.ReportUID)
	if err != nil {
		return "", err
	}
	if state == "" {
		return RetryPrefix + "anchor not finalized on the receiver yet", nil
	}
	// Always canonicalize with the agreement's template format.
	format := agreedFormat
	recomputed, err := canon.ReportContentHash(format, plain)
	if err != nil {
		recomputed = "0x" + strings.Repeat("0", 64)
	}
	// FR-D4: hash mismatch -> disputeReport (0 counter); hash match + schema
	// violation -> confirmReceipt (+1 counter) while download and Lore stay closed.
	status := InboundVerified
	switch {
	case !strings.EqualFold(recomputed, anchored):
		status = InboundDisputed
	case !res.OK:
		status = InboundVerifiedViolations
	}
	ack, _ := json.Marshal(InboundAck{Status: status, Violations: res.Violations, Format: format})
	ok := res.OK
	row := InboundReport{ReportID: rid, AgreementID: r.AgreementID, SenderNodeID: addr(m.FromNode), IdempotencyKey: m.MessageID,
		ReceivedHash: b.ContentHash, RecomputedHash: recomputed, AnchoredHash: anchored, SchemaOK: &ok,
		Status: status, AckJSON: string(ack), ReceivedAt: s.now().UnixMilli()}
	if status == InboundVerified && s.cfg.Archive != nil {
		raw, err = s.sealReport(row, plain)
		if err != nil {
			return "", err
		}
	}
	row.BlobPath, err = s.storeInbound(rid, raw)
	if err != nil {
		return "", err
	}
	if err := s.cfg.DB.WithContext(ctx).Create(&row).Error; err != nil {
		return "", err
	}
	refs := map[string]string{"agreement_id": b.AgreementID, "report_uid": b.ReportUID, "status": status,
		"recomputed_hash": recomputed, "anchored_hash": anchored, "violations": fmt.Sprint(len(res.Violations))}
	s.audit(ctx, EvReportReceived, addr(m.FromNode), refs)
	s.settleInbound(ctx, b.AgreementID, b.ReportUID, rid, status, recomputed)
	if r.LoreEnabled && status == InboundVerified {
		if _, err := s.indexLore(ctx, row, plain, format); err != nil {
			s.audit(ctx, "REPORT_LORE_INDEX_FAILED", s.self(), map[string]string{"report_id": rid, "agreement_id": r.AgreementID})
		}
	}
	return "", nil
}

func effectiveReportMaxBytes(condMaxBytes, templateMaxBytes int) int {
	maxBytes := templateMaxBytes
	if condMaxBytes > 0 && (maxBytes <= 0 || condMaxBytes < maxBytes) {
		maxBytes = condMaxBytes
	}
	return maxBytes
}

func (s *Service) storeInbound(rid string, env []byte) (string, error) {
	if s.cfg.InboxDir == "" {
		return "", nil
	}
	if err := os.MkdirAll(s.cfg.InboxDir, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(s.cfg.InboxDir, rid+".env")
	return p, os.WriteFile(p, env, 0o600)
}

// settleInbound confirms the receipt (hash matched) or disputes the report
// on chain: through the chain task queue when configured (SettlePending
// records the tx and retries), else directly (a failure leaves the tx empty).
func (s *Service) settleInbound(ctx context.Context, agreementID, uid, rid, status, recomputed string) {
	if s.cfg.Anchor != nil {
		s.settleQueued(ctx, agreementID, uid, rid, status, recomputed)
		return
	}
	rc, _, err := s.reportChain()
	if err != nil {
		return
	}
	aid, err := h32(agreementID)
	if err != nil {
		return
	}
	if status == InboundDisputed {
		ch, _ := h32(recomputed)
		tx, err := rc.DisputeReport(ctx, aid, ReportID32(uid), ch)
		if err == nil {
			s.cfg.DB.WithContext(ctx).Model(&InboundReport{}).Where("report_id = ?", rid).Update("dispute_tx", tx)
			s.audit(ctx, EvReportDisputed, s.self(), map[string]string{"agreement_id": agreementID, "report_uid": uid, "tx": tx, "computed_hash": recomputed})
		}
		return
	}
	tx, err := rc.ConfirmReceipt(ctx, aid, ReportID32(uid))
	if err == nil {
		s.cfg.DB.WithContext(ctx).Model(&InboundReport{}).Where("report_id = ?", rid).Update("receipt_tx", tx)
		s.audit(ctx, EvReceiptConfirmed, s.self(), map[string]string{"agreement_id": agreementID, "report_uid": uid, "tx": tx})
	}
}

// InboundReports lists received reports, newest first.
func (s *Service) InboundReports(ctx context.Context, limit int) ([]InboundReport, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []InboundReport
	err := s.cfg.DB.WithContext(ctx).Order("received_at DESC").Limit(limit).Find(&out).Error
	return out, err
}

// Inbound returns one received report by uid or on-chain id.
func (s *Service) Inbound(ctx context.Context, id string) (InboundReport, error) {
	rid := strings.TrimPrefix(strings.ToLower(id), "0x")
	if len(rid) != 64 {
		rid = hexNo0x(ReportID32(id))
	}
	var r InboundReport
	err := s.cfg.DB.WithContext(ctx).Where("report_id = ?", rid).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r, embassyports.ErrNotFound
	}
	return r, err
}
