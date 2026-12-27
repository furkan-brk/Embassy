// Life of a sandbox session: start, reuse, idle clean-up and orphan
// removal.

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

	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"github.com/agenttale/embassy-service/embassy/sandbox"
	"github.com/agenttale/shared/pkg/mcp"
	"sort"
)

// LabelToolSet marks every container this runner creates, so a restart can
// sweep containers orphaned by a crash. Mirrors discover/docker.go's
// "agenttale.discover" / "agenttale.base-url" label convention. The foreign
// runner uses its own key, so neither reaps the other's sandboxes.
const LabelToolSet = "agenttale.stdio-toolset"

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

// Spec is one toolset's process definition, as handed over by embassy.
type Spec struct {
	ToolSetID string            `json:"toolset_id"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

// Options hardens how sandboxes are created. The zero value is the
// development fallback (engine-default runtime, shared open network); main.go
// refuses that combination in production.
type Options struct {
	// Runtime is the OCI runtime for every sandbox ("runsc" = gVisor). The
	// manager verifies the engine has it registered and fails to start otherwise.
	Runtime string
	// EgressContainer is the name of the egress-proxy container. When set, every
	// sandbox gets its OWN internal network with that proxy attached — the only
	// way off the network — and EgressProxy is exported to it via HTTP(S)_PROXY.
	EgressContainer string
	EgressProxy     string
}

// session is one live container plus its attached stdio stream.
type session struct {
	toolSetID   string
	containerID string
	// networkName is the per-session network to delete on teardown ("" when the
	// legacy shared network is in use).
	networkName string
	// specHash fingerprints command+args+env+image, so Ensure can tell a
	// re-warm of the same spec from a different spec reusing the key.
	specHash   string
	conn       *sandbox.AttachConn
	rpc        *stdioConn
	serverName string
	tools      []mcp.Tool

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
	docker *sandbox.Docker
	opts   Options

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
	return NewManagerWithOptions(ctx, dockerHost, Options{})
}

// NewManagerWithOptions is NewManager with explicit hardening options.
func NewManagerWithOptions(ctx context.Context, dockerHost string, opts Options) (*Manager, error) {
	dc, err := sandbox.NewDocker(dockerHost)
	if err != nil {
		return nil, err
	}
	dc.Negotiate(ctx)
	if opts.Runtime != "" {
		ok, err := dc.HasRuntime(ctx, opts.Runtime)
		if err != nil {
			return nil, fmt.Errorf("checking container runtime %q: %w", opts.Runtime, err)
		}
		if !ok {
			return nil, fmt.Errorf("container runtime %q is not registered with the engine (install gVisor/runsc, or unset STDIO_SANDBOX_RUNTIME for development)", opts.Runtime)
		}
	}
	m := &Manager{
		docker:      dc,
		opts:        opts,
		idleTimeout: DefaultIdleTimeout,
		maxLifetime: DefaultMaxLifetime,
		sessions:    map[string]*session{},
		starting:    map[string]*sync.WaitGroup{},
		stop:        make(chan struct{}),
	}
	if opts.EgressContainer == "" {
		// Development fallback: one shared network with open egress.
		if err := dc.EnsureNetwork(ctx); err != nil {
			return nil, fmt.Errorf("sandbox network: %w", err)
		}
	}
	m.sweepOrphans(ctx)
	go m.reapLoop()
	return m, nil
}

// sweepOrphans force-removes containers left behind by a previous run. They
// are recognisable by the LabelToolSet label — nothing else in the platform
// sets it.
func (m *Manager) sweepOrphans(ctx context.Context) {
	ids, err := m.docker.ListByLabel(ctx, LabelToolSet)
	if err != nil {
		log.Printf("[stdiorunner] orphan sweep skipped: %v", err)
		return
	}
	for _, id := range ids {
		if err := m.docker.Remove(ctx, id); err != nil {
			log.Printf("[stdiorunner] orphan %s not removed: %v", short(id), err)
			continue
		}
		log.Printf("[stdiorunner] removed orphaned sandbox %s", short(id))
	}
	if nets, err := m.docker.ListSandboxNetworks(ctx); err == nil {
		for _, n := range nets {
			if err := m.docker.RemoveNetwork(ctx, n, m.opts.EgressContainer); err != nil {
				log.Printf("[stdiorunner] orphan network %s not removed: %v", n, err)
			}
		}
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
	if err := m.docker.Remove(ctx, s.containerID); err != nil {
		log.Printf("[stdiorunner] remove %s failed: %v", short(s.containerID), err)
	}
	m.dropNetwork(ctx, s.networkName)
}

// dropNetwork deletes a per-session network (no-op for ""). Best effort: the
// startup sweep removes anything left behind.
func (m *Manager) dropNetwork(ctx context.Context, name string) {
	if name == "" {
		return
	}
	if err := m.docker.RemoveNetwork(ctx, name, m.opts.EgressContainer); err != nil {
		log.Printf("[stdiorunner] remove network %s failed: %v", name, err)
	}
}

// specFingerprint is a stable hash of everything that determines what runs.
// It is only ever compared, never logged: env carries secrets.
func specFingerprint(image string, spec Spec) string {
	h := sha256.New()
	h.Write([]byte(image + "\x00" + spec.Command))
	for _, a := range spec.Args {
		h.Write([]byte("\x00a:" + a))
	}
	keys := make([]string, 0, len(spec.Env))
	for k := range spec.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte("\x00e:" + k + "=" + spec.Env[k]))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func newNetworkName() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "agenttale-stdio-" + hex.EncodeToString(b[:])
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

	hash := specFingerprint(image, spec)

	for {
		m.mu.Lock()
		if s, ok := m.sessions[spec.ToolSetID]; ok {
			if s.specHash == hash {
				m.mu.Unlock()
				s.touch()
				return s, nil
			}
			// Same key, different spec (another wallet's import, an edited
			// toolset…): never hand back a sandbox started from another spec.
			delete(m.sessions, spec.ToolSetID)
			m.mu.Unlock()
			m.destroy(s)
			continue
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
		if err == nil {
			s.specHash = hash
		}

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
	// Pull (digest-pinned) on first use, under its own, longer deadline: a cold
	// pull is far slower than the MCP handshake startupTimeout is sized for.
	pullCtx, pullCancel := context.WithTimeout(ctx, 10*time.Minute)
	pullErr := m.docker.EnsureImage(pullCtx, image)
	pullCancel()
	if pullErr != nil {
		return nil, fmt.Errorf("sandbox image %s: %w", image, pullErr)
	}

	ctx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	network := sandbox.SandboxNetwork
	netName := ""
	if m.opts.EgressContainer != "" {
		// One internal network per sandbox: no route to the platform, to other
		// sandboxes, or to the internet except through the egress proxy.
		netName = newNetworkName()
		if err := m.docker.CreateNetwork(ctx, netName, true); err != nil {
			return nil, fmt.Errorf("create sandbox network: %w", err)
		}
		network = netName
		if err := m.docker.ConnectNetwork(ctx, netName, m.opts.EgressContainer); err != nil {
			m.dropNetwork(context.Background(), netName)
			return nil, fmt.Errorf("attach egress proxy: %w", err)
		}
	}

	cmd := append([]string{spec.Command}, spec.Args...)
	id, err := m.docker.Create(ctx, sandbox.Spec{
		LabelKey:   LabelToolSet,
		LabelValue: spec.ToolSetID,
		Image:      image,
		Cmd:        cmd,
		Env:        buildEnv(spec.Env, m.opts.EgressProxy),
		Network:    network,
		Runtime:    m.opts.Runtime,
	})
	if err != nil {
		m.dropNetwork(context.Background(), netName)
		return nil, fmt.Errorf("create sandbox: %w", err)
	}
	cleanup := func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer rmCancel()
		_ = m.docker.Remove(rmCtx, id)
		m.dropNetwork(rmCtx, netName)
	}

	conn, err := m.docker.Attach(ctx, id)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("attach sandbox: %w", err)
	}
	if err := m.docker.Start(ctx, id); err != nil {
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
		networkName: netName,
		conn:        conn,
		rpc:         rpc,
		serverName:  name,
		tools:       tools,
		startedAt:   now,
		lastUsed:    now,
	}, nil
}

// CallTool runs tools/call on an existing session. It never starts one: the
// caller (embassy's executor) always warms the session first, so a missing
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
