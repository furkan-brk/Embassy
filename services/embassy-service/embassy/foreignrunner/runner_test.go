package foreignrunner

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

func run(t *testing.T, mode engineMode, opts Options, req RunRequest) (*RunResult, error, *fakeEngine) {
	t.Helper()
	f, dc := newFakeEngine(t, mode)
	r := newRunner(dc, opts)
	if req.Runtime == "" {
		req.Runtime = RuntimePython
	}
	if req.Wallet == "" {
		req.Wallet = "0xabc"
	}
	res, err := r.Run(context.Background(), req)
	return res, err, f
}

func TestPythonImageIsPinnedByDigest(t *testing.T) {
	if !regexp.MustCompile(`@sha256:[0-9a-f]{64}$`).MatchString(pythonImage) {
		t.Fatalf("%q must be pinned by digest: a moved tag could swap the runtime", pythonImage)
	}
}

// The properties that make this a sandbox, read off the container the runner
// actually asks the engine to create.
func TestRun_ContainerIsLockedDown(t *testing.T) {
	const secretCode = "result = 'unique-marker-4711'"
	res, err, f := run(t, modeRunPython, Options{Runtime: "runsc"}, RunRequest{Code: secretCode, Input: "unique-input-9"})
	if err != nil || res.Error != "" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	creates, removed, body := f.snapshot()
	if creates != 1 {
		t.Fatalf("creates = %d, want exactly one container per call", creates)
	}
	// User data travels on stdin — never argv, env or labels.
	if strings.Contains(string(body), "unique-marker-4711") || strings.Contains(string(body), "unique-input-9") {
		t.Fatalf("user code/input leaked into the create request: %s", body)
	}
	var c struct {
		Image      string            `json:"Image"`
		Cmd        []string          `json:"Cmd"`
		User       string            `json:"User"`
		Labels     map[string]string `json:"Labels"`
		HostConfig map[string]any    `json:"HostConfig"`
		Networking map[string]any    `json:"NetworkingConfig"`
	}
	if err := json.Unmarshal(body, &c); err != nil {
		t.Fatal(err)
	}
	if c.Image != pythonImage {
		t.Errorf("image = %q", c.Image)
	}
	if len(c.Cmd) < 5 || strings.Join(c.Cmd[:4], " ") != "python -I -S -c" || c.Cmd[4] != pythonBootstrap {
		t.Errorf("argv must be our fixed bootstrap, got %q", c.Cmd)
	}
	if c.User != sandbox.User {
		t.Errorf("user = %q", c.User)
	}
	if _, ok := c.Labels[LabelSandbox]; !ok {
		t.Errorf("no %s label — a crash could not be swept: %v", LabelSandbox, c.Labels)
	}
	hc := c.HostConfig
	if hc["NetworkMode"] != "none" || c.Networking != nil {
		t.Errorf("the sandbox must have no network at all: %v / %v", hc["NetworkMode"], c.Networking)
	}
	if hc["Runtime"] != "runsc" || hc["ReadonlyRootfs"] != true || hc["Privileged"] != false {
		t.Errorf("hardening lost: %v", hc)
	}
	if hc["Memory"] != float64(256<<20) || hc["PidsLimit"] != float64(64) {
		t.Errorf("limits = %v / %v", hc["Memory"], hc["PidsLimit"])
	}
	if _, ok := hc["Binds"]; ok {
		t.Error("a sandbox must never get a host bind")
	}
	if home, _ := hc["Tmpfs"].(map[string]any)[sandbox.Home].(string); !strings.Contains(home, "noexec") {
		t.Errorf("HOME must be noexec for a script runner: %q", home)
	}
	if len(removed) == 0 {
		t.Error("the container was not removed after the call")
	}
}

