package embassyjobs

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Recorded histories of the job workflows (written by the simulation with
// EMBASSY_DUMP_HISTORIES=1). A run in flight at deploy time is replayed by
// the NEW code, so the command sequence must keep matching. Keep old files
// when regenerating; add new ones next to them.
func TestReplay_RecordedHistories(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "histories", "*.json"))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(files), 8, "recorded histories went missing")
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			require.NoError(t, replayer().ReplayWorkflowHistoryFromJSONFile(quietLogger(), f))
		})
	}
}
