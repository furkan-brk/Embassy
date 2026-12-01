package chaintq

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// orderWriter records the order of writes and the peak number of writes in
// flight at once.
type orderWriter struct {
	mu       sync.Mutex
	order    []string
	inFlight int
	peak     int
}

func (w *orderWriter) AgreementWrite(_ context.Context, in AgreementWriteInput) (TxResult, error) {
	w.mu.Lock()
	w.inFlight++
	if w.inFlight > w.peak {
		w.peak = w.inFlight
	}
	w.order = append(w.order, in.ReportID)
	w.mu.Unlock()
	time.Sleep(2 * time.Millisecond)
	w.mu.Lock()
	w.inFlight--
	w.mu.Unlock()
	return TxResult{TxHash: "0x" + strings.Repeat("ab", 32)}, nil
}

// F-CHN-02: tasks are sent one at a time, in the order they were queued, even
// when callers enqueue concurrently with recovery running.
func TestAnchorPort_SingleSenderFIFO(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			w := &orderWriter{}
			now := int64(1_000)
			var nowMu sync.Mutex
			port, err := NewAnchorPort(AnchorPortConfig{DB: db, Temporal: w, Now: func() time.Time {
				nowMu.Lock()
				defer nowMu.Unlock()
				now++ // strictly increasing created_at, like a real clock between calls
				return time.UnixMilli(now)
			}})
			require.NoError(t, err)
			defer port.Close()

			aid := "0x" + strings.Repeat("aa", 32)
			const n = 20
			want := make([]string, n)
			ids := make([]string, n)
			for i := 0; i < n; i++ {
				rid := fmt.Sprintf("0x%064x", i+1)
				want[i] = rid
				ids[i], err = port.ConfirmReceipt(ctx, aid, rid)
				require.NoError(t, err)
				if i == n/2 {
					go func() { _ = port.RecoverPending(ctx) }() // must not send in parallel or twice
				}
			}
			require.Eventually(t, func() bool {
				for _, id := range ids {
					st, err := port.TaskStatus(ctx, id)
					if err != nil || st.Status != "confirmed" {
						return false
					}
				}
				return true
			}, 5*time.Second, 10*time.Millisecond)

			w.mu.Lock()
			defer w.mu.Unlock()
			require.Equal(t, 1, w.peak, "more than one chain write in flight")
			require.Equal(t, want, w.order, "writes not in FIFO order or sent twice")
		})
	}
}
