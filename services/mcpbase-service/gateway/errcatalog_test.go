package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
)

// typedErr stands in for a Temporal ApplicationError: an error with Type().
type typedErr string

func (e typedErr) Error() string { return "chain: " + string(e) }
func (e typedErr) Type() string  { return string(e) }

func TestCatalogCodeForRejectReason(t *testing.T) {
	want := map[chain.ReasonCode]string{
		chain.ReasonUnspecified:   ErrCodeJobRejected,
		chain.ReasonPolicyScope:   ErrCodeJobRejectedPolicyScope,
		chain.ReasonQuota:         ErrCodeJobRejectedQuota,
		chain.ReasonSize:          ErrCodeJobRejectedSize,
		chain.ReasonLink:          ErrCodeJobRejectedLink,
		chain.ReasonOperator:      ErrCodeJobRejectedOfficer,
		chain.ReasonKeyRevoked:    ErrCodeJobRejectedKeyRevoked,
		chain.ReasonBlobFetch:     ErrCodeJobRejectedBlobFetch,
		chain.ReasonDuplicateBlob: ErrCodeJobRejectedDuplicateBlob,
		chain.ReasonCode(42):      ErrCodeJobRejected,
	}
	for reason, code := range want {
		got := CatalogCodeForRejectReason(reason)
		if got != code {
			t.Errorf("reason %d -> %s, want %s", reason, got, code)
		}
		if _, ok := defaultCatalog[got]; !ok {
			t.Errorf("reason %d code %s missing from the catalogue", reason, got)
		}
	}
}

// TestErrCatalog_AllEntriesValidAndLocalized verifies F-GW-07 Step 1 & §7:
//   - Every Plan §16.1 core code and EPIC 3 gateway code is present in the
//     catalogue with a valid HTTP status, EN message/next_step, TR message/next_step,
//     and transitional "error" mirror field.
//   - Every typed Err* sentinel resolves via errors.Is and WriteError.
func TestErrCatalog_AllEntriesValidAndLocalized(t *testing.T) {
	requiredSection161Codes := []string{
		ErrCodeAuthFailed,
		ErrCodeWalletBlocked,
		ErrCodeRoleMissing,
		ErrCodeRPCUnreachable,
		ErrCodeLLMUnreachable,
		ErrCodeLLMBadAnswer,
		ErrCodeSSRFBlocked,
		ErrCodeSpecParse,
		ErrCodePeerUntrusted,
		ErrCodeTermsMismatch,
		ErrCodeAgreementNotActive,
		ErrCodeQuotaExhausted,
		ErrCodeToolDenied,
		ErrCodeSignatureInvalid,
		ErrCodeReportVoid,
		ErrCodeHashMismatch,
		ErrCodeStorageFull,
		ErrCodeUnsupportedVersion,
		ErrCodePayloadTooLarge,
		ErrCodeRateLimited,
		ErrCodeForbiddenRoute,
		ErrCodeAdminCannotApprove,
		ErrCodeOfficerPendingChain,
		ErrCodeSetupInvalidState,
		ErrCodePassphraseTooShort,
		ErrCodeNotFound,
		ErrCodeBadRequest,
		ErrCodeMethodNotAllowed,
		ErrCodeConfigInvalid,
		ErrCodeInternal,
		ErrCodePassphraseIncorrect,
		ErrCodeVaultLocked,
		ErrCodeForbidden,
		ErrCodeConflict,
		ErrCodeTemplateInvalid,
		ErrCodeRunLimitReached,
		ErrCodePeerReplay,
		ErrCodePeerClockSkew,
		ErrCodeNotOfficer,
		ErrCodeTamperDetected,
		ErrCodeToolConfidential,
		ErrCodeRerunLimitReached,
		ErrCodeDryRunRequired,
		ErrCodeUpstreamFailed,
		ErrCodeServiceUnavailable,
		ErrCodeUpstreamTimeout,
		ErrCodeNodeFrozen,
		ErrCodeNodeInactive,
		ErrCodeOwnerMismatch,
		ErrCodeInsufficientGas,
		ErrCodeTxAmbiguous,
		ErrCodeContractRevert,
		ErrCodeLinkNotActive,
		ErrCodeLinkState,
		ErrCodeScopeMismatch,
		ErrCodeJobState,
		ErrCodeKeyStale,
		ErrCodeChainWritesDisabled,
		ErrCodeNoToolCall,
		ErrCodeJobRejected,
		ErrCodeJobRejectedPolicyScope,
		ErrCodeJobRejectedQuota,
		ErrCodeJobRejectedSize,
		ErrCodeJobRejectedLink,
		ErrCodeJobRejectedOfficer,
		ErrCodeJobRejectedKeyRevoked,
		ErrCodeJobRejectedBlobFetch,
		ErrCodeJobRejectedDuplicateBlob,
		ErrCodePairCodeInvalid,
		ErrCodeDeviceRevoked,
		ErrCodePushNotConfigured,
		ErrCodeDeviceMismatch,
	}

	entries := CatalogEntries()
	if len(entries) != len(requiredSection161Codes) {
		t.Fatalf("CatalogEntries count = %d, want %d", len(entries), len(requiredSection161Codes))
	}

	for _, code := range requiredSection161Codes {
		t.Run(code, func(t *testing.T) {
			statusEN, bodyEN := LookupError(code, "en-US", "req-test-123")
			if statusEN < 400 || statusEN > 599 {
				t.Fatalf("%s: invalid HTTP status %d", code, statusEN)
			}
			if bodyEN.Code != code || bodyEN.Message == "" || bodyEN.NextStep == "" || bodyEN.RequestID != "req-test-123" {
				t.Fatalf("%s: incomplete EN ErrorBody: %+v", code, bodyEN)
			}
			if bodyEN.Error != bodyEN.Message {
				t.Fatalf("%s: transitional Error field %q != Message %q", code, bodyEN.Error, bodyEN.Message)
			}

			statusTR, bodyTR := LookupError(code, "tr-TR,tr;q=0.9", "req-test-123")
			if statusTR != statusEN {
				t.Fatalf("%s: TR status %d != EN status %d", code, statusTR, statusEN)
			}
			if bodyTR.Message == "" || bodyTR.NextStep == "" || bodyTR.Message == bodyEN.Message {
				t.Fatalf("%s: expected distinct Turkish Message, got TR=%q EN=%q", code, bodyTR.Message, bodyEN.Message)
			}
		})
	}
}

