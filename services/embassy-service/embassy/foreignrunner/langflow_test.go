package foreignrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

const testLangflowImage = "agenttale/lfx-runner:dev"

func langflowRunner(t *testing.T, reply string) (*Runner, *fakeEngine) {
	t.Helper()
	f, dc := newFakeEngine(t, modeCanned)
	f.reply = reply
	return newRunner(dc, Options{Runtime: "runsc", LangflowImage: testLangflowImage}), f
}

func TestLangflow_IsOffUnlessAnImageIsConfigured(t *testing.T) {
	f, dc := newFakeEngine(t, modeCanned)
	r := newRunner(dc, Options{})
	if got := r.Runtimes(); len(got) != 1 || got[0] != RuntimePython {
		t.Fatalf("runtimes = %v, want only python", got)
	}
	_, err := r.Run(context.Background(), RunRequest{Runtime: RuntimeLangflow, Wallet: "w", Code: "x"})
	if !errors.Is(err, ErrBadRequest) {
		t.Fatalf("err = %v, want ErrBadRequest for a runtime that is off", err)
	}
	if creates, _, _ := f.snapshot(); creates != 0 {
		t.Errorf("a refused call created %d container(s)", creates)
	}

	r = newRunner(dc, Options{LangflowImage: "   "})
	if len(r.Runtimes()) != 1 {
		t.Error("a blank image must not enable the runtime")
	}
}

func TestLangflow_ContainerAndStdin(t *testing.T) {
	const code = "class SecretLookingCode: pass  # marker-code-7788"
	r, f := langflowRunner(t, `{"output":"merged text","stdout_tail":"","error":""}`)
	if got := r.Runtimes(); len(got) != 2 || got[1] != RuntimeLangflow {
		t.Fatalf("runtimes = %v", got)
	}

	res, err := r.Run(context.Background(), RunRequest{
		Runtime: RuntimeLangflow, Wallet: "0xabc", NodeID: "n1", Code: code,
		Inputs:  map[string]string{"rag_context": "marker-input-1122"},
		Secrets: map[string]string{"api_key": "sk-marker-secret-9911"},
		Output:  "combined_output",
	})
	if err != nil || res.Error != "" || res.Output != "merged text" {
		t.Fatalf("res=%+v err=%v", res, err)
	}

	_, _, body := f.snapshot()
	var c struct {
		Image      string         `json:"Image"`
		Cmd        []string       `json:"Cmd"`
		Env        []string       `json:"Env"`
		Labels     map[string]any `json:"Labels"`
		HostConfig map[string]any `json:"HostConfig"`
		Networking map[string]any `json:"NetworkingConfig"`
	}
	if err := json.Unmarshal(body, &c); err != nil {
		t.Fatal(err)
	}
	if c.Image != testLangflowImage {
		t.Errorf("image = %q", c.Image)
	}
	// Our fixed script; lfx lives in site-packages, so no -S.
	if len(c.Cmd) != 4 || strings.Join(c.Cmd[:3], " ") != "python -I -c" || c.Cmd[3] != langflowBootstrap {
		t.Errorf("argv must be our fixed bootstrap, got %q", c.Cmd)
	}
	hc := c.HostConfig
	if hc["NetworkMode"] != "none" || c.Networking != nil {
		t.Errorf("the sandbox must have no network at all: %v / %v", hc["NetworkMode"], c.Networking)
	}
	if hc["Memory"] != float64(langflowMemoryBytes) || hc["PidsLimit"] != float64(langflowPidsLimit) || hc["CpuQuota"] != float64(langflowCPUQuota) {
		t.Errorf("limits = %v / %v / %v", hc["Memory"], hc["PidsLimit"], hc["CpuQuota"])
	}
	if hc["Runtime"] != "runsc" || hc["ReadonlyRootfs"] != true || hc["Privileged"] != false {
		t.Errorf("hardening lost: %v", hc)
	}
	if lbl := c.Labels[LabelSandbox]; lbl != RuntimeLangflow {
		t.Errorf("label %s = %v", LabelSandbox, lbl)
	}
	if !contains(c.Env, "DO_NOT_TRACK=true") {
		t.Errorf("telemetry must be off: %v", c.Env)
	}

	// Code, inputs and secrets travel on stdin — never argv, env or labels.
	for _, marker := range []string{"marker-code-7788", "marker-input-1122", "sk-marker-secret-9911"} {
		if strings.Contains(string(body), marker) {
			t.Errorf("%q leaked into the create request", marker)
		}
		if !strings.Contains(string(f.lastStdin()), marker) {
			t.Errorf("%q did not reach the sandbox's stdin", marker)
		}
	}
	var in struct {
		Code    string            `json:"code"`
		Inputs  map[string]string `json:"inputs"`
		Secrets map[string]string `json:"secrets"`
		Output  string            `json:"output"`
	}
	if err := json.Unmarshal(f.lastStdin(), &in); err != nil {
		t.Fatalf("stdin is not the documented line: %v", err)
	}
	if in.Code != code || in.Inputs["rag_context"] != "marker-input-1122" || in.Secrets["api_key"] != "sk-marker-secret-9911" || in.Output != "combined_output" {
		t.Errorf("stdin = %+v", in)
	}
}

