package foreignrunner

// integration_test.go runs the real thing: real containers from the pinned
// image, a real hijacked attach stream, and code that tries to get out. Gated
// like stdiorunner's — set the env var or it skips, so `go test ./...` stays
// green on a machine with no daemon:
//
//	DOCKER_INTEGRATION=1 go test ./embassy/foreignrunner/ -run Integration -v
//
// Production uses gVisor (runsc). A laptop engine usually has only runc; the
// test uses runsc when the engine has it and falls back to the engine default,
// so the checks that do not depend on gVisor (no network, caps, limits, rootfs)
// still run for real.

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

func integrationRunner(t *testing.T) *Runner {
	t.Helper()
	if os.Getenv("DOCKER_INTEGRATION") != "1" {
		t.Skip("set DOCKER_INTEGRATION=1 to run real Docker integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	probe, err := sandbox.NewDocker(os.Getenv("DOCKER_HOST"))
	if err != nil {
		t.Skipf("Docker unreachable: %v", err)
	}
	probe.Negotiate(ctx)
	opts := Options{}
	if ok, err := probe.HasRuntime(ctx, "runsc"); err == nil && ok {
		opts.Runtime = "runsc"
	} else {
		t.Log("gVisor (runsc) is not registered here: running on the engine default runtime")
	}
	r, err := New(ctx, os.Getenv("DOCKER_HOST"), opts)
	if err != nil {
		t.Skipf("Docker daemon unreachable: %v", err)
	}
	t.Cleanup(r.Shutdown)
	return r
}

func integrationRun(t *testing.T, r *Runner, code string, timeoutMS int) *RunResult {
	t.Helper()
	// The first call pulls the image.
	ctx, cancel := context.WithTimeout(context.Background(), 11*time.Minute)
	defer cancel()
	res, err := r.Run(ctx, RunRequest{Runtime: RuntimePython, Wallet: "0xintegration", Code: code, Input: "in", TimeoutMS: timeoutMS})
	if err != nil {
		t.Fatalf("runner error: %v", err)
	}
	return res
}

func TestIntegration_RoundTrip(t *testing.T) {
	r := integrationRunner(t)
	res := integrationRun(t, r, "print('side output')\nresult = input + '!' + str(sum(range(10)))", 0)
	if res.Error != "" || res.Output != "in!45" || !strings.Contains(res.StdoutTail, "side output") {
		t.Fatalf("res = %+v", res)
	}
}

func TestIntegration_HasNoNetworkAtAll(t *testing.T) {
	r := integrationRunner(t)
	// A public address and the cloud metadata address: neither may be reachable.
	res := integrationRun(t, r, `
import socket
out = []
for host in ("1.1.1.1", "169.254.169.254"):
    try:
        socket.create_connection((host, 80), 3)
        out.append(host + ":REACHED")
    except OSError as e:
        out.append(host + ":blocked")
result = ",".join(out)
`, 20000)
	if res.Error != "" || res.Output != "1.1.1.1:blocked,169.254.169.254:blocked" {
		t.Fatalf("the sandbox reached the network: %+v", res)
	}
}

func TestIntegration_LockedDownProcess(t *testing.T) {
	r := integrationRunner(t)
	res := integrationRun(t, r, `
import os
facts = {"uid": os.getuid()}
try:
    open("/etc/should-not-exist", "w").write("x"); facts["rootfs"] = "writable"
except OSError:
    facts["rootfs"] = "read-only"
try:
    open("/tmp/ok", "w").write("x"); facts["tmp"] = "writable"
except OSError:
    facts["tmp"] = "read-only"
try:
    os.listdir("/var/run/docker.sock"); facts["docker_sock"] = "present"
except OSError:
    facts["docker_sock"] = "absent"
result = facts
`, 20000)
	want := `{"uid": 10001, "rootfs": "read-only", "tmp": "writable", "docker_sock": "absent"}`
	if res.Error != "" || res.Output != want {
		t.Fatalf("output = %q (error %q), want %q", res.Output, res.Error, want)
	}
}

func TestIntegration_ProcessLimitStopsAThreadBomb(t *testing.T) {
	r := integrationRunner(t)
	res := integrationRun(t, r, `
import threading, time
started = 0
try:
    for _ in range(500):
        threading.Thread(target=time.sleep, args=(8,), daemon=True).start()
        started += 1
    result = "NO LIMIT: " + str(started)
except Exception as e:
    result = "limited"
`, 20000)
	if res.Error != "" || res.Output != "limited" {
		t.Fatalf("the PID cap did not hold: %+v", res)
	}
}

func TestIntegration_MemoryLimitKillsTheSandbox(t *testing.T) {
	r := integrationRunner(t)
	res := integrationRun(t, r, "x = bytearray(900 * 1024 * 1024)\nresult = 'allocated'", 30000)
	if res.Output == "allocated" {
		t.Fatalf("900 MiB was allocated inside a 256 MiB sandbox: %+v", res)
	}
	if res.Error == "" {
		t.Fatalf("expected an error result, got %+v", res)
	}
}

func TestIntegration_InfiniteLoopTimesOut(t *testing.T) {
	r := integrationRunner(t)
	start := time.Now()
	res := integrationRun(t, r, "while True:\n    pass", 1500)
	if !strings.Contains(res.Error, "timed out") {
		t.Fatalf("res = %+v", res)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Fatalf("a 1.5s timeout took %s", took)
	}
}

func TestIntegration_NothingIsLeftBehind(t *testing.T) {
	r := integrationRunner(t)
	integrationRun(t, r, "result = 'a'", 0)
	integrationRun(t, r, "while True:\n    pass", 1000)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// AutoRemove plus the force-remove in exec's defer: give the engine a moment.
	deadline := time.Now().Add(10 * time.Second)
	for {
		ids, err := r.docker.ListByLabel(ctx, LabelSandbox)
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("sandboxes leaked: %v", ids)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
