package gateway

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/curve25519"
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

type sealedKeyringDisk struct {
	State        SetupState `json:"state"`
	SaltHex      string     `json:"salt_hex"`
	NonceHex     string     `json:"nonce_hex"`
	CipherHex    string     `json:"cipher_hex"`
	OperatorAddr string     `json:"operator_addr,omitempty"`
	OwnerAddr    string     `json:"owner_addr,omitempty"`
	X25519Pub    string     `json:"x25519_pub,omitempty"`
	Ed25519Pub   string     `json:"ed25519_pub,omitempty"`
	KeyVersion   uint32     `json:"key_version,omitempty"`
	DisplayName  string     `json:"display_name,omitempty"`
	BlobEndpoint string     `json:"blob_endpoint,omitempty"`
	TxHash       string     `json:"tx_hash,omitempty"`
}

type secretKeyMaterial struct {
	X25519PrivHex    string `json:"x25519_priv"`
	Ed25519PrivHex   string `json:"ed25519_priv"`
	OperatorPrivHex  string `json:"operator_secp256k1_priv"`
	JWTHMACSecretHex string `json:"jwt_hmac_secret"`
}

// SetupWizardConfig configures the F-GW-08 node setup state machine.
type SetupWizardConfig struct {
	// StateDir is the directory where keyring.seal is atomically persisted
	// (temp -> fsync -> rename) so partial setups survive process restarts
	// (Plan §3.13 UC-B1, F-GW-08 §6). Optional (in-memory if empty).
	StateDir string

	ChainID          int64
	RegistryContract string

	// Registrar submits the register(...) transaction. If nil, a default mock
	// registrar that immediately finalizes is used.
	Registrar ChainRegistrar

	// Projection receives SetFinalizedOwner once registration finalizes so
	// RBACAuthorizer immediately recognizes the Owner wallet.
	Projection *InMemoryChainProjection

	Audit AuditSink

	// FastKDF reduces Argon2id memory in unit tests while keeping the exact
	// same Argon2id + AES-256-GCM sealing pipeline.
	FastKDF bool
}

// SetupWizard manages the cold-start node initialization and registration state
// machine (Plan §3.13 UC-B1, §8 F-GW-08, ADR-K01).
type SetupWizard struct {
	mu         sync.Mutex
	stateDir   string
	domain     RegisterNodeDomain
	registrar  ChainRegistrar
	projection *InMemoryChainProjection
	audit      AuditSink
	fastKDF    bool
	nowFunc    func() time.Time

	state          SetupState
	kek            []byte
	salt           []byte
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
	jwtSecret      []byte
}

// NewSetupWizard initializes a SetupWizard and recovers any partial setup state
// from cfg.StateDir/keyring.seal if present (§6 Risk mitigation: Yarım kalan kurulum).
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
		stateDir:   strings.TrimSpace(cfg.StateDir),
		domain:     RegisterNodeDomain{ChainID: chainID, VerifyingContract: regAddr},
		registrar:  cfg.Registrar,
		projection: cfg.Projection,
		audit:      cfg.Audit,
		fastKDF:    cfg.FastKDF,
		nowFunc:    func() time.Time { return time.Now().UTC() },
		state:      SetupStateUninitialized,
	}

	if w.stateDir != "" {
		if err := os.MkdirAll(w.stateDir, 0o700); err != nil {
			return nil, fmt.Errorf("setup: create state dir: %w", err)
		}
		w.recoverFromDiskLocked()
	}
	return w, nil
}

// SetClock overrides the time source for deterministic testing.
func (w *SetupWizard) SetClock(now func() time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if now != nil {
		w.nowFunc = now
	}
}

