package gateway

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// SetupState models the 5 node onboarding lifecycle states defined in
// Plan §3.13 (UC-B1), §8 F-GW-08, ADR-K01:
//
//	uninitialized ──POST /setup/init──► locked ──POST /setup/keys──► keys_ready
//	   ──POST /setup/register──► registering ──finalized NodeRegistered──► registered
type SetupState string

const (
	SetupStateUninitialized SetupState = "uninitialized"
	SetupStateLocked        SetupState = "locked"
	SetupStateKeysReady     SetupState = "keys_ready"
	SetupStateRegistering   SetupState = "registering"
	SetupStateRegistered    SetupState = "registered"
)

// Plan §3.13 (UC-B1) & §7 Argon2id / EIP-712 constants.
const (
	MinVaultPassphraseLen = 12
	DefaultMonadChainID   = 10143

	registryDomainName    = "EmbassyRegistry"
	registryDomainVersion = "2"
)

var (
	eip712DomainTypeHash = crypto.Keccak256Hash(
		[]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)"),
	)
	registerNodeTypeHash = crypto.Keccak256Hash(
		[]byte("RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)"),
	)
)

// RegisterNodeDomain defines the EIP-712 domain for EmbassyRegistry v2
// (Plan §5, §7, ADR-K01/K02).
type RegisterNodeDomain struct {
	ChainID           int64
	VerifyingContract common.Address
}

// Separator computes the EIP-712 domain separator for EmbassyRegistry v2.
func (d RegisterNodeDomain) Separator() [32]byte {
	chainID := d.ChainID
	if chainID <= 0 {
		chainID = DefaultMonadChainID
	}
	buf := make([]byte, 0, 5*32)
	buf = append(buf, eip712DomainTypeHash[:]...)
	buf = append(buf, crypto.Keccak256([]byte(registryDomainName))...)
	buf = append(buf, crypto.Keccak256([]byte(registryDomainVersion))...)
	buf = append(buf, common.LeftPadBytes(big.NewInt(chainID).Bytes(), 32)...)
	buf = append(buf, common.LeftPadBytes(d.VerifyingContract.Bytes(), 32)...)

	var out [32]byte
	copy(out[:], crypto.Keccak256(buf))
	return out
}

// RegisterNodeTypedDigest computes the EIP-712 digest
// keccak256("\x19\x01" ‖ domainSeparator ‖ structHash) for:
//
//	RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)
func RegisterNodeTypedDigest(
	domain RegisterNodeDomain,
	nodeAddr, ownerAddr common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
) [32]byte {
	sep := domain.Separator()

	st := make([]byte, 0, 6*32)
	st = append(st, registerNodeTypeHash[:]...)
	st = append(st, common.LeftPadBytes(nodeAddr.Bytes(), 32)...)
	st = append(st, common.LeftPadBytes(ownerAddr.Bytes(), 32)...)
	st = append(st, encPubKey[:]...)
	st = append(st, common.LeftPadBytes(new(big.Int).SetUint64(nonce).Bytes(), 32)...)
	st = append(st, common.LeftPadBytes(new(big.Int).SetUint64(deadline).Bytes(), 32)...)
	structHash := crypto.Keccak256(st)

	msg := make([]byte, 0, 2+32+32)
	msg = append(msg, 0x19, 0x01)
	msg = append(msg, sep[:]...)
	msg = append(msg, structHash...)

	var out [32]byte
	copy(out[:], crypto.Keccak256(msg))
	return out
}

// SignRegisterNodeTypedData signs the RegisterNode EIP-712 digest with ownerPriv
// and returns a 0x-prefixed 65-byte hex signature (v in [27, 28]).
func SignRegisterNodeTypedData(
	ownerPriv *ecdsa.PrivateKey,
	domain RegisterNodeDomain,
	nodeAddr, ownerAddr common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
) (string, error) {
	digest := RegisterNodeTypedDigest(domain, nodeAddr, ownerAddr, encPubKey, nonce, deadline)
	sig, err := crypto.Sign(digest[:], ownerPriv)
	if err != nil {
		return "", err
	}
	sig[64] += 27
	return "0x" + hex.EncodeToString(sig), nil
}

