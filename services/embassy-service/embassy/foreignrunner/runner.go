// Package foreignrunner runs code that came from somewhere else (today: Python
// from an imported workflow or typed into a Legend "python" node) in a
// disposable sandbox container.
//
// One call, one container. The container has no network at all, a read-only
// root filesystem, no host mounts, every capability dropped, and hard memory,
// process and CPU caps; in production it also runs under gVisor. The code
// travels on stdin as data — never as an argument — and the answer comes back
// as one line of JSON on stdout. The container is force-removed when the call
// ends, however it ends.
//
// SECURITY: like stdiorunner, this package holds a Docker socket handle (through
// sandbox, and in deployments only via the docker-socket-proxy). It is linked
// only into cmd/foreignrunner, a binary with no public routes.
package foreignrunner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// LabelSandbox marks every container this runner creates, so a restart can
// sweep the ones a crash orphaned. stdiorunner uses a different key, so
// neither runner can reap the other's sandboxes.
const LabelSandbox = "agenttale.foreign-sandbox"

// RuntimePython is the only runtime so far.
const RuntimePython = "python"

// Limits of one call.
const (
	DefaultTimeout = 10 * time.Second
	MaxTimeout     = 60 * time.Second
	MaxCodeBytes   = 64 << 10
	// MaxStdinBytes bounds the whole request line (code + input + vars).
	MaxStdinBytes = 1 << 20
	// MaxResultBytes bounds the one line the sandbox may answer with.
	MaxResultBytes = 1 << 20

	// Per-container resource caps. Tighter than an MCP server's: this is a
	// short script, not a long-lived process.
	sandboxMemoryBytes = 256 << 20
	sandboxPidsLimit   = 64

	startupTimeout = 30 * time.Second // create + attach + start
	pullTimeout    = 10 * time.Minute
	cleanupTimeout = 20 * time.Second
	acquireWait    = 2 * time.Second
)

var (
	// ErrBadRequest marks a call the caller got wrong (400).
	ErrBadRequest = errors.New("bad request")
	// ErrBusy means the runner or the wallet is at its concurrency limit (429).
	ErrBusy = errors.New("runner busy")
)

// Options configure the runner.
type Options struct {
	// Runtime is the OCI runtime for every sandbox ("runsc" = gVisor). New
	// refuses to start when the engine does not have it. Empty uses the engine
	// default — development only; main.go refuses that in production.
	Runtime string
	// MaxConcurrent bounds containers alive at once (default 8).
	MaxConcurrent int
	// PerWallet bounds one wallet's calls in flight (default 2).
	PerWallet int
}

// RunRequest is one call.
type RunRequest struct {
	Runtime string `json:"runtime"`
	Wallet  string `json:"wallet"`
	// RunKey and NodeID identify the call in the runner's log; they are not
	// passed to the code.
	RunKey string `json:"run_key"`
	NodeID string `json:"node_id"`
	Code   string `json:"code"`
	// Input is the node's text input; Vars are the outputs of earlier nodes.
	Input     string            `json:"input"`
	Vars      map[string]string `json:"vars"`
	TimeoutMS int               `json:"timeout_ms"`
}

// RunResult is the answer to one call. A failure of the user's code is a
// result with Error set — the call itself succeeded.
type RunResult struct {
	Output     string `json:"output"`
	StdoutTail string `json:"stdout_tail,omitempty"`
	Error      string `json:"error,omitempty"`
	DurationMS int64  `json:"duration_ms"`
}

// stdinLine is what the bootstrap script reads.
type stdinLine struct {
	Code  string            `json:"code"`
	Input string            `json:"input"`
	Vars  map[string]string `json:"vars"`
}

// Runner executes calls.
type Runner struct {
	docker *sandbox.Docker
	opts   Options

	sem         chan struct{}
	acquireWait time.Duration

	mu        sync.Mutex
	perWallet map[string]int

	imageMu    sync.Mutex
	imageReady bool
}

// New connects to the container runtime (host "" = the platform default),
// verifies the configured OCI runtime exists, and sweeps sandboxes a previous
// process left behind.
func New(ctx context.Context, dockerHost string, opts Options) (*Runner, error) {
	dc, err := sandbox.NewDocker(dockerHost)
	if err != nil {
		return nil, err
	}
	dc.Negotiate(ctx)
	if opts.Runtime != "" {
		ok, err := dc.HasRuntime(ctx, opts.Runtime)
		if err != nil {
			return nil, fmt.Errorf("check runtime %q: %w", opts.Runtime, err)
		}
		if !ok {
			return nil, fmt.Errorf("container runtime %q is not registered with the engine", opts.Runtime)
		}
	}
	r := newRunner(dc, opts)
	r.sweepOrphans(ctx)
	// Pull the image now, in the background, so the first call does not wait
	// for it. A call that arrives meanwhile shares this pull (ensureImage
	// serialises); a failure here is retried by the first call.
	go func() {
		pullCtx, cancel := context.WithTimeout(context.Background(), pullTimeout)
		defer cancel()
		if err := r.ensureImage(pullCtx); err != nil {
			log.Printf("[foreignrunner] image pre-pull failed (will retry on first use): %v", err)
		}
	}()
	return r, nil
}

