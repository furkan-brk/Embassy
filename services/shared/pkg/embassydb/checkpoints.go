// The last block the listener finished.

package embassydb

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// ChainCheckpoints implements embassyports.IChainCheckpoints over the
// embassy_chain_checkpoint table (F-CHN-04, F-CHN-05).
type ChainCheckpoints struct {
	db  *gorm.DB
	Now func() time.Time
}

var _ embassyports.IChainCheckpoints = (*ChainCheckpoints)(nil)

// NewChainCheckpoints wraps db (must have embassydb migrations applied).
func NewChainCheckpoints(db *gorm.DB) *ChainCheckpoints {
	return &ChainCheckpoints{db: db}
}

func (c *ChainCheckpoints) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func validateChainID(chainID uint64) error {
	if chainID == 0 || chainID > math.MaxInt64 {
		return fmt.Errorf("embassydb: invalid chain id %d", chainID)
	}
	return nil
}

// LastFinalized returns the last finalized block recorded for chainID (0 when none).
func (c *ChainCheckpoints) LastFinalized(ctx context.Context, chainID uint64) (uint64, error) {
	if c == nil || c.db == nil {
		return 0, errors.New("embassydb: checkpoints db is nil")
	}
	if err := validateChainID(chainID); err != nil {
		return 0, err
	}
	var row struct {
		LastFinalizedBlock int64 `gorm:"column:last_finalized_block"`
	}
	res := c.db.WithContext(ctx).Raw(
		`SELECT last_finalized_block FROM embassy_chain_checkpoint WHERE chain_id = ?`,
		int64(chainID),
	).Scan(&row)
	if res.Error != nil {
		return 0, fmt.Errorf("embassydb: read checkpoint: %w", res.Error)
	}
	if res.RowsAffected == 0 || row.LastFinalizedBlock < 0 {
		return 0, nil
	}
	return uint64(row.LastFinalizedBlock), nil
}

// Advance monotonically advances the finalized block checkpoint for chainID.
// Older or equal block numbers are ignored.
func (c *ChainCheckpoints) Advance(ctx context.Context, chainID, block uint64) error {
	if c == nil || c.db == nil {
		return errors.New("embassydb: checkpoints db is nil")
	}
	if err := validateChainID(chainID); err != nil {
		return err
	}
	if block > math.MaxInt64 {
		return fmt.Errorf("embassydb: block %d out of range", block)
	}
	err := c.db.WithContext(ctx).Exec(`
		INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT (chain_id) DO UPDATE SET
			last_finalized_block = excluded.last_finalized_block,
			updated_at = excluded.updated_at
		WHERE embassy_chain_checkpoint.last_finalized_block < excluded.last_finalized_block`,
		int64(chainID), int64(block), c.now().UTC().UnixMilli(),
	).Error
	if err != nil {
		return fmt.Errorf("embassydb: advance checkpoint: %w", err)
	}
	return nil
}