// TestErrCatalog_UnknownErrorsAndPanicsMapToInternalWithoutStackTrace verifies
// F-GW-07 Step 2 & §8:
//   - Unknown Go errors and panics map to 500 INTERNAL + request_id.
//   - Internal error strings, file names, and stack traces NEVER appear in the
//     HTTP response body.
func TestErrCatalog_UnknownErrorsAndPanicsMapToInternalWithoutStackTrace(t *testing.T) {
	// 1. Unknown raw error via WriteError -> 500 INTERNAL, secret internal details redacted.
	reqErr := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	reqErr = reqErr.WithContext(WithRequestID(reqErr.Context(), "req-secret-err-01"))
	recErr := httptest.NewRecorder()
	WriteError(recErr, reqErr, errors.New("sqlite3: disk I/O error at /data/embassy.db:goroutine 42 [running] runtime/debug.Stack"))

	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("unknown error status = %d, want 500", recErr.Code)
	}
	rawBody := recErr.Body.String()
	for _, forbidden := range []string{"sqlite3", "/data/embassy.db", "goroutine", "runtime/debug", ".go:"} {
		if strings.Contains(rawBody, forbidden) {
			t.Fatalf("500 response leaked internal detail %q: %s", forbidden, rawBody)
		}
	}
	var errBody ErrorBody
	if err := json.Unmarshal([]byte(rawBody), &errBody); err != nil {
		t.Fatalf("decode 500 ErrorBody: %v", err)
	}
	if errBody.Code != ErrCodeInternal || errBody.RequestID != "req-secret-err-01" {
		t.Fatalf("unexpected 500 ErrorBody: %+v", errBody)
	}

	// 2. Panic inside handler wrapped by RecoverAndCatalogMiddleware -> 500 INTERNAL, no stack trace.
	panicHandler := RecoverAndCatalogMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret-key-0xdeadbeef-panicked at internal/storage/keyring.go:99")
	}))
	reqPanic := httptest.NewRequest(http.MethodGet, "/api/v1/node", nil)
	recPanic := httptest.NewRecorder()
	panicHandler.ServeHTTP(recPanic, reqPanic)

	if recPanic.Code != http.StatusInternalServerError {
		t.Fatalf("panic recovery status = %d, want 500", recPanic.Code)
	}
	panicRaw := recPanic.Body.String()
	for _, forbidden := range []string{"secret-key", "0xdeadbeef", "keyring.go", "goroutine", "panic"} {
		if strings.Contains(panicRaw, forbidden) {
			t.Fatalf("panic response leaked internal detail %q: %s", forbidden, panicRaw)
		}
	}
}

