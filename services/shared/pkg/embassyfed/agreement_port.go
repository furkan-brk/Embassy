// Agreement actions behind embassyports.IAgreement.

package embassyfed

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/ethereum/go-ethereum/common"
)

// AgreementPort is embassyports.IAgreement (SDD Table 18) over the service.
//
// The SDD passes an Officer signature as bytes; the contract checks an
// EIP-712 signature that carries a deadline (ADR-K02), so the bytes are an
// officer authorization: the 65-byte signature followed by the deadline as
// 8 bytes big-endian unix seconds (PackOfficerAuth). The actor recorded in
// the audit is "officer" — the signature, not the caller, is the authority.
type AgreementPort struct{ S *Service }

var _ embassyports.IAgreement = AgreementPort{}

// AgreementPort returns the service's IAgreement.
func (s *Service) AgreementPort() AgreementPort { return AgreementPort{S: s} }

// PackOfficerAuth joins an Officer's EIP-712 signature and its deadline.
func PackOfficerAuth(sig []byte, deadline int64) []byte {
	out := make([]byte, 0, 73)
	out = append(out, sig...)
	return binary.BigEndian.AppendUint64(out, uint64(deadline))
}

func unpackOfficerAuth(b []byte) (string, int64, error) {
	if len(b) != 73 {
		return "", 0, fmt.Errorf("%w: officer authorization is a 65-byte signature and an 8-byte deadline", ErrBadInput)
	}
	return "0x" + common.Bytes2Hex(b[:65]), int64(binary.BigEndian.Uint64(b[65:])), nil
}

const portActor = "officer"

var reSlug = regexp.MustCompile(`[^a-z0-9]+`)

// CreateTemplate implements IAgreement. TemplateID defaults to a slug of the
// name; for format csv, Schema carries the CSV column spec. Errors:
// ErrInvalidSchema.
func (p AgreementPort) CreateTemplate(ctx context.Context, in embassyports.TemplateInput) (embassyports.TemplateRecord, error) {
	id := strings.TrimSpace(in.TemplateID)
	if id == "" {
		id = strings.Trim(reSlug.ReplaceAllString(strings.ToLower(in.Name), "-"), "-")
	}
	def := TemplateDef{TemplateID: id, Name: in.Name, Format: in.Format, MaxBytes: in.MaxBytes}
	if def.MaxBytes == 0 {
		def.MaxBytes = 1 << 20
	}
	switch in.Format {
	case "csv":
		var spec llm.CSVSpec
		if err := json.Unmarshal(in.Schema, &spec); err != nil {
			return embassyports.TemplateRecord{}, fmt.Errorf("%w: csv column spec: %v", embassyports.ErrInvalidSchema, err)
		}
		def.CSV = &spec
	default:
		def.Schema = in.Schema
	}
	t, err := p.S.CreateTemplate(ctx, portActor, def, in.Example)
	if err != nil {
		return embassyports.TemplateRecord{}, fmt.Errorf("%w: %v", embassyports.ErrInvalidSchema, err)
	}
	return embassyports.TemplateRecord{TemplateHash: t.TemplateHash, Name: t.Name, Format: t.Format, Version: t.Version,
		CreatedAt: t.CreatedAt}, nil
}

// ProposeAgreement implements IAgreement. Terms is the draft request
// (agreement_id from DraftAgreement, valid_from, schedule, conditions); the
// officer signature signed DraftAgreement's digest. Errors:
// ErrPeerUntrusted, ErrTermsInvalid.
func (p AgreementPort) ProposeAgreement(ctx context.Context, in embassyports.ProposeAgreement) (embassyports.AgreementRecord, error) {
	var req DraftRequest
	if len(in.Terms) > 0 {
		if err := json.Unmarshal(in.Terms, &req); err != nil {
			return embassyports.AgreementRecord{}, fmt.Errorf("%w: %v", embassyports.ErrTermsInvalid, err)
		}
	}
	req.Provider, req.TemplateHash = in.CounterpartyWallet, in.TemplateHash
	if in.ValidUntil > 0 {
		req.ValidUntil = in.ValidUntil
	}
	if in.MaxRuns > 0 {
		req.MaxRuns = in.MaxRuns
	}
	sig, deadline, err := unpackOfficerAuth(in.OfficerSignature)
	if err != nil {
		return embassyports.AgreementRecord{}, err
	}
	req.Deadline = deadline
	v, err := p.S.Propose(ctx, portActor, req, sig)
	if err != nil {
		return embassyports.AgreementRecord{}, err
	}
	return v.Agreement, nil
}