// VerifyRegisterNodeOwnerSignature verifies that signatureHex was produced by
// expectedOwner over the EIP-712 RegisterNode typed data (ADR-K01 §2).
func VerifyRegisterNodeOwnerSignature(
	domain RegisterNodeDomain,
	nodeAddr, expectedOwner common.Address,
	encPubKey [32]byte,
	nonce, deadline uint64,
	signatureHex string,
) (bool, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(signatureHex), "0x")
	raw = strings.TrimPrefix(raw, "0X")
	sigBytes, err := hex.DecodeString(raw)
	if err != nil || len(sigBytes) != 65 {
		return false, walletauth.ErrInvalidSignature
	}
	v := sigBytes[64]
	if v >= 27 {
		v -= 27
	}
	if v > 1 {
		return false, walletauth.ErrInvalidSignature
	}
	sigCopy := make([]byte, 65)
	copy(sigCopy, sigBytes)
	sigCopy[64] = v

	digest := RegisterNodeTypedDigest(domain, nodeAddr, expectedOwner, encPubKey, nonce, deadline)
	pub, err := crypto.SigToPub(digest[:], sigCopy)
	if err != nil {
		return false, err
	}
	recovered := crypto.PubkeyToAddress(*pub)
	return strings.EqualFold(recovered.Hex(), expectedOwner.Hex()), nil
}

// RegisterNodeTxInput carries the parameters submitted to EmbassyRegistry v2's
// register(encPubKey, blobEndpoint, displayName, owner, deadline, ownerSig).
type RegisterNodeTxInput struct {
	OperatorAddr string `json:"operatorAddr"`
	OwnerAddr    string `json:"ownerAddr"`
	EncPubKey    string `json:"encPubKey"`
	Ed25519Pub   string `json:"ed25519Pub"`
	DisplayName  string `json:"displayName"`
	BlobEndpoint string `json:"blobEndpoint"`
	Nonce        uint64 `json:"nonce"`
	Deadline     uint64 `json:"deadline"`
	OwnerSig     string `json:"ownerSig"`
}

// RegisterNodeTxResult describes the outcome of submitting the register tx.
type RegisterNodeTxResult struct {
	TxHash    string `json:"txHash"`
	Finalized bool   `json:"finalized"`
}

// ChainRegistrar submits the register transaction to EmbassyRegistry v2 on
// Monad testnet (or local Hardhat).
type ChainRegistrar interface {
	SubmitRegister(ctx context.Context, in RegisterNodeTxInput) (RegisterNodeTxResult, error)
}

// ChainRegistrarFunc adapts a function to ChainRegistrar.
type ChainRegistrarFunc func(ctx context.Context, in RegisterNodeTxInput) (RegisterNodeTxResult, error)

// SubmitRegister calls f(ctx, in).
func (f ChainRegistrarFunc) SubmitRegister(ctx context.Context, in RegisterNodeTxInput) (RegisterNodeTxResult, error) {
	return f(ctx, in)
}

// setupDisk is the wizard's non-secret progress record (StateDir/setup.json).
// Every key lives in the keyring vault (StateDir/keyring.vault, F-STO-05);
// nothing in this file is secret.
type setupDisk struct {
	State        SetupState `json:"state"`
	OperatorAddr string     `json:"operator_addr,omitempty"`
	OwnerAddr    string     `json:"owner_addr,omitempty"`
	X25519Pub    string     `json:"x25519_pub,omitempty"`
	Ed25519Pub   string     `json:"ed25519_pub,omitempty"`
	KeyVersion   uint32     `json:"key_version,omitempty"`
	OwnerNonce   uint64     `json:"owner_nonce,omitempty"`
	DisplayName  string     `json:"display_name,omitempty"`
	BlobEndpoint string     `json:"blob_endpoint,omitempty"`
	TxHash       string     `json:"tx_hash,omitempty"`
}