func newRunner(dc *sandbox.Docker, opts Options) *Runner {
	if opts.MaxConcurrent <= 0 {
		opts.MaxConcurrent = 8
	}
	if opts.PerWallet <= 0 {
		opts.PerWallet = 2
	}
	return &Runner{
		docker:      dc,
		opts:        opts,
		sem:         make(chan struct{}, opts.MaxConcurrent),
		acquireWait: acquireWait,
		perWallet:   map[string]int{},
	}
}

// InFlight is the number of calls running now.
func (r *Runner) InFlight() int { return len(r.sem) }

// Shutdown removes any sandbox still alive. Calls clean up after themselves;
// this is for a process that is being stopped mid-call.
func (r *Runner) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	r.sweepOrphans(ctx)
}

func (r *Runner) sweepOrphans(ctx context.Context) {
	ids, err := r.docker.ListByLabel(ctx, LabelSandbox)
	if err != nil {
		log.Printf("[foreignrunner] orphan sweep skipped: %v", err)
		return
	}
	for _, id := range ids {
		if err := r.docker.Remove(ctx, id); err != nil {
			log.Printf("[foreignrunner] orphan %s not removed: %v", short(id), err)
			continue
		}
		log.Printf("[foreignrunner] removed orphaned sandbox %s", short(id))
	}
}

func (req *RunRequest) validate() error {
	if req.Runtime != RuntimePython {
		return fmt.Errorf("%w: unsupported runtime %q", ErrBadRequest, req.Runtime)
	}
	if strings.TrimSpace(req.Wallet) == "" {
		return fmt.Errorf("%w: wallet is required", ErrBadRequest)
	}
	if strings.TrimSpace(req.Code) == "" {
		return fmt.Errorf("%w: code is empty", ErrBadRequest)
	}
	if len(req.Code) > MaxCodeBytes {
		return fmt.Errorf("%w: code is larger than %d bytes", ErrBadRequest, MaxCodeBytes)
	}
	if req.TimeoutMS < 0 {
		return fmt.Errorf("%w: timeout_ms is negative", ErrBadRequest)
	}
	return nil
}

func (req *RunRequest) timeout() time.Duration {
	d := time.Duration(req.TimeoutMS) * time.Millisecond
	switch {
	case d <= 0:
		return DefaultTimeout
	case d > MaxTimeout:
		return MaxTimeout
	}
	return d
}

// Run executes one call and always cleans up its container.
func (r *Runner) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	line, err := json.Marshal(stdinLine{Code: req.Code, Input: req.Input, Vars: req.Vars})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadRequest, err)
	}
	if len(line) > MaxStdinBytes {
		return nil, fmt.Errorf("%w: the request is larger than %d bytes", ErrBadRequest, MaxStdinBytes)
	}

	release, err := r.acquire(ctx, req.Wallet)
	if err != nil {
		return nil, err
	}
	defer release()

	started := time.Now()
	res, err := r.exec(ctx, append(line, '\n'), req.timeout())
	if err != nil {
		log.Printf("[foreignrunner] run wallet=%s node=%s failed after %s: %v", short(req.Wallet), req.NodeID, time.Since(started).Round(time.Millisecond), err)
		return nil, err
	}
	res.DurationMS = time.Since(started).Milliseconds()
	// Never the code or the input: both belong to the wallet.
	log.Printf("[foreignrunner] run wallet=%s node=%s run=%s %dms user_error=%t", short(req.Wallet), req.NodeID, req.RunKey, res.DurationMS, res.Error != "")
	return res, nil
}

