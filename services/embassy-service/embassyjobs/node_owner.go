// The owner wallet's signature on a node registration: message, checks and
// nonce.

package embassyjobs

import (
	"context"
	"encoding/hex"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
)

// EmbassyRegistry v2 registration (ADR-K01, F-CHN-01/03): the node's OWNER
// wallet (MetaMask / hardware, never funded) signs RegisterNode(node, owner,
// encPubKey, nonce, deadline); the node relays it. Because encPubKey is part
// of the signed message, registration has two steps:
//
//  1. PrepareRegister installs the X25519 key for the version the registry
//     will assign (same crash-safe rule as Register) and returns the EIP-712
//     typed data for eth_signTypedData_v4.
//  2. Register(…, owner) sends register with that signature.

// OwnerSignature is the owner's authorisation as the API receives it.
type OwnerSignature struct {
	Owner     string `json:"owner"`
	Deadline  string `json:"ownerDeadline"` // decimal unix seconds
	Signature string `json:"ownerSig"`      // 0x + 65 bytes
}

// validate checks the shape (the registry checks the signer).
func (o OwnerSignature) validate(self common.Address) error {
	if !common.IsHexAddress(o.Owner) {
		return nodeErr(http.StatusBadRequest, "owner_signature_required",
			"the owner wallet address is required (ADR-K01): prepare the typed data, sign it with the owner wallet, then register")
	}
	if common.HexToAddress(o.Owner) == self {
		return nodeErr(http.StatusBadRequest, "owner_is_operator", "the owner wallet must not be the node wallet")
	}
	if _, err := strconv.ParseUint(strings.TrimSpace(o.Deadline), 10, 63); err != nil {
		return nodeErr(http.StatusBadRequest, "owner_signature_required", "ownerDeadline must be decimal unix seconds")
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(o.Signature), "0x"))
	if err != nil || len(sig) != 65 {
		return nodeErr(http.StatusBadRequest, "owner_signature_required", "ownerSig must be a 65-byte hex signature")
	}
	return nil
}

func (o OwnerSignature) apply(in *chaintq.RegistryWriteInput) {
	in.Owner = o.Owner
	in.OwnerDeadline = strings.TrimSpace(o.Deadline)
	in.OwnerSig = o.Signature
}

// ownerNonceReader is the optional reader capability PrepareRegister needs
// (*chain.EmbassyNodeReader has it).
type ownerNonceReader interface {
	OwnerNonce(ctx context.Context, node common.Address) (*big.Int, error)
	RegistryAddress() common.Address
}

// RegisterTypedData is what the UI hands to eth_signTypedData_v4.
type RegisterTypedData struct {
	Domain      TypedDomain            `json:"domain"`
	PrimaryType string                 `json:"primaryType"`
	Types       map[string][]TypedSlot `json:"types"`
	Message     map[string]string      `json:"message"`
	KeyVersion  uint32                 `json:"keyVersion"`
	Note        string                 `json:"note"`
}

// TypedDomain is the EIP-712 domain as a wallet expects it.
type TypedDomain struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	ChainID           string `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
}

// TypedSlot is one field of an EIP-712 type.
type TypedSlot struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// RegisterSignatureTTL is how long a prepared RegisterNode signature stays valid.
const RegisterSignatureTTL = time.Hour

// PrepareRegister installs (or reuses) the key the registry will assign and
// returns the RegisterNode typed data for owner. Nothing is sent on-chain.
func (s *NodeService) PrepareRegister(ctx context.Context, owner string) (RegisterTypedData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !common.IsHexAddress(owner) {
		return RegisterTypedData{}, nodeErr(http.StatusBadRequest, "owner_signature_required", "owner must be a wallet address")
	}
	if common.HexToAddress(owner) == s.Self {
		return RegisterTypedData{}, nodeErr(http.StatusBadRequest, "owner_is_operator", "the owner wallet must not be the node wallet")
	}
	if s.Reader == nil {
		return RegisterTypedData{}, nodeErr(http.StatusServiceUnavailable, "chain_reads_unavailable", "MONAD_RPC_URL and EMBASSY_REGISTRY_ADDRESS are required")
	}
	nr, ok := s.Reader.(ownerNonceReader)
	if !ok || nr.RegistryAddress() == (common.Address{}) || s.ChainID == nil {
		return RegisterTypedData{}, nodeErr(http.StatusServiceUnavailable, "chain_reads_unavailable", "EMBASSY_REGISTRY_ADDRESS and MONAD_CHAIN_ID are required")
	}
	n, err := s.readSelf(ctx)
	if err != nil {
		return RegisterTypedData{}, err
	}
	if n.Active {
		return RegisterTypedData{}, nodeErr(http.StatusConflict, "already_registered", "the node is already registered (v%d)", n.KeyVersion)
	}
	expected := n.KeyVersion + 1
	cur, pub, curErr := s.Keyring.Current()
	if curErr == nil && cur > expected {
		return RegisterTypedData{}, nodeErr(http.StatusConflict, "key_ahead_of_chain",
			"local key v%d is ahead of the version the registry will assign (v%d)", cur, expected)
	}
	if curErr != nil || cur != expected {
		if pub, err = s.Keys.Rotate(ctx, s.Keyring, expected, false, s.now()); err != nil {
			return RegisterTypedData{}, nodeErr(http.StatusInternalServerError, "keyring_error", "could not install the X25519 key v%d: %v", expected, err)
		}
	}
	nonce, err := nr.OwnerNonce(ctx, s.Self)
	if err != nil {
		return RegisterTypedData{}, nodeErr(http.StatusServiceUnavailable, "chain_read_failed", "owner nonce read failed: %v", err)
	}
	deadline := s.now().Add(RegisterSignatureTTL).Unix()
	slots := make([]TypedSlot, len(eip712.RegisterNodeType.Fields))
	for i, f := range eip712.RegisterNodeType.Fields {
		slots[i] = TypedSlot{Name: f.Name, Type: f.Type}
	}
	return RegisterTypedData{
		Domain: TypedDomain{Name: eip712.RegistryName, Version: eip712.RegistryVersion, ChainID: s.ChainID.String(),
			VerifyingContract: nr.RegistryAddress().Hex()},
		PrimaryType: eip712.RegisterNodeType.Name,
		Types: map[string][]TypedSlot{
			"EIP712Domain":               {{"name", "string"}, {"version", "string"}, {"chainId", "uint256"}, {"verifyingContract", "address"}},
			eip712.RegisterNodeType.Name: slots,
		},
		Message: map[string]string{
			"node": s.Self.Hex(), "owner": common.HexToAddress(owner).Hex(), "encPubKey": pub.Hex(),
			"nonce": nonce.String(), "deadline": strconv.FormatInt(deadline, 10),
		},
		KeyVersion: expected,
		Note:       "Sign with the OWNER wallet (eth_signTypedData_v4), then POST /embassy/node/register with owner, ownerDeadline and ownerSig.",
	}, nil
}
