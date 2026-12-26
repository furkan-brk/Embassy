// Package gateway implements EPIC 3 (EmbassyAPIGateway) for the on-prem
// Embassy node: the TLS 1.3 edge reverse proxy (F-GW-01), wallet auth guard
// (F-GW-02), RBAC authorizer (F-GW-03), REST/SSE/Health surfaces (F-GW-04..06),
// unified error catalogue (F-GW-07), node init (F-GW-08), and operator tools
// (F-GW-09..10).
package gateway

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
)

// Error codes defined in Plan §16.1 plus EPIC 3 gateway codes (F-GW-01..07).
const (
	ErrCodeAuthFailed         = "AUTH_FAILED"
	ErrCodeWalletBlocked      = "WALLET_BLOCKED"
	ErrCodeRoleMissing        = "ROLE_MISSING"
	ErrCodeRPCUnreachable     = "RPC_UNREACHABLE"
	ErrCodeLLMUnreachable     = "LLM_UNREACHABLE"
	ErrCodeLLMBadAnswer       = "LLM_BAD_ANSWER"
	ErrCodeSSRFBlocked        = "SSRF_BLOCKED"
	ErrCodeSpecParse          = "SPEC_PARSE"
	ErrCodePeerUntrusted      = "PEER_UNTRUSTED"
	ErrCodeTermsMismatch      = "TERMS_MISMATCH"
	ErrCodeAgreementNotActive = "AGREEMENT_NOT_ACTIVE"
	ErrCodeQuotaExhausted     = "QUOTA_EXHAUSTED"
	ErrCodeToolDenied         = "TOOL_DENIED"
	ErrCodeSignatureInvalid   = "SIGNATURE_INVALID"
	ErrCodeReportVoid         = "REPORT_VOID"
	ErrCodeHashMismatch       = "HASH_MISMATCH"
	ErrCodeStorageFull        = "STORAGE_FULL"
	ErrCodeUnsupportedVersion = "UNSUPPORTED_VERSION"

	// Edge & Gateway codes (F-GW-01 / F-GW-03 / F-GW-07 / F-GW-08)
	ErrCodePayloadTooLarge     = "PAYLOAD_TOO_LARGE"
	ErrCodeRateLimited         = "RATE_LIMITED"
	ErrCodeForbiddenRoute      = "FORBIDDEN_ROUTE"
	ErrCodeAdminCannotApprove  = "ADMIN_CANNOT_APPROVE"
	ErrCodeOfficerPendingChain = "OFFICER_PENDING_ONCHAIN"
	ErrCodeSetupInvalidState   = "SETUP_INVALID_STATE"
	ErrCodePassphraseTooShort  = "PASSPHRASE_TOO_SHORT"
	ErrCodePassphraseIncorrect = "PASSPHRASE_INCORRECT"
	ErrCodeVaultLocked         = "VAULT_LOCKED"

	// Generic codes for platform-side (embassy-service) responses that have
	// no domain code: one per HTTP status class (F-GW-07, z8tj1j3ra9).
	ErrCodeTemplateInvalid    = "TEMPLATE_INVALID"
	ErrCodeRunLimitReached    = "RUN_LIMIT_REACHED"
	ErrCodePeerReplay         = "PEER_REPLAY"
	ErrCodePeerClockSkew      = "PEER_CLOCK_SKEW"
	ErrCodeNotOfficer         = "NOT_OFFICER"
	ErrCodeTamperDetected     = "TAMPER_DETECTED"
	ErrCodeToolConfidential   = "TOOL_CONFIDENTIAL"
	ErrCodeRerunLimitReached  = "RERUN_LIMIT_REACHED"
	ErrCodeDryRunRequired     = "DRY_RUN_REQUIRED"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeConflict           = "CONFLICT"
	ErrCodeUpstreamFailed     = "UPSTREAM_FAILED"
	ErrCodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	ErrCodeUpstreamTimeout    = "UPSTREAM_TIMEOUT"
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeBadRequest         = "BAD_REQUEST"
	ErrCodeMethodNotAllowed   = "METHOD_NOT_ALLOWED"
	ErrCodeConfigInvalid      = "CONFIG_INVALID"
	ErrCodeInternal           = "INTERNAL"

	// Chain domain codes (F-CHN-09, z8tj1j3ra9).
	ErrCodeNodeFrozen      = "NODE_FROZEN"
	ErrCodeNodeInactive    = "NODE_INACTIVE"
	ErrCodeOwnerMismatch   = "OWNER_MISMATCH"
	ErrCodeInsufficientGas = "INSUFFICIENT_GAS"
	ErrCodeTxAmbiguous     = "TX_AMBIGUOUS"
	ErrCodeContractRevert  = "CONTRACT_REVERT"

	// Link / job state codes from EmbassyJobs (z8tj1j3ra9, F-FED-15).
	ErrCodeLinkNotActive       = "LINK_NOT_ACTIVE"
	ErrCodeLinkState           = "LINK_STATE"
	ErrCodeScopeMismatch       = "SCOPE_MISMATCH"
	ErrCodeJobState            = "JOB_STATE"
	ErrCodeKeyStale            = "KEY_STALE"
	ErrCodeChainWritesDisabled = "CHAIN_WRITES_DISABLED"
	// An agreement run ended without calling any allowed tool (ADR-K15).
	ErrCodeNoToolCall = "NO_TOOL_CALL"

	// Inbound job rejection reasons (rejectJob reason codes, ADR §3.3). The
	// requester sees one of these for a rejected job (F-FED-15).
	ErrCodeJobRejected              = "JOB_REJECTED"
	ErrCodeJobRejectedPolicyScope   = "JOB_REJECTED_POLICY_SCOPE"
	ErrCodeJobRejectedQuota         = "JOB_REJECTED_QUOTA"
	ErrCodeJobRejectedSize          = "JOB_REJECTED_SIZE"
	ErrCodeJobRejectedLink          = "JOB_REJECTED_LINK"
	ErrCodeJobRejectedOfficer       = "JOB_REJECTED_OFFICER"
	ErrCodeJobRejectedKeyRevoked    = "JOB_REJECTED_KEY_REVOKED"
	ErrCodeJobRejectedBlobFetch     = "JOB_REJECTED_BLOB_FETCH"
	ErrCodeJobRejectedDuplicateBlob = "JOB_REJECTED_DUPLICATE_BLOB"

	// Mobile approver pairing, push & device revocation codes (EPIC 9, F-MOB-01..03).
	ErrCodePairCodeInvalid   = "PAIR_CODE_INVALID"
	ErrCodeDeviceRevoked     = "DEVICE_REVOKED"
	ErrCodePushNotConfigured = "PUSH_NOT_CONFIGURED"
	ErrCodeDeviceMismatch    = "DEVICE_MISMATCH"
)

