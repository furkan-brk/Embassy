// Client for the EmbassyRegistry contract: register, update and rotate a
// node.

package chain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// embassyRegistryABIJSON covers the node lifecycle, the v2 owner/officer
// functions (ADR-K01/K02), the views and the events. Must stay in sync with
// contracts/contracts/EmbassyRegistry.sol v2 (contract-owner pause/ownership
// functions deliberately omitted). Custom errors
// are decoded by selector in embassy_errors.go.
const embassyRegistryABIJSON = `[
  {"type":"function","name":"register","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"encPubKey"},{"type":"string","name":"blobEndpoint"},{"type":"string","name":"displayName"},{"type":"address","name":"nodeOwner"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"ownerSig"}],"outputs":[]},
  {"type":"function","name":"setOfficer","stateMutability":"nonpayable","inputs":[{"type":"address","name":"officer"},{"type":"bool","name":"active"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"ownerSig"}],"outputs":[]},
  {"type":"function","name":"freezeNode","stateMutability":"nonpayable","inputs":[{"type":"address","name":"node"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"ownerSig"}],"outputs":[]},
  {"type":"function","name":"ownerOf","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"address","name":""}]},
  {"type":"function","name":"ownerNonce","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"uint256","name":""}]},
  {"type":"function","name":"isOfficer","stateMutability":"view","inputs":[{"type":"address","name":""},{"type":"address","name":""}],"outputs":[{"type":"bool","name":""}]},
  {"type":"function","name":"frozen","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"bool","name":""}]},
  {"type":"function","name":"rotateKey","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"newEncPubKey"},{"type":"bool","name":"compromised"}],"outputs":[]},
  {"type":"function","name":"updateEndpoint","stateMutability":"nonpayable","inputs":[{"type":"string","name":"blobEndpoint"}],"outputs":[]},
  {"type":"function","name":"updateDisplayName","stateMutability":"nonpayable","inputs":[{"type":"string","name":"displayName"}],"outputs":[]},
  {"type":"function","name":"deregister","stateMutability":"nonpayable","inputs":[],"outputs":[]},
  {"type":"function","name":"isActive","stateMutability":"view","inputs":[{"type":"address","name":"node"}],"outputs":[{"type":"bool","name":""}]},
  {"type":"function","name":"keyVersionOf","stateMutability":"view","inputs":[{"type":"address","name":"node"}],"outputs":[{"type":"uint32","name":""}]},
  {"type":"function","name":"nodes","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"bytes32","name":"encPubKey"},{"type":"uint32","name":"keyVersion"},{"type":"bool","name":"active"},{"type":"bool","name":"keyCompromised"},{"type":"uint64","name":"updatedAt"},{"type":"string","name":"blobEndpoint"},{"type":"string","name":"displayName"}]},
  {"type":"event","name":"NodeRegistered","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"bytes32","name":"encPubKey","indexed":false},{"type":"uint32","name":"keyVersion","indexed":false},{"type":"string","name":"blobEndpoint","indexed":false},{"type":"string","name":"displayName","indexed":false}]},
  {"type":"event","name":"NodeKeyRotated","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"bytes32","name":"encPubKey","indexed":false},{"type":"uint32","name":"keyVersion","indexed":false},{"type":"bool","name":"compromised","indexed":false}]},
  {"type":"event","name":"NodeUpdated","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"string","name":"blobEndpoint","indexed":false},{"type":"string","name":"displayName","indexed":false}]},
  {"type":"event","name":"NodeDeregistered","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true}]},
  {"type":"event","name":"NodeOwnerBound","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"owner","indexed":true}]},
  {"type":"event","name":"OfficerSet","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"officer","indexed":true},{"type":"bool","name":"active","indexed":false},{"type":"uint256","name":"nonce","indexed":false}]},
  {"type":"event","name":"NodeFrozen","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"address","name":"owner","indexed":true}]}
]`

var embassyRegistryABI = mustParseABI(embassyRegistryABIJSON)

// Contract-enforced string limits (EmbassyRegistry MAX_*_BYTES), checked
// client-side before any RPC so a bad value never costs a round-trip. The
// contract also rejects ASCII control bytes (< 0x20 or 0x7F) in both strings.
const (
	EmbassyMaxEndpointBytes    = 256
	EmbassyMaxDisplayNameBytes = 64
)

