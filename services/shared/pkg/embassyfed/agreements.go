// Agreements: draft, terms hash, propose, decide, withdraw and cancel.

package embassyfed

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"gorm.io/gorm"
)

// Agreements (F-FED-05..08, plan §3.10). The chain decides the status; this
// node writes it only from FINALIZED events (reconcile.go). Every decision
// carries an Officer's EIP-712 signature (ADR-K02) that the contract
// verifies against the registry; the node wallet only pays for the tx.
//
// Flow: requester proposes on chain and sends the terms body to the
// provider over /peer/v1; the provider keeps them pending until the
// finalized proposal shows the same termsHash (TERMS_MISMATCH otherwise),
// then its Officer accepts, rejects or asks for a change. Before acceptance
// the requester may withdraw; an active agreement ends by mutual
// cancellation (both parties within 14 days, contract CANCEL_WINDOW), by
// validUntil (expired) or by reaching maxRuns (fulfilled).

const (
	kindAgreementTerms = "agreement.terms"
	kindChangeRequest  = "agreement.change_request"
	// kindTermsMismatch tells the requester that the terms it sent do not
	// match the finalized proposal (provider → requester, UC-08 E1).
	kindTermsMismatch = "agreement.terms_mismatch"

	roleRequester = "requester"
	roleProvider  = "provider"

	// DefaultDecisionTTL is how long an Officer signature stays valid.
	DefaultDecisionTTL = 30 * time.Minute
)

// Conditions are the agreement conditions hashed into the terms.
type Conditions struct {
	Network       *NetworkBinding `json:"network,omitempty"`
	NoPII         bool            `json:"noPii"`
	LocalLLMOnly  bool            `json:"localLlmOnly"`
	HumanApproval bool            `json:"humanApproval"`
	MaxBytes      int             `json:"maxBytes"`
	// CloudLLM: the provider may use a cloud model for this agreement; it
	// still needs the provider Admin's opt-in (F-EXE-01, ADR-K09).
	CloudLLM bool `json:"cloudLlm"`
	// Egress rules the provider runner enforces before a report leaves the
	// node (F-EXE-06): field/column names that may not appear, and the
	// smallest group an aggregated row may describe. Omitted when unset, so
	// terms without them hash as before.
	ForbiddenFields []string `json:"forbiddenFields,omitempty"`
	MinGroupSize    int      `json:"minGroupSize,omitempty"`
	// RequiredTools are the provider MCP tools the report needs; the
	// provider's feasibility check looks each one up (F-FED-06). Omitted
	// when unset, so terms without it hash as before.
	RequiredTools []string `json:"requiredTools,omitempty"`
}

func (c Conditions) asMap() map[string]any {
	m := map[string]any{"noPii": c.NoPII, "localLlmOnly": c.LocalLLMOnly, "humanApproval": c.HumanApproval,
		"maxBytes": c.MaxBytes, "cloudLlm": c.CloudLLM}
	if c.Network != nil {
		m["network"] = c.Network
	}
	if len(c.ForbiddenFields) > 0 {
		f := make([]any, len(c.ForbiddenFields))
		for i, x := range c.ForbiddenFields {
			f[i] = x
		}
		m["forbiddenFields"] = f
	}
	if c.MinGroupSize > 0 {
		m["minGroupSize"] = c.MinGroupSize
	}
	if len(c.RequiredTools) > 0 {
		f := make([]any, len(c.RequiredTools))
		for i, x := range c.RequiredTools {
			f[i] = x
		}
		m["requiredTools"] = f
	}
	return m
}

// DraftRequest is what an Officer fills in (requester side).
type DraftRequest struct {
	AgreementID  string     `json:"agreement_id,omitempty"` // 0x… 32 bytes; empty = new
	Provider     string     `json:"provider"`
	TemplateHash string     `json:"template_hash"`
	ValidFrom    int64      `json:"valid_from"`  // unix seconds; 0 = now
	ValidUntil   int64      `json:"valid_until"` // unix seconds
	MaxRuns      int        `json:"max_runs"`
	Schedule     string     `json:"schedule"`
	Conditions   Conditions `json:"conditions"`
	Deadline     int64      `json:"deadline,omitempty"` // signature deadline, unix seconds
}

// Draft is the terms plus the EIP-712 data the Officer signs.
type Draft struct {
	AgreementID string      `json:"agreement_id"`
	Terms       canon.Terms `json:"terms"`
	TermsHash   string      `json:"terms_hash"` // 0x…
	Deadline    int64       `json:"deadline"`
	Digest      string      `json:"digest"` // 0x… EIP-712 ProposeAgreement digest
	// TypedData is the same message as eth_signTypedData_v4 input, for a
	// browser wallet (a wallet will not sign a bare digest).
	TypedData map[string]any `json:"typed_data,omitempty"`
}

