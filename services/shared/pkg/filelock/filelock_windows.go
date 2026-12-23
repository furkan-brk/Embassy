//go:build windows

package filelock

import (
	"errors"
	"math"
	"os"

	"golang.org/x/sys/windows"
)

// Lock locks the whole range of f with LockFileEx.
func Lock(f *os.File, mode Mode) error {
	var flags uint32
	if mode.Exclusive {
		flags |= windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	if mode.NonBlocking {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	err := windows.LockFileEx(windows.Handle(f.Fd()), flags, 0,
		math.MaxUint32, math.MaxUint32, new(windows.Overlapped))
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return ErrLocked
	}
	return err
}