// Fallback gas limits per method = ceil(measured × 1.25), used only when
// eth_estimateGas is unavailable (normally the limit is estimate × 1.2, see
// gasLimitFor). Measured values come from contracts/test/vectors/embassy-gas.json
// (Hardhat, max(estimateGas, gasUsed) at the worst case: 256-byte endpoint +
// 64-byte name, first-time owner binding); TestEmbassyGasLimits_MatchHardhatMeasurements
// fails on drift. Monad charges the gas LIMIT, so keep these tight.
const (
	embassyGasRegister          = 587_064 // 469_651
	embassyGasRotateKey         = 43_475  // 34_780
	embassyGasUpdateEndpoint    = 342_968 // 274_374
	embassyGasUpdateDisplayName = 145_385 // 116_308
	embassyGasDeregister        = 34_712  // 27_769
)

// EmbassyNode is EmbassyRegistry.nodes(addr). A never-registered address
// returns the zero value (KeyVersion 0, Active false).
type EmbassyNode struct {
	EncPubKey      [32]byte // X25519 public key
	KeyVersion     uint32   // never reset, not even across deregister/register
	Active         bool
	KeyCompromised bool // latest rotation was an emergency rotation
	UpdatedAt      uint64
	BlobEndpoint   string
	DisplayName    string
}

// EmbassyRegistryClient reads and writes EmbassyRegistry as one node wallet
// (the registrar key). Writes are simulate-then-send (embassy_errors.go).
type EmbassyRegistryClient struct {
	embassyContract
}

// NewEmbassyRegistryClient dials the RPC and prepares the shared signer. The
// private key is parsed immediately and never stored as text or echoed.
func NewEmbassyRegistryClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*EmbassyRegistryClient, error) {
	base, err := newEmbassyContract(rpcURL, contractAddr, privKeyHex, chainID, embassyRegistryABI, "embassy registry")
	if err != nil {
		return nil, err
	}
	return &EmbassyRegistryClient{embassyContract: base}, nil
}

// NewEmbassyRegistryClientWithSigner is NewEmbassyRegistryClient for a node
// whose wallet key lives in the keyring vault: from is the vault address,
// sign is Vault.SignTransaction (F-CHN-02, ADR-K01 — no key in the env).
func NewEmbassyRegistryClientWithSigner(rpcURL, contractAddr string, from common.Address, sign SignHashFunc, chainID int64) (*EmbassyRegistryClient, error) {
	base, err := newEmbassyContractWithSigner(rpcURL, contractAddr, from, sign, chainID, embassyRegistryABI, "embassy registry")
	if err != nil {
		return nil, err
	}
	return &EmbassyRegistryClient{embassyContract: base}, nil
}

// Node reads the full record of node.
func (c *EmbassyRegistryClient) Node(ctx context.Context, node common.Address) (EmbassyNode, error) {
	vals, err := c.call(ctx, "nodes", node)
	if err != nil {
		return EmbassyNode{}, err
	}
	return decodeEmbassyNode(vals)
}

func decodeEmbassyNode(vals []interface{}) (EmbassyNode, error) {
	if len(vals) != 7 {
		return EmbassyNode{}, fmt.Errorf("chain: nodes: expected 7 outputs, got %d", len(vals))
	}
	var n EmbassyNode
	var ok [7]bool
	n.EncPubKey, ok[0] = vals[0].([32]byte)
	n.KeyVersion, ok[1] = vals[1].(uint32)
	n.Active, ok[2] = vals[2].(bool)
	n.KeyCompromised, ok[3] = vals[3].(bool)
	n.UpdatedAt, ok[4] = vals[4].(uint64)
	n.BlobEndpoint, ok[5] = vals[5].(string)
	n.DisplayName, ok[6] = vals[6].(string)
	for i, good := range ok {
		if !good {
			return EmbassyNode{}, fmt.Errorf("chain: nodes: unexpected type for output %d", i)
		}
	}
	return n, nil
}

// IsActive reports whether node is currently registered and active.
func (c *EmbassyRegistryClient) IsActive(ctx context.Context, node common.Address) (bool, error) {
	vals, err := c.call(ctx, "isActive", node)
	if err != nil {
		return false, err
	}
	v, ok := vals[0].(bool)
	if !ok {
		return false, fmt.Errorf("chain: isActive: unexpected output type %T", vals[0])
	}
	return v, nil
}

// KeyVersionOf returns node's current key version (0 = never registered).
func (c *EmbassyRegistryClient) KeyVersionOf(ctx context.Context, node common.Address) (uint32, error) {
	vals, err := c.call(ctx, "keyVersionOf", node)
	if err != nil {
		return 0, err
	}
	v, ok := vals[0].(uint32)
	if !ok {
		return 0, fmt.Errorf("chain: keyVersionOf: unexpected output type %T", vals[0])
	}
	return v, nil
}