func randomID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return "0x" + common.Bytes2Hex(b)
}

func (s *Service) buildTerms(ctx context.Context, req DraftRequest) (canon.Terms, Template, error) {
	if !common.IsHexAddress(req.Provider) || req.MaxRuns <= 0 || req.MaxRuns > 1<<31-1 {
		return canon.Terms{}, Template{}, fmt.Errorf("%w: provider and max_runs are required", ErrBadInput)
	}
	if req.ValidFrom == 0 {
		req.ValidFrom = s.now().Unix()
	}
	if req.ValidUntil <= req.ValidFrom {
		return canon.Terms{}, Template{}, fmt.Errorf("%w: valid_until must be after valid_from", ErrBadInput)
	}
	p, err := GetPeer(ctx, s.cfg.DB, req.Provider)
	if err != nil {
		return canon.Terms{}, Template{}, err
	}
	if p == nil || p.TrustState != TrustTrusted {
		return canon.Terms{}, Template{}, ErrPeerUntrusted
	}
	tpl, err := s.TemplateByHash(ctx, req.TemplateHash)
	if err != nil {
		return canon.Terms{}, Template{}, err
	}
	terms := canon.Terms{AgreementID: strings.ToLower(req.AgreementID), RequesterNode: s.self(), ProviderNode: addr(req.Provider),
		TemplateHash: "0x" + tpl.TemplateHash, ValidFrom: req.ValidFrom, ValidUntil: req.ValidUntil, MaxRuns: int64(req.MaxRuns),
		Schedule: req.Schedule, Conditions: req.Conditions.asMap(), Version: 1}
	if err := s.checkNetwork(ctx, terms, s.now()); err != nil {
		return canon.Terms{}, Template{}, err
	}
	return terms, tpl, nil
}

func proposal(t canon.Terms, termsHash [32]byte, deadline int64) (eip712.Proposal, error) {
	id, err := h32(t.AgreementID)
	if err != nil {
		return eip712.Proposal{}, err
	}
	tpl, err := h32(t.TemplateHash)
	if err != nil {
		return eip712.Proposal{}, err
	}
	return eip712.Proposal{AgreementID: id, Requester: common.HexToAddress(t.RequesterNode), Provider: common.HexToAddress(t.ProviderNode),
		TemplateHash: tpl, TermsHash: termsHash, ValidUntil: uint64(t.ValidUntil), MaxRuns: uint32(t.MaxRuns),
		Deadline: big.NewInt(deadline)}, nil
}

// DraftAgreement builds the terms, their hash and the ProposeAgreement
// digest for the requester Officer to sign (no state is written).
func (s *Service) DraftAgreement(ctx context.Context, req DraftRequest) (Draft, error) {
	if req.AgreementID == "" {
		req.AgreementID = randomID()
	}
	if req.Deadline == 0 {
		req.Deadline = s.now().Add(DefaultDecisionTTL).Unix()
	}
	t, _, err := s.buildTerms(ctx, req)
	if err != nil {
		return Draft{}, err
	}
	th, err := canon.TermsHash(t)
	if err != nil {
		return Draft{}, err
	}
	c, err := s.chain()
	if err != nil {
		return Draft{}, err
	}
	p, err := proposal(t, th, req.Deadline)
	if err != nil {
		return Draft{}, err
	}
	d, err := eip712.ProposeAgreementDigest(c.Domain(), p)
	if err != nil {
		return Draft{}, err
	}
	td, err := eip712.TypedData(c.Domain(), eip712.ProposeAgreementType, p.AgreementID, p.Requester, p.Provider,
		p.TemplateHash, p.TermsHash, p.ValidUntil, p.MaxRuns, p.Deadline)
	if err != nil {
		return Draft{}, err
	}
	return Draft{AgreementID: t.AgreementID, Terms: t, TermsHash: "0x" + hexNo0x(th), Deadline: req.Deadline, Digest: d.Hex(),
		TypedData: td}, nil
}

