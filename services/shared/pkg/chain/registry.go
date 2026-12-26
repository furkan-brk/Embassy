// Package chain provides the minimal Monad-testnet client used to anchor
// agent provenance (prompt + sigil image hashes) in the AgentRegistry
// contract. Hand-rolled ABI (no abigen): the surface is two methods and the
// repo carries no build artifacts to generate bindings from.
package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// registryABIJSON covers exactly the two functions the backend calls. Must
// stay in sync with contracts/contracts/AgentRegistry.sol.
const registryABIJSON = `[
  {"name":"registerAgent","type":"function","stateMutability":"nonpayable",
   "inputs":[{"name":"agentId","type":"uint256"},{"name":"contentHash","type":"bytes32"},{"name":"imageHash","type":"bytes32"}],
   "outputs":[]},
  {"name":"agents","type":"function","stateMutability":"view",
   "inputs":[{"name":"","type":"uint256"}],
   "outputs":[{"name":"creator","type":"address"},{"name":"contentHash","type":"bytes32"},{"name":"imageHash","type":"bytes32"},{"name":"registeredAt","type":"uint256"},{"name":"active","type":"bool"}]}
]`

// registerGasLimit comfortably covers registerAgent (~150k worst case with
// the creatorAgents array push); fixed to avoid an extra estimate round-trip.
const registerGasLimit = 250_000

// ErrReceiptTimeout is returned with a valid tx hash when the transaction was
// accepted but not mined within the wait window — callers should record the
// hash and treat the registration as pending.
var ErrReceiptTimeout = errors.New("chain: receipt not found before timeout (tx may still mine)")

// RegistryClient is a single-key writer for the AgentRegistry contract.
type RegistryClient struct {
	ec   *ethclient.Client
	abi  abi.ABI
	addr common.Address
	// signer is shared process-wide with every other client using the same
	// key: one registrar key is shared by up to
	// MaxConcurrentActivityExecutionSize parallel provenance activities and
	// by the credits/casebridge writers.
	signer *txSigner
}

// NewRegistryClient dials the RPC and prepares the signer. The private key
// hex is parsed immediately and never stored or logged; error messages never
// echo it.
func NewRegistryClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*RegistryClient, error) {
	if rpcURL == "" || contractAddr == "" || privKeyHex == "" {
		return nil, errors.New("chain: rpc url, contract address and registrar key are all required")
	}
	parsedABI, err := abi.JSON(strings.NewReader(registryABIJSON))
	if err != nil {
		return nil, fmt.Errorf("chain: parse abi: %w", err)
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(privKeyHex), "0x"))
	if err != nil {
		// Deliberately opaque — never include the input in the error.
		return nil, errors.New("chain: invalid registrar private key")
	}
	if !common.IsHexAddress(contractAddr) {
		return nil, errors.New("chain: invalid registry contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &RegistryClient{
		ec:     ec,
		abi:    parsedABI,
		addr:   common.HexToAddress(contractAddr),
		signer: signerFor(key, big.NewInt(chainID)),
	}, nil
}

// Keccak256Hash hashes arbitrary bytes to the bytes32 the contract stores.
func Keccak256Hash(data []byte) [32]byte {
	var h [32]byte
	copy(h[:], crypto.Keccak256(data))
	return h
}

// HashToHex renders a bytes32 as the 0x-prefixed hex stored on agent rows.
func HashToHex(h [32]byte) string { return "0x" + common.Bytes2Hex(h[:]) }

// IsRegistered checks agents(agentId).registeredAt != 0 via eth_call —
// used for idempotency (the contract reverts AlreadyRegistered on re-writes).
func (c *RegistryClient) IsRegistered(ctx context.Context, agentID uint64) (bool, error) {
	data, err := c.abi.Pack("agents", new(big.Int).SetUint64(agentID))
	if err != nil {
		return false, fmt.Errorf("chain: pack agents call: %w", err)
	}
	res, err := c.ec.CallContract(ctx, ethereum.CallMsg{To: &c.addr, Data: data}, nil)
	if err != nil {
		return false, fmt.Errorf("chain: agents call: %w", redactRPCError(err))
	}
	vals, err := c.abi.Unpack("agents", res)
	if err != nil || len(vals) < 4 {
		return false, fmt.Errorf("chain: unpack agents result: %w", err)
	}
	registeredAt, ok := vals[3].(*big.Int)
	return ok && registeredAt.Sign() > 0, nil
}

// RegisterAgent sends registerAgent(agentId, contentHash, imageHash) and
// waits up to 30s for the receipt. Returns the tx hash in all post-send
// outcomes — on ErrReceiptTimeout the caller should persist the hash and
// treat the registration as pending.
func (c *RegistryClient) RegisterAgent(ctx context.Context, agentID uint64, contentHash, imageHash [32]byte) (string, error) {
	data, err := c.abi.Pack("registerAgent", new(big.Int).SetUint64(agentID), contentHash, imageHash)
	if err != nil {
		return "", fmt.Errorf("chain: pack registerAgent: %w", err)
	}

	signed, err := c.signer.send(ctx, c.ec, c.addr, registerGasLimit, data)
	if err != nil {
		return "", err
	}

	txHash := signed.Hash()
	receipt, err := waitForReceipt(ctx, c.ec, txHash, 30*time.Second, 2*time.Second)
	if err != nil {
		return txHash.Hex(), err
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return txHash.Hex(), nil
	}
	return txHash.Hex(), errors.New("chain: registerAgent transaction reverted")
}
