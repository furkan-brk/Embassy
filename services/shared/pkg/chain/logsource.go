// Reads contract logs up to the finalized block.

package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// LogSource is the read-only slice of an RPC node the log listener needs. It
// is an interface so the listener can be tested against a scripted chain.
type LogSource interface {
	// FinalizedBlock is the number of the newest FINALIZED block. The listener
	// never reads past it, which is its whole reorg strategy (ADR §8).
	FinalizedBlock(ctx context.Context) (uint64, error)
	// FilterLogs returns the logs in [from, to] (inclusive) emitted by any of
	// addrs whose topic0 is one of topic0.
	FilterLogs(ctx context.Context, from, to uint64, addrs []common.Address, topic0 []common.Hash) ([]types.Log, error)
}

// RPCLogSource is the LogSource backed by a JSON-RPC endpoint. It holds no key.
type RPCLogSource struct {
	ec *ethclient.Client
}

// NewRPCLogSource dials rpcURL (errors are redacted like the other clients).
func NewRPCLogSource(rpcURL string) (*RPCLogSource, error) {
	if rpcURL == "" {
		return nil, fmt.Errorf("chain: rpc url is required")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &RPCLogSource{ec: ec}, nil
}

// FinalizedBlock asks for the "finalized" block tag (verified live on Monad
// testnet, ADR §12).
func (s *RPCLogSource) FinalizedBlock(ctx context.Context) (uint64, error) {
	h, err := s.ec.HeaderByNumber(ctx, big.NewInt(int64(rpc.FinalizedBlockNumber)))
	if err != nil {
		return 0, fmt.Errorf("chain: finalized header: %w", redactRPCError(err))
	}
	return h.Number.Uint64(), nil
}

// BlockTime returns the timestamp (unix seconds) of block n. The listener
// records it for the last finalized block it processed (chaintq.BlockTimer).
func (s *RPCLogSource) BlockTime(ctx context.Context, n uint64) (uint64, error) {
	h, err := s.ec.HeaderByNumber(ctx, new(big.Int).SetUint64(n))
	if err != nil {
		return 0, fmt.Errorf("chain: header %d: %w", n, redactRPCError(err))
	}
	return h.Time, nil
}

// Receipt returns the transaction's receipt, or (nil, nil) when the node does
// not know the transaction (not mined yet, or dropped).
func (s *RPCLogSource) Receipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	r, err := s.ec.TransactionReceipt(ctx, txHash)
	if errors.Is(err, ethereum.NotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("chain: receipt %s: %w", txHash.Hex(), redactRPCError(err))
	}
	return r, nil
}

// FilterLogs wraps eth_getLogs. Monad testnet caps the range at 100 blocks, so
// callers must window their queries.
func (s *RPCLogSource) FilterLogs(ctx context.Context, from, to uint64, addrs []common.Address, topic0 []common.Hash) ([]types.Log, error) {
	logs, err := s.ec.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from),
		ToBlock:   new(big.Int).SetUint64(to),
		Addresses: addrs,
		Topics:    [][]common.Hash{topic0},
	})
	if err != nil {
		return nil, fmt.Errorf("chain: filter logs [%d,%d]: %w", from, to, redactRPCError(err))
	}
	return logs, nil
}
