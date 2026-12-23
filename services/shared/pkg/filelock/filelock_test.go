package filelock

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSharedHoldersExcludeAnExclusiveOneUntilClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.lock")
	open := func() *os.File {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
		require.NoError(t, err)
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	exclusive := Mode{Exclusive: true, NonBlocking: true}
	shared := Mode{NonBlocking: true}

	first, second, writer := open(), open(), open()
	require.NoError(t, Lock(first, shared))
	require.NoError(t, Lock(second, shared))
	require.ErrorIs(t, Lock(writer, exclusive), ErrLocked)

	require.NoError(t, first.Close())
	require.ErrorIs(t, Lock(writer, exclusive), ErrLocked)
	require.NoError(t, second.Close())
	require.NoError(t, Lock(writer, exclusive))
	require.ErrorIs(t, Lock(open(), shared), ErrLocked)
}