func (r *Runner) acquire(ctx context.Context, wallet string) (func(), error) {
	r.mu.Lock()
	if n := r.perWallet[wallet]; n >= r.opts.PerWallet {
		r.mu.Unlock()
		return nil, fmt.Errorf("%w: this wallet already has %d runs in flight", ErrBusy, n)
	}
	r.perWallet[wallet]++
	r.mu.Unlock()

	releaseWallet := func() {
		r.mu.Lock()
		if r.perWallet[wallet]--; r.perWallet[wallet] <= 0 {
			delete(r.perWallet, wallet)
		}
		r.mu.Unlock()
	}
	t := time.NewTimer(r.acquireWait)
	defer t.Stop()
	select {
	case r.sem <- struct{}{}:
	case <-t.C:
		releaseWallet()
		return nil, fmt.Errorf("%w: the runner is at its limit of %d runs", ErrBusy, r.opts.MaxConcurrent)
	case <-ctx.Done():
		releaseWallet()
		return nil, ctx.Err()
	}
	return func() {
		<-r.sem
		releaseWallet()
	}, nil
}

// ensureImage pulls the pinned image the first time. The pull runs on the
// Docker host, not in a sandbox.
func (r *Runner) ensureImage(ctx context.Context) error {
	r.imageMu.Lock()
	defer r.imageMu.Unlock()
	if r.imageReady {
		return nil
	}
	pullCtx, cancel := context.WithTimeout(ctx, pullTimeout)
	defer cancel()
	if err := r.docker.EnsureImage(pullCtx, pythonImage); err != nil {
		return err
	}
	r.imageReady = true
	return nil
}

func (r *Runner) forgetImage() {
	r.imageMu.Lock()
	r.imageReady = false
	r.imageMu.Unlock()
}

// exec runs one sandbox. An error return means the runner failed; the user's
// code failing (or timing out) is a result with Error set.
func (r *Runner) exec(ctx context.Context, stdin []byte, timeout time.Duration) (*RunResult, error) {
	if err := r.ensureImage(ctx); err != nil {
		return nil, fmt.Errorf("sandbox image: %w", err)
	}

	setupCtx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()
	id, err := r.docker.Create(setupCtx, sandbox.Spec{
		LabelKey:   LabelSandbox,
		LabelValue: RuntimePython,
		Image:      pythonImage,
		// Our own fixed script; the user's code is on stdin, never in argv.
		Cmd:        []string{"python", "-I", "-S", "-c", pythonBootstrap},
		Env:        []string{"HOME=" + sandbox.Home, "PYTHONDONTWRITEBYTECODE=1", "PYTHONUNBUFFERED=1", "PYTHONHASHSEED=0"},
		Network:    sandbox.NetworkNone,
		Runtime:    r.opts.Runtime,
		Limits:     sandbox.Limits{MemoryBytes: sandboxMemoryBytes, PidsLimit: sandboxPidsLimit},
		HomeNoExec: true,
	})
	if err != nil {
		r.forgetImage() // a pruned image shows up here as a 404; re-check next time
		return nil, fmt.Errorf("create sandbox: %w", err)
	}
	defer func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer rmCancel()
		_ = r.docker.Remove(rmCtx, id)
	}()

	// Attach BEFORE start so no early output is lost.
	conn, err := r.docker.Attach(setupCtx, id)
	if err != nil {
		return nil, fmt.Errorf("attach sandbox: %w", err)
	}
	defer conn.Close()
	if err := r.docker.Start(setupCtx, id); err != nil {
		return nil, fmt.Errorf("start sandbox: %w", err)
	}

	_ = conn.SetDeadline(time.Now().Add(timeout))
	// A caller that goes away must not leave the code running.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if _, err := conn.Write(stdin); err != nil {
		return r.failed(ctx, err, timeout)
	}
	br := bufio.NewReaderSize(io.LimitReader(conn, MaxResultBytes+1), 64<<10)
	line, err := br.ReadBytes('\n')
	if len(line) > MaxResultBytes {
		return &RunResult{Error: fmt.Sprintf("the result is larger than %d bytes", MaxResultBytes)}, nil
	}
	if err != nil {
		return r.failed(ctx, err, timeout)
	}
	var out struct {
		Output     string `json:"output"`
		StdoutTail string `json:"stdout_tail"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(line, &out); err != nil {
		return &RunResult{Error: "the sandbox returned an unreadable result"}, nil
	}
	return &RunResult{Output: out.Output, StdoutTail: out.StdoutTail, Error: out.Error}, nil
}

// failed classifies a broken exchange. Caller cancellation is the runner's
// problem to report; a deadline or a dead sandbox is the code's.
func (r *Runner) failed(ctx context.Context, err error, timeout time.Duration) (*RunResult, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var ne net.Error
	if errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return &RunResult{Error: fmt.Sprintf("timed out after %s", timeout)}, nil
	}
	return &RunResult{Error: "the sandbox ended without a result (it hit a memory or process limit, or was killed)"}, nil
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