// Typed Err* sentinels corresponding to each catalogue code (Plan §8 F-GW-07).
var (
	ErrAuthFailed          = &CatalogError{Code: ErrCodeAuthFailed}
	ErrWalletBlocked       = &CatalogError{Code: ErrCodeWalletBlocked}
	ErrRoleMissing         = &CatalogError{Code: ErrCodeRoleMissing}
	ErrRPCUnreachable      = &CatalogError{Code: ErrCodeRPCUnreachable}
	ErrLLMUnreachable      = &CatalogError{Code: ErrCodeLLMUnreachable}
	ErrSSRFBlocked         = &CatalogError{Code: ErrCodeSSRFBlocked}
	ErrSpecParse           = &CatalogError{Code: ErrCodeSpecParse}
	ErrPeerUntrusted       = &CatalogError{Code: ErrCodePeerUntrusted}
	ErrTermsMismatch       = &CatalogError{Code: ErrCodeTermsMismatch}
	ErrAgreementNotActive  = &CatalogError{Code: ErrCodeAgreementNotActive}
	ErrQuotaExhausted      = &CatalogError{Code: ErrCodeQuotaExhausted}
	ErrToolDenied          = &CatalogError{Code: ErrCodeToolDenied}
	ErrSignatureInvalid    = &CatalogError{Code: ErrCodeSignatureInvalid}
	ErrReportVoid          = &CatalogError{Code: ErrCodeReportVoid}
	ErrHashMismatch        = &CatalogError{Code: ErrCodeHashMismatch}
	ErrStorageFull         = &CatalogError{Code: ErrCodeStorageFull}
	ErrUnsupportedVersion  = &CatalogError{Code: ErrCodeUnsupportedVersion}
	ErrPayloadTooLarge     = &CatalogError{Code: ErrCodePayloadTooLarge}
	ErrRateLimited         = &CatalogError{Code: ErrCodeRateLimited}
	ErrForbiddenRoute      = &CatalogError{Code: ErrCodeForbiddenRoute}
	ErrAdminCannotApprove  = &CatalogError{Code: ErrCodeAdminCannotApprove}
	ErrOfficerPendingChain = &CatalogError{Code: ErrCodeOfficerPendingChain}
	ErrSetupInvalidState   = &CatalogError{Code: ErrCodeSetupInvalidState}
	ErrPassphraseTooShort  = &CatalogError{Code: ErrCodePassphraseTooShort}
	ErrPassphraseIncorrect = &CatalogError{Code: ErrCodePassphraseIncorrect}
	ErrVaultLocked         = &CatalogError{Code: ErrCodeVaultLocked}
	ErrTemplateInvalid     = &CatalogError{Code: ErrCodeTemplateInvalid}
	ErrRunLimitReached     = &CatalogError{Code: ErrCodeRunLimitReached}
	ErrPeerReplay          = &CatalogError{Code: ErrCodePeerReplay}
	ErrPeerClockSkew       = &CatalogError{Code: ErrCodePeerClockSkew}
	ErrNotOfficer          = &CatalogError{Code: ErrCodeNotOfficer}
	ErrTamperDetected      = &CatalogError{Code: ErrCodeTamperDetected}
	ErrToolConfidential    = &CatalogError{Code: ErrCodeToolConfidential}
	ErrRerunLimitReached   = &CatalogError{Code: ErrCodeRerunLimitReached}
	ErrDryRunRequired      = &CatalogError{Code: ErrCodeDryRunRequired}
	ErrForbidden           = &CatalogError{Code: ErrCodeForbidden}
	ErrConflict            = &CatalogError{Code: ErrCodeConflict}
	ErrUpstreamFailed      = &CatalogError{Code: ErrCodeUpstreamFailed}
	ErrServiceUnavailable  = &CatalogError{Code: ErrCodeServiceUnavailable}
	ErrUpstreamTimeout     = &CatalogError{Code: ErrCodeUpstreamTimeout}
	ErrNotFound            = &CatalogError{Code: ErrCodeNotFound}
	ErrBadRequest          = &CatalogError{Code: ErrCodeBadRequest}
	ErrMethodNotAllowed    = &CatalogError{Code: ErrCodeMethodNotAllowed}
	ErrConfigInvalid       = &CatalogError{Code: ErrCodeConfigInvalid}
	ErrInternal            = &CatalogError{Code: ErrCodeInternal}
	ErrNodeFrozen          = &CatalogError{Code: ErrCodeNodeFrozen}
	ErrNodeInactive        = &CatalogError{Code: ErrCodeNodeInactive}
	ErrOwnerMismatch       = &CatalogError{Code: ErrCodeOwnerMismatch}
	ErrInsufficientGas     = &CatalogError{Code: ErrCodeInsufficientGas}
	ErrTxAmbiguous         = &CatalogError{Code: ErrCodeTxAmbiguous}
	ErrContractRevert      = &CatalogError{Code: ErrCodeContractRevert}
	ErrLinkNotActive       = &CatalogError{Code: ErrCodeLinkNotActive}
	ErrLinkState           = &CatalogError{Code: ErrCodeLinkState}
	ErrScopeMismatch       = &CatalogError{Code: ErrCodeScopeMismatch}
	ErrJobState            = &CatalogError{Code: ErrCodeJobState}
	ErrKeyStale            = &CatalogError{Code: ErrCodeKeyStale}
	ErrChainWritesDisabled = &CatalogError{Code: ErrCodeChainWritesDisabled}
	ErrNoToolCall          = &CatalogError{Code: ErrCodeNoToolCall}
	ErrPairCodeInvalid     = &CatalogError{Code: ErrCodePairCodeInvalid}
	ErrDeviceRevoked       = &CatalogError{Code: ErrCodeDeviceRevoked}
	ErrPushNotConfigured   = &CatalogError{Code: ErrCodePushNotConfigured}
	ErrDeviceMismatch      = &CatalogError{Code: ErrCodeDeviceMismatch}
)