const (
	setupFileName    = "setup.json"
	vaultFileName    = "keyring.vault"
	legacySealedName = "keyring.seal"

	// jwtKeyLabel derives the gateway's HS256 key from the vault's JWT key
	// (HMAC(jwt-hmac, label)): the vault key itself never leaves the vault and
	// a future purpose can derive its own subkey without sharing this one.
	jwtKeyLabel = "embassy-gateway-jwt-hs256-v1"
)

// SetupWizardConfig configures the F-GW-08 node setup state machine.
type SetupWizardConfig struct {
	// StateDir holds setup.json (progress) and, unless Vault is set,
	// keyring.vault. Both are written atomically, so a setup interrupted at
	// any step resumes from the last finished one (Plan §3.13, F-GW-08 §6).
	StateDir string

	// Vault is the node keyring (F-STO-05). Nil: keyring.Open(StateDir/keyring.vault).
	// With neither Vault nor StateDir, /setup/init answers CONFIG_INVALID.
	Vault *keyring.Vault

	ChainID          int64
	RegistryContract string

	// Registrar submits the register(...) transaction. If nil, a default mock
	// registrar that immediately finalizes is used — unless RequireChain is set.
	Registrar ChainRegistrar

	// RequireChain refuses /setup/register without a Registrar instead of
	// recording the mock registration (production nodes: a node must never
	// report "registered" without a NodeRegistered event on the chain).
	RequireChain bool

	// Projection receives SetFinalizedOwner once registration finalizes so
	// RBACAuthorizer immediately recognizes the Owner wallet.
	Projection *InMemoryChainProjection

	Audit AuditSink

	// OwnerNonce reads EmbassyRegistry.ownerNonce(node) — the nonce the owner
	// signs over. Nil: the wizard's local counter (no chain configured).
	OwnerNonce func(ctx context.Context, node common.Address) (uint64, error)

	// OnUnlock runs after every successful vault create/unlock (outside the
	// wizard lock): the node seals start-up material into the vault there.
	OnUnlock func(ctx context.Context)
}

// SetupWizard manages the cold-start node initialization and registration state
// machine (Plan §3.13 UC-B1, §8 F-GW-08, ADR-K01) on top of the keyring vault.
type SetupWizard struct {
	registerMu sync.Mutex
	mu         sync.Mutex
	stateDir   string
	vault      *keyring.Vault
	domain     RegisterNodeDomain
	registrar  ChainRegistrar
	// requireChain: SetupWizardConfig.RequireChain.
	requireChain bool
	projection   *InMemoryChainProjection
	audit        AuditSink
	onUnlock     func(ctx context.Context)
	onIdentity   func(operatorAddr, ownerAddr string)
	nonceOf      func(ctx context.Context, node common.Address) (uint64, error)
	nowFunc      func() time.Time

	state          SetupState
	operatorAddr   string
	ownerAddr      string
	x25519PubBytes [32]byte
	x25519PubHex   string
	ed25519PubHex  string
	keyVersion     uint32
	ownerNonce     uint64
	displayName    string
	blobEndpoint   string
	txHash         string
}

