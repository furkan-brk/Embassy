package nodeupgrade

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeRollout struct {
	state         State
	data, license string
	old, target   string
	running       string
	fail          string
	resume, calls int
	onQuiesce     func()
}

func (d *fakeRollout) paused() error {
	if release, err := d.state.Enter(); err != nil {
		return err
	} else {
		release()
		return errors.New("fence unexpectedly open")
	}
}

func (d *fakeRollout) Quiesce(context.Context) error {
	if !errors.Is(d.paused(), ErrPaused) {
		return errors.New("quiesced without fence")
	}
	if d.onQuiesce != nil {
		d.onQuiesce()
	}
	d.running = ""
	return nil
}
func (d *fakeRollout) Backup(_ context.Context, root string) error {
	raw, err := os.ReadFile(d.data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "db.dump"), raw, 0600)
}
func (d *fakeRollout) Restore(_ context.Context, root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "db.dump"))
	if err != nil {
		return err
	}
	return os.WriteFile(d.data, raw, 0600)
}
func (d *fakeRollout) Migrate(_ context.Context, path string) error {
	if path != d.target || d.running != "" {
		return errors.New("unexpected migration target")
	}
	if err := os.WriteFile(d.data, []byte("new schema"), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(d.license, []byte("new rights"), 0600); err != nil {
		return err
	}
	if d.fail == "migration" {
		return errors.New("injected migration failure")
	}
	return nil
}
func (d *fakeRollout) Activate(_ context.Context, path string) error {
	d.running = path
	return nil
}
func (d *fakeRollout) Healthy(_ context.Context, path string) error {
	if path != d.running || !errors.Is(d.paused(), ErrPaused) {
		return errors.New("probed wrong release or open Node")
	}
	if path == d.target && (d.fail == "health" || d.fail == "rollback-health") {
		return errors.New("new release is unhealthy")
	}
	if path == d.old && d.fail == "rollback-health" {
		return errors.New("old release is still unhealthy")
	}
	return nil
}
func (d *fakeRollout) Resume(_ context.Context, path string) error {
	if path != d.running || !errors.Is(d.paused(), ErrPaused) {
		return errors.New("resumed wrong release or open Node")
	}
	d.resume++
	return nil
}

func upgradeFixture(t *testing.T, failure string) (Updater, *fakeRollout) {
	t.Helper()
	state := State{Dir: t.TempDir()}
	other := t.TempDir()
	driver := &fakeRollout{state: state, fail: failure, data: filepath.Join(other, "data"),
		license: filepath.Join(other, "active.license"), old: filepath.Join(other, "4.3.0"),
		target: filepath.Join(other, "4.4.0")}
	driver.running = driver.old
	require.NoError(t, os.WriteFile(driver.data, []byte("old data"), 0600))
	require.NoError(t, os.WriteFile(driver.license, []byte("old rights"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(state.Dir, activeFile), []byte(driver.old+"\n"), 0600))
	return Updater{state, driver.license, driver}, driver
}

func TestUpgradeRestoresReleaseDataAndRightsAndRetainsReceipts(t *testing.T) {
	for _, failure := range []string{"migration", "health"} {
		t.Run(failure, func(t *testing.T) {
			u, driver := upgradeFixture(t, failure)
			send := func() (Receipt, error) {
				driver.calls++
				return Receipt{Reference: "provider-ack", At: time.Now()}, nil
			}
			keys := []string{"finter/campaign/1/2/3", "embassy/report/test-id"}
			for _, key := range keys {
				_, err := u.Dispatch(key, send) // external ACK, local queue still pending at backup
				require.NoError(t, err)
			}
			require.Error(t, u.Run(t.Context(), driver.old, driver.target))
			active, err := u.Active()
			require.NoError(t, err)
			require.Equal(t, driver.old, active)
			require.Equal(t, driver.old, driver.running)
			data, err := os.ReadFile(driver.data)
			require.NoError(t, err)
			require.Equal(t, "old data", string(data))
			rights, err := os.ReadFile(driver.license)
			require.NoError(t, err)
			require.Equal(t, "old rights", string(rights))
			for _, key := range keys {
				got, err := u.Dispatch(key, send)
				require.NoError(t, err)
				require.Equal(t, "provider-ack", got.Reference)
			}
			require.Equal(t, 2, driver.calls)
			require.Equal(t, 1, driver.resume)
		})
	}
}

func TestFailedRollbackHealthRetainsFenceUntilRecovery(t *testing.T) {
	u, d := upgradeFixture(t, "rollback-health")
	require.ErrorContains(t, u.Run(t.Context(), d.old, d.target), "rollback health check")
	_, err := u.Enter()
	require.ErrorIs(t, err, ErrPaused)
	require.FileExists(t, filepath.Join(u.Dir, recoveryFile))
	require.Zero(t, d.resume)
	d.fail = ""
	require.NoError(t, u.Recover())
	release, err := u.Enter()
	require.NoError(t, err)
	release()
	require.Equal(t, d.old, d.running)
	require.Equal(t, 1, d.resume)
}

func TestUpgradeCommitsOnlyAfterHealthyTarget(t *testing.T) {
	u, d := upgradeFixture(t, "")
	require.NoError(t, u.Run(t.Context(), d.old, d.target))
	active, err := u.Active()
	require.NoError(t, err)
	require.Equal(t, d.target, active)
	require.Equal(t, d.target, d.running)
	require.Equal(t, 1, d.resume)
	release, err := u.Enter()
	require.NoError(t, err)
	release()
}

func TestRecoverInterruptionBeforeSnapshotKeepsOriginal(t *testing.T) {
	u, d := upgradeFixture(t, "")
	require.NoError(t, u.pause())
	require.NoError(t, u.Recover())
	active, err := u.Active()
	require.NoError(t, err)
	require.Equal(t, d.old, active)
	require.Equal(t, 1, d.resume)
	require.NoFileExists(t, filepath.Join(u.Dir, "paused"))
}

func TestUpgradeQuiescesLongLivedIngressBeforeDraining(t *testing.T) {
	u, d := upgradeFixture(t, "")
	release, err := u.Enter()
	require.NoError(t, err)
	d.onQuiesce = release
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	require.NoError(t, u.Run(ctx, d.old, d.target))
}