// ErrorBody is the canonical error payload returned by every gateway surface
// (Plan §6.1, §16.1, NFR-U4). Stack traces are never included. The transitional
// Error field mirrors Message for backward compatibility with legacy clients
// (F-GW-04 §4, F-GW-07 §6).
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	NextStep  string `json:"next_step"`
	RequestID string `json:"request_id"`
	Error     string `json:"error,omitempty"`
	// Detail is operator-facing context for a 4xx (e.g. the spec parser's
	// "line 12, column 4", UC-03 3.0.E3). Only errors built with
	// NewPublicCatalogError carry it; never a stack trace or a value.
	Detail     string `json:"detail,omitempty"`
	DetailCode string `json:"detail_code,omitempty"`
}

// CatalogEntry defines the HTTP status and localized user-facing copy for one
// error code. JSON tags match the Dart generator export schema (F-GW-07 §4).
type CatalogEntry struct {
	Code       string `json:"code"`
	HTTPStatus int    `json:"http_status"`
	MessageEN  string `json:"message_en"`
	NextStepEN string `json:"next_step_en"`
	MessageTR  string `json:"message_tr"`
	NextStepTR string `json:"next_step_tr"`
}

//go:embed error_catalogue.json
var catalogJSON []byte

//go:embed error_details.json
var detailJSON []byte