// hasControlByte mirrors EmbassyRegistry._hasControlByte: UTF-8 multibyte
// sequences only use bytes >= 0x80, so non-ASCII text passes.
func hasControlByte(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func validateEndpoint(s string) error {
	if len(s) == 0 || len(s) > EmbassyMaxEndpointBytes || hasControlByte(s) {
		return fmt.Errorf("chain: blob endpoint must be 1..%d bytes without control characters: %w", EmbassyMaxEndpointBytes, ErrInvalidEndpoint)
	}
	return nil
}

func validateDisplayName(s string) error {
	if len(s) == 0 || len(s) > EmbassyMaxDisplayNameBytes || hasControlByte(s) {
		return fmt.Errorf("chain: display name must be 1..%d bytes without control characters: %w", EmbassyMaxDisplayNameBytes, ErrInvalidDisplayName)
	}
	return nil
}

func validateEncKey(k [32]byte) error {
	if k == ([32]byte{}) {
		return fmt.Errorf("chain: encryption key must be non-zero: %w", ErrZeroEncKey)
	}
	return nil
}

// OwnerAuth is an owner's EIP-712 authorisation (ADR-K01): the owner wallet
// signs off-chain, the node (operator) sends the transaction.
type OwnerAuth struct {
	Owner     common.Address
	Deadline  *big.Int // last block timestamp the signature is valid at
	Signature []byte   // 65 bytes r‖s‖v
}

func (a OwnerAuth) validate() error {
	if a.Deadline == nil || a.Deadline.Sign() < 0 {
		return fmt.Errorf("chain: owner signature deadline is required: %w", ErrSignatureExpired)
	}
	if len(a.Signature) != 65 {
		return fmt.Errorf("chain: owner signature must be 65 bytes: %w", ErrInvalidSignature)
	}
	return nil
}

// Register registers (or re-registers after Deregister) this node, bound to
// auth.Owner who signed RegisterNode(node, owner, encPubKey, nonce, deadline)
// (see RegisterNodeDigest). Returns the tx hash ("" if nothing was sent).
func (c *EmbassyRegistryClient) Register(ctx context.Context, encPubKey [32]byte, blobEndpoint, displayName string, auth OwnerAuth) (string, error) {
	if err := validateEncKey(encPubKey); err != nil {
		return "", err
	}
	if err := validateEndpoint(blobEndpoint); err != nil {
		return "", err
	}
	if err := validateDisplayName(displayName); err != nil {
		return "", err
	}
	switch {
	case auth.Owner == (common.Address{}):
		return "", fmt.Errorf("chain: owner address is required: %w", ErrZeroOwner)
	case auth.Owner == c.From():
		return "", fmt.Errorf("chain: the owner cannot be the node wallet: %w", ErrOwnerIsOperator)
	}
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "register", embassyGasRegister, encPubKey, blobEndpoint, displayName, auth.Owner, auth.Deadline, auth.Signature)
}

// RotateKey replaces this node's encryption key; compromised marks an
// emergency rotation (old key leaked).
func (c *EmbassyRegistryClient) RotateKey(ctx context.Context, newKey [32]byte, compromised bool) (string, error) {
	if err := validateEncKey(newKey); err != nil {
		return "", err
	}
	return c.write(ctx, "rotateKey", embassyGasRotateKey, newKey, compromised)
}

// UpdateEndpoint replaces this node's blob endpoint.
func (c *EmbassyRegistryClient) UpdateEndpoint(ctx context.Context, blobEndpoint string) (string, error) {
	if err := validateEndpoint(blobEndpoint); err != nil {
		return "", err
	}
	return c.write(ctx, "updateEndpoint", embassyGasUpdateEndpoint, blobEndpoint)
}

// UpdateDisplayName replaces this node's display name.
func (c *EmbassyRegistryClient) UpdateDisplayName(ctx context.Context, displayName string) (string, error) {
	if err := validateDisplayName(displayName); err != nil {
		return "", err
	}
	return c.write(ctx, "updateDisplayName", embassyGasUpdateDisplayName, displayName)
}

// Deregister marks this node inactive (keyVersion is kept).
func (c *EmbassyRegistryClient) Deregister(ctx context.Context) (string, error) {
	return c.write(ctx, "deregister", embassyGasDeregister)
}
