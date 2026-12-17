package chaintq

import (
	"context"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
	"sync/atomic"
	"testing"
	"time"
)

type journalTestWriter struct {
	signs   atomic.Int32
	replays atomic.Int32
}

func (w *journalTestWriter) JournalRotation(_ context.Context, _ [32]byte, _ bool, persist func(*types.Transaction) error) error {
	w.signs.Add(1)
	return persist(types.NewTx(&types.LegacyTx{Nonce: 27}))
}
func (w *journalTestWriter) ReplayRotation(_ context.Context, tx *types.Transaction) error {
	if tx.Nonce() == 27 {
		w.replays.Add(1)
	}
	return nil
}
func TestRotationRestartReusesJournaledTransaction(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			w := new(journalTestWriter)
			cfg := AnchorPortConfig{DB: db, Rotation: func() (RotationWriter, error) { return w, nil }}
			port, err := NewAnchorPort(cfg)
			require.NoError(t, err)
			key := [32]byte{1}
			id, err := port.SubmitRotation(ctx, 2, key, true)
			require.NoError(t, err)
			require.Eventually(t, func() bool { task, _ := port.TaskStatus(ctx, id); return task.Status == "sent" && task.TxHash != "" }, 3*time.Second, 10*time.Millisecond)
			port.Close()
			again, err := NewAnchorPort(cfg)
			require.NoError(t, err)
			defer again.Close()
			require.NoError(t, again.RecoverPending(ctx))
			retry, err := again.SubmitRotation(ctx, 2, key, true)
			require.NoError(t, err)
			require.Equal(t, id, retry)
			require.EqualValues(t, 1, w.signs.Load())
			require.EqualValues(t, 1, w.replays.Load())
		})
	}
}