type detailText struct {
	EN string
	TR string
}

var detailCatalog = func() map[string]detailText {
	var entries map[string]detailText
	if err := json.Unmarshal(detailJSON, &entries); err != nil {
		panic(err)
	}
	return entries
}()

var defaultCatalog = func() map[string]CatalogEntry {
	var list []CatalogEntry
	if err := json.Unmarshal(catalogJSON, &list); err != nil {
		panic(err)
	}
	entries := make(map[string]CatalogEntry, len(list))
	for _, entry := range list {
		if _, exists := entries[entry.Code]; exists || entry.Code == "" {
			panic("invalid error catalogue code: " + entry.Code)
		}
		entries[entry.Code] = entry
	}
	return entries
}()

// CatalogCodeForRejectReason maps a rejectJob reason code (ADR §3.3) to the
// catalogue code the requester is shown (F-FED-15). Unknown codes fall back
// to JOB_REJECTED.
func CatalogCodeForRejectReason(reason chain.ReasonCode) string {
	switch reason {
	case chain.ReasonPolicyScope:
		return ErrCodeJobRejectedPolicyScope
	case chain.ReasonQuota:
		return ErrCodeJobRejectedQuota
	case chain.ReasonSize:
		return ErrCodeJobRejectedSize
	case chain.ReasonLink:
		return ErrCodeJobRejectedLink
	case chain.ReasonOperator:
		return ErrCodeJobRejectedOfficer
	case chain.ReasonKeyRevoked:
		return ErrCodeJobRejectedKeyRevoked
	case chain.ReasonBlobFetch:
		return ErrCodeJobRejectedBlobFetch
	case chain.ReasonDuplicateBlob:
		return ErrCodeJobRejectedDuplicateBlob
	}
	return ErrCodeJobRejected
}

// codeForChainType maps a chaintq typed outcome (RegistryError.Type,
// LinkError.Type or a Temporal ApplicationError's Type()) to a code.
func codeForChainType(t string) (string, bool) {
	switch t {
	case chaintq.ErrTypeEmbassyNotOfficer:
		return ErrCodeNotOfficer, true
	case chaintq.ErrTypeEmbassyOfficerSignature, chaintq.ErrTypeEmbassyOwnerSignature:
		return ErrCodeSignatureInvalid, true
	case chaintq.ErrTypeEmbassyNodeFrozen:
		return ErrCodeNodeFrozen, true
	case chaintq.ErrTypeEmbassyNodeInactive:
		return ErrCodeNodeInactive, true
	case chaintq.ErrTypeEmbassyWrongParty, chaintq.ErrTypeEmbassyNotJobParty, chaintq.ErrTypeEmbassyNotAuthorized:
		return ErrCodeForbidden, true
	case chaintq.ErrTypeEmbassyAgreementState, chaintq.ErrTypeEmbassyNodeAlreadyActive:
		return ErrCodeConflict, true
	case chaintq.ErrTypeEmbassyAgreementBadInput, chaintq.ErrTypeEmbassyRegistryBadInput, chaintq.ErrTypeEmbassyBadScope:
		return ErrCodeBadRequest, true
	case chaintq.ErrTypeEmbassyPaused, chaintq.ErrTypeNotConfigured:
		return ErrCodeServiceUnavailable, true
	case chaintq.ErrTypeEmbassySignerMismatch:
		return ErrCodeConfigInvalid, true
	case chaintq.ErrTypeInsufficientFunds:
		return ErrCodeInsufficientGas, true
	case chaintq.ErrTypeSendAmbiguous:
		return ErrCodeTxAmbiguous, true
	case chaintq.ErrTypeTxFailed:
		return ErrCodeContractRevert, true
	case chaintq.ErrTypeEmbassyLinkNotActive:
		return ErrCodeLinkNotActive, true
	case chaintq.ErrTypeEmbassyLinkState:
		return ErrCodeLinkState, true
	case chaintq.ErrTypeEmbassyScopeMismatch:
		return ErrCodeScopeMismatch, true
	case chaintq.ErrTypeEmbassyJobNotOpen, chaintq.ErrTypeEmbassyJobNotAccepted:
		return ErrCodeJobState, true
	case chaintq.ErrTypeEmbassyStaleKey:
		return ErrCodeKeyStale, true
	}
	return "", false
}

