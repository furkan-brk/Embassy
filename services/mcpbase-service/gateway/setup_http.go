// HTTP handlers of the setup wizard: create or unlock the vault, make the node
// keys, show the message to sign, register and report status.

package gateway

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/common"
)

func decodePassphrase(rw http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if r.Method != http.MethodPost {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return nil, false
	}
	var req struct {
		Passphrase string `json:"passphrase"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return nil, false
	}
	if len(req.Passphrase) < MinVaultPassphraseLen {
		WriteCatalogError(rw, r, ErrCodePassphraseTooShort)
		return nil, false
	}
	return []byte(req.Passphrase), true
}

// writeVaultError maps a keyring error to the catalogue.
func writeVaultError(rw http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, embassyports.ErrPassphraseIncorrect):
		WriteCatalogError(rw, r, ErrCodePassphraseIncorrect)
	case errors.Is(err, keyring.ErrPassphraseShort):
		WriteCatalogError(rw, r, ErrCodePassphraseTooShort)
	case errors.Is(err, embassyports.ErrSealed):
		WriteCatalogError(rw, r, ErrCodeVaultLocked)
	default:
		WriteCatalogError(rw, r, ErrCodeInternal)
	}
}

// HandleInit serves POST /setup/init (and /api/v1/setup/init).
// Creates the keyring vault under the passphrase (every node key is generated
// inside it, sealed with Argon2id → AES-256-GCM) or, when a vault already
// exists from an interrupted setup, unlocks it. uninitialized → locked.
func (w *SetupWizard) HandleInit(rw http.ResponseWriter, r *http.Request) {
	pass, ok := decodePassphrase(rw, r)
	if !ok {
		return
	}
	defer clear(pass)

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.state == SetupStateRegistered {
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}
	if w.vault == nil {
		WriteCatalogError(rw, r, ErrCodeConfigInvalid)
		return
	}
	var err error
	if w.vault.Exists() {
		err = w.vault.UnsealNodeKey(r.Context(), pass)
	} else {
		err = w.vault.Create(r.Context(), pass)
	}
	if err != nil {
		writeVaultError(rw, r, err)
		return
	}
	if w.state == SetupStateUninitialized {
		w.state = SetupStateLocked
	}
	if err := w.persistDiskLocked(); err != nil {
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}
	writeJSON(rw, http.StatusOK, w.statusLocked())
	w.afterUnlock(r.Context())
}

// HandleUnlock serves POST /setup/unlock: opens the existing vault after a
// restart, in any state past uninitialized (a registered node included).
// The vault is never unlocked from an environment variable in production
// (ADR-K14); this endpoint is how an operator brings a node back.
func (w *SetupWizard) HandleUnlock(rw http.ResponseWriter, r *http.Request) {
	pass, ok := decodePassphrase(rw, r)
	if !ok {
		return
	}
	defer clear(pass)

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.vault == nil {
		WriteCatalogError(rw, r, ErrCodeConfigInvalid)
		return
	}
	if w.state == SetupStateUninitialized || !w.vault.Exists() {
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}
	if err := w.vault.UnsealNodeKey(r.Context(), pass); err != nil {
		writeVaultError(rw, r, err)
		return
	}
	if w.audit != nil {
		w.audit.RecordAudit(r.Context(), AuditEvent{Timestamp: w.nowFunc().UTC().UnixMilli(),
			EventType: AuditEventVaultUnlocked, Actor: w.operatorAddr})
	}
	writeJSON(rw, http.StatusOK, w.statusLocked())
	w.afterUnlock(r.Context())
}

// HandleKeys serves POST /setup/keys (and /api/v1/setup/keys).
// Publishes the public halves of the vault's keys (operator secp256k1 wallet,
// X25519 envelope, Ed25519 peer signing) and moves locked → keys_ready.
// Idempotent: the keys live in the vault, a repeat returns the same values.
func (w *SetupWizard) HandleKeys(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}

	w.mu.Lock()
	if w.state != SetupStateLocked && w.state != SetupStateKeysReady {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}
	if w.vault == nil || !w.vault.Unlocked() {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeVaultLocked)
		return
	}
	opAddr, err := w.vault.Address()
	if err != nil {
		w.mu.Unlock()
		writeVaultError(rw, r, err)
		return
	}
	xPub, err := w.vault.PublicKey(embassyports.PurposeEnvelope)
	if err != nil || len(xPub) != 32 {
		w.mu.Unlock()
		writeVaultError(rw, r, err)
		return
	}
	edPub, err := w.vault.PublicKey(embassyports.PurposePeerSigning)
	if err != nil {
		w.mu.Unlock()
		writeVaultError(rw, r, err)
		return
	}
	copy(w.x25519PubBytes[:], xPub)
	w.x25519PubHex = "0x" + hex.EncodeToString(xPub)
	w.ed25519PubHex = "0x" + hex.EncodeToString(edPub)
	w.operatorAddr = strings.ToLower(opAddr)
	w.keyVersion = 1
	w.state = SetupStateKeysReady
	if err := w.persistDiskLocked(); err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}
	status := w.statusLocked()
	normOp := w.operatorAddr
	ownAddr := w.ownerAddr
	onIdentity := w.onIdentity
	w.mu.Unlock()
	if onIdentity != nil {
		onIdentity(normOp, ownAddr)
	}
	writeJSON(rw, http.StatusOK, status)
}

// HandleOwnerTypedData serves GET /setup/owner-typed-data?owner=0x...&deadline=...
// Only open in keys_ready (or registering retry) state. Returns the EIP-712
// RegisterNode typed data structure and precomputed digest for the Owner wallet
// to sign via eth_signTypedData_v4 (ADR-K01/K02, Plan §7, §8 F-GW-08).
func (w *SetupWizard) HandleOwnerTypedData(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	ownerParam := walletauth.NormalizeWallet(r.URL.Query().Get("owner"))
	if !walletauth.IsValidWalletAddress(ownerParam) {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}

	w.mu.Lock()
	if w.state != SetupStateKeysReady && w.state != SetupStateRegistering {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}
	// ADR-K01 Rule 1: owner != operatorAddr.
	if strings.EqualFold(ownerParam, w.operatorAddr) {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}

	now := w.nowFunc().UTC()
	deadline := uint64(now.Add(15 * time.Minute).Unix())
	if dlRaw := strings.TrimSpace(r.URL.Query().Get("deadline")); dlRaw != "" {
		parsedDL, err := strconv.ParseUint(dlRaw, 10, 64)
		if err != nil || parsedDL <= uint64(now.Unix()) {
			w.mu.Unlock()
			WriteCatalogError(rw, r, ErrCodeBadRequest)
			return
		}
		deadline = parsedDL
	}

	opAddr := common.HexToAddress(w.operatorAddr)
	ownAddr := common.HexToAddress(ownerParam)
	pubBytes := w.x25519PubBytes
	pubHex := w.x25519PubHex
	nonce := w.ownerNonce
	dom := w.domain
	nonceOf := w.nonceOf
	w.mu.Unlock()
	if nonceOf != nil {
		n, err := nonceOf(r.Context(), opAddr)
		if err != nil {
			if code, ok := CatalogCodeForChainError(err); ok {
				WriteCatalogError(rw, r, code)
			} else {
				WriteCatalogError(rw, r, ErrCodeRPCUnreachable)
			}
			return
		}
		nonce = n
	}

	digest := RegisterNodeTypedDigest(dom, opAddr, ownAddr, pubBytes, nonce, deadline)

	payload := map[string]any{
		"primaryType": "RegisterNode",
		"domain": map[string]any{
			"name":              registryDomainName,
			"version":           registryDomainVersion,
			"chainId":           dom.ChainID,
			"verifyingContract": strings.ToLower(dom.VerifyingContract.Hex()),
		},
		"types": map[string]any{
			"RegisterNode": []map[string]string{
				{"name": "node", "type": "address"},
				{"name": "owner", "type": "address"},
				{"name": "encPubKey", "type": "bytes32"},
				{"name": "nonce", "type": "uint256"},
				{"name": "deadline", "type": "uint256"},
			},
		},
		"message": map[string]any{
			"node":      strings.ToLower(opAddr.Hex()),
			"owner":     strings.ToLower(ownAddr.Hex()),
			"encPubKey": pubHex,
			"nonce":     nonce,
			"deadline":  deadline,
		},
		"digest": "0x" + hex.EncodeToString(digest[:]),
	}
	writeJSON(rw, http.StatusOK, payload)
}

// HandleRegister serves POST /setup/register (and /api/v1/setup/register).
// Verifies the Owner's EIP-712 RegisterNode signature, submits the registry v2
// transaction via ChainRegistrar, transitions keys_ready -> registering ->
// registered (upon finalized NodeRegistered), and emits NODE_REGISTERED audit.
func (w *SetupWizard) HandleRegister(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	var req RegisterSetupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	status, err := w.Register(r.Context(), req, w.requireChain)
	if err != nil {
		WriteCatalogError(rw, r, err.Code)
		return
	}
	writeJSON(rw, http.StatusOK, status)
}

// HandleStatus serves GET /setup/status (and /api/v1/setup/status).
func (w *SetupWizard) HandleStatus(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	writeJSON(rw, http.StatusOK, w.Status())
}