type agreementRow struct {
	AgreementID        string `gorm:"column:agreement_id;primaryKey"`
	LocalRole          string `gorm:"column:local_role"`
	CounterpartyWallet string `gorm:"column:counterparty_wallet"`
	RequesterWallet    string `gorm:"column:requester_wallet"`
	ProviderWallet     string `gorm:"column:provider_wallet"`
	TemplateHash       string `gorm:"column:template_hash"`
	Terms              string `gorm:"column:terms"`
	TermsHash          string `gorm:"column:terms_hash"`
	ValidFrom          int64  `gorm:"column:valid_from"`
	ValidUntil         int64  `gorm:"column:valid_until"`
	MaxRuns            int    `gorm:"column:max_runs"`
	RunsApproved       int    `gorm:"column:runs_approved"`
	RunsConfirmed      int    `gorm:"column:runs_confirmed"`
	ScheduleHint       string `gorm:"column:schedule_hint"`
	CondNoPII          bool   `gorm:"column:cond_no_pii"`
	CondLocalLLMOnly   bool   `gorm:"column:cond_local_llm_only"`
	CondHumanApproval  bool   `gorm:"column:cond_human_approval"`
	CondMaxBytes       int    `gorm:"column:cond_max_bytes"`
	Status             string `gorm:"column:status"`
	ChainStatus        string `gorm:"column:chain_status"`
	Suspended          bool   `gorm:"column:suspended"`
	Feasibility        string `gorm:"column:feasibility"`
	RequesterSig       string `gorm:"column:requester_sig"`
	ProviderSig        string `gorm:"column:provider_sig"`
	ProposeTx          string `gorm:"column:propose_tx"`
	DecisionTx         string `gorm:"column:decision_tx"`
	CancelTx           string `gorm:"column:cancel_tx"`
	TermsDelivered     bool   `gorm:"column:terms_delivered"`
	LoreEnabled        bool   `gorm:"column:lore_enabled"`
	TermsMismatch      string `gorm:"column:terms_mismatch"`
	ChangeRequest      string `gorm:"column:change_request"`
	ChangeRequestedAt  int64  `gorm:"column:change_requested_at"`
	CancelRequestedBy  string `gorm:"column:cancel_requested_by"`
	CancelWindowEndsAt int64  `gorm:"column:cancel_window_ends_at"`
	Version            int64  `gorm:"column:version"`
}

func (agreementRow) TableName() string { return "embassy_report_agreements" }

func rowFromTerms(t canon.Terms, termsHash [32]byte, role, counterparty string) (agreementRow, error) {
	raw, err := json.Marshal(t)
	if err != nil {
		return agreementRow{}, err
	}
	c, _ := json.Marshal(t.Conditions)
	var cond Conditions
	_ = json.Unmarshal(c, &cond)
	return agreementRow{AgreementID: strings.TrimPrefix(t.AgreementID, "0x"), LocalRole: role, CounterpartyWallet: addr(counterparty),
		RequesterWallet: addr(t.RequesterNode), ProviderWallet: addr(t.ProviderNode), TemplateHash: strings.TrimPrefix(t.TemplateHash, "0x"),
		Terms: string(raw), TermsHash: hexNo0x(termsHash), ValidFrom: t.ValidFrom * 1000, ValidUntil: t.ValidUntil * 1000,
		MaxRuns: int(t.MaxRuns), ScheduleHint: t.Schedule, CondNoPII: cond.NoPII, CondLocalLLMOnly: cond.LocalLLMOnly,
		CondHumanApproval: cond.HumanApproval, CondMaxBytes: cond.MaxBytes, Status: string(embassyports.AgreementProposed), Version: 1}, nil
}

// AgreementView is the dashboard view of an agreement.
type AgreementView struct {
	embassyports.Agreement
	ChainStatus  string          `json:"chain_status"` // finalized on-chain status ("" = not seen yet)
	Suspended    bool            `json:"suspended"`
	Feasibility  []string        `json:"feasibility,omitempty"`
	Conditions   Conditions      `json:"conditions"`
	Schedule     string          `json:"schedule"`
	ProposeTx    string          `json:"propose_tx,omitempty"`
	DecisionTx   string          `json:"decision_tx,omitempty"`
	CancelTx     string          `json:"cancel_tx,omitempty"`
	TermsDetails json.RawMessage `json:"-"`
	// TermsMismatch (requester side): the provider found that our terms do
	// not match the finalized proposal; the agreement cannot be accepted.
	TermsMismatch string `json:"terms_mismatch,omitempty"`
	// ChangeRequest (requester side): the provider Officer's last change
	// request {reason, change}; ChangeRequestedAt unix ms.
	ChangeRequest     json.RawMessage `json:"change_request,omitempty"`
	ChangeRequestedAt int64           `json:"change_requested_at,omitempty"`
	// CancelRequestedBy: parties with a finalized cancellation request;
	// CancelWindowEndsAt (unix ms) is when the first request lapses unless
	// the other party also asks (contract CANCEL_WINDOW, 14 days).
	CancelRequestedBy  []string `json:"cancel_requested_by,omitempty"`
	CancelWindowEndsAt int64    `json:"cancel_window_ends_at,omitempty"`
	// LoreEnabled (requester side): verified reports of this agreement may
	// be indexed into Lore (F-EXE-10, UC-25).
	LoreEnabled bool `json:"lore_enabled"`
	// The exact template version agreed on. The template list shows only the
	// newest version, so a client cannot find an older one there.
	TemplateName    string `json:"template_name,omitempty"`
	TemplateVersion int    `json:"template_version,omitempty"`
	TemplateFormat  string `json:"template_format,omitempty"`
	// Template is the full definition of that version, as it was hashed. Only
	// Agreement fills it in; lists and decision answers leave it out. Nil when
	// this node does not hold the template.
	Template *Template `json:"template,omitempty"`
}