func TestRun_PythonRoundTrip(t *testing.T) {
	cases := []struct {
		name, code string
		wantOut    string
		wantTail   string
		wantErr    string // substring; "" = no error
	}{
		{"string result from input and vars", `result = input.upper() + "|" + vars["a"]`, "HELLO|from-a", "", ""},
		{"non-string result is JSON", `result = {"n": 1, "ok": True}`, `{"n": 1, "ok": true}`, "", ""},
		{"no result is empty", `x = 1`, "", "", ""},
		{"print is captured, not the answer", `print("hi"); result = "r"`, "r", "hi\n", ""},
		{"an exception comes back as error", `raise ValueError("boom")`, "", "", "ValueError: boom"},
		{"a syntax error comes back as error", `def (`, "", "", "SyntaxError"},
		{"sys.exit is the code's own problem", `import sys; sys.exit(3)`, "", "", "SystemExit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err, _ := run(t, modeRunPython, Options{}, RunRequest{Code: tc.code, Input: "hello", Vars: map[string]string{"a": "from-a"}})
			if err != nil {
				t.Fatalf("a failing script is a result, not a runner error: %v", err)
			}
			if res.Output != tc.wantOut || res.StdoutTail != tc.wantTail {
				t.Errorf("output=%q tail=%q, want %q / %q", res.Output, res.StdoutTail, tc.wantOut, tc.wantTail)
			}
			if tc.wantErr == "" && res.Error != "" {
				t.Errorf("unexpected error: %s", res.Error)
			}
			if tc.wantErr != "" && !strings.Contains(res.Error, tc.wantErr) {
				t.Errorf("error %q does not contain %q", res.Error, tc.wantErr)
			}
			// The wrapper is ours; the user's traceback must not walk through it.
			if strings.Contains(res.Error, "main()") || strings.Contains(res.Error, "pythonBootstrap") {
				t.Errorf("traceback shows the bootstrap: %s", res.Error)
			}
		})
	}
}

func TestRun_TimeoutIsAnAnswerAndTheSandboxIsRemoved(t *testing.T) {
	start := time.Now()
	res, err, f := run(t, modeHang, Options{}, RunRequest{Code: "while True: pass", TimeoutMS: 300})
	if err != nil {
		t.Fatalf("a runaway script is a result, not a runner error: %v", err)
	}
	if !strings.Contains(res.Error, "timed out") {
		t.Errorf("error = %q", res.Error)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %s: the deadline did not bound the call", time.Since(start))
	}
	if _, removed, _ := f.snapshot(); len(removed) == 0 {
		t.Error("a timed-out sandbox must be force-removed")
	}
}

func TestRun_TimeoutIsClamped(t *testing.T) {
	py := map[int]time.Duration{0: DefaultTimeout, 250: 250 * time.Millisecond, 999999: MaxTimeout}
	for ms, want := range py {
		if got := pythonSpec().timeout(ms); got != want {
			t.Errorf("python timeout(%d) = %s, want %s", ms, got, want)
		}
	}
	// Langflow has a longer clock: a cold start imports pandas and langchain.
	lf := map[int]time.Duration{0: langflowDefaultTimeout, 5000: 5 * time.Second, 999999: langflowMaxTimeout}
	for ms, want := range lf {
		if got := langflowSpec("img").timeout(ms); got != want {
			t.Errorf("langflow timeout(%d) = %s, want %s", ms, got, want)
		}
	}
}

func TestRun_SandboxKilledWithoutAnAnswer(t *testing.T) {
	res, err, _ := run(t, modeDie, Options{}, RunRequest{Code: "x = [0] * 10**10"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Error, "ended without a result") {
		t.Errorf("error = %q", res.Error)
	}
}

func TestRun_OversizedResultIsRefused(t *testing.T) {
	res, err, _ := run(t, modeHuge, Options{}, RunRequest{Code: "result = 'a' * 10**7"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Error, "larger than") || res.Output != "" {
		t.Errorf("res = %+v", res)
	}
}

func TestRun_RejectsBadRequestsBeforeAnyContainer(t *testing.T) {
	cases := map[string]RunRequest{
		"unknown runtime": {Runtime: "ruby", Wallet: "w", Code: "x"},
		"no wallet":       {Runtime: RuntimePython, Code: "x"},
		"empty code":      {Runtime: RuntimePython, Wallet: "w", Code: "  \n"},
		"code too big":    {Runtime: RuntimePython, Wallet: "w", Code: strings.Repeat("x", MaxCodeBytes+1)},
		"negative time":   {Runtime: RuntimePython, Wallet: "w", Code: "x", TimeoutMS: -1},
		"request too big": {Runtime: RuntimePython, Wallet: "w", Code: "x", Input: strings.Repeat("a", MaxStdinBytes)},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			f, dc := newFakeEngine(t, modeRunPython)
			_, err := newRunner(dc, Options{}).Run(context.Background(), req)
			if !errors.Is(err, ErrBadRequest) {
				t.Fatalf("err = %v, want ErrBadRequest", err)
			}
			if creates, _, _ := f.snapshot(); creates != 0 {
				t.Errorf("a rejected request still created %d container(s)", creates)
			}
		})
	}
}

