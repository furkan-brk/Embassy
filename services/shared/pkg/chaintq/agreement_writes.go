// Agreement writes: propose, decide, anchor a report, receipt and dispute.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// EmbassyAgreements writes on chain-tq (F-CHN-02/09, ADR-K02). Same rules as
// the registry and job writes: the key lives only in the chain worker, one
// attempt, no Temporal retry (the chain client itself retries a send that
// definitely did not leave the process), typed outcomes, the tx hash in
// Details when the send is ambiguous. Officer signatures are produced
// off-chain by the officer's wallet and only relayed here.

// AgreementsWriter is the slice of *chain.EmbassyAgreementsClient the activities need.
type AgreementsWriter interface {
	Propose(ctx context.Context, p eip712.Proposal, auth chain.OfficerAuth) (string, error)
	Accept(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
	Reject(ctx context.Context, id, reasonHash [32]byte, auth chain.OfficerAuth) (string, error)
	Cancel(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
	RequestCancellation(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
	AnchorReport(ctx context.Context, agreementID, reportID, contentHash [32]byte, auth chain.OfficerAuth) (string, error)
	ConfirmReceipt(ctx context.Context, agreementID, reportID [32]byte) (string, error)
	DisputeReport(ctx context.Context, agreementID, reportID, computedHash [32]byte) (string, error)
	AnchorAuditHead(ctx context.Context, index uint64, headHash [32]byte) (string, error)
	From() common.Address
}

// Agreement operations (AgreementWriteInput.Op).
const (
	AgreementOpPropose             = "propose"
	AgreementOpAccept              = "accept"
	AgreementOpReject              = "reject"
	AgreementOpCancel              = "cancel"
	AgreementOpRequestCancellation = "requestCancellation"
	AgreementOpAnchorReport        = "anchorReport"
	AgreementOpConfirmReceipt      = "confirmReceipt"
	AgreementOpDisputeReport       = "disputeReport"
	AgreementOpManualDispute       = "manuallyDisputeReport"
	AgreementOpAnchorAuditHead     = "anchorAuditHead"
)

// Typed agreement outcomes (on top of the shared ErrType*/Embassy* set).
const (
	ErrTypeEmbassyAgreementBadInput = "EmbassyAgreementBadInput" // zero ids/hashes, bad numbers, malformed input
	ErrTypeEmbassyNotOfficer        = "EmbassyNotOfficer"        // the signature does not come from an officer of the calling node
	ErrTypeEmbassyOfficerSignature  = "EmbassyOfficerSignature"  // officer signature malformed or expired
	ErrTypeEmbassyWrongParty        = "EmbassyWrongParty"        // this node is not the party the call needs
	ErrTypeEmbassyAgreementState    = "EmbassyAgreementState"    // the state machine refuses (not active, exists, already anchored, …)
)

// AgreementErrorType classifies an agreement write error ("" = no typed reason).
func AgreementErrorType(err error) string {
	var notOfficer *chain.ErrNotOfficer
	switch {
	case err == nil:
		return ""
	case chain.IsInsufficientFunds(err):
		return ErrTypeInsufficientFunds
	case errors.As(err, &notOfficer):
		return ErrTypeEmbassyNotOfficer
	case errors.Is(err, chain.ErrInvalidSignature), errors.Is(err, chain.ErrSignatureExpired):
		return ErrTypeEmbassyOfficerSignature
	case errors.Is(err, chain.ErrWrongParty), errors.Is(err, chain.ErrSelfAgreement):
		return ErrTypeEmbassyWrongParty
	case errors.Is(err, chain.ErrInvalidState), errors.Is(err, chain.ErrAgreementNotActive),
		errors.Is(err, chain.ErrAgreementExists), errors.Is(err, chain.ErrReportExists),
		errors.Is(err, chain.ErrReportNotAnchored), errors.Is(err, chain.ErrHashMatches),
		errors.Is(err, chain.ErrCancellationPending), errors.Is(err, chain.ErrInvalidAuditIndex):
		return ErrTypeEmbassyAgreementState
	case errors.Is(err, chain.ErrZeroAgreementID), errors.Is(err, chain.ErrZeroHash),
		errors.Is(err, chain.ErrInvalidValidity), errors.Is(err, chain.ErrZeroMaxRuns), errors.Is(err, errBadAgreementInput):
		return ErrTypeEmbassyAgreementBadInput
	}
	return EmbassyErrorType(err)
}

var errBadAgreementInput = errors.New("chaintq: bad agreement input")

func mapAgreementOutcome(hash string, err error) (TxResult, error) {
	if t := AgreementErrorType(err); t != "" {
		return TxResult{}, temporal.NewNonRetryableApplicationError(err.Error(), t, nil, hash)
	}
	return mapOutcome(hash, err)
}

// AgreementWriteInput is one EmbassyAgreements write. Ids and hashes are
// 0x-hex 32 bytes; Deadline is decimal unix seconds and Signature 0x-hex 65
// bytes (the officer's EIP-712 signature; unused by confirm/dispute/audit head).
type AgreementWriteInput struct {
	Op           string
	AgreementID  string
	Provider     string // propose
	TemplateHash string // propose
	TermsHash    string // propose
	ValidUntil   uint64 // propose
	MaxRuns      uint32 // propose
	ReasonHash   string // reject (optional, informational)
	ReportID     string // anchor / confirm / dispute
	ContentHash  string // anchor
	ComputedHash string // dispute
	AuditIndex   uint64 // anchorAuditHead
	HeadHash     string // anchorAuditHead
	Deadline     string
	Signature    string
	ChainQueue   string
}

func (in AgreementWriteInput) hash(field, v string, optional bool) ([32]byte, error) {
	if optional && strings.TrimSpace(v) == "" {
		return [32]byte{}, nil
	}
	h, err := hex32(strings.TrimSpace(v))
	if err != nil {
		return h, fmt.Errorf("%s: %s must be 32 bytes of hex: %w", in.Op, field, errBadAgreementInput)
	}
	return h, nil
}

func (in AgreementWriteInput) auth() (chain.OfficerAuth, error) {
	d, ok := new(big.Int).SetString(strings.TrimSpace(in.Deadline), 10)
	if !ok || d.Sign() < 0 {
		return chain.OfficerAuth{}, fmt.Errorf("%s: deadline must be decimal unix seconds: %w", in.Op, chain.ErrSignatureExpired)
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(in.Signature), "0x"))
	if err != nil || len(sig) != 65 {
		return chain.OfficerAuth{}, fmt.Errorf("%s: signature must be 65 bytes of hex: %w", in.Op, chain.ErrInvalidSignature)
	}
	return chain.OfficerAuth{Deadline: d, Signature: sig}, nil
}

// AgreementWrite is the single chain-tq activity for EmbassyAgreements; the
// Op picks the contract call. Not retried.
func (a *Activities) AgreementWrite(ctx context.Context, in AgreementWriteInput) (TxResult, error) {
	if a.Agreements == nil {
		return TxResult{}, notConfigured("embassy agreements contract")
	}
	hash, err := a.agreementSend(ctx, in)
	return mapAgreementOutcome(hash, err)
}

func (a *Activities) agreementSend(ctx context.Context, in AgreementWriteInput) (string, error) {
	w := a.Agreements
	id, err := in.hash("agreementId", in.AgreementID, false)
	if err != nil {
		return "", err
	}
	switch in.Op {
	case AgreementOpPropose:
		if !common.IsHexAddress(in.Provider) {
			return "", fmt.Errorf("propose: provider must be an address: %w", errBadAgreementInput)
		}
		tpl, err := in.hash("templateHash", in.TemplateHash, false)
		if err != nil {
			return "", err
		}
		terms, err := in.hash("termsHash", in.TermsHash, false)
		if err != nil {
			return "", err
		}
		auth, err := in.auth()
		if err != nil {
			return "", err
		}
		return w.Propose(ctx, eip712.Proposal{AgreementID: id, Requester: w.From(), Provider: common.HexToAddress(in.Provider),
			TemplateHash: tpl, TermsHash: terms, ValidUntil: in.ValidUntil, MaxRuns: in.MaxRuns, Deadline: auth.Deadline}, auth)
	case AgreementOpAccept, AgreementOpCancel, AgreementOpRequestCancellation:
		auth, err := in.auth()
		if err != nil {
			return "", err
		}
		switch in.Op {
		case AgreementOpAccept:
			return w.Accept(ctx, id, auth)
		case AgreementOpCancel:
			return w.Cancel(ctx, id, auth)
		}
		return w.RequestCancellation(ctx, id, auth)
	case AgreementOpReject:
		reason, err := in.hash("reasonHash", in.ReasonHash, true)
		if err != nil {
			return "", err
		}
		auth, err := in.auth()
		if err != nil {
			return "", err
		}
		return w.Reject(ctx, id, reason, auth)
	case AgreementOpAnchorReport:
		rid, err := in.hash("reportId", in.ReportID, false)
		if err != nil {
			return "", err
		}
		ch, err := in.hash("contentHash", in.ContentHash, false)
		if err != nil {
			return "", err
		}
		auth, err := in.auth()
		if err != nil {
			return "", err
		}
		return w.AnchorReport(ctx, id, rid, ch, auth)
	case AgreementOpConfirmReceipt:
		rid, err := in.hash("reportId", in.ReportID, false)
		if err != nil {
			return "", err
		}
		return w.ConfirmReceipt(ctx, id, rid)
	case AgreementOpDisputeReport:
		rid, err := in.hash("reportId", in.ReportID, false)
		if err != nil {
			return "", err
		}
		computed, err := in.hash("computedHash", in.ComputedHash, false)
		if err != nil {
			return "", err
		}
		return w.DisputeReport(ctx, id, rid, computed)
	case AgreementOpManualDispute:
		writer, ok := w.(interface {
			ManuallyDisputeReport(context.Context, [32]byte, [32]byte, [32]byte, chain.OfficerAuth) (string, error)
		})
		if !ok {
			return "", fmt.Errorf("manual dispute writer unavailable: %w", errBadAgreementInput)
		}
		rid, err := in.hash("reportId", in.ReportID, false)
		if err != nil {
			return "", err
		}
		reason, err := in.hash("reasonHash", in.ReasonHash, false)
		if err != nil {
			return "", err
		}
		auth, err := in.auth()
		if err != nil {
			return "", err
		}
		return writer.ManuallyDisputeReport(ctx, id, rid, reason, auth)
	}
	return "", fmt.Errorf("unknown agreement op %q: %w", in.Op, errBadAgreementInput)
}

// AuditHeadWrite anchors this node's audit-log head (F-STO-08 uses it). Not retried.
func (a *Activities) AuditHeadWrite(ctx context.Context, in AgreementWriteInput) (TxResult, error) {
	if a.Agreements == nil {
		return TxResult{}, notConfigured("embassy agreements contract")
	}
	head, err := in.hash("headHash", in.HeadHash, false)
	if err != nil {
		return mapAgreementOutcome("", err)
	}
	hash, err := a.Agreements.AnchorAuditHead(ctx, in.AuditIndex, head)
	return mapAgreementOutcome(hash, err)
}

// AgreementWorkflow runs on the CALLER's queue (no key) and executes exactly
// one write on chain-tq.
func AgreementWorkflow(ctx workflow.Context, in AgreementWriteInput) (TxResult, error) {
	var a *Activities
	act := interface{}(a.AgreementWrite)
	if in.Op == AgreementOpAnchorAuditHead {
		act = a.AuditHeadWrite
	}
	var res TxResult
	err := workflow.ExecuteActivity(writeCtx(ctx, in.ChainQueue), act, in).Get(ctx, &res)
	return res, err
}

// AgreementWrite starts AgreementWorkflow on c.PlatformQueue and waits for the
// verdict; failures come back as *RegistryError (same Type/Msg/TxHash shape).
// The workflow ID is derived from the op and its target, so a caller that
// retries after a timeout joins the first attempt instead of sending twice.
func (c *Client) AgreementWrite(ctx context.Context, in AgreementWriteInput) (TxResult, error) {
	if c == nil || c.Temporal == nil {
		return TxResult{}, errNotConfigured
	}
	if in.ChainQueue == "" {
		in.ChainQueue = c.ChainQueue
	}
	wait := c.Wait
	if wait <= 0 {
		wait = DefaultWait
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	run, err := c.Temporal.ExecuteWorkflow(waitCtx, client.StartWorkflowOptions{
		ID:        AgreementWorkflowID(in),
		TaskQueue: c.PlatformQueue,
	}, AgreementWorkflow, in)
	if err != nil {
		return TxResult{}, fmt.Errorf("chain: start agreement %s: %w", in.Op, err)
	}
	var res TxResult
	if err := run.Get(waitCtx, &res); err != nil {
		if waitCtx.Err() != nil {
			return TxResult{}, &RegistryError{Msg: "no answer from chain-tq in time; the write may still land — re-read the agreement before retrying"}
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) {
			re := &RegistryError{Type: app.Type(), Msg: app.Message()}
			var hash string
			if app.HasDetails() && app.Details(&hash) == nil {
				re.TxHash = hash
			}
			return TxResult{}, re
		}
		return TxResult{}, &RegistryError{Msg: err.Error()}
	}
	return res, nil
}

// AgreementWorkflowID is deterministic per (op, agreement[, report | audit index]):
// a second start while the first is still running joins it (the SDK returns
// the existing run). After it closed, a new start runs again — harmless, the
// contract's state machine refuses a repeated transition (typed
// EmbassyAgreementState) and the caller re-reads the agreement.
func AgreementWorkflowID(in AgreementWriteInput) string {
	key := strings.ToLower(strings.TrimPrefix(in.AgreementID, "0x"))
	switch in.Op {
	case AgreementOpAnchorReport, AgreementOpConfirmReceipt, AgreementOpDisputeReport, AgreementOpManualDispute:
		key += "-" + strings.ToLower(strings.TrimPrefix(in.ReportID, "0x"))
	case AgreementOpAnchorAuditHead:
		key = "audit-" + strconv.FormatUint(in.AuditIndex, 10)
	}
	if key == "" {
		key = uuid.NewString()
	}
	return "embassy-agreement-" + in.Op + "-" + key
}