// The runner logs what ran, never what it ran on.
func TestLangflow_SecretsAndCodeAreNeverLogged(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	r, _ := langflowRunner(t, `{"output":"x","stdout_tail":"","error":""}`)
	_, err := r.Run(context.Background(), RunRequest{
		Runtime: RuntimeLangflow, Wallet: "0xabc", Code: "marker-code-5566",
		Secrets: map[string]string{"api_key": "sk-marker-secret-3344"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); strings.Contains(out, "marker-code-5566") || strings.Contains(out, "sk-marker-secret-3344") {
		t.Errorf("the log shows wallet data:\n%s", out)
	}
	if !strings.Contains(buf.String(), "runtime=langflow") {
		t.Errorf("the log should say which runtime ran:\n%s", buf.String())
	}
}

func TestLangflow_ValidatesLikeAnyCall(t *testing.T) {
	r, f := langflowRunner(t, `{}`)
	cases := map[string]RunRequest{
		"no wallet":  {Runtime: RuntimeLangflow, Code: "x"},
		"empty code": {Runtime: RuntimeLangflow, Wallet: "w", Code: " "},
		"code big":   {Runtime: RuntimeLangflow, Wallet: "w", Code: strings.Repeat("x", MaxCodeBytes+1)},
	}
	for name, req := range cases {
		if _, err := r.Run(context.Background(), req); !errors.Is(err, ErrBadRequest) {
			t.Errorf("%s: err = %v, want ErrBadRequest", name, err)
		}
	}
	if creates, _, _ := f.snapshot(); creates != 0 {
		t.Errorf("rejected requests created %d container(s)", creates)
	}
}

func TestLangflow_ComponentErrorsAreResults(t *testing.T) {
	r, _ := langflowRunner(t, `{"output":"","stdout_tail":"","error":"ValueError: nope"}`)
	res, err := r.Run(context.Background(), RunRequest{Runtime: RuntimeLangflow, Wallet: "w", Code: "x"})
	if err != nil {
		t.Fatalf("a failing component is a result, not a runner error: %v", err)
	}
	if res.Error != "ValueError: nope" {
		t.Errorf("res = %+v", res)
	}
}

func TestLangflow_PullsItsOwnImage(t *testing.T) {
	var asked []string
	f, dc := newFakeEngine(t, modeCanned)
	f.reply = `{"output":"x","stdout_tail":"","error":""}`
	f.onRequest = func(r *http.Request) { asked = append(asked, r.URL.Path) }
	r := newRunner(dc, Options{LangflowImage: testLangflowImage})
	if _, err := r.Run(context.Background(), RunRequest{Runtime: RuntimeLangflow, Wallet: "w", Code: "x"}); err != nil {
		t.Fatal(err)
	}
	var sawLangflow, sawPython bool
	for _, p := range asked {
		sawLangflow = sawLangflow || strings.Contains(p, "/images/"+testLangflowImage+"/json")
		sawPython = sawPython || strings.Contains(p, "python:3.13-alpine")
	}
	if !sawLangflow || sawPython {
		t.Errorf("image checks = %v: a langflow call must check the langflow image, and only it", asked)
	}
}

func TestValidateLangflowImage(t *testing.T) {
	digest := "ghcr.io/o/agenttale-lfx-runner@sha256:" + strings.Repeat("a", 64)
	cases := []struct {
		image      string
		production bool
		wantErr    bool
	}{
		{"", true, false}, // off is always allowed
		{"", false, false},
		{testLangflowImage, false, false}, // a local tag on a laptop
		{testLangflowImage, true, true},   // a tag in production could be swapped
		{"ghcr.io/o/x:latest", true, true},
		{digest, true, false},
		{"ghcr.io/o/x@sha256:abc", true, true}, // not a full digest
	}
	for _, tc := range cases {
		err := ValidateLangflowImage(tc.image, tc.production)
		if (err != nil) != tc.wantErr {
			t.Errorf("ValidateLangflowImage(%q, prod=%v) err=%v, wantErr=%v", tc.image, tc.production, err, tc.wantErr)
		}
	}
}

func TestAPI_ManifestAdvertisesLangflowOnlyWhenOn(t *testing.T) {
	srv, _ := apiServer(t, modeCanned, Options{LangflowImage: testLangflowImage})
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/internal/foreign/manifest", nil)
	req.Header.Set("X-Internal-Service-Token", testToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var m struct {
		Runtimes []string `json:"runtimes"`
		Limits   map[string]struct {
			Default int `json:"timeout_default_ms"`
			Max     int `json:"timeout_max_ms"`
		} `json:"limits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if len(m.Runtimes) != 2 || m.Runtimes[1] != "langflow" {
		t.Errorf("runtimes = %v", m.Runtimes)
	}
	if m.Limits["langflow"].Default != 60000 || m.Limits["langflow"].Max != 120000 {
		t.Errorf("langflow limits = %+v", m.Limits["langflow"])
	}
}

func TestSandboxUserAndHomeAreSharedWithLangflow(t *testing.T) {
	// The image's own user must match what the runner asks the engine to run as.
	r, f := langflowRunner(t, `{"output":"x","stdout_tail":"","error":""}`)
	if _, err := r.Run(context.Background(), RunRequest{Runtime: RuntimeLangflow, Wallet: "w", Code: "x"}); err != nil {
		t.Fatal(err)
	}
	_, _, body := f.snapshot()
	var c struct {
		User string `json:"User"`
	}
	_ = json.Unmarshal(body, &c)
	if c.User != sandbox.User {
		t.Errorf("user = %q, want %q (the Dockerfile creates uid 10001)", c.User, sandbox.User)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
