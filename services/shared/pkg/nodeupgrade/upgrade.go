// Upgrades a node: pause, back up, migrate, check, and roll back on
// failure.

package nodeupgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
)

// Driver binds site-specific topology and storage to the upgrade transaction.
// Activate starts a release in probe mode with mutation/queue workers stopped.
// Resume starts normal service. The shared fence remains held during both.
type Driver interface {
	Quiesce(context.Context) error
	Backup(context.Context, string) error
	Restore(context.Context, string) error
	Migrate(context.Context, string) error
	Activate(context.Context, string) error
	Healthy(context.Context, string) error
	Resume(context.Context, string) error
}

// Updater moves a node from one release to another.
type Updater struct {
	State
	LicenseFile string
	Driver      Driver
}

type checkpoint struct {
	Previous string            `json:"previous"`
	Backup   string            `json:"backup"`
	Hashes   map[string]string `json:"hashes"`
}

const activeFile = "active-release"
const recoveryFile = "recovery.json"

// Active returns the release that is running.
func (u Updater) Active() (string, error) {
	raw, err := os.ReadFile(filepath.Join(u.Dir, activeFile))
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(string(raw))
	if !filepath.IsAbs(path) {
		return "", errors.New("active release must identify an absolute directory")
	}
	return path, nil
}

// Run upgrades from previous to target, and goes back when a step fails.
func (u Updater) Run(ctx context.Context, previous, target string) error {
	if u.Dir == "" || u.LicenseFile == "" || u.Driver == nil || previous == target ||
		!filepath.IsAbs(previous) || !filepath.IsAbs(target) {
		return errors.New("upgrade needs local state, license, driver and distinct releases")
	}
	lock, err := u.lock("update.lock", true)
	if err != nil {
		return err
	}
	defer lock.Close()
	active, err := u.Active()
	if err != nil || active != previous {
		return errors.New("active release changed before upgrade")
	}
	if err := u.pause(); err != nil {
		return err
	}
	if err := u.Driver.Quiesce(ctx); err != nil {
		return fmt.Errorf("quiesce failed; Node remains paused: %w", err)
	}
	if err := u.drain(ctx); err != nil {
		return err
	}
	cp, err := u.snapshot(ctx, previous)
	if err != nil {
		return errors.Join(fmt.Errorf("backup: %w", err), u.resumeOriginal(ctx, previous))
	}
	for _, step := range []struct {
		name string
		run  func(context.Context, string) error
	}{
		{"migration", u.Driver.Migrate},
		{"probe activation", u.Driver.Activate},
		{"health check", u.Driver.Healthy},
		{"resume", u.Driver.Resume},
	} {
		if err := step.run(ctx, target); err != nil {
			return errors.Join(fmt.Errorf("%s failed: %w", step.name, err), u.rollback(cp))
		}
	}
	if err := atomicfs.WriteFile(filepath.Join(u.Dir, activeFile), []byte(target+"\n"), 0600); err != nil {
		return errors.Join(err, u.rollback(cp))
	}
	return u.finish()
}

func (u Updater) resumeOriginal(ctx context.Context, previous string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()
	if err := u.Driver.Activate(ctx, previous); err != nil {
		return err
	}
	if err := u.Driver.Healthy(ctx, previous); err != nil {
		return err
	}
	if err := u.Driver.Resume(ctx, previous); err != nil {
		return err
	}
	return u.unpause()
}

func (u Updater) snapshot(ctx context.Context, previous string) (checkpoint, error) {
	root, err := os.MkdirTemp(u.Dir, "backup-")
	if err != nil {
		return checkpoint{}, err
	}
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0700); err != nil {
		return checkpoint{}, err
	}
	if err := u.Driver.Backup(ctx, dataDir); err != nil {
		return checkpoint{}, err
	}
	license, err := os.ReadFile(u.LicenseFile)
	if err != nil {
		return checkpoint{}, err
	}
	if err := atomicfs.WriteFile(filepath.Join(root, "node.license"), license, 0600); err != nil {
		return checkpoint{}, err
	}
	hashes, err := snapshotHashes(root)
	if err != nil {
		return checkpoint{}, err
	}
	if len(hashes) < 2 {
		return checkpoint{}, errors.New("backup command produced no data")
	}
	cp := checkpoint{Previous: previous, Backup: root, Hashes: hashes}
	encoded, err := json.Marshal(cp)
	if err != nil {
		return checkpoint{}, err
	}
	return cp, atomicfs.WriteFile(filepath.Join(u.Dir, recoveryFile), encoded, 0600)
}

