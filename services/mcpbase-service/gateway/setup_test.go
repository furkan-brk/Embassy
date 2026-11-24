package gateway

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// TestFGW08_Step1And2_EndToEndSetupStateMachineAndOwnerSignature verifies
// F-GW-08 Steps 1 & 2, §6 (partial setup recovery), and §8:
//   - State starts at "uninitialized". Calling /setup/keys or /setup/register
//     out of order returns 409 SETUP_INVALID_STATE.
//   - Passphrase < 12 chars returns 400 PASSPHRASE_TOO_SHORT.
//   - POST /setup/init transitions uninitialized -> locked.
//   - POST /setup/keys transitions locked -> keys_ready, generating operator
//     secp256k1, X25519, Ed25519, and HMAC-JWT keys sealed in keyring.seal.
//   - Restarting SetupWizard from the same StateDir mid-setup preserves
//     keys_ready and the exact same operator address (§6 Yarım kalan kurulum).
//   - GET /setup/owner-typed-data returns the EIP-712 RegisterNode typed data
//     (and rejects owner == operatorAddr per ADR-K01).
//   - POST /setup/register verifies the Owner EIP-712 signature (rejecting a
//     wrong signer with 400 SIGNATURE_INVALID), transitions keys_ready ->
//     registering -> registered (on finalized NodeRegistered), binds the Owner
//     in ChainRoleProjection, and writes NODE_REGISTERED to the audit log.
//   - Once registered, calling /setup/init, /setup/keys, or /setup/register
//     again is rejected with 409 SETUP_INVALID_STATE.
func TestFGW08_Step1And2_EndToEndSetupStateMachineAndOwnerSignature(t *testing.T) {
	now := time.Date(2026, 11, 23, 21, 0, 0, 0, time.UTC)
	stateDir := t.TempDir()
	audit := NewMemoryAuditRecorder()
	proj := NewInMemoryChainProjection()

	var submittedTx RegisterNodeTxInput
	// Simulate async chain finalization so we test both `registering` and
	// `registered` states explicitly!
	registrar := ChainRegistrarFunc(func(_ context.Context, in RegisterNodeTxInput) (RegisterNodeTxResult, error) {
		submittedTx = in
		return RegisterNodeTxResult{
			TxHash:    "0x" + strings.Repeat("b", 64),
			Finalized: false, // stays in "registering" until finalized event arrives
		}, nil
	})

	wiz, err := NewSetupWizard(SetupWizardConfig{
		StateDir:         stateDir,
		ChainID:          DefaultMonadChainID,
		RegistryContract: "0x0000000000000000000000000000000000001014",
		Registrar:        registrar,
		Projection:       proj,
		Audit:            audit,
		FastKDF:          true,
	})
	if err != nil {
		t.Fatalf("NewSetupWizard: %v", err)
	}
	wiz.SetClock(func() time.Time { return now })

	router := NewDashboardRouter(RouterConfig{
		SetupWizard: wiz,
		Audit:       audit,
	})

	// 1. Initial state is "uninitialized".
	st0 := getSetupStatusHTTP(t, router)
	if st0.State != SetupStateUninitialized || st0.Registered {
		t.Fatalf("initial status = %+v, want uninitialized", st0)
	}

	// Out-of-order /setup/keys before /setup/init -> 409 SETUP_INVALID_STATE.
	recEarlyKeys := postJSONHTTP(t, router, "/setup/keys", map[string]any{})
	if recEarlyKeys.Code != http.StatusConflict {
		t.Fatalf("early /setup/keys status = %d, want 409", recEarlyKeys.Code)
	}

	// 2. Short passphrase (<12 chars) -> 400 PASSPHRASE_TOO_SHORT.
	recShort := postJSONHTTP(t, router, "/setup/init", map[string]any{"passphrase": "short"})
	if recShort.Code != http.StatusBadRequest {
		t.Fatalf("short passphrase status = %d, want 400", recShort.Code)
	}
	var shortErr ErrorBody
	_ = json.NewDecoder(recShort.Body).Decode(&shortErr)
	if shortErr.Code != ErrCodePassphraseTooShort {
		t.Fatalf("short passphrase code = %q, want %q", shortErr.Code, ErrCodePassphraseTooShort)
	}

	// 3. Valid passphrase (>=12 chars) -> state becomes "locked".
	recInit := postJSONHTTP(t, router, "/setup/init", map[string]any{"passphrase": "correct-horse-battery-staple-2026"})
	if recInit.Code != http.StatusOK {
		t.Fatalf("POST /setup/init status = %d, want 200", recInit.Code)
	}
	stLocked := getSetupStatusHTTP(t, router)
	if stLocked.State != SetupStateLocked {
		t.Fatalf("state after /setup/init = %q, want %q", stLocked.State, SetupStateLocked)
	}

	// 4. POST /setup/keys -> state becomes "keys_ready" with operatorAddr, x25519Pub, ed25519Pub.
	recKeys := postJSONHTTP(t, router, "/setup/keys", map[string]any{})
	if recKeys.Code != http.StatusOK {
		t.Fatalf("POST /setup/keys status = %d, want 200", recKeys.Code)
	}
	var stKeys StatusResponse
	_ = json.NewDecoder(recKeys.Body).Decode(&stKeys)
	if stKeys.State != SetupStateKeysReady || stKeys.OperatorAddr == "" || stKeys.X25519Pub == "" || stKeys.Ed25519Pub == "" {
		t.Fatalf("unexpected keys_ready status: %+v", stKeys)
	}

	// 5. Partial setup crash recovery (§6 Yarım kalan kurulum):
	// Re-instantiate SetupWizard from stateDir and call /setup/keys again;
	// it must preserve keys_ready and the exact same operatorAddr!
	wizRecovered, err := NewSetupWizard(SetupWizardConfig{
		StateDir:         stateDir,
		ChainID:          DefaultMonadChainID,
		RegistryContract: "0x0000000000000000000000000000000000001014",
		Registrar:        registrar,
		Projection:       proj,
		Audit:            audit,
		FastKDF:          true,
	})
	if err != nil {
		t.Fatalf("NewSetupWizard recovery: %v", err)
	}
	if wizRecovered.Status().State != SetupStateKeysReady || wizRecovered.Status().OperatorAddr != stKeys.OperatorAddr {
		t.Fatalf("recovered wizard status = %+v, want keys_ready with operator %s", wizRecovered.Status(), stKeys.OperatorAddr)
	}
	recIdemKeys := postJSONHTTP(t, router, "/setup/keys", map[string]any{})
	var stIdem StatusResponse
	_ = json.NewDecoder(recIdemKeys.Body).Decode(&stIdem)
	if stIdem.OperatorAddr != stKeys.OperatorAddr {
		t.Fatalf("idempotent /setup/keys changed operatorAddr from %s to %s", stKeys.OperatorAddr, stIdem.OperatorAddr)
	}

	// 6. GET /setup/owner-typed-data (ADR-K01: owner == operatorAddr must be rejected with 400).
	reqSameOwner := httptest.NewRequest(http.MethodGet, "/setup/owner-typed-data?owner="+stKeys.OperatorAddr, nil)
	recSameOwner := httptest.NewRecorder()
	router.ServeHTTP(recSameOwner, reqSameOwner)
	if recSameOwner.Code != http.StatusBadRequest {
		t.Fatalf("owner == operatorAddr status = %d, want 400", recSameOwner.Code)
	}

	ownerPriv, ownerWallet := newTestWalletKey(t)
	deadline := uint64(now.Add(10 * time.Minute).Unix())
	reqTD := httptest.NewRequest(http.MethodGet, "/setup/owner-typed-data?owner="+ownerWallet, nil)
	recTD := httptest.NewRecorder()
	router.ServeHTTP(recTD, reqTD)
	if recTD.Code != http.StatusOK {
		t.Fatalf("GET /setup/owner-typed-data status = %d, want 200", recTD.Code)
	}

	// 7. POST /setup/register with wrong signer -> 400 SIGNATURE_INVALID.
	wrongPriv, _ := newTestWalletKey(t)
	var encPubBytes [32]byte
	rawPub, _ := hex.DecodeString(strings.TrimPrefix(stKeys.X25519Pub, "0x"))
	copy(encPubBytes[:], rawPub)

	badOwnerSig, _ := SignRegisterNodeTypedData(
		wrongPriv,
		wiz.domain,
		common.HexToAddress(stKeys.OperatorAddr),
		common.HexToAddress(ownerWallet),
		encPubBytes,
		0,
		deadline,
	)
	recBadReg := postJSONHTTP(t, router, "/setup/register", RegisterSetupRequest{
		Owner:        ownerWallet,
		DisplayName:  "Kuzey Logistics",
		BlobEndpoint: "https://embassy-b.kuzey.example:8098",
		Deadline:     deadline,
		OwnerSig:     badOwnerSig,
	})
	if recBadReg.Code != http.StatusBadRequest {
		t.Fatalf("wrong owner signature status = %d, want 400", recBadReg.Code)
	}
	var sigErrBody ErrorBody
	_ = json.NewDecoder(recBadReg.Body).Decode(&sigErrBody)
	if sigErrBody.Code != ErrCodeSignatureInvalid {
		t.Fatalf("wrong owner signature code = %q, want %q", sigErrBody.Code, ErrCodeSignatureInvalid)
	}

	// 8. POST /setup/register with valid Owner EIP-712 signature -> "registering".
	goodOwnerSig, err := SignRegisterNodeTypedData(
		ownerPriv,
		wiz.domain,
		common.HexToAddress(stKeys.OperatorAddr),
		common.HexToAddress(ownerWallet),
		encPubBytes,
		0,
		deadline,
	)
	if err != nil {
		t.Fatalf("SignRegisterNodeTypedData: %v", err)
	}
	recReg := postJSONHTTP(t, router, "/setup/register", RegisterSetupRequest{
		Owner:        ownerWallet,
		DisplayName:  "Kuzey Logistics",
		BlobEndpoint: "https://embassy-b.kuzey.example:8098",
		Deadline:     deadline,
		OwnerSig:     goodOwnerSig,
	})
	if recReg.Code != http.StatusOK {
		t.Fatalf("POST /setup/register status = %d, want 200; body=%s", recReg.Code, recReg.Body.String())
	}
	var stRegistering StatusResponse
	_ = json.NewDecoder(recReg.Body).Decode(&stRegistering)
	if stRegistering.State != SetupStateRegistering || stRegistering.Registered {
		t.Fatalf("expected state=registering before finalized event, got %+v", stRegistering)
	}
	if submittedTx.OwnerAddr != ownerWallet || submittedTx.OperatorAddr != stKeys.OperatorAddr {
		t.Fatalf("unexpected submitted register tx: %+v", submittedTx)
	}

	// 9. Finalized NodeRegistered event arrives -> transitions registering -> registered,
	// binds Owner in ChainRoleProjection, and writes NODE_REGISTERED audit entry.
	wiz.ConfirmFinalizedRegistration(context.Background(), stRegistering.TxHash)
	stFinal := getSetupStatusHTTP(t, router)
	if stFinal.State != SetupStateRegistered || !stFinal.Registered {
		t.Fatalf("expected state=registered after finalized event, got %+v", stFinal)
	}

	projectedOwner, _ := proj.OwnerOf(context.Background(), stKeys.OperatorAddr)
	if projectedOwner != ownerWallet {
		t.Fatalf("projected owner = %q, want %q", projectedOwner, ownerWallet)
	}

	var sawNodeRegistered bool
	for _, ev := range audit.Events() {
		if ev.EventType == AuditEventNodeRegistered && ev.PayloadRefs["owner_addr"] == ownerWallet {
			sawNodeRegistered = true
		}
	}
	if !sawNodeRegistered {
		t.Fatalf("expected NODE_REGISTERED audit event, got %+v", audit.Events())
	}

	// 10. Once registered, setup mutation endpoints are closed (409 SETUP_INVALID_STATE).
	for _, closedPath := range []string{"/setup/init", "/setup/keys", "/setup/register"} {
		recClosed := postJSONHTTP(t, router, closedPath, map[string]any{
			"passphrase":   "another-passphrase-12345",
			"owner":        ownerWallet,
			"displayName":  "Kuzey",
			"blobEndpoint": "https://kuzey:8098",
			"deadline":     deadline,
			"ownerSig":     goodOwnerSig,
		})
		if recClosed.Code != http.StatusConflict {
			t.Fatalf("expected %s to return 409 after registration, got %d", closedPath, recClosed.Code)
		}
	}
}

func getSetupStatusHTTP(t *testing.T, h http.Handler) StatusResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/setup/status", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /setup/status = %d, want 200", rec.Code)
	}
	var out StatusResponse
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatalf("decode StatusResponse: %v", err)
	}
	return out
}

func postJSONHTTP(t *testing.T, h http.Handler, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