// CatalogCodeForChainError maps pkg/chain, pkg/chaintq, and pkg/embassyfed
// errors to canonical gateway catalogue codes (F-CHN-09, z8tj1j3ra9).
func CatalogCodeForChainError(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	var notOfficer *chain.ErrNotOfficer
	if errors.As(err, &notOfficer) {
		return ErrCodeNotOfficer, true
	}
	var nodeInactive *chain.ErrNodeInactive
	if errors.As(err, &nodeInactive) {
		return ErrCodeNodeInactive, true
	}
	var sendAmbiguous *chain.ErrSendAmbiguous
	if errors.As(err, &sendAmbiguous) {
		return ErrCodeTxAmbiguous, true
	}
	var regErr *chaintq.RegistryError
	if errors.As(err, &regErr) {
		if code, ok := codeForChainType(regErr.Type); ok {
			return code, true
		}
	}
	var linkErr *chaintq.LinkError
	if errors.As(err, &linkErr) {
		if code, ok := codeForChainType(linkErr.Type); ok {
			return code, true
		}
	}
	// Job writes come back as Temporal application errors; read their Type()
	// through an interface so the gateway does not import the SDK.
	var typed interface{ Type() string }
	if errors.As(err, &typed) {
		if code, ok := codeForChainType(typed.Type()); ok {
			return code, true
		}
	}
	switch {
	case errors.Is(err, embassyfed.ErrNotOfficer), errors.Is(err, embassyports.ErrNotOfficer):
		return ErrCodeNotOfficer, true
	case errors.Is(err, embassyfed.ErrSignatureExpired), errors.Is(err, chain.ErrSignatureExpired),
		errors.Is(err, chain.ErrInvalidSignature), errors.Is(err, chain.ErrZeroOwner),
		errors.Is(err, chain.ErrOwnerIsOperator):
		return ErrCodeSignatureInvalid, true
	case errors.Is(err, chain.ErrOwnerMismatch):
		return ErrCodeOwnerMismatch, true
	case errors.Is(err, chain.ErrNodeIsFrozen):
		return ErrCodeNodeFrozen, true
	case errors.Is(err, chain.ErrNodeNotActive):
		return ErrCodeNodeInactive, true
	case errors.Is(err, chain.ErrWrongParty), errors.Is(err, chain.ErrSelfAgreement):
		return ErrCodeForbidden, true
	case errors.Is(err, chain.ErrAgreementNotActive):
		return ErrCodeAgreementNotActive, true
	case errors.Is(err, chain.ErrInvalidState), errors.Is(err, chain.ErrAgreementExists),
		errors.Is(err, chain.ErrReportExists), errors.Is(err, chain.ErrReportNotAnchored),
		errors.Is(err, chain.ErrHashMatches), errors.Is(err, chain.ErrCancellationPending),
		errors.Is(err, chain.ErrInvalidAuditIndex), errors.Is(err, chain.ErrNodeAlreadyActive):
		return ErrCodeConflict, true
	case errors.Is(err, chain.ErrZeroAgreementID), errors.Is(err, chain.ErrZeroHash),
		errors.Is(err, chain.ErrInvalidValidity), errors.Is(err, chain.ErrZeroMaxRuns),
		errors.Is(err, chain.ErrInvalidOfficer), errors.Is(err, chain.ErrUnknownNode),
		errors.Is(err, chain.ErrInvalidEndpoint), errors.Is(err, chain.ErrInvalidDisplayName),
		errors.Is(err, chain.ErrZeroEncKey):
		return ErrCodeBadRequest, true
	case errors.Is(err, chain.ErrPaused):
		return ErrCodeServiceUnavailable, true
	case errors.Is(err, chain.ErrLinkNotActive):
		return ErrCodeLinkNotActive, true
	case errors.Is(err, chain.ErrNotProposed), errors.Is(err, chain.ErrNotCountered),
		errors.Is(err, chain.ErrNoPendingProposal), errors.Is(err, chain.ErrNothingToRevoke):
		return ErrCodeLinkState, true
	case errors.Is(err, chain.ErrJobNotOpen), errors.Is(err, chain.ErrJobNotAccepted):
		return ErrCodeJobState, true
	case errors.Is(err, chain.ErrNotAuthorized), errors.Is(err, chain.ErrNotJobSender),
		errors.Is(err, chain.ErrNotJobRecipient):
		return ErrCodeForbidden, true
	case errors.Is(err, chain.ErrNotPaused), errors.Is(err, chain.ErrRenounceDisabled):
		return ErrCodeConflict, true
	case errors.Is(err, chain.ErrSelfJob), errors.Is(err, chain.ErrSelfLink),
		errors.Is(err, chain.ErrZeroAddress), errors.Is(err, chain.ErrZeroPayloadHash),
		errors.Is(err, chain.ErrZeroPayloadSize), errors.Is(err, chain.ErrZeroResultHash),
		errors.Is(err, chain.ErrZeroScopeHash), errors.Is(err, chain.ErrInvalidScopeTool):
		return ErrCodeBadRequest, true
	case errors.Is(err, chain.ErrNoSigner), errors.Is(err, chain.ErrRegistryNotConfigured):
		return ErrCodeConfigInvalid, true
	case errors.Is(err, chaintq.ErrDisabled):
		return ErrCodeChainWritesDisabled, true
	case errors.Is(err, chain.ErrTxReverted), errors.Is(err, chain.ErrOutOfGas):
		return ErrCodeContractRevert, true
	case errors.Is(err, chain.ErrUnexpectedLog), errors.Is(err, chain.ErrLogWrongContract),
		errors.Is(err, chain.ErrLogRemoved), errors.Is(err, chain.ErrJobCreatedLogMissing),
		errors.Is(err, chain.ErrJobCreatedLogMismatch):
		return ErrCodeTxAmbiguous, true
	case errors.Is(err, netguard.ErrBodyTooLarge):
		return ErrCodeUpstreamFailed, true
	case chain.IsInsufficientFunds(err):
		return ErrCodeInsufficientGas, true
	case errors.Is(err, chain.ErrReceiptTimeout):
		return ErrCodeTxAmbiguous, true
	case errors.Is(err, chain.ErrContractRevert):
		return ErrCodeContractRevert, true
	}
	return "", false
}

