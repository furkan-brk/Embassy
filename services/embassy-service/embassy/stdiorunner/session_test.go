package stdiorunner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// fakeDocker stands in for the Engine API so lifecycle logic can be tested
// without a daemon. It records which containers were asked to be removed,
// which is the property that actually matters: a reaped session must not leak
// a container.
type fakeDocker struct {
	mu      sync.Mutex
	removed []string
}

func (f *fakeDocker) removedIDs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.removed...)
}

func newFakeDockerManager(t *testing.T) (*Manager, *fakeDocker) {
	t.Helper()
	fd := &fakeDocker{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/"):
			parts := strings.Split(strings.TrimSuffix(r.URL.Path, "/"), "/")
			fd.mu.Lock()
			fd.removed = append(fd.removed, parts[len(parts)-1])
			fd.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		}
	}))
	t.Cleanup(srv.Close)

	dc, err := sandbox.NewDocker("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatalf("newDockerClient: %v", err)
	}
	return &Manager{
		docker:      dc,
		idleTimeout: DefaultIdleTimeout,
		maxLifetime: DefaultMaxLifetime,
		sessions:    map[string]*session{},
		starting:    map[string]*sync.WaitGroup{},
		stop:        make(chan struct{}),
	}, fd
}

// track registers a synthetic session with controllable clocks. conn is nil,
// which destroy() tolerates — the point here is the reaping decision, not the
// attach stream.
func (m *Manager) track(toolSetID, containerID string, startedAt, lastUsed time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[toolSetID] = &session{
		toolSetID:   toolSetID,
		containerID: containerID,
		startedAt:   startedAt,
		lastUsed:    lastUsed,
	}
}

func TestReapOnce_RemovesIdleSessionsAndKeepsActiveOnes(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	now := time.Now()

	m.track("idle", "c-idle", now.Add(-20*time.Minute), now.Add(-11*time.Minute))
	m.track("active", "c-active", now.Add(-20*time.Minute), now.Add(-1*time.Minute))

	m.reapOnce(now)

	if got := fd.removedIDs(); len(got) != 1 || got[0] != "c-idle" {
		t.Fatalf("removed = %v, want exactly [c-idle]", got)
	}
	if m.Count() != 1 {
		t.Fatalf("live sessions = %d, want 1 (the active one)", m.Count())
	}
	if _, ok := m.sessions["active"]; !ok {
		t.Fatal("the active session was reaped")
	}
}

// The max-lifetime net exists precisely for the case where activity keeps
// resetting the idle clock forever.
func TestReapOnce_MaxLifetimeKillsAContinuouslyBusySession(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	now := time.Now()
	m.track("busy", "c-busy", now.Add(-3*time.Hour), now) // used this instant

	m.reapOnce(now)

	if got := fd.removedIDs(); len(got) != 1 || got[0] != "c-busy" {
		t.Fatalf("removed = %v, want [c-busy] — max lifetime must override activity", got)
	}
	if m.Count() != 0 {
		t.Fatalf("session survived its max lifetime")
	}
}

func TestTouch_ResetsTheIdleClock(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	now := time.Now()
	m.track("t", "c-t", now.Add(-time.Minute), now.Add(-11*time.Minute))

	m.mu.Lock()
	s := m.sessions["t"]
	m.mu.Unlock()
	s.touch()

	m.reapOnce(time.Now())
	if got := fd.removedIDs(); len(got) != 0 {
		t.Fatalf("removed = %v, want none after touch()", got)
	}
}

func TestDrop_TearsDownAndIsIdempotent(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	m.track("x", "c-x", time.Now(), time.Now())

	if !m.Drop("x") {
		t.Fatal("Drop reported no session for a tracked toolset")
	}
	if m.Drop("x") {
		t.Fatal("second Drop should report false, not re-remove")
	}
	if m.Drop("never-existed") {
		t.Fatal("Drop of an unknown toolset should be false, not an error")
	}
	if got := fd.removedIDs(); len(got) != 1 {
		t.Fatalf("removed = %v, want exactly one removal", got)
	}
}

func TestShutdown_RemovesEverySandbox(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	m.track("a", "c-a", time.Now(), time.Now())
	m.track("b", "c-b", time.Now(), time.Now())

	m.Shutdown()

	if got := fd.removedIDs(); len(got) != 2 {
		t.Fatalf("removed = %v, want both containers torn down on shutdown", got)
	}
	if m.Count() != 0 {
		t.Fatalf("sessions remain after Shutdown: %d", m.Count())
	}
}

// Ensure must reject a disallowed command before any Docker call — the
// fakeDocker records no create, and the error is the typed 400 one.
func TestEnsure_RejectsDisallowedCommandBeforeTouchingDocker(t *testing.T) {
	m, fd := newFakeDockerManager(t)
	_, err := m.Ensure(context.Background(), Spec{ToolSetID: "1", Command: "bash", Args: []string{"-c", "id"}})
	if err == nil {
		t.Fatal("bash was accepted")
	}
	if statusFor(err) != http.StatusBadRequest {
		t.Fatalf("statusFor = %d, want 400", statusFor(err))
	}
	if len(fd.removedIDs()) != 0 || m.Count() != 0 {
		t.Fatal("a rejected spec must not have created or tracked anything")
	}
}

func TestCallTool_WithoutSessionIsARetryableConflict(t *testing.T) {
	m, _ := newFakeDockerManager(t)
	_, err := m.CallTool(context.Background(), "42", "some_tool", nil)
	if err == nil || statusFor(err) != http.StatusConflict {
		t.Fatalf("err = %v (status %d), want ErrNoSession → 409", err, statusFor(err))
	}
}