func (p AgreementPort) ticket(ctx context.Context, id, kind string) (embassyports.TxTicket, error) {
	v, err := p.S.Agreement(ctx, id)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	tx := v.DecisionTx
	if kind == "withdraw" || kind == "request_cancellation" {
		tx = v.CancelTx
	}
	return embassyports.TxTicket{Kind: "agreement:" + kind, Status: "sent", TxHash: tx}, nil
}

// DecideAgreement implements IAgreement (provider accept / reject). Errors:
// ErrTermsMismatch (the received terms never matched the chain), ErrExpired.
func (p AgreementPort) DecideAgreement(ctx context.Context, id string, decision embassyports.DecisionKind, officerSig []byte) (embassyports.TxTicket, error) {
	sig, deadline, err := unpackOfficerAuth(officerSig)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	r, err := p.S.getRow(ctx, p.S.cfg.DB, id)
	if err != nil {
		var pend pendingRow
		if p.S.cfg.DB.WithContext(ctx).Where("agreement_id = ? AND state = ?", strings.TrimPrefix(strings.ToLower(id), "0x"), "mismatch").
			Limit(1).Find(&pend).RowsAffected == 1 {
			return embassyports.TxTicket{}, embassyports.ErrTermsMismatch
		}
		return embassyports.TxTicket{}, err
	}
	if r.Status == string(embassyports.AgreementExpired) {
		return embassyports.TxTicket{}, embassyports.ErrExpired
	}
	if _, err := p.S.Decide(ctx, portActor, id, DecisionRequest{Decision: string(decision), Deadline: deadline, OfficerSig: sig}); err != nil {
		return embassyports.TxTicket{}, err
	}
	return p.ticket(ctx, id, string(decision))
}

// WithdrawOrCancel implements IAgreement: a Proposed agreement is withdrawn
// (requester), an Active one gets a cancellation request (either party).
// Errors: ErrInvalidState.
func (p AgreementPort) WithdrawOrCancel(ctx context.Context, id string, officerSig []byte) (embassyports.TxTicket, error) {
	sig, deadline, err := unpackOfficerAuth(officerSig)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	r, err := p.S.getRow(ctx, p.S.cfg.DB, id)
	if err != nil {
		return embassyports.TxTicket{}, err
	}
	kind := "request_cancellation"
	switch r.Status {
	case string(embassyports.AgreementProposed):
		kind = "withdraw"
	case string(embassyports.AgreementActive):
	default:
		return embassyports.TxTicket{}, fmt.Errorf("%w: agreement is %s", embassyports.ErrInvalidState, r.Status)
	}
	if _, err := p.S.Decide(ctx, portActor, id, DecisionRequest{Decision: kind, Deadline: deadline, OfficerSig: sig}); err != nil {
		return embassyports.TxTicket{}, err
	}
	return p.ticket(ctx, id, kind)
}

// ListAgreements implements IAgreement (FR-A8). Cursor paging is not
// needed at this volume: one page of up to Limit (default 500).
func (p AgreementPort) ListAgreements(ctx context.Context, f embassyports.AgreementFilter) (embassyports.Page[embassyports.AgreementSummary], error) {
	views, err := p.S.AgreementList(ctx, string(f.Status), f.Counterparty, f.Limit)
	if err != nil {
		return embassyports.Page[embassyports.AgreementSummary]{}, err
	}
	out := embassyports.Page[embassyports.AgreementSummary]{Items: make([]embassyports.AgreementSummary, 0, len(views))}
	for _, v := range views {
		if !f.From.IsZero() && v.ValidUntil < f.From.UnixMilli() || !f.To.IsZero() && v.ValidFrom > f.To.UnixMilli() {
			continue
		}
		var txs []string
		for _, t := range []string{v.ProposeTx, v.DecisionTx, v.CancelTx} {
			if t != "" {
				txs = append(txs, t)
			}
		}
		out.Items = append(out.Items, embassyports.AgreementSummary{AgreementID: v.AgreementID, CounterpartyWallet: v.CounterpartyWallet,
			Status: v.Status, ValidUntil: v.ValidUntil, MaxRuns: v.MaxRuns, RunsApproved: v.RunsApproved, TxHashes: txs})
	}
	return out, nil
}