// CatalogEntries returns all error catalogue entries sorted deterministically
// by code (used for tests and JSON export to Dart/Flutter; F-GW-07 §4).
func CatalogEntries() []CatalogEntry {
	keys := make([]string, 0, len(defaultCatalog))
	for k := range defaultCatalog {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]CatalogEntry, 0, len(keys))
	for _, k := range keys {
		out = append(out, defaultCatalog[k])
	}
	return out
}

// ExportCatalogJSON serializes the entire error catalogue as deterministic
// indented JSON for Dart/Flutter synchronization (F-GW-07 Step 3).
func ExportCatalogJSON() ([]byte, error) {
	b, err := json.MarshalIndent(CatalogEntries(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// CatalogError is a typed domain error that maps directly to an ErrorCatalogue
// entry. Detail is for server-side logs only and is NEVER sent to the client.
type CatalogError struct {
	Code   string
	Detail string
	// Public: Detail may be shown to the operator (4xx only).
	Public     bool
	DetailCode string
}

func (e *CatalogError) Error() string {
	if e.Detail != "" {
		return e.Code + ": " + e.Detail
	}
	return e.Code
}

// Is allows errors.Is comparisons against sentinel *CatalogError instances by
// matching on Code.
func (e *CatalogError) Is(target error) bool {
	t, ok := target.(*CatalogError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// NewCatalogError creates a typed error for the given catalogue code.
func NewCatalogError(code, detail string) *CatalogError {
	return &CatalogError{Code: code, Detail: detail}
}

// NewPublicCatalogError is NewCatalogError whose detail the operator sees in
// the response's "detail" field (4xx only). Use it for validation messages
// that name a place (a line, a field path), never for values or internals.
func NewPublicCatalogError(code, detail string) *CatalogError {
	return &CatalogError{Code: code, Detail: detail, Public: true}
}

// NewValidationError exposes only catalogue text, never submitted values.
func NewValidationError(code, key string) *CatalogError {
	return &CatalogError{Code: code, DetailCode: key, Detail: detailCatalog[key].EN, Public: true}
}

// LookupError resolves an error code to its HTTP status and localized
// ErrorBody. Unknown codes (or legacy "INTERNAL_ERROR") map safely to
// ErrCodeInternal ("INTERNAL", 500; F-GW-07 §4).
func LookupError(code, lang, requestID string) (int, ErrorBody) {
	if code == "INTERNAL_ERROR" {
		code = ErrCodeInternal
	}
	entry, ok := defaultCatalog[code]
	if !ok {
		entry = defaultCatalog[ErrCodeInternal]
		code = ErrCodeInternal
	}
	useTR := isTurkish(lang)
	msg := entry.MessageEN
	next := entry.NextStepEN
	if useTR && entry.MessageTR != "" {
		msg = entry.MessageTR
		next = entry.NextStepTR
	}
	return entry.HTTPStatus, ErrorBody{
		Code:      code,
		Message:   msg,
		NextStep:  next,
		RequestID: requestID,
		Error:     msg,
	}
}

// clientStatus is the status a node response goes out with. Cloudflare, which
// the panels sit behind, swaps the body of an origin's 502 or 504 for its own
// page, so the reason and next step would be lost. Those go out as 503; the
// catalogue code in the body still says what happened.
func clientStatus(status int) int {
	if status == http.StatusBadGateway || status == http.StatusGatewayTimeout {
		return http.StatusServiceUnavailable
	}
	return status
}

// WriteCatalogError writes a standardized JSON error response for the given
// catalogue code, pulling the request ID and language preference from r.
func WriteCatalogError(w http.ResponseWriter, r *http.Request, code string) {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	status, body := LookupError(code, lang, reqID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(clientStatus(status))
	_ = json.NewEncoder(w).Encode(body)
}

func writeCatalogErrorDetail(w http.ResponseWriter, r *http.Request, code, detail, detailCode string) {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	status, body := LookupError(code, lang, reqID)
	body.Detail = detail
	if text, ok := detailCatalog[detailCode]; ok {
		body.DetailCode = detailCode
		if isTurkish(lang) {
			body.Detail = text.TR
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(clientStatus(status))
	_ = json.NewEncoder(w).Encode(body)
}

// CodeForStatus is the generic catalogue code for an HTTP error status, used
// where a response has no domain code (F-GW-07).
func CodeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return ErrCodeBadRequest
	case http.StatusUnauthorized:
		return ErrCodeAuthFailed
	case http.StatusForbidden:
		return ErrCodeForbidden
	case http.StatusNotFound:
		return ErrCodeNotFound
	case http.StatusMethodNotAllowed:
		return ErrCodeMethodNotAllowed
	case http.StatusConflict:
		return ErrCodeConflict
	case http.StatusRequestEntityTooLarge:
		return ErrCodePayloadTooLarge
	case http.StatusTooManyRequests:
		return ErrCodeRateLimited
	case http.StatusBadGateway:
		return ErrCodeUpstreamFailed
	case http.StatusServiceUnavailable:
		return ErrCodeServiceUnavailable
	case http.StatusGatewayTimeout:
		return ErrCodeUpstreamTimeout
	}
	if status >= 400 && status < 500 {
		return ErrCodeBadRequest
	}
	return ErrCodeInternal
}

// DetailedErrorBody is the catalogue body for a response that keeps its own
// HTTP status, its specific (content-free) text in Error, and optionally a
// domain code instead of the generic one. It is the bridge for services
// whose clients already read "error" / domain "code" (embassy-service).
// For 500 the detail is logged with the request id and never returned.
func DetailedErrorBody(w http.ResponseWriter, r *http.Request, status int, domainCode, detail string) ErrorBody {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	generic := CodeForStatus(status)
	_, body := LookupError(generic, lang, reqID)
	if domainCode != "" {
		body.Code = domainCode
	}
	switch {
	case status >= 500 && status != http.StatusBadGateway && status != http.StatusServiceUnavailable && status != http.StatusGatewayTimeout:
		if detail != "" {
			slog.ErrorContext(logCtx(r, reqID), "5xx response", "component", "catalog", "code", body.Code, "detail", detail)
		}
	case detail != "":
		body.Error = detail
	}
	return body
}

// WriteError maps any Go error (including *CatalogError, http.MaxBytesError, or
// unknown internal errors) to a standardized ErrorBody response. For 5xx or
// unknown errors, internal details are logged server-side with request_id and
// NEVER leaked into the HTTP response (F-GW-07 §3, §4).
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	reqID := ensureRequestID(w, r)
	var catErr *CatalogError
	if errors.As(err, &catErr) {
		status, _ := LookupError(catErr.Code, "", reqID)
		if status >= 500 && catErr.Detail != "" {
			slog.ErrorContext(logCtx(r, reqID), "5xx catalog error", "component", "gateway", "code", catErr.Code, "detail", catErr.Detail)
		}
		if catErr.Public && status < 500 && catErr.Detail != "" {
			writeCatalogErrorDetail(w, r, catErr.Code, catErr.Detail, catErr.DetailCode)
			return
		}
		WriteCatalogError(w, r, catErr.Code)
		return
	}
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		WriteCatalogError(w, r, ErrCodePayloadTooLarge)
		return
	}
	if err != nil {
		slog.ErrorContext(logCtx(r, reqID), "internal error", "component", "gateway", "code", ErrCodeInternal, "detail", err.Error())
	}
	WriteCatalogError(w, r, ErrCodeInternal)
}

// RecoverAndCatalogMiddleware catches any panic in next, logs the panic value
// server-side with the request ID (without sending any stack trace to the
// client), and writes a clean 500 INTERNAL ErrorBody response (F-GW-07 Step 2).
func RecoverAndCatalogMiddleware(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				reqID := ensureRequestID(w, r)
				slog.ErrorContext(logCtx(r, reqID), "recovered panic", "component", "gateway", "code", ErrCodeInternal, "panic", fmt.Sprint(rec))
				WriteCatalogError(w, r, ErrCodeInternal)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func ensureRequestID(w http.ResponseWriter, r *http.Request) string {
	reqID := RequestIDFromRequest(r)
	if reqID == "" {
		reqID = newRequestID()
		if r != nil {
			r.Header.Set(HeaderRequestID, reqID)
		}
	}
	if w != nil {
		w.Header().Set(HeaderRequestID, reqID)
	}
	return reqID
}

func isTurkish(acceptLang string) bool {
	primary := strings.ToLower(strings.TrimSpace(acceptLang))
	if idx := strings.IndexAny(primary, ",;"); idx >= 0 {
		primary = primary[:idx]
	}
	return primary == "tr" || strings.HasPrefix(primary, "tr-")
}

type reqIDKeyType struct{}

// HeaderRequestID is the canonical request correlation header set by the edge.
const HeaderRequestID = "X-Request-Id"

// WithRequestID returns a copy of ctx carrying the request ID.
// The ID is also handed to elog so structured log lines written with this
// context carry request_id (F-FND-04).
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(elog.WithRequestID(ctx, id), reqIDKeyType{}, id)
}

// RequestIDFromContext extracts the request ID stored by the edge middleware.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(reqIDKeyType{}).(string)
	return id
}

// RequestIDFromRequest extracts the request ID from r's context or header.
func RequestIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	if id := RequestIDFromContext(r.Context()); id != "" {
		return id
	}
	return fmt.Sprint(strings.TrimSpace(r.Header.Get(HeaderRequestID)))
}

// logCtx is r's context with reqID, so the JSON log line carries request_id
// (and trace_id when the edge set one) as fields (F-FND-04).
func logCtx(r *http.Request, reqID string) context.Context {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	if elog.RequestID(ctx) == "" && reqID != "" {
		ctx = elog.WithRequestID(ctx, reqID)
	}
	return ctx
}
