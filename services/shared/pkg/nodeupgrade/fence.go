// Package nodeupgrade coordinates local release changes and protects external
// dispatch across rollback of the application database and object stores.
package nodeupgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/filelock"
)

const EnvDir = "NODE_UPGRADE_STATE_DIR"

var (
	ErrPaused    = errors.New("Node update has paused writes and external dispatch")
	ErrUncertain = errors.New("external operation needs receipt reconciliation")
)

// State is the folder that holds the pause marker and the receipts.
type State struct{ Dir string }

// FromEnv returns the state folder of this node; an empty one turns the
// fence off.
func FromEnv() State { return State{Dir: os.Getenv(EnvDir)} }

func (s State) lock(name string, exclusive bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(s.Dir, name), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := filelock.Lock(f, filelock.Mode{Exclusive: exclusive, NonBlocking: true}); err != nil {
		f.Close()
		if errors.Is(err, filelock.ErrLocked) {
			return nil, ErrPaused
		}
		return nil, err
	}
	return f, nil
}

// Enter admits work until its returned release function is called. The
// maintenance marker survives a process crash and keeps restarted services held.
func (s State) Enter() (func(), error) {
	if s.Dir == "" {
		return func() {}, nil
	}
	f, err := s.lock("admission.lock", false)
	if err != nil {
		return nil, err
	}
	release := func() { _ = f.Close() }
	_, err = os.Stat(filepath.Join(s.Dir, "paused"))
	if errors.Is(err, os.ErrNotExist) {
		return release, nil
	}
	release()
	if err == nil {
		return nil, ErrPaused
	}
	return nil, err
}

func (s State) pause() error {
	// The updater lock serializes this write. Already-admitted operations
	// keep their shared leases until drain observes them completing.
	path := filepath.Join(s.Dir, "paused")
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return ErrPaused
		}
		return err
	}
	return atomicfs.WriteFile(path, []byte("maintenance\n"), 0600)
}

func (s State) unpause() error {
	if err := os.Remove(filepath.Join(s.Dir, "paused")); err != nil {
		return err
	}
	return atomicfs.SyncDir(s.Dir)
}

// Receipt is the proof that an outside call was made.
type Receipt struct {
	Reference string    `json:"reference"`
	At        time.Time `json:"at"`
}

// DispatchError is the error of the outside call itself.
type DispatchError struct{ Cause error }

func (e *DispatchError) Error() string { return e.Cause.Error() }
func (e *DispatchError) Unwrap() error { return e.Cause }

// Dispatch reserves a stable business operation outside the restored data.
// A confirmed receipt is returned without another send. An interrupted or
// ambiguous send retains its reservation for reconciliation.
func (s State) Dispatch(key string, send func() (Receipt, error)) (Receipt, error) {
	release, err := s.Enter()
	if err != nil {
		return Receipt{}, err
	}
	defer release()
	if s.Dir == "" {
		receipt, err := send()
		if err != nil {
			return receipt, &DispatchError{err}
		}
		return receipt, nil
	}
	path := s.receiptPath(key)
	claims := filepath.Dir(path)
	if err := os.MkdirAll(claims, 0700); err != nil {
		return Receipt{}, err
	}
	// Make the directory entry durable before admitting a first send.
	if err := atomicfs.SyncDir(s.Dir); err != nil {
		return Receipt{}, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return readReceipt(path)
	}
	if err != nil {
		return Receipt{}, err
	}
	if err := errors.Join(f.Sync(), f.Close(), atomicfs.SyncDir(claims)); err != nil {
		return Receipt{}, err
	}
	receipt, err := send()
	if err != nil {
		// Even a transport error may mean the remote accepted the operation.
		return Receipt{}, errors.Join(ErrUncertain, &DispatchError{err})
	}
	data, err := json.Marshal(receipt)
	if err != nil {
		return Receipt{}, err
	}
	if err := atomicfs.WriteFile(path, data, 0600); err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

// Receipt looks up a prior confirmed operation before making other external calls.
func (s State) Receipt(key string) (Receipt, bool, error) {
	if s.Dir == "" {
		return Receipt{}, false, nil
	}
	r, err := readReceipt(s.receiptPath(key))
	if errors.Is(err, os.ErrNotExist) {
		return Receipt{}, false, nil
	}
	return r, err == nil, err
}

func (s State) receiptPath(key string) string {
	digest := sha256.Sum256([]byte(key))
	return filepath.Join(s.Dir, "receipts", hex.EncodeToString(digest[:]))
}

// Confirm records an externally checked receipt for a pending operation.
// It serializes against dispatch and never creates a new operation.
func (s State) Confirm(key string, receipt Receipt) error {
	if s.Dir == "" || key == "" || receipt.Reference == "" || receipt.At.IsZero() {
		return errors.New("state, operation key, provider reference and confirmation time are required")
	}
	lock, err := s.lock("admission.lock", true)
	if err != nil {
		return err
	}
	defer lock.Close()
	path := s.receiptPath(key)
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() != 0 {
		return errors.New("operation already has a recorded receipt")
	}
	data, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(path, data, 0600)
}

func readReceipt(path string) (Receipt, error) {
	var receipt Receipt
	f, err := os.Open(path)
	if err != nil {
		return receipt, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil {
		return receipt, err
	}
	if len(raw) == 0 {
		return receipt, ErrUncertain
	}
	if len(raw) > 65536 || json.Unmarshal(raw, &receipt) != nil || receipt.At.IsZero() {
		return Receipt{}, ErrUncertain
	}
	return receipt, nil
}
