package foreignrunner

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const testToken = "test-internal-token"

func apiServer(t *testing.T, mode engineMode, opts Options) (*httptest.Server, *fakeEngine) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	f, dc := newFakeEngine(t, mode)
	r := gin.New()
	RegisterRoutes(r, NewAPI(newRunner(dc, opts)), testToken)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, f
}

func post(t *testing.T, srv *httptest.Server, token string, body any) (*http.Response, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/internal/foreign/run", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Internal-Service-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func TestAPI_RequiresTheInternalToken(t *testing.T) {
	srv, f := apiServer(t, modeRunPython, Options{})
	body := map[string]any{"runtime": "python", "wallet": "w", "code": "result='x'"}
	for name, token := range map[string]string{"missing": "", "wrong": "nope"} {
		resp, _ := post(t, srv, token, body)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s token: status %d, want 401", name, resp.StatusCode)
		}
	}
	if creates, _, _ := f.snapshot(); creates != 0 {
		t.Errorf("an unauthenticated call created %d container(s)", creates)
	}
	resp, err := http.Get(srv.URL + "/internal/foreign/manifest")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("manifest without a token: %d, want 401", resp.StatusCode)
	}
}

func TestAPI_RunReturnsTheResult(t *testing.T) {
	srv, _ := apiServer(t, modeRunPython, Options{})
	resp, out := post(t, srv, testToken, map[string]any{"runtime": "python", "wallet": "w", "code": "result = input[::-1]", "input": "abc"})
	if resp.StatusCode != http.StatusOK || out["output"] != "cba" {
		t.Fatalf("status %d body %v", resp.StatusCode, out)
	}
}

func TestAPI_ErrorsMapToStatusCodes(t *testing.T) {
	srv, _ := apiServer(t, modeRunPython, Options{})
	cases := []struct {
		name string
		body any
		want int
	}{
		{"not json", "this is not an object", http.StatusBadRequest},
		{"unknown runtime", map[string]any{"runtime": "ruby", "wallet": "w", "code": "x"}, http.StatusBadRequest},
		{"empty code", map[string]any{"runtime": "python", "wallet": "w", "code": ""}, http.StatusBadRequest},
	}
	for _, tc := range cases {
		resp, out := post(t, srv, testToken, tc.body)
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status %d (%v), want %d", tc.name, resp.StatusCode, out, tc.want)
		}
	}
}

func TestAPI_ABusyRunnerIs429(t *testing.T) {
	srv, f := apiServer(t, modeHang, Options{PerWallet: 1})
	done := make(chan struct{})
	go func() {
		defer close(done)
		post(t, srv, testToken, map[string]any{"runtime": "python", "wallet": "w", "code": "x", "timeout_ms": 1200})
	}()
	waitFor(t, func() bool { c, _, _ := f.snapshot(); return c == 1 })
	resp, _ := post(t, srv, testToken, map[string]any{"runtime": "python", "wallet": "w", "code": "x"})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("status %d, want 429", resp.StatusCode)
	}
	<-done
}

func TestAPI_OversizedBodyIsRefused(t *testing.T) {
	srv, f := apiServer(t, modeRunPython, Options{})
	resp, _ := post(t, srv, testToken, map[string]any{"runtime": "python", "wallet": "w", "code": "x", "input": strings.Repeat("a", 2*MaxStdinBytes)})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status %d, want 400", resp.StatusCode)
	}
	if creates, _, _ := f.snapshot(); creates != 0 {
		t.Errorf("an oversized request still created %d container(s)", creates)
	}
}

func TestAPI_Manifest(t *testing.T) {
	srv, _ := apiServer(t, modeRunPython, Options{})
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
			Max int `json:"timeout_max_ms"`
		} `json:"limits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if len(m.Runtimes) != 1 || m.Runtimes[0] != "python" || m.Limits["python"].Max != 60000 {
		t.Errorf("manifest = %+v", m)
	}
	if _, ok := m.Limits["langflow"]; ok {
		t.Error("the langflow runtime is off, but the manifest advertises it")
	}
}