func (r agreementRow) view() AgreementView {
	v := AgreementView{Agreement: embassyports.Agreement{AgreementID: "0x" + r.AgreementID, LocalRole: r.LocalRole,
		CounterpartyWallet: r.CounterpartyWallet, RequesterWallet: r.RequesterWallet, ProviderWallet: r.ProviderWallet,
		TemplateHash: r.TemplateHash, Terms: json.RawMessage(r.Terms), TermsHash: r.TermsHash, ValidFrom: r.ValidFrom,
		ValidUntil: r.ValidUntil, MaxRuns: r.MaxRuns, RunsApproved: r.RunsApproved, RunsConfirmed: r.RunsConfirmed,
		Status: embassyports.AgreementStatus(r.Status), Version: r.Version},
		ChainStatus: r.ChainStatus, Suspended: r.Suspended, Schedule: r.ScheduleHint, ProposeTx: r.ProposeTx,
		DecisionTx: r.DecisionTx, CancelTx: r.CancelTx,
		Conditions: Conditions{NoPII: r.CondNoPII, LocalLLMOnly: r.CondLocalLLMOnly, HumanApproval: r.CondHumanApproval, MaxBytes: r.CondMaxBytes}}
	var t canon.Terms
	if json.Unmarshal([]byte(r.Terms), &t) == nil {
		// The columns hold the four core flags; the rest lives only in the
		// hashed terms.
		var c Conditions
		if raw, err := json.Marshal(t.Conditions); err == nil && json.Unmarshal(raw, &c) == nil {
			v.Conditions.Network = c.Network
			v.Conditions.CloudLLM = c.CloudLLM
			v.Conditions.ForbiddenFields = c.ForbiddenFields
			v.Conditions.MinGroupSize = c.MinGroupSize
			v.Conditions.RequiredTools = c.RequiredTools
		}
	}
	if r.Feasibility != "" {
		_ = json.Unmarshal([]byte(r.Feasibility), &v.Feasibility)
	}
	v.TermsMismatch, v.ChangeRequestedAt, v.CancelWindowEndsAt = r.TermsMismatch, r.ChangeRequestedAt, r.CancelWindowEndsAt
	v.LoreEnabled = r.LoreEnabled
	if r.ChangeRequest != "" {
		v.ChangeRequest = json.RawMessage(r.ChangeRequest)
	}
	if r.CancelRequestedBy != "" {
		v.CancelRequestedBy = strings.Split(r.CancelRequestedBy, ",")
	}
	return v
}