// NewSetupWizard initializes a SetupWizard and recovers any partial setup state
// from cfg.StateDir/setup.json if present (§6 Risk mitigation: Yarım kalan kurulum).
// The vault starts locked: after a restart /setup/unlock opens it again.
func NewSetupWizard(cfg SetupWizardConfig) (*SetupWizard, error) {
	chainID := cfg.ChainID
	if chainID <= 0 {
		chainID = DefaultMonadChainID
	}
	regAddr := common.HexToAddress(cfg.RegistryContract)
	if cfg.RegistryContract == "" {
		regAddr = common.HexToAddress("0x0000000000000000000000000000000000001014")
	}

	w := &SetupWizard{
		stateDir:     strings.TrimSpace(cfg.StateDir),
		vault:        cfg.Vault,
		domain:       RegisterNodeDomain{ChainID: chainID, VerifyingContract: regAddr},
		registrar:    cfg.Registrar,
		projection:   cfg.Projection,
		audit:        cfg.Audit,
		onUnlock:     cfg.OnUnlock,
		nonceOf:      cfg.OwnerNonce,
		requireChain: cfg.RequireChain,
		nowFunc:      func() time.Time { return time.Now().UTC() },
		state:        SetupStateUninitialized,
	}

	if w.stateDir != "" {
		if err := os.MkdirAll(w.stateDir, 0o700); err != nil {
			return nil, fmt.Errorf("setup: create state dir: %w", err)
		}
		if w.vault == nil {
			w.vault = keyring.Open(filepath.Join(w.stateDir, vaultFileName))
		}
		if err := w.recoverFromDiskLocked(); err != nil {
			return nil, err
		}
	}
	return w, nil
}

// Vault is the node keyring the wizard opened (nil when unconfigured). The
// node hands it to every key consumer: JWT, chain signer, envelope keys.
func (w *SetupWizard) Vault() *keyring.Vault { return w.vault }

// SetClock overrides the time source for deterministic testing.
func (w *SetupWizard) SetClock(now func() time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if now != nil {
		w.nowFunc = now
	}
}

// SetProjection attaches an in-memory role projection after construction (for
// example when dashboardRouter wires the gateway after openKeys). If setup
// already recovered in the registered state from setup.json, the owner binding
// is applied immediately unless an owner was already seeded.
func (w *SetupWizard) SetProjection(proj *InMemoryChainProjection) {
	w.mu.Lock()
	w.projection = proj
	registered := w.state == SetupStateRegistered
	opAddr := w.operatorAddr
	ownAddr := w.ownerAddr
	w.mu.Unlock()
	if proj != nil && registered && opAddr != "" && ownAddr != "" {
		if existing, _ := proj.OwnerOf(context.Background(), opAddr); existing == "" {
			_ = proj.SetFinalizedOwner(opAddr, ownAddr)
		}
	}
}

// SetOnIdentity registers a callback invoked (outside the wizard lock)
// whenever the node's operator address is published (/setup/keys) or
// registration finalizes.
func (w *SetupWizard) SetOnIdentity(fn func(operatorAddr, ownerAddr string)) {
	w.mu.Lock()
	w.onIdentity = fn
	w.mu.Unlock()
}

// JWTSecretProvider returns a SecretProvider backed by the vault's JWT key
// (a derived HS256 subkey, see jwtKeyLabel) so WalletAuthGuard (F-GW-02)
// signs tokens with the node's vault secret. A locked vault fails closed.
func (w *SetupWizard) JWTSecretProvider() SecretProvider {
	return func() ([]byte, error) { return VaultJWTSecret(w.vault) }
}

// VaultJWTSecret derives the gateway HS256 key from v's JWT key.
func VaultJWTSecret(v *keyring.Vault) ([]byte, error) {
	if v == nil {
		return nil, errors.New("setup: no keyring vault configured")
	}
	return v.MAC(embassyports.PurposeSession, []byte(jwtKeyLabel))
}

// StatusResponse is the JSON payload returned by GET /setup/status (F-GW-08 §3).
type StatusResponse struct {
	State         SetupState `json:"state"`
	Registered    bool       `json:"registered"`
	VaultUnlocked bool       `json:"vaultUnlocked"`
	OperatorAddr  string     `json:"operatorAddr,omitempty"`
	OwnerAddr     string     `json:"ownerAddr,omitempty"`
	X25519Pub     string     `json:"x25519Pub,omitempty"`
	Ed25519Pub    string     `json:"ed25519Pub,omitempty"`
	KeyVersion    uint32     `json:"keyVersion,omitempty"`
	DisplayName   string     `json:"displayName,omitempty"`
	BlobEndpoint  string     `json:"blobEndpoint,omitempty"`
	TxHash        string     `json:"txHash,omitempty"`
}