// Recover resumes rollback following an interrupted upgrade. The state
// directory is local operator-owned data, outside the restored snapshots.
func (u Updater) Recover() error {
	lock, err := u.lock("update.lock", true)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err := os.Stat(filepath.Join(u.Dir, "paused")); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(u.Dir, recoveryFile))
	if errors.Is(err, os.ErrNotExist) {
		// Mutating steps cannot begin until the checkpoint is durable.
		active, err := u.Active()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := u.Driver.Quiesce(ctx); err != nil {
			return err
		}
		if err := u.drain(ctx); err != nil {
			return err
		}
		return u.resumeOriginal(ctx, active)
	}
	if err != nil {
		return err
	}
	var cp checkpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		return err
	}
	return u.rollback(cp)
}

func (u Updater) rollback(cp checkpoint) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := u.Driver.Quiesce(ctx); err != nil {
		return fmt.Errorf("rollback quiesce: %w", err)
	}
	if err := u.drain(ctx); err != nil {
		return err
	}
	got, err := snapshotHashes(cp.Backup)
	if err != nil || !sameHashes(got, cp.Hashes) {
		return fmt.Errorf("rollback backup did not verify: %v", err)
	}
	if err := u.Driver.Restore(ctx, filepath.Join(cp.Backup, "data")); err != nil {
		return fmt.Errorf("rollback data restore: %w", err)
	}
	license, err := os.ReadFile(filepath.Join(cp.Backup, "node.license"))
	if err != nil {
		return err
	}
	if err := atomicfs.WriteFile(u.LicenseFile, license, 0600); err != nil {
		return fmt.Errorf("rollback license restore: %w", err)
	}
	if err := u.Driver.Activate(ctx, cp.Previous); err != nil {
		return fmt.Errorf("rollback release: %w", err)
	}
	if err := u.Driver.Healthy(ctx, cp.Previous); err != nil {
		return fmt.Errorf("rollback health check: %w", err)
	}
	if err := atomicfs.WriteFile(filepath.Join(u.Dir, activeFile), []byte(cp.Previous+"\n"), 0600); err != nil {
		return err
	}
	if err := u.Driver.Resume(ctx, cp.Previous); err != nil {
		return err
	}
	return u.finish()
}

func (u Updater) finish() error {
	// Reopen only after verification and while the upgrade lock is held. A
	// leftover recovery note without a pause marker cannot trigger rollback.
	if err := u.unpause(); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(u.Dir, recoveryFile)); err != nil {
		return err
	}
	return atomicfs.SyncDir(u.Dir)
}

func (s State) drain(ctx context.Context) error {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		f, err := s.lock("admission.lock", true)
		if err == nil {
			return f.Close()
		}
		if !errors.Is(err, ErrPaused) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func snapshotHashes(root string) (map[string]string, error) {
	hashes := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return atomicfs.SyncDir(path)
		}
		if !info.Type().IsRegular() {
			return fmt.Errorf("backup contains non-regular file: %s", path)
		}
		mode := os.O_RDONLY
		if runtime.GOOS == "windows" {
			mode = os.O_RDWR // Windows only syncs handles opened for writing.
		}
		f, err := os.OpenFile(path, mode, 0)
		if err != nil {
			return err
		}
		hash := sha256.New()
		count, err := io.Copy(hash, f)
		if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("empty backup file: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		hashes[rel] = hex.EncodeToString(hash.Sum(nil))
		return nil
	})
	return hashes, err
}

func sameHashes(a, b map[string]string) bool {
	if len(a) != len(b) || len(b) < 2 {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
