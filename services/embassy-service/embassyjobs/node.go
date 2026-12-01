package embassyjobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

// Node registration, key rotation and gas UX (E9 #20, ADR §3.1/§6.3/§10).
//
// This worker holds the X25519 private keys but NOT the wallet key, so every
// registry write goes to the chain worker over chain-tq (chaintq.RegistryWorkflow)
// and only PUBLIC values (the public key, endpoint, name) ever reach Temporal
// history. Reads (record, balance, gas price) are key-less RPC calls.
//
// Every mutating operation is idempotent against a crash: it first reads the
// chain, then derives what is still missing. In particular the local key is
// installed BEFORE the chain write (installing it after would leave the chain
// advertising a key nobody holds if we crashed in between), and a re-run
// reuses a local key whose version is exactly chain+1 instead of generating
// another one.

// NodeChainReader is the key-less read side (chain.EmbassyNodeReader).
type NodeChainReader interface {
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
	Balance(ctx context.Context, account common.Address) (*big.Int, error)
	GasPrice(ctx context.Context) (*big.Int, error)
}

// NodeRegistryWriter is the chain-tq write side (*chaintq.Client).
type NodeRegistryWriter interface {
	RegistryWrite(ctx context.Context, in chaintq.RegistryWriteInput) (chaintq.RegistryWriteResult, error)
}

// GasThresholds are the absolute balance thresholds (EMBASSY_GAS_LOW_WEI /
// EMBASSY_GAS_CRITICAL_WEI). Nil = derived from the gas price.
type GasThresholds struct {
	Low      *big.Int
	Critical *big.Int
}

// ParseGasThresholds parses the two env values (decimal wei; empty = derived).
func ParseGasThresholds(low, critical string) (GasThresholds, error) {
	var th GasThresholds
	for _, p := range []struct {
		raw string
		dst **big.Int
		env string
	}{{low, &th.Low, "EMBASSY_GAS_LOW_WEI"}, {critical, &th.Critical, "EMBASSY_GAS_CRITICAL_WEI"}} {
		if strings.TrimSpace(p.raw) == "" {
			continue
		}
		v, ok := new(big.Int).SetString(strings.TrimSpace(p.raw), 10)
		if !ok || v.Sign() < 0 {
			return th, fmt.Errorf("%s must be a non-negative decimal wei amount", p.env)
		}
		*p.dst = v
	}
	return th, nil
}

// Derived thresholds, from the measured gas LIMITS (Monad charges the limit):
//
//	critical = price × register limit (the largest single write this node
//	           makes; below it the next write may not be payable)
//	low      = price × (register limit + gasLowJobBudget × createJob limit)
//
// estimatedActions = balance / (price × createJob limit): roughly how many
// outbound jobs the wallet can still open.
const gasLowJobBudget = 50

// Gas levels.
const (
	GasOK       = "ok"
	GasLow      = "low"
	GasCritical = "critical"
	GasUnknown  = "unknown"
)

// GasStatus is the "gas" object of GET /embassy/node.
type GasStatus struct {
	BalanceWei        string `json:"balanceWei,omitempty"`
	GasPriceWei       string `json:"gasPriceWei,omitempty"`
	Level             string `json:"level"`
	MinRecommendedWei string `json:"minRecommendedWei,omitempty"`
	CriticalWei       string `json:"criticalWei,omitempty"`
	EstimatedActions  *int64 `json:"estimatedActions,omitempty"`
	Message           string `json:"message,omitempty"`
}