// Status returns the current node setup state snapshot.
func (w *SetupWizard) Status() StatusResponse {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.statusLocked()
}

func (w *SetupWizard) statusLocked() StatusResponse {
	return StatusResponse{
		State:         w.state,
		Registered:    w.state == SetupStateRegistered,
		VaultUnlocked: w.vault != nil && w.vault.Unlocked(),
		OperatorAddr:  w.operatorAddr,
		OwnerAddr:     w.ownerAddr,
		X25519Pub:     w.x25519PubHex,
		Ed25519Pub:    w.ed25519PubHex,
		KeyVersion:    w.keyVersion,
		DisplayName:   w.displayName,
		BlobEndpoint:  w.blobEndpoint,
		TxHash:        w.txHash,
	}
}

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

// afterUnlock starts the OnUnlock hook. Callers hold the wizard lock, so the
// hook runs on its own goroutine and may call back into the wizard.
func (w *SetupWizard) afterUnlock(ctx context.Context) {
	if w.onUnlock == nil {
		return
	}
	hook := w.onUnlock
	go hook(context.WithoutCancel(ctx))
}

// UnlockWith opens the existing vault with passphrase (the dev start-up path,
// EMBASSY_DEV_KEYS=true + EMBASSY_KEYRING_PASSPHRASE) and runs OnUnlock.
func (w *SetupWizard) UnlockWith(ctx context.Context, passphrase []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.vault == nil {
		return errors.New("setup: no keyring vault configured")
	}
	if err := w.vault.UnsealNodeKey(ctx, passphrase); err != nil {
		return err
	}
	w.afterUnlock(ctx)
	return nil
}

