// Client for the CaseBridgeConsensus contract.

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

// caseBridgeABIJSON covers exactly the three functions the backend calls. Must
// stay in sync with contracts/contracts/CaseBridgeConsensus.sol.
const caseBridgeABIJSON = `[
  {"type":"function","name":"registerAgreement","stateMutability":"nonpayable",
   "inputs":[{"name":"bridgeId","type":"uint256"},{"name":"agreementHash","type":"bytes32"},
              {"name":"partyA","type":"address"},{"name":"partyB","type":"address"}],
   "outputs":[]},
  {"type":"function","name":"sign","stateMutability":"nonpayable",
   "inputs":[{"name":"bridgeId","type":"uint256"},{"name":"signature","type":"bytes"}],
   "outputs":[]},
  {"type":"function","name":"isApproved","stateMutability":"view",
   "inputs":[{"name":"bridgeId","type":"uint256"}],
   "outputs":[{"type":"bool"}]}
]`

// caseBridgeGasLimit comfortably covers registerAgreement and sign; fixed to
// avoid an extra estimate round-trip.
const caseBridgeGasLimit = 200_000

// Receipt wait window for CaseBridge writes; vars so tests can shorten them.
var (
	caseBridgeReceiptTimeout = 30 * time.Second
	caseBridgePollInterval   = 2 * time.Second
)

// CaseBridgeClient writes to the CaseBridgeConsensus contract on Monad.
type CaseBridgeClient struct {
	ec   *ethclient.Client
	abi  abi.ABI
	addr common.Address
	// signer serializes nonce acquisition + send across best-effort goroutines
	// and every other client in this process sharing the registrar key.
	signer *txSigner
}

// NewCaseBridgeClient dials the RPC and prepares the signer. The private key
// hex is parsed immediately and never stored or logged; error messages never
// echo it.
func NewCaseBridgeClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*CaseBridgeClient, error) {
	if rpcURL == "" || contractAddr == "" || privKeyHex == "" {
		return nil, errors.New("chain: rpc url, contract address and registrar key are all required")
	}
	parsedABI, err := abi.JSON(strings.NewReader(caseBridgeABIJSON))
	if err != nil {
		return nil, fmt.Errorf("chain: parse casebridge abi: %w", err)
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(privKeyHex), "0x"))
	if err != nil {
		// Deliberately opaque — never include the input in the error.
		return nil, errors.New("chain: invalid registrar private key")
	}
	if !common.IsHexAddress(contractAddr) {
		return nil, errors.New("chain: invalid casebridge contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &CaseBridgeClient{
		ec:     ec,
		abi:    parsedABI,
		addr:   common.HexToAddress(contractAddr),
		signer: signerFor(key, big.NewInt(chainID)),
	}, nil
}

// RegisterAgreement anchors the agreement hash + parties on-chain (nonpayable).
// The bridgeID is passed as uint256 via big.Int.
func (c *CaseBridgeClient) RegisterAgreement(ctx context.Context, bridgeID uint, hash [32]byte, partyA, partyB common.Address) (string, error) {
	data, err := c.abi.Pack("registerAgreement", new(big.Int).SetUint64(uint64(bridgeID)), hash, partyA, partyB)
	if err != nil {
		return "", fmt.Errorf("chain: pack registerAgreement: %w", err)
	}
	signed, err := c.signer.send(ctx, c.ec, c.addr, caseBridgeGasLimit, data)
	if err != nil {
		return "", err
	}
	return c.waitReceipt(ctx, signed.Hash())
}

// SignOnChain relays a MetaMask signature to the contract's sign() function.
func (c *CaseBridgeClient) SignOnChain(ctx context.Context, bridgeID uint, sig []byte) (string, error) {
	data, err := c.abi.Pack("sign", new(big.Int).SetUint64(uint64(bridgeID)), sig)
	if err != nil {
		return "", fmt.Errorf("chain: pack sign: %w", err)
	}
	signed, err := c.signer.send(ctx, c.ec, c.addr, caseBridgeGasLimit, data)
	if err != nil {
		return "", err
	}
	return c.waitReceipt(ctx, signed.Hash())
}

// IsApproved performs an eth_call to read the approval status.
func (c *CaseBridgeClient) IsApproved(ctx context.Context, bridgeID uint) (bool, error) {
	callData, err := c.abi.Pack("isApproved", new(big.Int).SetUint64(uint64(bridgeID)))
	if err != nil {
		return false, fmt.Errorf("chain: pack isApproved: %w", err)
	}
	res, err := c.ec.CallContract(ctx, ethereum.CallMsg{To: &c.addr, Data: callData}, nil)
	if err != nil {
		return false, fmt.Errorf("chain: isApproved call: %w", redactRPCError(err))
	}
	vals, err := c.abi.Unpack("isApproved", res)
	if err != nil || len(vals) == 0 {
		return false, fmt.Errorf("chain: unpack isApproved: %w", err)
	}
	approved, ok := vals[0].(bool)
	return ok && approved, nil
}

// waitReceipt polls for the receipt up to 30s. Returns the tx hash in all
// post-send outcomes — on ErrReceiptTimeout the caller should treat the write
// as pending (the off-chain DB remains the source of truth).
func (c *CaseBridgeClient) waitReceipt(ctx context.Context, txHash common.Hash) (string, error) {
	receipt, err := waitForReceipt(ctx, c.ec, txHash, caseBridgeReceiptTimeout, caseBridgePollInterval)
	if err != nil {
		return txHash.Hex(), err
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return txHash.Hex(), nil
	}
	return txHash.Hex(), errors.New("chain: casebridge tx reverted")
}
