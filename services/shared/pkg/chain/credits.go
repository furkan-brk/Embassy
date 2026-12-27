// Client for the AgentTaleCredits contract: read a balance and spend.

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

// creditsABIJSON covers exactly the three AgentTaleCredits functions the MCP
// bridge calls when charging a tool invocation. Must stay in sync with
// contracts/contracts/AgentTaleCredits.sol.
const creditsABIJSON = `[
  {"name":"spendCredits","type":"function","stateMutability":"nonpayable",
   "inputs":[{"name":"user","type":"address"},{"name":"amount","type":"uint256"},{"name":"reason","type":"string"}],
   "outputs":[]},
  {"name":"hasEnough","type":"function","stateMutability":"view",
   "inputs":[{"name":"user","type":"address"},{"name":"amount","type":"uint256"}],
   "outputs":[{"name":"","type":"bool"}]},
  {"name":"balanceOf","type":"function","stateMutability":"view",
   "inputs":[{"name":"user","type":"address"}],
   "outputs":[{"name":"","type":"uint256"}]}
]`

// spendGasLimit comfortably covers spendCredits (a few SSTOREs + an event);
// fixed to avoid an extra estimate round-trip, matching registerGasLimit.
const spendGasLimit = 120_000

// CreditsClient is a single-key minter for the AgentTaleCredits contract. The
// registrar key (REGISTRY_PRIVATE_KEY) must be registered as a minter on the
// contract for spendCredits to succeed.
type CreditsClient struct {
	ec     *ethclient.Client
	abi    abi.ABI
	addr   common.Address
	signer *txSigner // process-wide; shared with every client on the same key
}

// NewCreditsClient dials the RPC and prepares the minter signer. As with
// RegistryClient, the private key is parsed immediately and never logged.
func NewCreditsClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*CreditsClient, error) {
	if rpcURL == "" || contractAddr == "" || privKeyHex == "" {
		return nil, errors.New("chain: rpc url, credits contract address and minter key are all required")
	}
	parsedABI, err := abi.JSON(strings.NewReader(creditsABIJSON))
	if err != nil {
		return nil, fmt.Errorf("chain: parse credits abi: %w", err)
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(privKeyHex), "0x"))
	if err != nil {
		return nil, errors.New("chain: invalid minter private key")
	}
	if !common.IsHexAddress(contractAddr) {
		return nil, errors.New("chain: invalid credits contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &CreditsClient{
		ec:     ec,
		abi:    parsedABI,
		addr:   common.HexToAddress(contractAddr),
		signer: signerFor(key, big.NewInt(chainID)),
	}, nil
}

// NewCreditsReader dials the RPC for read-only calls (HasEnough, BalanceOf).
// It holds NO private key — services that only pre-flight a balance use this so
// the chain write key can live in the single chain-tq worker. SpendCredits on a
// reader returns ErrNoSigner.
func NewCreditsReader(rpcURL, contractAddr string) (*CreditsClient, error) {
	if rpcURL == "" || contractAddr == "" {
		return nil, errors.New("chain: rpc url and credits contract address are required")
	}
	parsedABI, err := abi.JSON(strings.NewReader(creditsABIJSON))
	if err != nil {
		return nil, fmt.Errorf("chain: parse credits abi: %w", err)
	}
	if !common.IsHexAddress(contractAddr) {
		return nil, errors.New("chain: invalid credits contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &CreditsClient{ec: ec, abi: parsedABI, addr: common.HexToAddress(contractAddr)}, nil
}

// ErrNoSigner is returned by a write call on a client built without a key.
var ErrNoSigner = errors.New("chain: client has no signing key (read-only)")

// HasEnough checks the on-chain balance covers amount via eth_call (no gas).
// Used as the pre-flight spend gate before a tool call runs.
func (c *CreditsClient) HasEnough(ctx context.Context, wallet string, amount int64) (bool, error) {
	if !common.IsHexAddress(wallet) {
		return false, errors.New("chain: invalid wallet address")
	}
	data, err := c.abi.Pack("hasEnough", common.HexToAddress(wallet), big.NewInt(amount))
	if err != nil {
		return false, fmt.Errorf("chain: pack hasEnough: %w", err)
	}
	res, err := c.ec.CallContract(ctx, ethereum.CallMsg{To: &c.addr, Data: data}, nil)
	if err != nil {
		return false, fmt.Errorf("chain: hasEnough call: %w", redactRPCError(err))
	}
	vals, err := c.abi.Unpack("hasEnough", res)
	if err != nil || len(vals) < 1 {
		return false, fmt.Errorf("chain: unpack hasEnough: %w", err)
	}
	ok, _ := vals[0].(bool)
	return ok, nil
}

// BalanceOf returns the on-chain credit balance for wallet.
func (c *CreditsClient) BalanceOf(ctx context.Context, wallet string) (int64, error) {
	if !common.IsHexAddress(wallet) {
		return 0, errors.New("chain: invalid wallet address")
	}
	data, err := c.abi.Pack("balanceOf", common.HexToAddress(wallet))
	if err != nil {
		return 0, fmt.Errorf("chain: pack balanceOf: %w", err)
	}
	res, err := c.ec.CallContract(ctx, ethereum.CallMsg{To: &c.addr, Data: data}, nil)
	if err != nil {
		return 0, fmt.Errorf("chain: balanceOf call: %w", redactRPCError(err))
	}
	vals, err := c.abi.Unpack("balanceOf", res)
	if err != nil || len(vals) < 1 {
		return 0, fmt.Errorf("chain: unpack balanceOf: %w", err)
	}
	bal, _ := vals[0].(*big.Int)
	if bal == nil {
		return 0, nil
	}
	return bal.Int64(), nil
}

// SpendCredits charges amount credits from wallet on-chain and returns the tx
// hash. Waits up to 30s for the receipt; on timeout it returns the hash with
// ErrReceiptTimeout so the caller can treat the spend as pending (the tool call
// already succeeded — we don't roll it back).
func (c *CreditsClient) SpendCredits(ctx context.Context, wallet string, amount int64, reason string) (string, error) {
	if !common.IsHexAddress(wallet) {
		return "", errors.New("chain: invalid wallet address")
	}
	if c.signer == nil {
		return "", ErrNoSigner
	}
	data, err := c.abi.Pack("spendCredits", common.HexToAddress(wallet), big.NewInt(amount), reason)
	if err != nil {
		return "", fmt.Errorf("chain: pack spendCredits: %w", err)
	}

	signed, err := c.signer.send(ctx, c.ec, c.addr, spendGasLimit, data)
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
	return txHash.Hex(), errors.New("chain: spendCredits transaction reverted")
}