func TestRun_PerWalletLimit(t *testing.T) {
	f, dc := newFakeEngine(t, modeHang)
	r := newRunner(dc, Options{PerWallet: 1, MaxConcurrent: 4})
	first := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		close(first)
		_, _ = r.Run(context.Background(), RunRequest{Runtime: RuntimePython, Wallet: "0xa", Code: "x", TimeoutMS: 1500})
	}()
	<-first
	waitFor(t, func() bool { c, _, _ := f.snapshot(); return c == 1 })

	_, err := r.Run(context.Background(), RunRequest{Runtime: RuntimePython, Wallet: "0xa", Code: "x"})
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("a second run for the same wallet: err = %v, want ErrBusy", err)
	}
	if creates, _, _ := f.snapshot(); creates != 1 {
		t.Errorf("the refused call created a container (creates=%d)", creates)
	}
	wg.Wait()
	// The slot is free again once the first call is done.
	if _, err := r.Run(context.Background(), RunRequest{Runtime: RuntimePython, Wallet: "0xa", Code: "x", TimeoutMS: 100}); errors.Is(err, ErrBusy) {
		t.Fatal("the wallet's slot was never released")
	}
}

func TestRun_GlobalLimit(t *testing.T) {
	_, dc := newFakeEngine(t, modeHang)
	r := newRunner(dc, Options{PerWallet: 5, MaxConcurrent: 1})
	r.acquireWait = 50 * time.Millisecond
	go func() {
		_, _ = r.Run(context.Background(), RunRequest{Runtime: RuntimePython, Wallet: "0xa", Code: "x", TimeoutMS: 1500})
	}()
	waitFor(t, func() bool { return r.InFlight() == 1 })

	_, err := r.Run(context.Background(), RunRequest{Runtime: RuntimePython, Wallet: "0xb", Code: "x"})
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("err = %v, want ErrBusy when the runner is full", err)
	}
	// The refused wallet must not stay counted.
	r.mu.Lock()
	_, stuck := r.perWallet["0xb"]
	r.mu.Unlock()
	if stuck {
		t.Error("a refused call left its wallet counted")
	}
}

func TestRun_CallerCancellationKillsTheSandbox(t *testing.T) {
	f, dc := newFakeEngine(t, modeHang)
	r := newRunner(dc, Options{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := r.Run(ctx, RunRequest{Runtime: RuntimePython, Wallet: "0xa", Code: "x", TimeoutMS: 30000})
		done <- err
	}()
	waitFor(t, func() bool { return r.InFlight() == 1 })
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancellation did not stop the call")
	}
	if _, removed, _ := f.snapshot(); len(removed) == 0 {
		t.Error("the sandbox outlived its caller")
	}
}

func TestNew_RefusesAnEngineWithoutTheRuntime(t *testing.T) {
	f, _ := newFakeEngine(t, modeRunPython)
	f.runtimes = map[string]json.RawMessage{"runc": json.RawMessage(`{}`)}
	if _, err := New(context.Background(), f.host(), Options{Runtime: "runsc"}); err == nil {
		t.Fatal("started without gVisor registered: untrusted code would run on a weaker runtime")
	}
	// An explicit empty runtime is the documented development fallback.
	if _, err := New(context.Background(), f.host(), Options{}); err != nil {
		t.Fatalf("dev fallback: %v", err)
	}
}

func TestNew_SweepsOnlyItsOwnOrphans(t *testing.T) {
	f, _ := newFakeEngine(t, modeRunPython)
	f.listed = []string{"orphan-1", "orphan-2"}
	if _, err := New(context.Background(), f.host(), Options{Runtime: "runsc"}); err != nil {
		t.Fatal(err)
	}
	_, removed, _ := f.snapshot()
	if len(removed) != 2 {
		t.Errorf("removed = %v, want both orphans", removed)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition never became true")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