// JWTSecretProvider returns a SecretProvider backed by the sealed vault's
// HMAC-JWT key so WalletAuthGuard (F-GW-02) can sign tokens with the node's
// vault secret.
func (w *SetupWizard) JWTSecretProvider() SecretProvider {
	return func() ([]byte, error) {
		w.mu.Lock()
		defer w.mu.Unlock()
		if len(w.jwtSecret) == 0 {
			return nil, errors.New("setup: vault JWT secret not initialized")
		}
		cp := make([]byte, len(w.jwtSecret))
		copy(cp, w.jwtSecret)
		return cp, nil
	}
}

// StatusResponse is the JSON payload returned by GET /setup/status (F-GW-08 §3).
type StatusResponse struct {
	State        SetupState `json:"state"`
	Registered   bool       `json:"registered"`
	OperatorAddr string     `json:"operatorAddr,omitempty"`
	OwnerAddr    string     `json:"ownerAddr,omitempty"`
	X25519Pub    string     `json:"x25519Pub,omitempty"`
	Ed25519Pub   string     `json:"ed25519Pub,omitempty"`
	KeyVersion   uint32     `json:"keyVersion,omitempty"`
	DisplayName  string     `json:"displayName,omitempty"`
	BlobEndpoint string     `json:"blobEndpoint,omitempty"`
	TxHash       string     `json:"txHash,omitempty"`
}

// Status returns the current node setup state snapshot.
func (w *SetupWizard) Status() StatusResponse {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.statusLocked()
}

func (w *SetupWizard) statusLocked() StatusResponse {
	return StatusResponse{
		State:        w.state,
		Registered:   w.state == SetupStateRegistered,
		OperatorAddr: w.operatorAddr,
		OwnerAddr:    w.ownerAddr,
		X25519Pub:    w.x25519PubHex,
		Ed25519Pub:   w.ed25519PubHex,
		KeyVersion:   w.keyVersion,
		DisplayName:  w.displayName,
		BlobEndpoint: w.blobEndpoint,
		TxHash:       w.txHash,
	}
}

