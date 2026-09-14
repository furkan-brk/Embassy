package stdiorunner

// session.go owns the container lifecycle: one sandbox container per ToolSet,
// started lazily, handshaked once, reused across calls, and reaped on idle.
//
// Isolation note: sessions are keyed by ToolSet id, never by command or image.
// Two toolsets that happen to run the same server get two containers, so one
// tenant's server process can never observe another's stdio or env.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/mcp"
)

// Lifecycle timings.
const (
	// DefaultIdleTimeout reaps a session that has served no call recently.
	DefaultIdleTimeout = 10 * time.Minute
	// DefaultMaxLifetime force-kills a container regardless of activity — the
	// safety net for the case where idle tracking itself fails to fire.
	DefaultMaxLifetime = 2 * time.Hour
	// sweepInterval is how often the single reaper goroutine checks the set.
	// One ticker for all sessions, not a goroutine per session.
	sweepInterval = 30 * time.Second
	// startupTimeout bounds create+attach+start+initialize+tools/list. `npx -y`
	// downloads the package on first run, so this is generous.
	startupTimeout = 3 * time.Minute
	// callTimeout bounds one tools/call exchange.
	callTimeout = 2 * time.Minute
)

// ErrNoSession is returned when a call targets a toolset with no live session.
var ErrNoSession = errors.New("no live stdio session for this toolset")

