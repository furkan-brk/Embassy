//go:build !windows

package filelock

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Lock locks f with flock(2).
func Lock(f *os.File, mode Mode) error {
	operation := unix.LOCK_SH
	if mode.Exclusive {
		operation = unix.LOCK_EX
	}
	if mode.NonBlocking {
		operation |= unix.LOCK_NB
	}
	err := unix.Flock(int(f.Fd()), operation)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return ErrLocked
	}
	return err
}