func (s *Service) getRow(ctx context.Context, db *gorm.DB, id string) (*agreementRow, error) {
	var r agreementRow
	err := db.WithContext(ctx).Where("agreement_id = ?", strings.TrimPrefix(strings.ToLower(id), "0x")).Take(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, embassyports.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func officerAuth(deadline int64, sigHex string) (chain.OfficerAuth, error) {
	sig := common.FromHex(strings.TrimSpace(sigHex))
	if len(sig) != 65 || deadline <= 0 {
		return chain.OfficerAuth{}, fmt.Errorf("%w: officer signature (65 bytes hex) and deadline are required", ErrBadInput)
	}
	return chain.OfficerAuth{Deadline: big.NewInt(deadline), Signature: sig}, nil
}

// Propose sends the Officer-signed proposal on chain, stores the agreement
// (status proposed until the finalized event) and queues the terms body to
// the provider (F-FED-05). req must carry the AgreementID and Deadline of
// the draft the Officer signed.
func (s *Service) Propose(ctx context.Context, actor string, req DraftRequest, officerSig string) (AgreementView, error) {
	if req.AgreementID == "" || req.Deadline == 0 {
		return AgreementView{}, fmt.Errorf("%w: agreement_id and deadline of the signed draft are required", ErrBadInput)
	}
	auth, err := officerAuth(req.Deadline, officerSig)
	if err != nil {
		return AgreementView{}, err
	}
	t, tpl, err := s.buildTerms(ctx, req)
	if err != nil {
		return AgreementView{}, err
	}
	th, err := canon.TermsHash(t)
	if err != nil {
		return AgreementView{}, err
	}
	if prev, _ := s.getRow(ctx, s.cfg.DB, t.AgreementID); prev != nil {
		return AgreementView{}, fmt.Errorf("%w: agreement already exists", ErrBadState)
	}
	p, err := proposal(t, th, req.Deadline)
	if err != nil {
		return AgreementView{}, err
	}
	c, err := s.chain()
	if err != nil {
		return AgreementView{}, err
	}
	dg, err := eip712.ProposeAgreementDigest(c.Domain(), p)
	if err != nil {
		return AgreementView{}, err
	}
	if _, err := s.VerifyOfficer(ctx, dg.Hex(), officerSig, req.Deadline); err != nil {
		return AgreementView{}, err
	}
	var tx string
	if s.cfg.Anchor != nil {
		tx, err = s.submitAgreement(ctx, "propose", p.AgreementID, proposePayload(p), auth)
	} else {
		tx, err = c.Propose(ctx, p, auth)
	}
	if err != nil {
		return AgreementView{}, err
	}
	row, err := rowFromTerms(t, th, roleRequester, t.ProviderNode)
	if err != nil {
		return AgreementView{}, err
	}
	row.ProposeTx, row.RequesterSig = tx, strings.ToLower(officerSig)
	peer, _ := GetPeer(ctx, s.cfg.DB, t.ProviderNode)
	err = s.cfg.DB.WithContext(ctx).Transaction(func(dbtx *gorm.DB) error {
		if err := dbtx.Create(&row).Error; err != nil {
			return err
		}
		_, err := Enqueue(dbtx, t.ProviderNode, peer.Endpoint, kindAgreementTerms, termsBody{Terms: t, Template: tpl.hashedDef()})
		return err
	})
	if err != nil {
		return AgreementView{}, err
	}
	s.notify()
	s.audit(ctx, EvAgreementProposed, actor, map[string]string{"agreement": t.AgreementID, "peer": t.ProviderNode,
		"terms_hash": hexNo0x(th), "tx": tx})
	return row.view(), nil
}

type termsBody struct {
	Terms    canon.Terms `json:"terms"`
	Template TemplateDef `json:"template"`
}

// onAgreementTerms keeps the provider's copy of the terms pending until the
// finalized proposal confirms its hash (F-FED-06).
func (s *Service) onAgreementTerms(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	var b termsBody
	if err := decodeBody(m, &b); err != nil {
		return "malformed terms", nil
	}
	if addr(b.Terms.RequesterNode) != addr(m.FromNode) || addr(b.Terms.ProviderNode) != s.self() {
		return "terms do not name this pair of nodes", nil
	}
	th, err := canon.TermsHash(b.Terms)
	if err != nil {
		return "terms are not canonicalizable", nil
	}
	termsRaw, _ := json.Marshal(b.Terms)
	tplRaw, _ := json.Marshal(b.Template)
	id := strings.TrimPrefix(strings.ToLower(b.Terms.AgreementID), "0x")
	if len(id) != 64 {
		return "bad agreement id", nil
	}
	err = s.cfg.DB.WithContext(ctx).Exec(`INSERT INTO embassy_pending_terms (agreement_id, from_peer, terms, terms_hash, template, received_at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, id, addr(m.FromNode), string(termsRaw), hexNo0x(th), string(tplRaw), s.now().UnixMilli()).Error
	if err != nil {
		return "", err
	}
	// The finalized proposal may already be projected: then the answer is
	// known now and a mismatch is refused with TERMS_MISMATCH (409).
	if err := s.VerifyPending(ctx); err != nil {
		return "", err
	}
	var p pendingRow
	if s.cfg.DB.WithContext(ctx).Where("agreement_id = ?", id).Limit(1).Find(&p).RowsAffected == 1 &&
		p.State == "mismatch" && addr(p.FromPeer) == addr(m.FromNode) {
		return CodeTermsMismatch + ": " + p.Reason, nil
	}
	return "", nil
}

type mismatchBody struct {
	AgreementID string `json:"agreement_id"`
	Reason      string `json:"reason"`
}

// onTermsMismatch: the provider reports that our terms do not match the
// finalized proposal (sent when it verified them after the ACK).
func (s *Service) onTermsMismatch(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	var b mismatchBody
	if err := decodeBody(m, &b); err != nil {
		return "malformed mismatch report", nil
	}
	return s.markTermsMismatch(ctx, b.AgreementID, m.FromNode, b.Reason)
}

// markTermsMismatch records a provider's TERMS_MISMATCH on our proposal
// (once; repeats are no-ops).
func (s *Service) markTermsMismatch(ctx context.Context, id, from, reason string) (string, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil || r.LocalRole != roleRequester || r.CounterpartyWallet != addr(from) {
		return "unknown agreement for this peer", nil
	}
	if r.TermsMismatch != "" {
		return "", nil
	}
	if reason == "" {
		reason = "terms do not match the on-chain record"
	}
	if len(reason) > 300 {
		reason = reason[:300]
	}
	res := s.cfg.DB.WithContext(ctx).Model(&agreementRow{}).Where("agreement_id = ? AND terms_mismatch = ?", r.AgreementID, "").
		Updates(map[string]any{"terms_mismatch": reason, "version": gorm.Expr("version + 1")})
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 1 {
		s.audit(ctx, EvAgreementMismatch, addr(from), map[string]string{"agreement": "0x" + r.AgreementID, "peer": addr(from),
			"reason": reason, "code": CodeTermsMismatch, "side": roleRequester})
	}
	return "", nil
}

// OnAck is the outbox ACK callback (F-FED-02): a peer's refusal is audited
// instead of being dropped, and a TERMS_MISMATCH refusal of our terms is
// recorded on the agreement.
func (s *Service) OnAck(ctx context.Context, peer string, env Envelope, ack embassyports.PeerAck) {
	if ack.Accepted {
		return
	}
	s.audit(ctx, EvPeerMessageRefused, addr(peer), map[string]string{"peer": addr(peer), "kind": env.Kind,
		"message": env.MessageID, "reason": ack.Reason, "code": ack.Code})
	if env.Kind == kindAgreementTerms && ack.Code == CodeTermsMismatch {
		var b termsBody
		if json.Unmarshal(env.Body, &b) == nil {
			_, _ = s.markTermsMismatch(ctx, b.Terms.AgreementID, peer, ack.Reason)
		}
	}
}

// DecisionDigest returns the EIP-712 AgreementDecision digest an Officer
// signs for decision (accept | reject | change_request | withdraw |
// request_cancellation) of agreement id.
func (s *Service) DecisionDigest(ctx context.Context, id, decision string, deadline int64) (string, int64, error) {
	td, deadline, err := s.DecisionTypedData(ctx, id, decision, deadline)
	if err != nil {
		return "", 0, err
	}
	return td["digest"].(string), deadline, nil
}

// DecisionTypedData is the AgreementDecision an Officer signs, as
// eth_signTypedData_v4 input with its digest (two-step decision flow).
func (s *Service) DecisionTypedData(ctx context.Context, id, decision string, deadline int64) (map[string]any, int64, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return nil, 0, err
	}
	d, err := decisionCode(decision)
	if err != nil {
		return nil, 0, err
	}
	if deadline == 0 {
		deadline = s.now().Add(DefaultDecisionTTL).Unix()
	}
	c, err := s.chain()
	if err != nil {
		return nil, 0, err
	}
	aid, _ := h32(r.AgreementID)
	th, _ := h32(r.TermsHash)
	td, err := eip712.TypedData(c.Domain(), eip712.AgreementDecisionType, aid, th, uint8(d), big.NewInt(deadline))
	if err != nil {
		return nil, 0, err
	}
	return td, deadline, nil
}

func decisionCode(decision string) (eip712.Decision, error) {
	switch decision {
	case "accept":
		return eip712.DecisionAccept, nil
	case "reject", "change_request":
		return eip712.DecisionReject, nil
	case "withdraw":
		return eip712.DecisionCancel, nil
	case "request_cancellation":
		return eip712.DecisionRequestCancellation, nil
	}
	return 0, fmt.Errorf("%w: decision must be accept, reject, change_request, withdraw or request_cancellation", ErrBadInput)
}

// DecisionRequest is an Officer decision on an agreement.
type DecisionRequest struct {
	Decision   string     `json:"decision"`
	Deadline   int64      `json:"deadline"`
	OfficerSig string     `json:"officer_sig"`
	Reason     string     `json:"reason,omitempty"`
	Change     *ChangeAsk `json:"change,omitempty"` // change_request: what the provider would accept
}

// ChangeAsk is the provider's counter-proposal sketch; the requester
// answers with a NEW proposal (new agreement id, new termsHash).
type ChangeAsk struct {
	ValidUntil int64       `json:"valid_until,omitempty"`
	MaxRuns    int         `json:"max_runs,omitempty"`
	Schedule   string      `json:"schedule,omitempty"`
	Conditions *Conditions `json:"conditions,omitempty"`
	Note       string      `json:"note,omitempty"`
}

type changeBody struct {
	AgreementID string     `json:"agreement_id"`
	Reason      string     `json:"reason"`
	Change      *ChangeAsk `json:"change,omitempty"`
}

// Decide applies an Officer decision (F-FED-07 accept / reject /
// change_request on the provider side; F-FED-08 withdraw (requester,
// proposed) and request_cancellation (either side, active)). The local
// status changes only when the finalized event arrives (reconcile).
func (s *Service) Decide(ctx context.Context, actor, id string, req DecisionRequest) (AgreementView, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return AgreementView{}, err
	}
	dec, err := decisionCode(req.Decision)
	if err != nil {
		return AgreementView{}, err
	}
	auth, err := officerAuth(req.Deadline, req.OfficerSig)
	if err != nil {
		return AgreementView{}, err
	}
	if req.Decision == "accept" {
		if err := s.checkRowNetwork(ctx, r, s.now()); err != nil {
			return AgreementView{}, err
		}
	}
	state := r.ChainStatus
	need := func(role, chainState string) error {
		if r.LocalRole != role && role != "" {
			return fmt.Errorf("%w: only the %s can %s", ErrBadState, role, req.Decision)
		}
		if state != chainState {
			return fmt.Errorf("%w: agreement is %q on chain, %s needs %q", ErrBadState, state, req.Decision, chainState)
		}
		if r.Suspended && req.Decision == "accept" {
			return fmt.Errorf("%w: agreement is suspended (peer revoked)", ErrBadState)
		}
		return nil
	}
	switch req.Decision {
	case "accept", "reject", "change_request":
		err = need(roleProvider, "proposed")
	case "withdraw":
		err = need(roleRequester, "proposed")
	case "request_cancellation":
		err = need("", "active")
	}
	if err != nil {
		return AgreementView{}, err
	}
	c, err := s.chain()
	if err != nil {
		return AgreementView{}, err
	}
	aid, _ := h32(r.AgreementID)
	th, err := h32(r.TermsHash)
	if err != nil {
		return AgreementView{}, err
	}
	dg, err := eip712.AgreementDecisionDigest(c.Domain(), aid, th, dec, auth.Deadline)
	if err != nil {
		return AgreementView{}, err
	}
	if _, err := s.VerifyOfficer(ctx, dg.Hex(), req.OfficerSig, req.Deadline); err != nil {
		return AgreementView{}, err
	}
	var tx, ev string
	switch req.Decision {
	case "accept":
		if s.cfg.Anchor != nil {
			tx, err = s.submitAgreement(ctx, "accept", aid, embassyports.AgreementTxPayload{}, auth)
		} else {
			tx, err = c.Accept(ctx, aid, auth)
		}
		ev = EvAgreementAccepted
	case "reject", "change_request":
		reason := req.Reason
		if req.Decision == "change_request" {
			reason = "change_request: " + reason
		}
		var rh [32]byte
		copy(rh[:], crypto.Keccak256([]byte(reason)))
		if s.cfg.Anchor != nil {
			tx, err = s.submitAgreement(ctx, "reject", aid, embassyports.AgreementTxPayload{ReasonHash: hex0x(rh)}, auth)
		} else {
			tx, err = c.Reject(ctx, aid, rh, auth)
		}
		ev = map[bool]string{true: EvAgreementChangeReq, false: EvAgreementRejected}[req.Decision == "change_request"]
	case "withdraw":
		if s.cfg.Anchor != nil {
			tx, err = s.submitAgreement(ctx, "cancel", aid, embassyports.AgreementTxPayload{}, auth)
		} else {
			tx, err = c.Cancel(ctx, aid, auth)
		}
		ev = EvAgreementWithdrawn
	case "request_cancellation":
		if s.cfg.Anchor != nil {
			tx, err = s.submitAgreement(ctx, "requestCancellation", aid, embassyports.AgreementTxPayload{}, auth)
		} else {
			tx, err = c.RequestCancellation(ctx, aid, auth)
		}
		ev = EvAgreementCancelReq
	}
	if err != nil {
		return AgreementView{}, err
	}
	col := "decision_tx"
	if req.Decision == "withdraw" || req.Decision == "request_cancellation" {
		col = "cancel_tx"
	}
	err = s.cfg.DB.WithContext(ctx).Transaction(func(dbtx *gorm.DB) error {
		if err := dbtx.Exec("UPDATE embassy_report_agreements SET "+col+" = ?, version = version + 1 WHERE agreement_id = ?",
			tx, r.AgreementID).Error; err != nil {
			return err
		}
		if req.Decision == "change_request" {
			peer, _ := GetPeer(ctx, dbtx, r.CounterpartyWallet)
			if peer == nil {
				return ErrPeerNotFound
			}
			_, err := Enqueue(dbtx, r.CounterpartyWallet, peer.Endpoint, kindChangeRequest,
				changeBody{AgreementID: "0x" + r.AgreementID, Reason: req.Reason, Change: req.Change})
			return err
		}
		return nil
	})
	if err != nil {
		return AgreementView{}, err
	}
	s.notify()
	s.audit(ctx, ev, actor, map[string]string{"agreement": "0x" + r.AgreementID, "tx": tx})
	out, err := s.getRow(ctx, s.cfg.DB, r.AgreementID)
	if err != nil {
		return AgreementView{}, err
	}
	return out.view(), nil
}

func (s *Service) onChangeRequest(ctx context.Context, m embassyports.PeerMessage) (string, error) {
	var b changeBody
	if err := decodeBody(m, &b); err != nil {
		return "malformed change request", nil
	}
	r, err := s.getRow(ctx, s.cfg.DB, b.AgreementID)
	if err != nil || r.LocalRole != roleRequester || r.CounterpartyWallet != addr(m.FromNode) {
		return "unknown agreement for this peer", nil
	}
	refs := map[string]string{"agreement": "0x" + r.AgreementID, "peer": addr(m.FromNode), "reason": b.Reason}
	if b.Change != nil {
		raw, _ := json.Marshal(b.Change)
		refs["change"] = string(raw)
	}
	// Keep the request on the agreement so the requester Officer can act on
	// it (UC-08 8.2); the latest request wins.
	stored, _ := json.Marshal(map[string]any{"reason": b.Reason, "change": b.Change})
	if err := s.cfg.DB.WithContext(ctx).Model(&agreementRow{}).Where("agreement_id = ?", r.AgreementID).
		Updates(map[string]any{"change_request": string(stored), "change_requested_at": s.now().UnixMilli(),
			"version": gorm.Expr("version + 1")}).Error; err != nil {
		return "", err
	}
	s.audit(ctx, EvAgreementChangeReq, addr(m.FromNode), refs)
	return "", nil
}

// SetLore turns Lore indexing of verified reports on or off for one
// agreement (requester side only: the provider has no inbound reports).
func (s *Service) SetLore(ctx context.Context, actor, id string, enabled bool) (AgreementView, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return AgreementView{}, err
	}
	if r.LocalRole != roleRequester {
		return AgreementView{}, fmt.Errorf("%w: only the requester keeps reports in Lore", ErrBadState)
	}
	if err := s.cfg.DB.WithContext(ctx).Model(&agreementRow{}).Where("agreement_id = ?", r.AgreementID).
		Updates(map[string]any{"lore_enabled": enabled, "version": gorm.Expr("version + 1")}).Error; err != nil {
		return AgreementView{}, err
	}
	s.audit(ctx, "AGREEMENT_LORE_SET", actor, map[string]string{"agreement": "0x" + r.AgreementID, "enabled": fmt.Sprint(enabled)})
	r.LoreEnabled = enabled
	return r.view(), nil
}

// Agreement returns one agreement with the template version it is bound to.
func (s *Service) Agreement(ctx context.Context, id string) (AgreementView, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return AgreementView{}, err
	}
	out := []AgreementView{r.view()}
	if err := s.nameTemplates(ctx, out); err != nil {
		return AgreementView{}, err
	}
	t, err := s.TemplateByHash(ctx, r.TemplateHash)
	if err != nil && !errors.Is(err, ErrTemplateNotFound) {
		return AgreementView{}, err
	}
	if err == nil {
		t.TemplateDef = t.hashedDef()
		out[0].Template = &t
	}
	return out[0], nil
}

// nameTemplates fills in the template name, version and format of each view.
// A template this node does not hold leaves them empty.
func (s *Service) nameTemplates(ctx context.Context, views []AgreementView) error {
	key := func(hash string) string { return strings.TrimPrefix(strings.ToLower(hash), "0x") }
	hashes := make([]string, 0, len(views))
	for _, v := range views {
		hashes = append(hashes, key(v.TemplateHash))
	}
	if len(hashes) == 0 {
		return nil
	}
	var rows []templateRow
	if err := s.cfg.DB.WithContext(ctx).Select("name", "version", "format", "template_hash").
		Where("template_hash IN ?", hashes).Find(&rows).Error; err != nil {
		return err
	}
	byHash := make(map[string]templateRow, len(rows))
	for _, t := range rows {
		byHash[t.TemplateHash] = t
	}
	for i := range views {
		if t, ok := byHash[key(views[i].TemplateHash)]; ok {
			views[i].TemplateName, views[i].TemplateVersion, views[i].TemplateFormat = t.Name, t.Version, t.Format
		}
	}
	return nil
}

// AgreementList filters by status / counterparty, newest valid_from first.
func (s *Service) AgreementList(ctx context.Context, status, counterparty string, limit int) ([]AgreementView, error) {
	q := s.cfg.DB.WithContext(ctx).Model(&agreementRow{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if counterparty != "" {
		q = q.Where("counterparty_wallet = ?", addr(counterparty))
	}
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	var rows []agreementRow
	if err := q.Order("valid_from DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]AgreementView, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.view())
	}
	return out, s.nameTemplates(ctx, out)
}