// ClassifyGas computes the gas level. balance nil = unreadable (unknown);
// price nil only works with both absolute thresholds configured.
func ClassifyGas(balance, price *big.Int, th GasThresholds) GasStatus {
	st := GasStatus{Level: GasUnknown}
	if price != nil {
		st.GasPriceWei = price.String()
	}
	critical, low := th.Critical, th.Low
	if price != nil && price.Sign() > 0 {
		if critical == nil {
			critical = mulGas(price, chain.EmbassyGasLimitRegister)
		}
		if low == nil {
			low = mulGas(price, chain.EmbassyGasLimitRegister+gasLowJobBudget*chain.EmbassyGasLimitCreateJob)
		}
	}
	if critical != nil && low != nil && low.Cmp(critical) < 0 {
		low = critical
	}
	if critical != nil {
		st.CriticalWei = critical.String()
	}
	if low != nil {
		st.MinRecommendedWei = low.String()
	}
	if balance == nil {
		st.Message = "node wallet balance could not be read (RPC unavailable)"
		return st
	}
	st.BalanceWei = balance.String()
	if price != nil && price.Sign() > 0 {
		n := new(big.Int).Quo(balance, mulGas(price, chain.EmbassyGasLimitCreateJob))
		if n.IsInt64() {
			v := n.Int64()
			st.EstimatedActions = &v
		}
	}
	switch {
	case critical == nil || low == nil:
		st.Message = "gas price unavailable and no EMBASSY_GAS_*_WEI thresholds configured"
	case balance.Cmp(critical) < 0:
		st.Level = GasCritical
		st.Message = fmt.Sprintf("node wallet balance %s wei is below %s wei: registry and job writes may fail — fund the wallet now", balance, critical)
	case balance.Cmp(low) < 0:
		st.Level = GasLow
		st.Message = fmt.Sprintf("node wallet balance %s wei is below the recommended %s wei — top it up soon", balance, low)
	default:
		st.Level = GasOK
	}
	return st
}

func mulGas(price *big.Int, gas uint64) *big.Int {
	return new(big.Int).Mul(price, new(big.Int).SetUint64(gas))
}

// opGasLimit is the gas limit of each registry write (the most it can cost).
var opGasLimit = map[string]uint64{
	chaintq.RegistryOpRegister:          chain.EmbassyGasLimitRegister,
	chaintq.RegistryOpRotateKey:         chain.EmbassyGasLimitRotateKey,
	chaintq.RegistryOpUpdateEndpoint:    chain.EmbassyGasLimitUpdateEndpoint,
	chaintq.RegistryOpUpdateDisplayName: chain.EmbassyGasLimitUpdateDisplayName,
	chaintq.RegistryOpDeregister:        chain.EmbassyGasLimitDeregister,
}

// NodeError is a node-API failure with its HTTP status and a stable code.
type NodeError struct {
	Status int
	Code   string
	Msg    string
	TxHash string
}

func (e *NodeError) Error() string { return e.Code + ": " + e.Msg }

func nodeErr(status int, code, format string, args ...any) *NodeError {
	return &NodeError{Status: status, Code: code, Msg: fmt.Sprintf(format, args...)}
}

// PrivacyNotice is shown with every node view (ADR §10): the two strings are
// public and permanent on-chain.
const PrivacyNotice = "displayName and blobEndpoint are written to a public blockchain and can never be deleted. " +
	"Use a trade name or alias, not a person's name (KVKK)."

// Key mismatch reasons.
const (
	// MismatchRotationIncomplete: the local key is exactly chain+1 — a
	// register/rotate installed it locally but its tx did not land. Re-run it.
	MismatchRotationIncomplete = "rotation_incomplete"
	// MismatchKey: the chain advertises a key this node does not hold — the
	// node wallet may be compromised (ADR §6.3 alarm). Rotate as compromised.
	MismatchKey = "key_mismatch"
)

// NodeView is GET /embassy/node (and the "node" of every write response).
type NodeView struct {
	Address           string                `json:"address"`
	Registered        bool                  `json:"registered"`
	DisplayName       string                `json:"displayName,omitempty"`
	BlobEndpoint      string                `json:"blobEndpoint,omitempty"`
	KeyVersion        uint32                `json:"keyVersion"`
	ChainKeyVersion   uint32                `json:"chainKeyVersion"`
	KeyMismatch       bool                  `json:"keyMismatch"`
	KeyMismatchReason string                `json:"keyMismatchReason,omitempty"`
	Compromised       bool                  `json:"compromised"`
	ChainReadable     bool                  `json:"chainReadable"`
	ChainError        string                `json:"chainError,omitempty"`
	KeyCheckedAt      *time.Time            `json:"keyCheckedAt,omitempty"`
	Gas               GasStatus             `json:"gas"`
	LastOp            *models.EmbassyNodeOp `json:"lastOp,omitempty"`
	Warnings          []string              `json:"warnings,omitempty"`
	PrivacyNotice     string                `json:"privacyNotice"`
}

