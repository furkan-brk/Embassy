// Follows the chain and hands over each finalized event once.

package chaintq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Listener window and cadence. Monad testnet rejects eth_getLogs ranges above
// 100 blocks (ADR §12), so a catch-up after downtime walks in windows of this
// size.
const (
	LogWindow         = 100
	DefaultPollEvery  = 2 * time.Second
	maxBackoff        = 30 * time.Second
	initialBackoff    = 500 * time.Millisecond
	retentionBlocks   = 1_000_000 // ChainEventSeen rows older than this are pruned
	pruneEveryBatches = 500
)

// LogHandler receives one finalized, address-checked log. It is called AT LEAST
// once: a crash between the handler returning and the listener recording the
// log replays it, so handlers must be idempotent (start-with-REJECT_DUPLICATE,
// signal-by-deterministic-ID). Returning an error stops the listener's
// progress at that log and retries it with backoff — a log is never skipped.
type LogHandler func(ctx context.Context, l types.Log) error

// ListenerConfig describes one listener.
type ListenerConfig struct {
	// Name keys the checkpoint row; one name per listener.
	Name string
	// Addresses are the ONLY contracts logs are accepted from (the filter AND a
	// per-log check — anyone can emit a log with our topics from their own contract).
	Addresses []common.Address
	// Topics are the topic0 values to subscribe to; Handler is called for each.
	Topics []common.Hash
	// StartBlock seeds the checkpoint on the first run (typically the contract's
	// deploy block). Ignored once a checkpoint exists.
	StartBlock uint64
	PollEvery  time.Duration
	Handler    LogHandler
	// ChainID + Checkpoints, when both set, mirror finalized block progress
	// monotonically into embassyports.IChainCheckpoints (embassy_chain_checkpoint).
	ChainID     uint64
	Checkpoints embassyports.IChainCheckpoints
}

// Listener turns finalized contract logs into handler calls, exactly once as
// far as the handler can tell (at-least-once delivery + a persisted seen-set):
//
//   - reads only FINALIZED blocks, so there is no reorg handling to get wrong;
//   - a persistent checkpoint, so a restart resumes and replays any downtime;
//   - a (listener, tx, logIndex) seen-set, so the replay after a crash between
//     handler and checkpoint does not double-process.
type Listener struct {
	cfg ListenerConfig
	src chain.LogSource
	db  *gorm.DB

	batches int
}

// NewListener validates cfg. db must have ChainCheckpoint and ChainEventSeen migrated.
func NewListener(db *gorm.DB, src chain.LogSource, cfg ListenerConfig) (*Listener, error) {
	switch {
	case db == nil || src == nil:
		return nil, errors.New("chaintq: listener needs a db and a log source")
	case cfg.Name == "":
		return nil, errors.New("chaintq: listener needs a name")
	case len(cfg.Addresses) == 0 || len(cfg.Topics) == 0:
		return nil, errors.New("chaintq: listener needs at least one contract address and one topic")
	case cfg.Handler == nil:
		return nil, errors.New("chaintq: listener needs a handler")
	}
	if cfg.PollEvery <= 0 {
		cfg.PollEvery = DefaultPollEvery
	}
	return &Listener{cfg: cfg, src: src, db: db}, nil
}

// Run polls until ctx is cancelled. RPC and handler errors never end it: they
// are logged and retried with capped exponential backoff, and because the
// checkpoint only advances after a window is fully handled, nothing is skipped.
func (l *Listener) Run(ctx context.Context) error {
	backoff := initialBackoff
	for {
		advanced, err := l.Step(ctx)
		wait := l.cfg.PollEvery
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil:
			log.Printf("[chain-listener %s] step failed (retrying in %s): %v", l.cfg.Name, backoff, err)
			wait = backoff
			if backoff *= 2; backoff > maxBackoff {
				backoff = maxBackoff
			}
		case advanced:
			backoff = initialBackoff
			wait = 0 // more finalized blocks may already be waiting: keep catching up
		default:
			backoff = initialBackoff
		}
		if wait > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
	}
}

// Step processes at most one window. It reports whether the checkpoint moved.
func (l *Listener) Step(ctx context.Context) (bool, error) {
	next, err := l.nextBlock()
	if err != nil {
		return false, err
	}
	finalized, err := l.src.FinalizedBlock(ctx)
	if err != nil {
		return false, err
	}
	if next > finalized {
		return false, nil
	}
	to := next + LogWindow - 1
	if to > finalized {
		to = finalized
	}
	logs, err := l.src.FilterLogs(ctx, next, to, l.cfg.Addresses, l.cfg.Topics)
	if err != nil {
		return false, err
	}
	sort.SliceStable(logs, func(i, j int) bool {
		if logs[i].BlockNumber != logs[j].BlockNumber {
			return logs[i].BlockNumber < logs[j].BlockNumber
		}
		return logs[i].Index < logs[j].Index
	})
	for _, lg := range logs {
		if err := l.deliver(ctx, lg, next, to); err != nil {
			return false, err
		}
	}
	if err := l.saveCheckpoint(to + 1); err != nil {
		return false, err
	}
	if l.cfg.Checkpoints != nil && l.cfg.ChainID != 0 {
		if err := l.cfg.Checkpoints.Advance(ctx, l.cfg.ChainID, to); err != nil {
			return false, fmt.Errorf("advance chain checkpoint: %w", err)
		}
		l.recordBlockTime(ctx, to)
	}
	if l.batches++; l.batches%pruneEveryBatches == 0 {
		l.prune(to)
	}
	return true, nil
}

