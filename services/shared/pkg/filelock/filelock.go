// Package filelock takes advisory whole-file locks shared between processes.
// A lock belongs to the open file and is released when that file is closed.
package filelock

import "errors"

// ErrLocked reports that a non-blocking request met a conflicting lock.
var ErrLocked = errors.New("filelock: file is locked")

// Mode selects how a lock is taken.
type Mode struct {
	// Exclusive admits a single holder; otherwise holders share the lock.
	Exclusive bool
	// NonBlocking returns ErrLocked instead of waiting for the holder.
	NonBlocking bool
}
