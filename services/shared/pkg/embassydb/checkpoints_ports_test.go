package embassydb

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestChainCheckpoints_PortsContract(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		var cp embassyports.IChainCheckpoints = NewChainCheckpoints(db)

		// Empty checkpoint reads as 0.
		got, err := cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(0), got)

		// Invalid chainID=0 is rejected.
		_, err = cp.LastFinalized(ctx, 0)
		require.Error(t, err)
		require.Error(t, cp.Advance(ctx, 0, 10))

		// Advance forward and verify monotonic guard ignores older/equal blocks.
		require.NoError(t, cp.Advance(ctx, 10143, 100))
		got, err = cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(100), got)

		require.NoError(t, cp.Advance(ctx, 10143, 50))
		got, err = cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(100), got)

		require.NoError(t, cp.Advance(ctx, 10143, 100))
		got, err = cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(100), got)

		require.NoError(t, cp.Advance(ctx, 10143, 250))
		got, err = cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(250), got)

		// Multi-chain isolation.
		require.NoError(t, cp.Advance(ctx, 31337, 42))
		gotOther, err := cp.LastFinalized(ctx, 31337)
		require.NoError(t, err)
		require.Equal(t, uint64(42), gotOther)

		gotMonad, err := cp.LastFinalized(ctx, 10143)
		require.NoError(t, err)
		require.Equal(t, uint64(250), gotMonad)
	})
}
