package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// Exported gas LIMITS per EmbassyRegistry / EmbassyJobs write (E9 #20). Monad
// charges the limit, not the gas used, so these are what a write can cost at
// most: limit × gas price. The node's gas warning (embassyjobs GET /node)
// derives its thresholds from them; the values themselves are the measured
// constants in embassy_registry.go / embassy_jobs.go.
const (
	EmbassyGasLimitRegister          = embassyGasRegister
	EmbassyGasLimitRotateKey         = embassyGasRotateKey
	EmbassyGasLimitUpdateEndpoint    = embassyGasUpdateEndpoint
	EmbassyGasLimitUpdateDisplayName = embassyGasUpdateDisplayName
	EmbassyGasLimitDeregister        = embassyGasDeregister
	EmbassyGasLimitCreateJob         = embassyGasCreateJob
	EmbassyGasLimitAcceptJob         = embassyGasAcceptJob
	EmbassyGasLimitCompleteJob       = embassyGasCompleteJob
)

// EmbassyNodeReader reads a node's registry record, its native balance and
// the current gas price with NO key: eth_call / eth_getBalance /
// eth_gasPrice only. It lets the key-less jobs worker (embassyjobs) show the
// node state and the gas warning without a chain-tq round-trip.
type EmbassyNodeReader struct {
	reg EmbassyRegistryClient // signer is nil: only view calls are made
}

// NewEmbassyNodeReader dials rpcURL. registryAddr may be empty: Node then
// reports ErrRegistryNotConfigured while Balance/GasPrice keep working.
func NewEmbassyNodeReader(rpcURL, registryAddr string) (*EmbassyNodeReader, error) {
	if rpcURL == "" {
		return nil, errors.New("chain: rpc url is required")
	}
	if registryAddr != "" && !common.IsHexAddress(registryAddr) {
		return nil, errors.New("chain: invalid embassy registry contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	r := &EmbassyNodeReader{reg: EmbassyRegistryClient{embassyContract{ec: ec, abi: embassyRegistryABI}}}
	if registryAddr != "" {
		r.reg.addr = common.HexToAddress(registryAddr)
	}
	return r, nil
}

// ErrRegistryNotConfigured: the reader was built without a registry address.
var ErrRegistryNotConfigured = errors.New("chain: embassy registry address not configured")

// Node reads EmbassyRegistry.nodes(node).
func (r *EmbassyNodeReader) Node(ctx context.Context, node common.Address) (EmbassyNode, error) {
	if r.reg.addr == (common.Address{}) {
		return EmbassyNode{}, ErrRegistryNotConfigured
	}
	return r.reg.Node(ctx, node)
}

// Balance is the account's native balance at the latest block, in wei.
func (r *EmbassyNodeReader) Balance(ctx context.Context, account common.Address) (*big.Int, error) {
	b, err := r.reg.ec.BalanceAt(ctx, account, nil)
	if err != nil {
		return nil, fmt.Errorf("chain: balance: %w", redactRPCError(err))
	}
	return b, nil
}

// GasPrice is the node's suggested gas price (the price the signer uses).
func (r *EmbassyNodeReader) GasPrice(ctx context.Context) (*big.Int, error) {
	p, err := r.reg.ec.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("chain: gas price: %w", redactRPCError(err))
	}
	return p, nil
}

// IsInsufficientFunds reports whether err is the RPC's "the sender cannot pay
// gas × price" rejection. The signer surfaces it as a definitive send error
// (nothing was broadcast). Geth says "insufficient funds for gas * price +
// value"; the "insufficient balance" spelling is matched too because the
// exact Monad wording is not verified yet (TODO: confirm on testnet).
func IsInsufficientFunds(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "insufficient funds") || strings.Contains(s, "insufficient balance")
}
