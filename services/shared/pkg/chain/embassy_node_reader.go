// Reads the Registry without a key: nodes, roles, balance and gas price.

package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rpc"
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
	EmbassyGasLimitProposeLink       = embassyGasProposeLink
	EmbassyGasLimitAcceptLink        = embassyGasAcceptLink
	EmbassyGasLimitCounterLink       = embassyGasCounterLink
	EmbassyGasLimitAcceptCounter     = embassyGasAcceptCounter
	EmbassyGasLimitRejectLink        = embassyGasRejectLink
	EmbassyGasLimitRevokeLink        = embassyGasRevokeLink
	EmbassyGasLimitSetGrant          = embassyGasSetGrant
	EmbassyGasLimitRejectJob         = embassyGasRejectJob
	EmbassyGasLimitCancelJob         = embassyGasCancelJob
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

// NodeFinalized returns the node record at the finalized head.
func (r *EmbassyNodeReader) NodeFinalized(ctx context.Context, node common.Address) (EmbassyNode, error) {
	values, err := r.callFinalized(ctx, "nodes", node)
	if err != nil {
		return EmbassyNode{}, err
	}
	return decodeEmbassyNode(values)
}

// Balance is the account's native balance at the latest block, in wei.
func (r *EmbassyNodeReader) Balance(ctx context.Context, account common.Address) (*big.Int, error) {
	b, err := r.reg.ec.BalanceAt(ctx, account, nil)
	if err != nil {
		return nil, fmt.Errorf("chain: balance: %w", redactRPCError(err))
	}
	return b, nil
}

// BlockNumber is the RPC's latest block (health probe, F-GW-06).
func (r *EmbassyNodeReader) BlockNumber(ctx context.Context) (uint64, error) {
	n, err := r.reg.ec.BlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("chain: block number: %w", redactRPCError(err))
	}
	return n, nil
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

// finalizedTag is the block tag the role reads use: only state that can no
// longer be reorged decides who an owner or officer is (K-10).
var finalizedTag = big.NewInt(int64(rpc.FinalizedBlockNumber))

// callFinalized runs a registry view at the finalized block.
func (r *EmbassyNodeReader) callFinalized(ctx context.Context, method string, args ...interface{}) ([]interface{}, error) {
	if r.reg.addr == (common.Address{}) {
		return nil, ErrRegistryNotConfigured
	}
	data, err := r.reg.abi.Pack(method, args...)
	if err != nil {
		return nil, fmt.Errorf("chain: pack %s: %w", method, err)
	}
	res, err := r.reg.ec.CallContract(ctx, ethereum.CallMsg{To: &r.reg.addr, Data: data}, finalizedTag)
	if err != nil {
		return nil, fmt.Errorf("chain: %s at finalized: %w", method, redactRPCError(err))
	}
	return r.reg.abi.Unpack(method, res)
}

// OwnerOfFinalized is EmbassyRegistry.ownerOf(node) at the finalized block
// (zero address = no owner bound).
func (r *EmbassyNodeReader) OwnerOfFinalized(ctx context.Context, node common.Address) (common.Address, error) {
	vals, err := r.callFinalized(ctx, "ownerOf", node)
	if err != nil {
		return common.Address{}, err
	}
	a, ok := vals[0].(common.Address)
	if !ok {
		return common.Address{}, fmt.Errorf("chain: ownerOf: unexpected output type %T", vals[0])
	}
	return a, nil
}

// IsOfficerFinalized is EmbassyRegistry.isOfficer(node, account) at the finalized block.
func (r *EmbassyNodeReader) IsOfficerFinalized(ctx context.Context, node, account common.Address) (bool, error) {
	vals, err := r.callFinalized(ctx, "isOfficer", node, account)
	if err != nil {
		return false, err
	}
	b, ok := vals[0].(bool)
	if !ok {
		return false, fmt.Errorf("chain: isOfficer: unexpected output type %T", vals[0])
	}
	return b, nil
}

// FrozenFinalized is EmbassyRegistry.frozen(node) at the finalized block.
func (r *EmbassyNodeReader) FrozenFinalized(ctx context.Context, node common.Address) (bool, error) {
	vals, err := r.callFinalized(ctx, "frozen", node)
	if err != nil {
		return false, err
	}
	b, ok := vals[0].(bool)
	if !ok {
		return false, fmt.Errorf("chain: frozen: unexpected output type %T", vals[0])
	}
	return b, nil
}

// OwnerNonce is EmbassyRegistry.ownerNonce(node) at the LATEST block: the
// nonce the next owner signature must carry (it is consumed by the next
// register / setOfficer / freezeNode of that node).
func (r *EmbassyNodeReader) OwnerNonce(ctx context.Context, node common.Address) (*big.Int, error) {
	if r.reg.addr == (common.Address{}) {
		return nil, ErrRegistryNotConfigured
	}
	return r.reg.OwnerNonce(ctx, node)
}

// RegistryAddress is the registry this reader reads (zero if not configured).
func (r *EmbassyNodeReader) RegistryAddress() common.Address { return r.reg.addr }