// HandleInit serves POST /setup/init (and /api/v1/setup/init).
// Validates passphrase >= 12 chars, derives the Argon2id KEK, and transitions
// uninitialized -> locked (or unlocks an existing partial setup on restart).
func (w *SetupWizard) HandleInit(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	var req struct {
		Passphrase string `json:"passphrase"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(rw, r, ErrCodeBadRequest)
		return
	}
	if len(req.Passphrase) < MinVaultPassphraseLen {
		WriteCatalogError(rw, r, ErrCodePassphraseTooShort)
		return
	}

	w.mu.Lock()
	if w.state == SetupStateRegistered {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}

	if len(w.salt) == 0 {
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			w.mu.Unlock()
			WriteCatalogError(rw, r, ErrCodeInternal)
			return
		}
		w.salt = salt
	}
	w.kek = w.deriveKEK(req.Passphrase, w.salt)
	if w.state == SetupStateUninitialized {
		w.state = SetupStateLocked
	}
	_ = w.persistDiskLocked(nil)
	resp := w.statusLocked()
	w.mu.Unlock()

	writeJSON(rw, http.StatusOK, resp)
}

// HandleKeys serves POST /setup/keys (and /api/v1/setup/keys).
// Generates {X25519, Ed25519, operator secp256k1, HMAC-JWT} keys, seals them
// with AES-256-GCM under the Argon2id KEK, and transitions locked -> keys_ready.
// Idempotent when already in keys_ready (crash/partial setup recovery; §6).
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
	if len(w.kek) == 0 {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSetupInvalidState)
		return
	}

	// Idempotent recovery: if keys were already generated before a partial
	// setup interruption, return the existing public keys without overwriting
	// the operator wallet address (§6 Yarım kalan kurulum).
	if w.state == SetupStateKeysReady && w.operatorAddr != "" {
		resp := w.statusLocked()
		w.mu.Unlock()
		writeJSON(rw, http.StatusOK, resp)
		return
	}

	// 1. X25519 encryption keypair.
	var xPriv [32]byte
	if _, err := rand.Read(xPriv[:]); err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}
	xPub, err := curve25519.X25519(xPriv[:], curve25519.Basepoint)
	if err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}

	// 2. Ed25519 signing keypair.
	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}

	// 3. Operator secp256k1 wallet keypair (ADR-K01).
	opPriv, err := crypto.GenerateKey()
	if err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}
	opAddr := strings.ToLower(crypto.PubkeyToAddress(opPriv.PublicKey).Hex())

	// 4. HMAC-JWT 32-byte secret.
	jwtKey := make([]byte, 32)
	if _, err := rand.Read(jwtKey); err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}

	copy(w.x25519PubBytes[:], xPub)
	w.x25519PubHex = "0x" + hex.EncodeToString(xPub)
	w.ed25519PubHex = "0x" + hex.EncodeToString(edPub)
	w.operatorAddr = opAddr
	w.keyVersion = 1
	w.jwtSecret = jwtKey
	w.state = SetupStateKeysReady

	secrets := &secretKeyMaterial{
		X25519PrivHex:    hex.EncodeToString(xPriv[:]),
		Ed25519PrivHex:   hex.EncodeToString(edPriv),
		OperatorPrivHex:  hex.EncodeToString(crypto.FromECDSA(opPriv)),
		JWTHMACSecretHex: hex.EncodeToString(jwtKey),
	}
	if err := w.persistDiskLocked(secrets); err != nil {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeInternal)
		return
	}
	resp := w.statusLocked()
	w.mu.Unlock()

	writeJSON(rw, http.StatusOK, resp)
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
	w.mu.Unlock()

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
	owner := walletauth.NormalizeWallet(req.Owner)
	displayName := strings.TrimSpace(req.DisplayName)
	blobEndpoint := strings.TrimSpace(req.BlobEndpoint)
	ownerSig := strings.TrimSpace(req.OwnerSig)

	if !walletauth.IsValidWalletAddress(owner) || displayName == "" || blobEndpoint == "" || ownerSig == "" {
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
	if strings.EqualFold(owner, w.operatorAddr) {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSignatureInvalid)
		return
	}
	now := w.nowFunc().UTC()
	if req.Deadline <= uint64(now.Unix()) {
		w.mu.Unlock()
		WriteCatalogError(rw, r, ErrCodeSignatureInvalid)
		return
	}

	opAddr := common.HexToAddress(w.operatorAddr)
	ownAddr := common.HexToAddress(owner)
	pubBytes := w.x25519PubBytes
	pubHex := w.x25519PubHex
	edHex := w.ed25519PubHex
	nonce := w.ownerNonce
	dom := w.domain
	w.mu.Unlock()

	ok, err := VerifyRegisterNodeOwnerSignature(dom, opAddr, ownAddr, pubBytes, nonce, req.Deadline, ownerSig)
	if err != nil || !ok {
		WriteCatalogError(rw, r, ErrCodeSignatureInvalid)
		return
	}

	// Transition to registering before submitting the chain transaction.
	w.mu.Lock()
	w.state = SetupStateRegistering
	w.ownerAddr = owner
	w.displayName = displayName
	w.blobEndpoint = blobEndpoint
	_ = w.persistDiskLocked(nil)
	registrar := w.registrar
	w.mu.Unlock()

	var txRes RegisterNodeTxResult
	if registrar != nil {
		txRes, err = registrar.SubmitRegister(r.Context(), RegisterNodeTxInput{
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
			WriteCatalogError(rw, r, ErrCodeRPCUnreachable)
			return
		}
	} else {
		txRes = RegisterNodeTxResult{
			TxHash:    "0x" + strings.Repeat("a", 64),
			Finalized: true,
		}
	}

	if txRes.Finalized {
		w.ConfirmFinalizedRegistration(r.Context(), txRes.TxHash)
	} else {
		w.mu.Lock()
		w.txHash = txRes.TxHash
		_ = w.persistDiskLocked(nil)
		w.mu.Unlock()
	}

	writeJSON(rw, http.StatusOK, w.Status())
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
	_ = w.persistDiskLocked(nil)
	proj := w.projection
	aud := w.audit
	now := w.nowFunc().UTC()
	w.mu.Unlock()

	if proj != nil && opAddr != "" && ownAddr != "" {
		_ = proj.SetFinalizedOwner(opAddr, ownAddr)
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

func (w *SetupWizard) deriveKEK(passphrase string, salt []byte) []byte {
	if w.fastKDF {
		// Fast test parameters (t=1, m=1MiB, p=1) for unit test speed.
		return argon2.IDKey([]byte(passphrase), salt, 1, 1024, 1, 32)
	}
	// Plan §7 production parameters: Argon2id(t=3, m=64MiB, p=2, 16B salt) -> 32B KEK.
	return argon2.IDKey([]byte(passphrase), salt, 3, 64*1024, 2, 32)
}

func (w *SetupWizard) sealFilePath() string {
	if w.stateDir == "" {
		return ""
	}
	return filepath.Join(w.stateDir, "keyring.seal")
}

func (w *SetupWizard) persistDiskLocked(secrets *secretKeyMaterial) error {
	target := w.sealFilePath()
	if target == "" {
		return nil
	}

	rec := sealedKeyringDisk{
		State:        w.state,
		SaltHex:      hex.EncodeToString(w.salt),
		OperatorAddr: w.operatorAddr,
		OwnerAddr:    w.ownerAddr,
		X25519Pub:    w.x25519PubHex,
		Ed25519Pub:   w.ed25519PubHex,
		KeyVersion:   w.keyVersion,
		DisplayName:  w.displayName,
		BlobEndpoint: w.blobEndpoint,
		TxHash:       w.txHash,
	}

	// Preserve existing encrypted payload if we are only updating state metadata.
	if secrets == nil {
		if prevRaw, err := os.ReadFile(target); err == nil {
			var prev sealedKeyringDisk
			if json.Unmarshal(prevRaw, &prev) == nil {
				rec.NonceHex = prev.NonceHex
				rec.CipherHex = prev.CipherHex
			}
		}
	} else if len(w.kek) == 32 {
		pt, err := json.Marshal(secrets)
		if err != nil {
			return err
		}
		block, err := aes.NewCipher(w.kek)
		if err != nil {
			return err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return err
		}
		nonce := make([]byte, gcm.NonceSize())
		if _, err := rand.Read(nonce); err != nil {
			return err
		}
		ct := gcm.Seal(nil, nonce, pt, nil)
		rec.NonceHex = hex.EncodeToString(nonce)
		rec.CipherHex = hex.EncodeToString(ct)
	}

	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	tmp := target + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func (w *SetupWizard) recoverFromDiskLocked() {
	target := w.sealFilePath()
	if target == "" {
		return
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		return
	}
	var rec sealedKeyringDisk
	if err := json.Unmarshal(raw, &rec); err != nil {
		return
	}
	if rec.State != "" {
		w.state = rec.State
	}
	if salt, err := hex.DecodeString(rec.SaltHex); err == nil {
		w.salt = salt
	}
	w.operatorAddr = rec.OperatorAddr
	w.ownerAddr = rec.OwnerAddr
	w.x25519PubHex = rec.X25519Pub
	if pubRaw, err := hex.DecodeString(strings.TrimPrefix(rec.X25519Pub, "0x")); err == nil && len(pubRaw) == 32 {
		copy(w.x25519PubBytes[:], pubRaw)
	}
	w.ed25519PubHex = rec.Ed25519Pub
	w.keyVersion = rec.KeyVersion
	w.displayName = rec.DisplayName
	w.blobEndpoint = rec.BlobEndpoint
	w.txHash = rec.TxHash
}