// Spec is one toolset's process definition, as handed over by mcpbridge.
type Spec struct {
	ToolSetID string            `json:"toolset_id"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

// session is one live container plus its attached stdio stream.
type session struct {
	toolSetID   string
	containerID string
	conn        *attachConn
	rpc         *stdioConn
	serverName  string
	tools       []mcp.Tool

	startedAt time.Time

	mu       sync.Mutex
	lastUsed time.Time
	closed   bool
}

func (s *session) touch() {
	s.mu.Lock()
	s.lastUsed = time.Now()
	s.mu.Unlock()
}

func (s *session) idleFor(now time.Time) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return now.Sub(s.lastUsed)
}

// Manager tracks every live sandbox session.
type Manager struct {
	docker *dockerClient

	idleTimeout time.Duration
	maxLifetime time.Duration

	mu       sync.Mutex
	sessions map[string]*session
	// starting collapses concurrent warm requests for the same toolset onto
	// one container. Without it, two simultaneous cold calls would each
	// create a container and one would leak.
	starting map[string]*sync.WaitGroup

	stop chan struct{}
	once sync.Once
}

// NewManager builds a manager against the given Docker host ("" = platform
// default). It performs the startup sweep for containers orphaned by a
// previous process before returning.
func NewManager(ctx context.Context, dockerHost string) (*Manager, error) {
	dc, err := newDockerClient(dockerHost)
	if err != nil {
		return nil, err
	}
	m := &Manager{
		docker:      dc,
		idleTimeout: DefaultIdleTimeout,
		maxLifetime: DefaultMaxLifetime,
		sessions:    map[string]*session{},
		starting:    map[string]*sync.WaitGroup{},
		stop:        make(chan struct{}),
	}
	if err := dc.EnsureNetwork(ctx); err != nil {
		return nil, fmt.Errorf("sandbox network: %w", err)
	}
	m.sweepOrphans(ctx)
	go m.reapLoop()
	return m, nil
}

// sweepOrphans force-removes containers left behind by a previous run. They
// are recognisable by the LabelToolSet label — nothing else in the platform
// sets it.
func (m *Manager) sweepOrphans(ctx context.Context) {
	ids, err := m.docker.ListStdioContainers(ctx)
	if err != nil {
		log.Printf("[stdiorunner] orphan sweep skipped: %v", err)
		return
	}
	for _, id := range ids {
		if err := m.docker.RemoveContainer(ctx, id); err != nil {
			log.Printf("[stdiorunner] orphan %s not removed: %v", short(id), err)
			continue
		}
		log.Printf("[stdiorunner] removed orphaned sandbox %s", short(id))
	}
}

// reapLoop is the single sweeper: it enforces both the idle timeout and the
// hard max lifetime for every tracked session.
func (m *Manager) reapLoop() {
	t := time.NewTicker(sweepInterval)
	defer t.Stop()
	for {
		select {
		case <-m.stop:
			return
		case now := <-t.C:
			m.reapOnce(now)
		}
	}
}

func (m *Manager) reapOnce(now time.Time) {
	m.mu.Lock()
	var doomed []*session
	for id, s := range m.sessions {
		reason := ""
		switch {
		case now.Sub(s.startedAt) > m.maxLifetime:
			reason = "max lifetime"
		case s.idleFor(now) > m.idleTimeout:
			reason = "idle"
		}
		if reason != "" {
			delete(m.sessions, id)
			doomed = append(doomed, s)
			log.Printf("[stdiorunner] reaping sandbox for toolset %s (%s)", id, reason)
		}
	}
	m.mu.Unlock()
	for _, s := range doomed {
		m.destroy(s)
	}
}

// Shutdown stops the reaper and force-removes every tracked container. Called
// from the SIGTERM handler so a restart never leaks sandboxes.
func (m *Manager) Shutdown() {
	m.once.Do(func() { close(m.stop) })
	m.mu.Lock()
	all := make([]*session, 0, len(m.sessions))
	for id, s := range m.sessions {
		all = append(all, s)
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	for _, s := range all {
		m.destroy(s)
	}
}

// destroy closes the attach stream and force-removes the container. Best
// effort by design: a container we cannot remove is logged, not retried
// forever — the startup sweep is the backstop.
func (m *Manager) destroy(s *session) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()

	if s.conn != nil {
		_ = s.conn.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := m.docker.RemoveContainer(ctx, s.containerID); err != nil {
		log.Printf("[stdiorunner] remove %s failed: %v", short(s.containerID), err)
	}
}

// Ensure returns the live session for spec.ToolSetID, starting one if needed.
// Idempotent: a second call while a session exists just refreshes its
// activity clock and returns the tool list already on hand.
func (m *Manager) Ensure(ctx context.Context, spec Spec) (*session, error) {
	if spec.ToolSetID == "" {
		return nil, fmt.Errorf("toolset_id is required")
	}
	// The authoritative allowlist check. Everything below it assumes it ran.
	image, err := ValidateSpec(spec.Command, spec.Args, spec.Env)
	if err != nil {
		return nil, err
	}

	for {
		m.mu.Lock()
		if s, ok := m.sessions[spec.ToolSetID]; ok {
			m.mu.Unlock()
			s.touch()
			return s, nil
		}
		if wg, ok := m.starting[spec.ToolSetID]; ok {
			// Someone else is bringing this one up; wait and re-check rather
			// than racing them to a second container.
			m.mu.Unlock()
			done := make(chan struct{})
			go func() { wg.Wait(); close(done) }()
			select {
			case <-done:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		wg := &sync.WaitGroup{}
		wg.Add(1)
		m.starting[spec.ToolSetID] = wg
		m.mu.Unlock()

		s, err := m.start(ctx, spec, image)

		m.mu.Lock()
		delete(m.starting, spec.ToolSetID)
		if err == nil {
			m.sessions[spec.ToolSetID] = s
		}
		m.mu.Unlock()
		wg.Done()
		return s, err
	}
}

// start creates, attaches, starts and handshakes one sandbox. Attach happens
// BEFORE start so no early stdout is lost, and every failure path removes the
// container it created.
func (m *Manager) start(ctx context.Context, spec Spec, image string) (*session, error) {
	ctx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	cmd := append([]string{spec.Command}, spec.Args...)
	id, err := m.docker.CreateContainer(ctx, CreateSpec{
		ToolSetID: spec.ToolSetID,
		Image:     image,
		Cmd:       cmd,
		Env:       buildEnv(spec.Env),
	})
	if err != nil {
		return nil, fmt.Errorf("create sandbox: %w", err)
	}
	cleanup := func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer rmCancel()
		_ = m.docker.RemoveContainer(rmCtx, id)
	}

	conn, err := m.docker.Attach(ctx, id)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("attach sandbox: %w", err)
	}
	if err := m.docker.StartContainer(ctx, id); err != nil {
		_ = conn.Close()
		cleanup()
		return nil, fmt.Errorf("start sandbox: %w", err)
	}

	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	rpc := newStdioConn(conn)
	name, err := rpc.initialize(ctx)
	if err != nil {
		_ = conn.Close()
		cleanup()
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}
	tools, err := rpc.listTools(ctx)
	if err != nil {
		_ = conn.Close()
		cleanup()
		return nil, fmt.Errorf("mcp tools/list: %w", err)
	}
	_ = conn.SetDeadline(time.Time{})

	now := time.Now()
	log.Printf("[stdiorunner] sandbox up for toolset %s (%s, %d tools, container %s)",
		spec.ToolSetID, image, len(tools), short(id))
	return &session{
		toolSetID:   spec.ToolSetID,
		containerID: id,
		conn:        conn,
		rpc:         rpc,
		serverName:  name,
		tools:       tools,
		startedAt:   now,
		lastUsed:    now,
	}, nil
}

// CallTool runs tools/call on an existing session. It never starts one: the
// caller (mcpbridge's executor) always warms the session first, so a missing
// session here means it was reaped mid-flight and the caller should retry.
func (m *Manager) CallTool(ctx context.Context, toolSetID, toolName string, args map[string]any) (*mcp.CallResult, error) {
	m.mu.Lock()
	s, ok := m.sessions[toolSetID]
	m.mu.Unlock()
	if !ok {
		return nil, ErrNoSession
	}
	s.touch()

	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	if dl, ok := ctx.Deadline(); ok {
		_ = s.conn.SetDeadline(dl)
	}
	res, err := s.rpc.callTool(ctx, toolName, args)
	_ = s.conn.SetDeadline(time.Time{})
	if err != nil {
		// A JSON-RPC-level error means the server is alive and answered; a
		// transport error means the pipe is gone and the session is useless.
		var rerr *rpcError
		if errors.As(err, &rerr) {
			s.touch()
			return nil, err
		}
		m.Drop(toolSetID)
		return nil, err
	}
	s.touch()
	return res, nil
}

// Drop force-tears-down the session for one toolset. Used by the internal
// DELETE route (toolset deleted or import cancelled) and by CallTool when the
// stdio pipe breaks. A toolset with no session is not an error.
func (m *Manager) Drop(toolSetID string) bool {
	m.mu.Lock()
	s, ok := m.sessions[toolSetID]
	if ok {
		delete(m.sessions, toolSetID)
	}
	m.mu.Unlock()
	if !ok {
		return false
	}
	m.destroy(s)
	return true
}

// Count reports how many sessions are live (health/diagnostics).
func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sessions)
}

func short(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