// BlockTimer is an optional LogSource extension: the timestamp of a block.
// With it the listener stores the finalized block time next to the
// checkpoint (embassy_chain_checkpoint.finalized_block_time), which is the
// clock agreement expiry is judged on (F-FED-08/09).
type BlockTimer interface {
	BlockTime(ctx context.Context, n uint64) (uint64, error)
}

// recordBlockTime is best effort: a failed header read leaves the previous
// time, and the next window retries.
func (l *Listener) recordBlockTime(ctx context.Context, block uint64) {
	bt, ok := l.src.(BlockTimer)
	if !ok {
		return
	}
	ts, err := bt.BlockTime(ctx, block)
	if err != nil {
		log.Printf("[chain-listener %s] block time of %d: %v", l.cfg.Name, block, err)
		return
	}
	if err := l.db.WithContext(ctx).Exec(`UPDATE embassy_chain_checkpoint SET finalized_block_time = ?
		WHERE chain_id = ? AND finalized_block_time < ?`, int64(ts), int64(l.cfg.ChainID), int64(ts)).Error; err != nil {
		log.Printf("[chain-listener %s] store block time: %v", l.cfg.Name, err)
	}
}

// deliver hands one log to the handler unless it is foreign, removed, outside
// the window, or already seen.
func (l *Listener) deliver(ctx context.Context, lg types.Log, from, to uint64) error {
	if lg.Removed || lg.BlockNumber < from || lg.BlockNumber > to || !l.ownAddress(lg.Address) {
		return nil
	}
	seen, err := l.alreadySeen(lg)
	if err != nil || seen {
		return err
	}
	if err := l.cfg.Handler(ctx, lg); err != nil {
		return fmt.Errorf("handler for tx %s log %d: %w", lg.TxHash.Hex(), lg.Index, err)
	}
	return l.markSeen(lg)
}

func (l *Listener) ownAddress(a common.Address) bool {
	for _, x := range l.cfg.Addresses {
		if x == a {
			return true
		}
	}
	return false
}

// LastProcessed is the last fully handled block (checkpoint − 1; 0 before
// the first window). EventBus.Checkpoint can use it for GetCheckpoint.
func (l *Listener) LastProcessed(_ context.Context) (uint64, error) {
	next, err := l.nextBlock()
	if err != nil || next == 0 {
		return 0, err
	}
	return next - 1, nil
}

func (l *Listener) nextBlock() (uint64, error) {
	var cp models.ChainCheckpoint
	err := l.db.Where("name = ?", l.cfg.Name).Take(&cp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return l.cfg.StartBlock, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read checkpoint: %w", err)
	}
	return cp.NextBlock, nil
}

func (l *Listener) saveCheckpoint(next uint64) error {
	cp := models.ChainCheckpoint{Name: l.cfg.Name, NextBlock: next}
	err := l.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"next_block", "updated_at"}),
	}).Create(&cp).Error
	if err != nil {
		return fmt.Errorf("save checkpoint: %w", err)
	}
	return nil
}

func (l *Listener) alreadySeen(lg types.Log) (bool, error) {
	var n int64
	err := l.db.Model(&models.ChainEventSeen{}).
		Where("listener = ? AND tx_hash = ? AND log_index = ?", l.cfg.Name, lg.TxHash.Hex(), lg.Index).
		Count(&n).Error
	if err != nil {
		return false, fmt.Errorf("read seen-set: %w", err)
	}
	return n > 0, nil
}

func (l *Listener) markSeen(lg types.Log) error {
	row := models.ChainEventSeen{Listener: l.cfg.Name, TxHash: lg.TxHash.Hex(), LogIndex: lg.Index, BlockNumber: lg.BlockNumber}
	if err := l.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return fmt.Errorf("record seen log: %w", err)
	}
	return nil
}

// prune drops seen-set rows far behind the cursor; the checkpoint already
// guarantees they are never re-read, the seen-set only covers the crash window.
func (l *Listener) prune(head uint64) {
	if head <= retentionBlocks {
		return
	}
	l.db.Where("listener = ? AND block_number < ?", l.cfg.Name, head-retentionBlocks).Delete(&models.ChainEventSeen{})
}
