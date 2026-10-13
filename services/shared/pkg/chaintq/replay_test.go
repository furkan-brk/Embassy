package chaintq

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/worker"
)

// Recorded histories of SpendWorkflow / AttestWorkflow (see
// aipipeline-service/cmd/dumphistories). A run in flight at deploy time is
// replayed by the NEW code, so the command sequence must keep matching. Keep old
// files when regenerating; add new ones next to them.
func TestReplay_RecordedHistories(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "histories", "*.json"))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(files), 4, "recorded histories went missing")
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			r := worker.NewWorkflowReplayer()
			r.RegisterWorkflow(SpendWorkflow)
			r.RegisterWorkflow(AttestWorkflow)
			require.NoError(t, r.ReplayWorkflowHistoryFromJSONFile(nil, f))
		})
	}
}