// WriteResult is the body of a successful (or pending) write.
type WriteResult struct {
	Op      string   `json:"op"`
	Status  string   `json:"status"` // ok | pending | converged
	TxHash  string   `json:"txHash,omitempty"`
	TxCount int      `json:"txCount"`
	Note    string   `json:"note,omitempty"`
	Node    NodeView `json:"node"`
}

// NodeService owns this node's registry record.
type NodeService struct {
	DB           *gorm.DB
	Keys         *KeyringStore
	Keyring      *embassycrypto.Keyring
	Self         common.Address
	Reader       NodeChainReader                  // nil = no RPC: state/gas unknown, writes refused
	Writer       NodeRegistryWriter               // nil = chain writes unavailable (no Temporal)
	RegistryPort embassyports.IChainRegistry      // F-CHN-05 concrete registry port
	Checkpoints  embassyports.IChainCheckpoints   // F-CHN-05 concrete checkpoints port
	AnchorSvc    embassyports.IChainAnchorService // F-CHN-05 concrete anchor service port
	Guard        *netguard.Guard                  // blob endpoint check (same CIDR allow-list the fetchers use)
	Gas          GasThresholds
	Now          func() time.Time
	// ChainID is the EIP-712 chainId of the registry domain (MONAD_CHAIN_ID).
	ChainID *big.Int

	mu sync.Mutex // serialises mutating operations (one replica)

	alarmMu sync.Mutex
	alarm   keyAlarm
}

type keyAlarm struct {
	checkedAt time.Time
	mismatch  bool
	reason    string
}

func (s *NodeService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// ── validation ──────────────────────────────────────────────────────────────

func hasControlByte(v string) bool {
	for i := 0; i < len(v); i++ {
		if v[i] < 0x20 || v[i] == 0x7f {
			return true
		}
	}
	return false
}

// ValidateDisplayName applies the registry rules (1..64 bytes, no ASCII
// control / bidi-control bytes) client-side.
func ValidateDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > chain.EmbassyMaxDisplayNameBytes || hasControlByte(name) {
		return "", nodeErr(http.StatusBadRequest, "invalid_display_name",
			"displayName must be 1..%d bytes without control characters", chain.EmbassyMaxDisplayNameBytes)
	}
	return name, nil
}