// RegistrationState is what a registrar needs to finish a pending
// registration after a restart.
func (w *SetupWizard) RegistrationState() (state SetupState, operator, owner, txHash string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.state, w.operatorAddr, w.ownerAddr, w.txHash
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

// RegisterSetupRequest is the JSON request body for POST /setup/register.
type RegisterSetupRequest struct {
	Owner        string `json:"owner"`
	DisplayName  string `json:"displayName"`
	BlobEndpoint string `json:"blobEndpoint"`
	Deadline     uint64 `json:"deadline"`
	OwnerSig     string `json:"ownerSig"`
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

// Register uses the same onboarding state machine for both node API entry points.
func (w *SetupWizard) Register(ctx context.Context, req RegisterSetupRequest, requireChain bool) (StatusResponse, *CatalogError) {
	w.registerMu.Lock()
	defer w.registerMu.Unlock()
	if requireChain && w.registrar == nil {
		return StatusResponse{}, ErrChainWritesDisabled
	}
	owner := walletauth.NormalizeWallet(req.Owner)
	displayName := strings.TrimSpace(req.DisplayName)
	blobEndpoint := strings.TrimSpace(req.BlobEndpoint)
	ownerSig := strings.TrimSpace(req.OwnerSig)

	if !walletauth.IsValidWalletAddress(owner) || displayName == "" || blobEndpoint == "" || ownerSig == "" {
		return StatusResponse{}, NewCatalogError(ErrCodeBadRequest, "")
	}

	w.mu.Lock()
	if w.state != SetupStateKeysReady && w.state != SetupStateRegistering {
		w.mu.Unlock()
		return StatusResponse{}, NewCatalogError(ErrCodeSetupInvalidState, "")
	}
	// ADR-K01 Rule 1: owner != operatorAddr.
	if strings.EqualFold(owner, w.operatorAddr) {
		w.mu.Unlock()
		return StatusResponse{}, NewCatalogError(ErrCodeSignatureInvalid, "")
	}
	now := w.nowFunc().UTC()
	if req.Deadline <= uint64(now.Unix()) {
		w.mu.Unlock()
		return StatusResponse{}, NewCatalogError(ErrCodeSignatureInvalid, "")
	}

	opAddr := common.HexToAddress(w.operatorAddr)
	ownAddr := common.HexToAddress(owner)
	pubBytes := w.x25519PubBytes
	pubHex := w.x25519PubHex
	edHex := w.ed25519PubHex
	nonce := w.ownerNonce
	dom := w.domain
	nonceOf := w.nonceOf
	w.mu.Unlock()
	if nonceOf != nil {
		n, err := nonceOf(ctx, opAddr)
		if err != nil {
			if code, ok := CatalogCodeForChainError(err); ok {
				return StatusResponse{}, NewCatalogError(code, "")
			}
			return StatusResponse{}, NewCatalogError(ErrCodeRPCUnreachable, "")
		}
		nonce = n
	}

	ok, err := VerifyRegisterNodeOwnerSignature(dom, opAddr, ownAddr, pubBytes, nonce, req.Deadline, ownerSig)
	if err != nil || !ok {
		return StatusResponse{}, NewCatalogError(ErrCodeSignatureInvalid, "")
	}

	// Transition to registering before submitting the chain transaction.
	w.mu.Lock()
	w.state = SetupStateRegistering
	w.ownerAddr = owner
	w.displayName = displayName
	w.blobEndpoint = blobEndpoint
	_ = w.persistDiskLocked()
	registrar := w.registrar
	w.mu.Unlock()

	var txRes RegisterNodeTxResult
	if registrar != nil {
		txRes, err = registrar.SubmitRegister(ctx, RegisterNodeTxInput{
			OperatorAddr: strings.ToLower(opAddr.Hex()),
			OwnerAddr:    owner,
			EncPubKey:    pubHex,
			Ed25519Pub:   edHex,
			DisplayName:  displayName,
			BlobEndpoint: blobEndpoint,
			Nonce:        nonce,
			Deadline:     req.Deadline,
			OwnerSig:     ownerSig,
		})
		if err != nil {
			// Nothing reached the chain: step back so the owner can sign again
			// (a "registering" state without a tx would block the panel).
			w.mu.Lock()
			if w.state == SetupStateRegistering && w.txHash == "" {
				w.state = SetupStateKeysReady
				_ = w.persistDiskLocked()
			}
			w.mu.Unlock()
			log.Printf("embassy: registration transaction not sent: %v", err)
			if code, ok := CatalogCodeForChainError(err); ok {
				return StatusResponse{}, NewCatalogError(code, "")
			}
			return StatusResponse{}, NewCatalogError(ErrCodeRPCUnreachable, "")
		}
	} else {
		txRes = RegisterNodeTxResult{
			TxHash:    "0x" + strings.Repeat("a", 64),
			Finalized: true,
		}
	}

	if txRes.Finalized {
		w.ConfirmFinalizedRegistration(ctx, txRes.TxHash)
	} else {
		w.mu.Lock()
		w.txHash = txRes.TxHash
		_ = w.persistDiskLocked()
		w.mu.Unlock()
	}

	return w.Status(), nil
}

// ConfirmFinalizedRegistration transitions the node from registering ->
// registered upon receiving the finalized NodeRegistered event from the chain,
// updates the ChainRoleProjection with OwnerOf(node) = owner, and appends the
// genesis NODE_REGISTERED audit record (Plan §3.13 UC-B1, §8 F-GW-08).
func (w *SetupWizard) ConfirmFinalizedRegistration(ctx context.Context, txHash string) {
	w.mu.Lock()
	if txHash != "" {
		w.txHash = txHash
	}
	wasRegistered := w.state == SetupStateRegistered
	w.state = SetupStateRegistered
	w.ownerNonce++
	opAddr := w.operatorAddr
	ownAddr := w.ownerAddr
	tx := w.txHash
	_ = w.persistDiskLocked()
	proj := w.projection
	aud := w.audit
	onIdentity := w.onIdentity
	now := w.nowFunc().UTC()
	w.mu.Unlock()

	if proj != nil && opAddr != "" && ownAddr != "" {
		_ = proj.SetFinalizedOwner(opAddr, ownAddr)
	}
	if onIdentity != nil && opAddr != "" {
		onIdentity(opAddr, ownAddr)
	}
	if !wasRegistered && aud != nil {
		if ctx == nil {
			ctx = context.Background()
		}
		aud.RecordAudit(ctx, AuditEvent{
			Timestamp: now.UnixMilli(),
			EventType: AuditEventNodeRegistered,
			Actor:     ownAddr,
			PayloadRefs: map[string]string{
				"operator_addr": opAddr,
				"owner_addr":    ownAddr,
				"tx_hash":       tx,
			},
		})
	}
}

// HandleStatus serves GET /setup/status (and /api/v1/setup/status).
func (w *SetupWizard) HandleStatus(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	writeJSON(rw, http.StatusOK, w.Status())
}

func (w *SetupWizard) setupFilePath() string {
	if w.stateDir == "" {
		return ""
	}
	return filepath.Join(w.stateDir, setupFileName)
}

func (w *SetupWizard) persistDiskLocked() error {
	target := w.setupFilePath()
	if target == "" {
		return nil
	}
	raw, err := json.MarshalIndent(setupDisk{
		State:        w.state,
		OperatorAddr: w.operatorAddr,
		OwnerAddr:    w.ownerAddr,
		X25519Pub:    w.x25519PubHex,
		Ed25519Pub:   w.ed25519PubHex,
		KeyVersion:   w.keyVersion,
		OwnerNonce:   w.ownerNonce,
		DisplayName:  w.displayName,
		BlobEndpoint: w.blobEndpoint,
		TxHash:       w.txHash,
	}, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(target, raw, 0o600)
}

// recoverFromDiskLocked restores progress from setup.json. A pre-vault
// keyring.seal (whose secrets the old wizard never read back) is not
// trusted: the node starts over at uninitialized with a log line.
func (w *SetupWizard) recoverFromDiskLocked() error {
	raw, err := os.ReadFile(w.setupFilePath())
	if errors.Is(err, os.ErrNotExist) {
		if _, lerr := os.Stat(filepath.Join(w.stateDir, legacySealedName)); lerr == nil {
			log.Printf("embassy setup: ignoring legacy %s (pre-keyring format); run node setup again", legacySealedName)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("setup: read %s: %w", setupFileName, err)
	}
	var rec setupDisk
	if err := json.Unmarshal(raw, &rec); err != nil {
		return fmt.Errorf("setup: %s is malformed: %w", setupFileName, err)
	}
	if rec.State != SetupStateUninitialized && rec.State != "" && !w.vault.Exists() {
		return fmt.Errorf("setup: %s says %q but %s is missing", setupFileName, rec.State, vaultFileName)
	}
	if rec.State != "" {
		w.state = rec.State
	}
	w.operatorAddr = rec.OperatorAddr
	w.ownerAddr = rec.OwnerAddr
	w.x25519PubHex = rec.X25519Pub
	if pubRaw, err := hex.DecodeString(strings.TrimPrefix(rec.X25519Pub, "0x")); err == nil && len(pubRaw) == 32 {
		copy(w.x25519PubBytes[:], pubRaw)
	}
	w.ed25519PubHex = rec.Ed25519Pub
	w.keyVersion = rec.KeyVersion
	w.ownerNonce = rec.OwnerNonce
	w.displayName = rec.DisplayName
	w.blobEndpoint = rec.BlobEndpoint
	w.txHash = rec.TxHash
	// A registration interrupted before its transaction was sent has nothing
	// to wait for: resume at keys_ready so the owner can sign again.
	if w.state == SetupStateRegistering && w.txHash == "" {
		w.state = SetupStateKeysReady
	}
	return nil
}