// TestErrCatalog_JSONExportMatchesCommittedFile verifies F-GW-07 Step 3:
//   - ExportCatalogJSON() matches testdata/error_catalogue.json byte-for-byte
//     so Go and Flutter/Dart stay locked to the exact same error catalogue.
func TestErrCatalog_JSONExportMatchesCommittedFile(t *testing.T) {
	exported, err := ExportCatalogJSON()
	if err != nil {
		t.Fatalf("ExportCatalogJSON: %v", err)
	}
	path := filepath.Join("testdata", "error_catalogue.json")
	if os.Getenv("EMBASSY_WRITE_ERROR_CATALOG") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, exported, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	committed, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	// Normalize CRLF vs LF on Windows git checkouts before comparing.
	normExported := bytes.ReplaceAll(exported, []byte("\r\n"), []byte("\n"))
	normCommitted := bytes.ReplaceAll(committed, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(normExported, normCommitted) {
		t.Fatalf("testdata/error_catalogue.json is out of sync with errcatalog.go!\ngot:\n%s\nwant:\n%s",
			string(normCommitted), string(normExported))
	}
}

// F-GW-07: every status maps to a catalogue code whose entry has that status
// (so a platform response's status and code never disagree), and the
// detailed body keeps 4xx text, hides 500 detail and keeps a domain code.
func TestCodeForStatusAndDetailedBody(t *testing.T) {
	for _, st := range []int{400, 401, 403, 404, 405, 409, 413, 429, 502, 503, 504, 500} {
		code := CodeForStatus(st)
		status, _ := LookupError(code, "", "r")
		if status != st {
			t.Errorf("status %d -> %s whose entry is %d", st, code, status)
		}
	}
	if CodeForStatus(418) != ErrCodeBadRequest || CodeForStatus(599) != ErrCodeInternal {
		t.Fatal("fallbacks")
	}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Accept-Language", "tr-TR")
	b := DetailedErrorBody(httptest.NewRecorder(), req, 400, "", "spec has no paths")
	if b.Code != ErrCodeBadRequest || b.Error != "spec has no paths" || b.RequestID == "" || b.NextStep == "" {
		t.Fatalf("4xx body: %+v", b)
	}
	b = DetailedErrorBody(httptest.NewRecorder(), req, 500, "", "pq: password authentication failed")
	if strings.Contains(b.Error+b.Message, "pq:") {
		t.Fatalf("500 detail leaked: %+v", b)
	}
	b = DetailedErrorBody(httptest.NewRecorder(), req, 409, "scope_mismatch", "list does not hash")
	if b.Code != "scope_mismatch" || b.Error != "list does not hash" {
		t.Fatalf("domain code: %+v", b)
	}
}

func TestCatalogCodeForChainError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
		ok   bool
	}{
		{"nil", nil, "", false},
		{"plain", errors.New("unrelated"), "", false},
		{"not officer ptr", &chain.ErrNotOfficer{Signer: common.Address{1}}, ErrCodeNotOfficer, true},
		{"not officer fed", embassyfed.ErrNotOfficer, ErrCodeNotOfficer, true},
		{"not officer ports", embassyports.ErrNotOfficer, ErrCodeNotOfficer, true},
		{"sig expired", chain.ErrSignatureExpired, ErrCodeSignatureInvalid, true},
		{"fed sig expired", embassyfed.ErrSignatureExpired, ErrCodeSignatureInvalid, true},
		{"invalid sig", chain.ErrInvalidSignature, ErrCodeSignatureInvalid, true},
		{"owner mismatch", chain.ErrOwnerMismatch, ErrCodeOwnerMismatch, true},
		{"node frozen", chain.ErrNodeIsFrozen, ErrCodeNodeFrozen, true},
		{"node inactive sentinel", chain.ErrNodeNotActive, ErrCodeNodeInactive, true},
		{"node inactive ptr", &chain.ErrNodeInactive{Node: common.Address{2}}, ErrCodeNodeInactive, true},
		{"wrong party", chain.ErrWrongParty, ErrCodeForbidden, true},
		{"self agreement", chain.ErrSelfAgreement, ErrCodeForbidden, true},
		{"agreement not active", chain.ErrAgreementNotActive, ErrCodeAgreementNotActive, true},
		{"invalid state", chain.ErrInvalidState, ErrCodeConflict, true},
		{"report exists", chain.ErrReportExists, ErrCodeConflict, true},
		{"bad input", chain.ErrZeroAgreementID, ErrCodeBadRequest, true},
		{"paused", chain.ErrPaused, ErrCodeServiceUnavailable, true},
		{"insufficient funds", errors.New("insufficient funds for gas * price + value"), ErrCodeInsufficientGas, true},
		{"ambiguous send", &chain.ErrSendAmbiguous{Err: errors.New("timeout")}, ErrCodeTxAmbiguous, true},
		{"receipt timeout", chain.ErrReceiptTimeout, ErrCodeTxAmbiguous, true},
		{"unknown revert catch-all", &chain.ErrUnknownRevert{Data: []byte{1, 2, 3, 4}}, ErrCodeContractRevert, true},
		{"chaintq not officer", &chaintq.RegistryError{Type: chaintq.ErrTypeEmbassyNotOfficer}, ErrCodeNotOfficer, true},
		{"chaintq owner sig", &chaintq.RegistryError{Type: chaintq.ErrTypeEmbassyOwnerSignature}, ErrCodeSignatureInvalid, true},
		{"chaintq frozen", &chaintq.RegistryError{Type: chaintq.ErrTypeEmbassyNodeFrozen}, ErrCodeNodeFrozen, true},
		{"chaintq inactive", &chaintq.RegistryError{Type: chaintq.ErrTypeEmbassyNodeInactive}, ErrCodeNodeInactive, true},
		{"chaintq insufficient", &chaintq.RegistryError{Type: chaintq.ErrTypeInsufficientFunds}, ErrCodeInsufficientGas, true},
		{"chaintq ambiguous", &chaintq.RegistryError{Type: chaintq.ErrTypeSendAmbiguous}, ErrCodeTxAmbiguous, true},
		// z8tj1j3ra9: link and job outcomes, config, logs and the response guard.
		{"link not active", chain.ErrLinkNotActive, ErrCodeLinkNotActive, true},
		{"link not proposed", chain.ErrNotProposed, ErrCodeLinkState, true},
		{"link not countered", chain.ErrNotCountered, ErrCodeLinkState, true},
		{"no pending proposal", chain.ErrNoPendingProposal, ErrCodeLinkState, true},
		{"nothing to revoke", chain.ErrNothingToRevoke, ErrCodeLinkState, true},
		{"job not open", chain.ErrJobNotOpen, ErrCodeJobState, true},
		{"job not accepted", chain.ErrJobNotAccepted, ErrCodeJobState, true},
		{"not authorized", chain.ErrNotAuthorized, ErrCodeForbidden, true},
		{"not job sender", chain.ErrNotJobSender, ErrCodeForbidden, true},
		{"not job recipient", chain.ErrNotJobRecipient, ErrCodeForbidden, true},
		{"not paused", chain.ErrNotPaused, ErrCodeConflict, true},
		{"renounce disabled", chain.ErrRenounceDisabled, ErrCodeConflict, true},
		{"self job", chain.ErrSelfJob, ErrCodeBadRequest, true},
		{"self link", chain.ErrSelfLink, ErrCodeBadRequest, true},
		{"zero address", chain.ErrZeroAddress, ErrCodeBadRequest, true},
		{"zero payload hash", chain.ErrZeroPayloadHash, ErrCodeBadRequest, true},
		{"zero payload size", chain.ErrZeroPayloadSize, ErrCodeBadRequest, true},
		{"zero result hash", chain.ErrZeroResultHash, ErrCodeBadRequest, true},
		{"zero scope hash", chain.ErrZeroScopeHash, ErrCodeBadRequest, true},
		{"invalid scope tool", chain.ErrInvalidScopeTool, ErrCodeBadRequest, true},
		{"no signer", chain.ErrNoSigner, ErrCodeConfigInvalid, true},
		{"registry not configured", chain.ErrRegistryNotConfigured, ErrCodeConfigInvalid, true},
		{"chain writes disabled", chaintq.ErrDisabled, ErrCodeChainWritesDisabled, true},
		{"tx reverted", chain.ErrTxReverted, ErrCodeContractRevert, true},
		{"out of gas", chain.ErrOutOfGas, ErrCodeContractRevert, true},
		{"unexpected log", chain.ErrUnexpectedLog, ErrCodeTxAmbiguous, true},
		{"log wrong contract", chain.ErrLogWrongContract, ErrCodeTxAmbiguous, true},
		{"log removed", chain.ErrLogRemoved, ErrCodeTxAmbiguous, true},
		{"job created log missing", chain.ErrJobCreatedLogMissing, ErrCodeTxAmbiguous, true},
		{"job created log mismatch", chain.ErrJobCreatedLogMismatch, ErrCodeTxAmbiguous, true},
		{"body too large", netguard.ErrBodyTooLarge, ErrCodeUpstreamFailed, true},
		{"link err not active", &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyLinkNotActive}, ErrCodeLinkNotActive, true},
		{"link err state", &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyLinkState}, ErrCodeLinkState, true},
		{"link err scope", &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyScopeMismatch}, ErrCodeScopeMismatch, true},
		{"link err not authorized", &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyNotAuthorized}, ErrCodeForbidden, true},
		{"link err bad scope", &chaintq.LinkError{Type: chaintq.ErrTypeEmbassyBadScope}, ErrCodeBadRequest, true},
		{"registry signer mismatch", &chaintq.RegistryError{Type: chaintq.ErrTypeEmbassySignerMismatch}, ErrCodeConfigInvalid, true},
		{"job app job not open", typedErr(chaintq.ErrTypeEmbassyJobNotOpen), ErrCodeJobState, true},
		{"job app job not accepted", typedErr(chaintq.ErrTypeEmbassyJobNotAccepted), ErrCodeJobState, true},
		{"job app not party", typedErr(chaintq.ErrTypeEmbassyNotJobParty), ErrCodeForbidden, true},
		{"job app stale key", typedErr(chaintq.ErrTypeEmbassyStaleKey), ErrCodeKeyStale, true},
		{"job app tx failed", typedErr(chaintq.ErrTypeTxFailed), ErrCodeContractRevert, true},
		{"job app unknown type", typedErr("SomethingElse"), "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CatalogCodeForChainError(tc.err)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("CatalogCodeForChainError(%v) = (%q, %v), want (%q, %v)", tc.err, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestValidationDetailLocale(t *testing.T) {
	for key, text := range detailCatalog {
		for lang, want := range map[string]string{"en": text.EN, "tr-TR": text.TR, "de": text.EN} {
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Header.Set("Accept-Language", lang)
			res := httptest.NewRecorder()
			WriteError(res, req, NewValidationError(ErrCodeBadRequest, key))
			var body ErrorBody
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if res.Code != 400 || want == "" || body.DetailCode != key || body.Detail != want || body.RequestID == "" {
				t.Errorf("%s %s: %+v", key, lang, body)
			}
		}
	}
}
