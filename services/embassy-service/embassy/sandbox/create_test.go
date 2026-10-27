package sandbox

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// captureCreate runs Create against a fake engine and returns the container
// create body the engine received.
func captureCreate(t *testing.T, spec Spec) (map[string]any, error) {
	t.Helper()
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/containers/create") {
			body, _ = io.ReadAll(r.Body)
			_, _ = w.Write([]byte(`{"Id":"c1"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	d, err := NewDocker("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Create(context.Background(), spec); err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("create body: %v", err)
	}
	return out, nil
}

func hostConfig(t *testing.T, create map[string]any) map[string]any {
	t.Helper()
	hc, _ := create["HostConfig"].(map[string]any)
	if hc == nil {
		t.Fatal("create body has no HostConfig")
	}
	return hc
}

func TestCreate_RequiresALabelKey(t *testing.T) {
	if _, err := captureCreate(t, Spec{Image: "x", Network: NetworkNone}); err == nil {
		t.Fatal("a container with no label could never be swept, but Create accepted it")
	}
}

func TestCreate_NoNetworkSandbox(t *testing.T) {
	c, err := captureCreate(t, Spec{LabelKey: "agenttale.test", LabelValue: "v", Image: "x", Network: NetworkNone, Runtime: "runsc"})
	if err != nil {
		t.Fatal(err)
	}
	hc := hostConfig(t, c)
	if hc["NetworkMode"] != "none" {
		t.Errorf("NetworkMode = %v, want none", hc["NetworkMode"])
	}
	if _, has := c["NetworkingConfig"]; has {
		t.Error("a no-network sandbox must not ask for any endpoint")
	}
	// The same lock-downs as every sandbox.
	if hc["ReadonlyRootfs"] != true || hc["Privileged"] != false || hc["Runtime"] != "runsc" {
		t.Errorf("hardening lost: %v", hc)
	}
	if _, has := hc["Binds"]; has {
		t.Error("a sandbox must never get a host bind")
	}
	if _, has := hc["Mounts"]; has {
		t.Error("a sandbox must never get a host mount")
	}
	if lbl, _ := c["Labels"].(map[string]any); lbl["agenttale.test"] != "v" {
		t.Errorf("labels = %v", c["Labels"])
	}
}

func TestCreate_LimitsDefaultAndOverride(t *testing.T) {
	c, err := captureCreate(t, Spec{LabelKey: "k", Image: "x", Network: NetworkNone})
	if err != nil {
		t.Fatal(err)
	}
	hc := hostConfig(t, c)
	if hc["Memory"] != float64(sandboxMemoryBytes) || hc["PidsLimit"] != float64(sandboxPidsLimit) || hc["CpuQuota"] != float64(sandboxCPUQuota) {
		t.Errorf("defaults not applied: %v", hc)
	}

	c, err = captureCreate(t, Spec{LabelKey: "k", Image: "x", Network: NetworkNone,
		Limits: Limits{MemoryBytes: 64 << 20, PidsLimit: 32}})
	if err != nil {
		t.Fatal(err)
	}
	hc = hostConfig(t, c)
	if hc["Memory"] != float64(64<<20) || hc["MemorySwap"] != float64(64<<20) || hc["PidsLimit"] != float64(32) {
		t.Errorf("override not applied (swap must equal memory): %v", hc)
	}
	if hc["CpuQuota"] != float64(sandboxCPUQuota) {
		t.Errorf("an unset field must keep its default: %v", hc["CpuQuota"])
	}
}

func TestCreate_HomeExecIsOptOut(t *testing.T) {
	home := func(noExec bool) string {
		c, err := captureCreate(t, Spec{LabelKey: "k", Image: "x", Network: NetworkNone, HomeNoExec: noExec})
		if err != nil {
			t.Fatal(err)
		}
		tmp, _ := hostConfig(t, c)["Tmpfs"].(map[string]any)
		s, _ := tmp[Home].(string)
		return s
	}
	if !strings.Contains(home(false), ",exec,") {
		t.Error("the MCP runner's HOME must stay exec (npx/uvx run what they unpack)")
	}
	if !strings.Contains(home(true), "noexec") {
		t.Error("HomeNoExec must mount HOME noexec")
	}
}

func TestListByLabel_FiltersOnTheRunnersOwnKey(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query().Get("filters")
		_, _ = w.Write([]byte(`[{"Id":"a"},{"Id":"b"}]`))
	}))
	t.Cleanup(srv.Close)
	d, err := NewDocker("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	ids, err := d.ListByLabel(context.Background(), "agenttale.foreign-sandbox")
	if err != nil || len(ids) != 2 {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	if !strings.Contains(query, "agenttale.foreign-sandbox") || strings.Contains(query, "stdio") {
		t.Errorf("filter %q must name only the caller's label", query)
	}
}