// ValidateBlobEndpoint checks a blob endpoint the way remote fetchers will
// treat it: https only, no credentials/query/fragment, no path (APISIX
// publishes exactly {endpoint}/v1/blobs/*), registry byte rules, and a
// netguard resolve that refuses private / link-local / metadata addresses
// (unless allow-listed in ALLOWED_TOOL_CIDRS, as for the fetchers). Returns
// the normalised https://host[:port].
func ValidateBlobEndpoint(guard *netguard.Guard, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	bad := func(why string) error {
		return nodeErr(http.StatusBadRequest, "invalid_blob_endpoint", "blobEndpoint %s", why)
	}
	if raw == "" || len(raw) > chain.EmbassyMaxEndpointBytes || hasControlByte(raw) {
		return "", bad(fmt.Sprintf("must be 1..%d bytes without control characters", chain.EmbassyMaxEndpointBytes))
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.Host == "" {
		return "", bad("is not an absolute URL")
	}
	if u.Scheme != "https" {
		return "", bad("must use https")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return "", bad("must not carry credentials, a query or a fragment")
	}
	if u.Path != "" && u.Path != "/" {
		return "", bad("must be a bare origin (https://host[:port]); the blob route is served at /v1/blobs/")
	}
	norm := "https://" + u.Host
	if guard == nil {
		guard = netguard.New(nil)
	}
	if err := guard.Check(norm); err != nil {
		return "", bad("must resolve to a public address: " + err.Error())
	}
	return norm, nil
}

// ── reads ───────────────────────────────────────────────────────────────────

// Status builds the node view from the chain (key-less reads), the local
// keyring and the last recorded op. It never fails: an unreadable chain is
// reported in the view.
func (s *NodeService) Status(ctx context.Context) NodeView {
	v := NodeView{Address: s.Self.Hex(), PrivacyNotice: PrivacyNotice}
	if ver, _, err := s.Keyring.Current(); err == nil {
		v.KeyVersion = ver
	}
	var balance, price *big.Int
	if s.Reader == nil {
		v.ChainError = "MONAD_RPC_URL / EMBASSY_REGISTRY_ADDRESS not configured"
	} else {
		n, err := s.Reader.Node(ctx, s.Self)
		if err != nil {
			v.ChainError = "registry read failed: " + err.Error()
		} else {
			v.ChainReadable = true
			v.Registered, v.Compromised = n.Active, n.KeyCompromised
			v.DisplayName, v.BlobEndpoint, v.ChainKeyVersion = n.DisplayName, n.BlobEndpoint, n.KeyVersion
			v.KeyMismatch, v.KeyMismatchReason = s.keyState(n)
			s.setAlarm(v.KeyMismatch, v.KeyMismatchReason)
		}
		if b, err := s.Reader.Balance(ctx, s.Self); err == nil {
			balance = b
		}
		if p, err := s.Reader.GasPrice(ctx); err == nil {
			price = p
		}
	}
	a := s.getAlarm()
	if !v.ChainReadable && !a.checkedAt.IsZero() {
		v.KeyMismatch, v.KeyMismatchReason = a.mismatch, a.reason // last known
	}
	if !a.checkedAt.IsZero() {
		t := a.checkedAt
		v.KeyCheckedAt = &t
	}
	v.Gas = ClassifyGas(balance, price, s.Gas)
	if v.Gas.Level == GasLow || v.Gas.Level == GasCritical {
		v.Warnings = append(v.Warnings, v.Gas.Message)
	}
	switch v.KeyMismatchReason {
	case MismatchRotationIncomplete:
		v.Warnings = append(v.Warnings, fmt.Sprintf("local key v%d is installed but the chain still shows v%d: the last register/rotate-key did not land — run it again", v.KeyVersion, v.ChainKeyVersion))
	case MismatchKey:
		v.Warnings = append(v.Warnings, "ALARM: the on-chain encryption key is not the key this node holds — the node wallet may be compromised. Rotate with compromised=true and secure the wallet.")
	}
	if v.Registered && v.Compromised {
		v.Warnings = append(v.Warnings, "the latest rotation was an emergency (compromised) rotation")
	}
	var last models.EmbassyNodeOp
	if err := s.DB.WithContext(ctx).Order("id DESC").Take(&last).Error; err == nil {
		v.LastOp = &last
	}
	return v
}

// keyState compares an ACTIVE on-chain record with the local current key.
func (s *NodeService) keyState(n chain.EmbassyNode) (bool, string) {
	if !n.Active {
		return false, ""
	}
	if s.Keyring.CheckOnChain(embassycrypto.PublicKey(n.EncPubKey), n.KeyVersion) == nil {
		return false, ""
	}
	if cur, _, err := s.Keyring.Current(); err == nil && cur == n.KeyVersion+1 {
		return true, MismatchRotationIncomplete
	}
	return true, MismatchKey
}

func (s *NodeService) setAlarm(mismatch bool, reason string) {
	s.alarmMu.Lock()
	defer s.alarmMu.Unlock()
	s.alarm = keyAlarm{checkedAt: s.now(), mismatch: mismatch, reason: reason}
}

func (s *NodeService) getAlarm() keyAlarm {
	s.alarmMu.Lock()
	defer s.alarmMu.Unlock()
	return s.alarm
}

// CheckKey is one key-mismatch check (ADR §6.3 alarm). It logs loudly on a
// mismatch — versions only, never key bytes — and records the verdict for
// GET /embassy/node. Returns the mismatch reason ("" = consistent / not
// registered).
func (s *NodeService) CheckKey(ctx context.Context) (string, error) {
	if s.Reader == nil {
		return "", errors.New("embassyjobs: key check needs a chain reader")
	}
	n, err := s.Reader.Node(ctx, s.Self)
	if err != nil {
		return "", err
	}
	mismatch, reason := s.keyState(n)
	s.setAlarm(mismatch, reason)
	if mismatch {
		local, _, _ := s.Keyring.Current()
		switch reason {
		case MismatchRotationIncomplete:
			log.Printf("[embassyjobs] WARNING: local X25519 key v%d is not on-chain yet (chain v%d) — re-run register/rotate-key", local, n.KeyVersion)
		default:
			log.Printf("[embassyjobs] ALARM: on-chain encryption key (v%d) does not match the local key (v%d) for node %s — the node wallet may be compromised; rotate with compromised=true (runbook: docs/vault/40-Servisler/Embassy-Isler.md)",
				n.KeyVersion, local, s.Self.Hex())
		}
	}
	return reason, nil
}

// RunKeyCheck runs CheckKey now and then every interval until ctx ends
// (EMBASSY_KEY_CHECK_INTERVAL; ≤0 = off).
func (s *NodeService) RunKeyCheck(ctx context.Context, interval time.Duration) {
	if interval <= 0 || s.Reader == nil {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if _, err := s.CheckKey(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[embassyjobs] key check: registry read failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// ── writes ──────────────────────────────────────────────────────────────────

func (s *NodeService) requireChain() error {
	if s.Writer == nil {
		return nodeErr(http.StatusServiceUnavailable, "chain_writes_unavailable", "chain writes need Temporal and the chain worker (USE_TEMPORAL=true, chain-tq)")
	}
	if s.Reader == nil {
		return nodeErr(http.StatusServiceUnavailable, "chain_reads_unavailable", "MONAD_RPC_URL and EMBASSY_REGISTRY_ADDRESS are required to read the node state before a write")
	}
	return nil
}

func (s *NodeService) readSelf(ctx context.Context) (chain.EmbassyNode, error) {
	n, err := s.Reader.Node(ctx, s.Self)
	if err != nil {
		return n, nodeErr(http.StatusServiceUnavailable, "chain_read_failed", "registry read failed: %v", err)
	}
	return n, nil
}

// checkGas refuses a write the wallet cannot pay for BEFORE anything is
// installed or sent. An unreadable balance/price lets the write proceed (the
// RPC's insufficient-funds rejection is still mapped if it happens).
func (s *NodeService) checkGas(ctx context.Context, ops ...string) error {
	var gas uint64
	for _, op := range ops {
		gas += opGasLimit[op]
	}
	balance, err1 := s.Reader.Balance(ctx, s.Self)
	price, err2 := s.Reader.GasPrice(ctx)
	if err1 != nil || err2 != nil || price == nil || balance == nil {
		return nil
	}
	need := mulGas(price, gas)
	if balance.Cmp(need) < 0 {
		return nodeErr(http.StatusConflict, "insufficient_gas",
			"node wallet %s holds %s wei but %s needs up to %s wei (gas limit %d × price %s wei). Fund the wallet and retry.",
			s.Self.Hex(), balance, strings.Join(ops, "+"), need, gas, price)
	}
	return nil
}

// write sends one registry op and records it. A pending receipt or an
// ambiguous send is a success with Status pending (the next call re-reads
// the chain and converges).
func (s *NodeService) write(ctx context.Context, operator string, keyVersion uint32, in chaintq.RegistryWriteInput) (string, string, error) {
	in.ExpectSigner = s.Self.Hex()
	res, err := s.Writer.RegistryWrite(ctx, in)
	op := models.EmbassyNodeOp{Op: in.Op, Operator: operator, KeyVersion: keyVersion, CreatedAt: s.now().UTC()}
	var re *chaintq.RegistryError
	switch {
	case err == nil:
		op.TxHash, op.Status = res.TxHash, models.EmbassyNodeOpOK
		if res.Pending {
			op.Status = models.EmbassyNodeOpPending
		}
	case errors.As(err, &re) && re.Type == chaintq.ErrTypeSendAmbiguous:
		op.TxHash, op.Status, op.ErrorType = re.TxHash, models.EmbassyNodeOpPending, re.Type
		err = nil
	default:
		op.Status = models.EmbassyNodeOpFailed
		if errors.As(err, &re) {
			op.ErrorType, op.TxHash = re.Type, re.TxHash
		}
	}
	if dbErr := s.DB.WithContext(ctx).Create(&op).Error; dbErr != nil {
		log.Printf("[embassyjobs] record node op %s: %v", in.Op, dbErr)
	}
	if err != nil {
		return "", "", mapRegistryErr(in.Op, err)
	}
	return op.TxHash, op.Status, nil
}

func (s *NodeService) recordConverged(ctx context.Context, op, operator string, keyVersion uint32) {
	row := models.EmbassyNodeOp{Op: op, Operator: operator, KeyVersion: keyVersion, Status: models.EmbassyNodeOpConverged, CreatedAt: s.now().UTC()}
	if err := s.DB.WithContext(ctx).Create(&row).Error; err != nil {
		log.Printf("[embassyjobs] record node op %s: %v", op, err)
	}
}

func mapRegistryErr(op string, err error) error {
	var re *chaintq.RegistryError
	if !errors.As(err, &re) {
		return nodeErr(http.StatusServiceUnavailable, "chain_unavailable", "%s: %v", op, err)
	}
	e := func(status int, code, msg string) error {
		return &NodeError{Status: status, Code: code, Msg: op + ": " + msg, TxHash: re.TxHash}
	}
	switch re.Type {
	case chaintq.ErrTypeInsufficientFunds:
		return e(http.StatusConflict, "insufficient_gas", "the node wallet cannot pay the gas for this write — fund it and retry (nothing was sent)")
	case chaintq.ErrTypeEmbassyNodeAlreadyActive:
		return e(http.StatusConflict, "already_registered", "the node is already registered")
	case chaintq.ErrTypeEmbassyNodeInactive:
		return e(http.StatusConflict, "not_registered", "the node is not registered")
	case chaintq.ErrTypeEmbassyRegistryBadInput:
		return e(http.StatusBadRequest, "invalid_input", re.Msg)
	case chaintq.ErrTypeEmbassyPaused:
		return e(http.StatusServiceUnavailable, "registry_paused", "the registry contract is paused")
	case chaintq.ErrTypeEmbassySignerMismatch:
		return e(http.StatusConflict, "signer_mismatch", re.Msg)
	case chaintq.ErrTypeNotConfigured:
		return e(http.StatusServiceUnavailable, "chain_not_configured", "the chain worker has no EMBASSY_REGISTRY_ADDRESS client")
	case "":
		return e(http.StatusGatewayTimeout, "chain_timeout", re.Msg)
	}
	return e(http.StatusBadGateway, "chain_write_failed", re.Msg)
}

// Register registers this node (or re-registers it after a deregister).
// Re-running after a crash converges: an active record with our key is
// reported as converged (nothing sent); a local key at chain+1 is reused.
func (s *NodeService) Register(ctx context.Context, operator, displayName, blobEndpoint string, owner OwnerSignature) (WriteResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name, err := ValidateDisplayName(displayName)
	if err != nil {
		return WriteResult{}, err
	}
	endpoint, err := ValidateBlobEndpoint(s.Guard, blobEndpoint)
	if err != nil {
		return WriteResult{}, err
	}
	if err := s.requireChain(); err != nil {
		return WriteResult{}, err
	}
	n, err := s.readSelf(ctx)
	if err == nil && !n.Active {
		if err := owner.validate(s.Self); err != nil {
			return WriteResult{}, err
		}
	}
	if err != nil {
		return WriteResult{}, err
	}
	if n.Active {
		if mismatch, reason := s.keyState(n); mismatch {
			return WriteResult{}, nodeErr(http.StatusConflict, reason,
				"the node is registered on-chain (v%d) with a key this node does not hold as current — use rotate-key (compromised=true if the wallet may be stolen)", n.KeyVersion)
		}
		s.recordConverged(ctx, chaintq.RegistryOpRegister, operator, n.KeyVersion)
		note := "already registered with this node's key; nothing sent"
		if n.DisplayName != name || n.BlobEndpoint != endpoint {
			note += " — use PUT /embassy/node to change displayName/blobEndpoint"
		}
		return WriteResult{Op: chaintq.RegistryOpRegister, Status: models.EmbassyNodeOpConverged, Note: note, Node: s.Status(ctx)}, nil
	}

	expected := n.KeyVersion + 1
	cur, pub, curErr := s.Keyring.Current()
	reuse := curErr == nil && cur == expected
	if curErr == nil && cur > expected {
		return WriteResult{}, nodeErr(http.StatusConflict, "key_ahead_of_chain",
			"local key v%d is ahead of the version the registry will assign (v%d); the keyring cannot go back — restore the matching key or contact the operator runbook", cur, expected)
	}
	if err := s.checkGas(ctx, chaintq.RegistryOpRegister); err != nil {
		return WriteResult{}, err
	}
	if !reuse {
		if pub, err = s.Keys.Rotate(ctx, s.Keyring, expected, false, s.now()); err != nil {
			return WriteResult{}, nodeErr(http.StatusInternalServerError, "keyring_error", "could not install the X25519 key v%d: %v", expected, err)
		}
	}
	in := chaintq.RegistryWriteInput{Op: chaintq.RegistryOpRegister, EncPubKey: pub.Hex(), BlobEndpoint: endpoint, DisplayName: name}
	owner.apply(&in)
	hash, status, err := s.write(ctx, operator, expected, in)
	if err != nil {
		return WriteResult{}, err
	}
	return WriteResult{Op: chaintq.RegistryOpRegister, Status: status, TxHash: hash, TxCount: 1, Node: s.Status(ctx)}, nil
}

// RotateKey rotates the X25519 key (ADR §6.3). Normal: the previous key stays
// for EMBASSY_KEY_GRACE + EMBASSY_BLOB_TTL from now. compromised: the previous
// key is destroyed at once and jobs sealed to it are rejected with reason 6.
// Peers seal to the new version as soon as rotateKey lands (they read the
// registry fresh per job).
func (s *NodeService) RotateKey(ctx context.Context, operator string, compromised bool) (WriteResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireChain(); err != nil {
		return WriteResult{}, err
	}
	n, err := s.readSelf(ctx)
	if err != nil {
		return WriteResult{}, err
	}
	if !n.Active {
		return WriteResult{}, nodeErr(http.StatusConflict, "not_registered", "the node is not registered — register first")
	}
	expected := n.KeyVersion + 1
	cur, pub, curErr := s.Keyring.Current()
	reuse := curErr == nil && cur == expected
	if curErr == nil && cur > expected {
		return WriteResult{}, nodeErr(http.StatusConflict, "key_ahead_of_chain",
			"local key v%d is ahead of the version the registry will assign (v%d)", cur, expected)
	}
	if err := s.checkGas(ctx, chaintq.RegistryOpRotateKey); err != nil {
		return WriteResult{}, err
	}
	switch {
	case reuse && compromised:
		// An earlier normal rotation was installed locally but never landed:
		// the key it retired is now declared compromised — destroy it now.
		s.Keyring.Revoke(n.KeyVersion)
		if err := s.Keys.Save(ctx, s.Keyring); err != nil {
			return WriteResult{}, nodeErr(http.StatusInternalServerError, "keyring_error", "could not persist the revoked key: %v", err)
		}
	case !reuse:
		if pub, err = s.Keys.Rotate(ctx, s.Keyring, expected, compromised, s.now()); err != nil {
			return WriteResult{}, nodeErr(http.StatusInternalServerError, "keyring_error", "could not install the X25519 key v%d: %v", expected, err)
		}
	}
	hash, status, err := s.write(ctx, operator, expected, chaintq.RegistryWriteInput{
		Op: chaintq.RegistryOpRotateKey, EncPubKey: pub.Hex(), Compromised: compromised})
	if err != nil {
		return WriteResult{}, err
	}
	return WriteResult{Op: chaintq.RegistryOpRotateKey, Status: status, TxHash: hash, TxCount: 1, Node: s.Status(ctx)}, nil
}

// Update changes the display name and/or the blob endpoint. Unchanged values
// are skipped (no gas spent); the endpoint goes first.
func (s *NodeService) Update(ctx context.Context, operator string, displayName, blobEndpoint *string) (WriteResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if displayName == nil && blobEndpoint == nil {
		return WriteResult{}, nodeErr(http.StatusBadRequest, "nothing_to_update", "send displayName and/or blobEndpoint")
	}
	var name, endpoint string
	var err error
	if displayName != nil {
		if name, err = ValidateDisplayName(*displayName); err != nil {
			return WriteResult{}, err
		}
	}
	if blobEndpoint != nil {
		if endpoint, err = ValidateBlobEndpoint(s.Guard, *blobEndpoint); err != nil {
			return WriteResult{}, err
		}
	}
	if err := s.requireChain(); err != nil {
		return WriteResult{}, err
	}
	n, err := s.readSelf(ctx)
	if err != nil {
		return WriteResult{}, err
	}
	if !n.Active {
		return WriteResult{}, nodeErr(http.StatusConflict, "not_registered", "the node is not registered — register first")
	}
	var ops []chaintq.RegistryWriteInput
	if blobEndpoint != nil && endpoint != n.BlobEndpoint {
		ops = append(ops, chaintq.RegistryWriteInput{Op: chaintq.RegistryOpUpdateEndpoint, BlobEndpoint: endpoint})
	}
	if displayName != nil && name != n.DisplayName {
		ops = append(ops, chaintq.RegistryWriteInput{Op: chaintq.RegistryOpUpdateDisplayName, DisplayName: name})
	}
	if len(ops) == 0 {
		return WriteResult{Op: "update", Status: models.EmbassyNodeOpConverged, Note: "values already on-chain; nothing sent", Node: s.Status(ctx)}, nil
	}
	names := make([]string, len(ops))
	for i, o := range ops {
		names[i] = o.Op
	}
	if err := s.checkGas(ctx, names...); err != nil {
		return WriteResult{}, err
	}
	out := WriteResult{Op: "update", Status: models.EmbassyNodeOpOK}
	for i, in := range ops {
		hash, status, err := s.write(ctx, operator, n.KeyVersion, in)
		if err != nil {
			if i > 0 {
				var ne *NodeError
				if errors.As(err, &ne) {
					ne.Msg += fmt.Sprintf(" (%s already sent: tx %s)", ops[0].Op, out.TxHash)
				}
			}
			return WriteResult{}, err
		}
		out.TxHash, out.TxCount = hash, out.TxCount+1
		if status == models.EmbassyNodeOpPending {
			out.Status = status
		}
	}
	out.Node = s.Status(ctx)
	return out, nil
}

// Deregister marks this node inactive. confirm must be this node's address
// (explicit, typed confirmation: deregistering stops every peer from opening
// new jobs to this node). Keys are kept — open jobs may still need them.
func (s *NodeService) Deregister(ctx context.Context, operator, confirm string) (WriteResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !strings.EqualFold(strings.TrimSpace(confirm), s.Self.Hex()) {
		return WriteResult{}, nodeErr(http.StatusBadRequest, "confirmation_required",
			"set \"confirm\" to this node's address (%s) to deregister", s.Self.Hex())
	}
	if err := s.requireChain(); err != nil {
		return WriteResult{}, err
	}
	n, err := s.readSelf(ctx)
	if err != nil {
		return WriteResult{}, err
	}
	if !n.Active {
		s.recordConverged(ctx, chaintq.RegistryOpDeregister, operator, n.KeyVersion)
		return WriteResult{Op: chaintq.RegistryOpDeregister, Status: models.EmbassyNodeOpConverged, Note: "not registered; nothing sent", Node: s.Status(ctx)}, nil
	}
	if err := s.checkGas(ctx, chaintq.RegistryOpDeregister); err != nil {
		return WriteResult{}, err
	}
	hash, status, err := s.write(ctx, operator, n.KeyVersion, chaintq.RegistryWriteInput{Op: chaintq.RegistryOpDeregister})
	if err != nil {
		return WriteResult{}, err
	}
	return WriteResult{Op: chaintq.RegistryOpDeregister, Status: status, TxHash: hash, TxCount: 1, Node: s.Status(ctx)}, nil
}

// RegisterNodeWorkflows puts chaintq.RegistryWorkflow on w (embassy-jobs-tq):
// the key-less workflow NodeService's chain-tq client starts. Its write
// activities run on chain-tq in the chain worker.
func RegisterNodeWorkflows(w worker.Registry) {
	w.RegisterWorkflow(chaintq.RegistryWorkflow)
}
