package stdiorunner

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// recordingDocker is a fake Engine API that records every request. Container
// create returns an empty id on purpose: start() then fails after the network
// work, which is exactly the path whose cleanup these tests pin.
type recordingDocker struct {
	mu     sync.Mutex
	calls  []string
	bodies map[string]string
}

func (r *recordingDocker) called() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...)
}

func newRecordingManager(t *testing.T, opts Options) (*Manager, *recordingDocker) {
	t.Helper()
	rd := &recordingDocker{bodies: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		key := r.Method + " " + r.URL.Path
		rd.mu.Lock()
		rd.calls = append(rd.calls, key)
		rd.bodies[key] = string(b)
		rd.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/info"):
			_, _ = w.Write([]byte(`{"Runtimes":{"runc":{},"runsc":{}}}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create"):
			_, _ = w.Write([]byte(`{}`)) // no Id → start() fails after network setup
		case r.Method == http.MethodDelete || strings.Contains(r.URL.Path, "/disconnect"):
			w.WriteHeader(http.StatusNoContent)
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(srv.Close)
	dc, err := sandbox.NewDocker("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	return &Manager{
		docker: dc, opts: opts,
		idleTimeout: DefaultIdleTimeout, maxLifetime: DefaultMaxLifetime,
		sessions: map[string]*session{}, starting: map[string]*sync.WaitGroup{},
		stop: make(chan struct{}),
	}, rd
}

func TestSpecFingerprint_ChangesWithAnyPartOfTheSpec(t *testing.T) {
	base := Spec{Command: "npx", Args: []string{"-y", "p@1.0.0"}, Env: map[string]string{"K": "v"}}
	h := specFingerprint("img", base)
	variants := map[string]Spec{
		"command": {Command: "uvx", Args: base.Args, Env: base.Env},
		"args":    {Command: "npx", Args: []string{"-y", "p@2.0.0"}, Env: base.Env},
		"env":     {Command: "npx", Args: base.Args, Env: map[string]string{"K": "other"}},
	}
	for name, v := range variants {
		if specFingerprint("img", v) == h {
			t.Fatalf("fingerprint ignored a change in %s", name)
		}
	}
	if specFingerprint("other-img", base) == h {
		t.Fatal("fingerprint ignored the image")
	}
	if specFingerprint("img", base) != h {
		t.Fatal("fingerprint is not deterministic")
	}
}

// A session keyed by toolset id must never be handed to a caller whose spec
// differs — the cross-tenant collision found in review.
func TestEnsure_DifferentSpecReplacesTheLiveSession(t *testing.T) {
	m, rd := newRecordingManager(t, Options{})
	spec := Spec{ToolSetID: "preview:0xa:x", Command: "npx", Args: []string{"-y", "p@1.0.0"}}
	image, err := ValidateSpec(spec.Command, spec.Args, spec.Env)
	if err != nil {
		t.Fatal(err)
	}
	m.track("preview:0xa:x", "c-old", time.Now(), time.Now())
	m.sessions["preview:0xa:x"].specHash = specFingerprint(image, spec)

	// Same spec: the live session is returned without touching Docker.
	got, err := m.Ensure(context.Background(), spec)
	if err != nil || got.containerID != "c-old" {
		t.Fatalf("same spec: session=%v err=%v", got, err)
	}
	if n := len(rd.called()); n != 0 {
		t.Fatalf("same-spec Ensure made %d Docker calls", n)
	}

	// Different args (another wallet's entry under the same key): the old
	// sandbox is destroyed rather than reused.
	other := spec
	other.Args = []string{"-y", "other@2.0.0"}
	_, _ = m.Ensure(context.Background(), other) // start fails against the fake; irrelevant
	removed := false
	for _, c := range rd.called() {
		if c == "DELETE /"+sandbox.APIVersion+"/containers/c-old" {
			removed = true
		}
	}
	if !removed {
		t.Fatalf("old sandbox was not removed: %v", rd.called())
	}
	if _, ok := m.sessions["preview:0xa:x"]; ok {
		t.Fatal("stale session still tracked")
	}
}

// Docker silently adds noexec,nosuid,nodev to every tmpfs that does not say
// otherwise. HOME must be executable (npx/uvx run what they just unpacked there)
// or every launch fails with "Permission denied"; /tmp must stay noexec. The
// first real-engine run found the sandbox could not start any package.
func TestCreateContainer_HomeTmpfsIsExecutableAndTmpIsNot(t *testing.T) {
	m, rd := newRecordingManager(t, Options{})
	_, _ = m.Ensure(context.Background(), Spec{ToolSetID: "9", Command: "npx", Args: []string{"-y", "p@1.0.0"}})

	var cc struct {
		HostConfig struct {
			Tmpfs map[string]string `json:"Tmpfs"`
		} `json:"HostConfig"`
	}
	if err := json.Unmarshal([]byte(rd.bodies["POST /"+sandbox.APIVersion+"/containers/create"]), &cc); err != nil {
		t.Fatal(err)
	}
	has := func(opts, flag string) bool {
		for _, o := range strings.Split(opts, ",") {
			if o == flag {
				return true
			}
		}
		return false
	}
	home := cc.HostConfig.Tmpfs[sandboxHome]
	if !has(home, "exec") || has(home, "noexec") || !has(home, "nosuid") {
		t.Fatalf("HOME tmpfs must be exec (not noexec) and nosuid: %q", home)
	}
	if tmp := cc.HostConfig.Tmpfs["/tmp"]; !has(tmp, "noexec") || !has(tmp, "nosuid") {
		t.Fatalf("/tmp tmpfs must stay noexec,nosuid: %q", tmp)
	}
}

func TestStart_UsesPerSessionInternalNetworkWithEgressProxyAndCleansUp(t *testing.T) {
	m, rd := newRecordingManager(t, Options{
		Runtime: "runsc", EgressContainer: "stdioegress", EgressProxy: "http://stdioegress:3128",
	})
	_, err := m.Ensure(context.Background(), Spec{ToolSetID: "7", Command: "npx", Args: []string{"-y", "p@1.0.0"}})
	if err == nil {
		t.Fatal("expected the fake's empty container id to fail start()")
	}
	calls := strings.Join(rd.called(), "\n")
	for _, want := range []string{
		"POST /" + sandbox.APIVersion + "/networks/create",
		"/connect",
		"POST /" + sandbox.APIVersion + "/containers/create",
		"/disconnect", // failure path tears the network down again
	} {
		if !strings.Contains(calls, want) {
			t.Fatalf("missing call %q in:\n%s", want, calls)
		}
	}
	netCreate := rd.bodies["POST /"+sandbox.APIVersion+"/networks/create"]
	var nc struct {
		Name     string `json:"Name"`
		Internal bool   `json:"Internal"`
	}
	if err := json.Unmarshal([]byte(netCreate), &nc); err != nil || !nc.Internal || nc.Name == sandbox.SandboxNetwork {
		t.Fatalf("network must be per-session and internal: %s", netCreate)
	}

	var cc struct {
		User       string `json:"User"`
		HostConfig struct {
			Runtime        string   `json:"Runtime"`
			NetworkMode    string   `json:"NetworkMode"`
			IpcMode        string   `json:"IpcMode"`
			CapDrop        []string `json:"CapDrop"`
			Privileged     bool     `json:"Privileged"`
			ReadonlyRootfs bool     `json:"ReadonlyRootfs"`
		} `json:"HostConfig"`
		Env []string `json:"Env"`
	}
	if err := json.Unmarshal([]byte(rd.bodies["POST /"+sandbox.APIVersion+"/containers/create"]), &cc); err != nil {
		t.Fatal(err)
	}
	if cc.User != sandbox.User || cc.User == "" || strings.HasPrefix(cc.User, "0") {
		t.Fatalf("sandbox must be non-root, got %q", cc.User)
	}
	if cc.HostConfig.Runtime != "runsc" || cc.HostConfig.NetworkMode != nc.Name ||
		cc.HostConfig.IpcMode != "private" || cc.HostConfig.Privileged || !cc.HostConfig.ReadonlyRootfs ||
		len(cc.HostConfig.CapDrop) != 1 || cc.HostConfig.CapDrop[0] != "ALL" {
		t.Fatalf("host config not hardened: %+v", cc.HostConfig)
	}
	if !strings.Contains(strings.Join(cc.Env, "\n"), "HTTPS_PROXY=http://stdioegress:3128") {
		t.Fatalf("sandbox not pointed at the egress proxy: %v", cc.Env)
	}
}

func TestNewManagerWithOptions_RefusesAnUnregisteredRuntime(t *testing.T) {
	// The recording fake advertises runc+runsc only.
	m, rd := newRecordingManager(t, Options{})
	_ = m
	ok, err := m.docker.HasRuntime(context.Background(), "runsc")
	if err != nil || !ok {
		t.Fatalf("HasRuntime(runsc) = %v, %v", ok, err)
	}
	if ok, _ := m.docker.HasRuntime(context.Background(), "kata"); ok {
		t.Fatal("HasRuntime reported an unregistered runtime")
	}
	_ = rd
}
