package stdiorunner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The pinned v1.43 made every call fail on Docker Engine 29 ("client version
// 1.43 is too old", minimum 1.44) the first time the runner met a current
// engine. These pin the negotiation that replaced it.
func TestPickAPIVersion(t *testing.T) {
	cases := []struct {
		name, max, min, want string
	}{
		{"current engine (Docker 29: 1.44..1.52)", "1.52", "1.44", "v1.44"},
		{"old engine tops out at 1.43 (Docker 24)", "1.43", "1.24", "v1.43"},
		{"a future engine that raises its minimum", "1.60", "1.50", "v1.50"},
		{"engine that does not report a range", "", "", "v1.44"},
		{"garbage bounds are ignored", "latest", "n/a", "v1.44"},
	}
	for _, tc := range cases {
		if got := pickAPIVersion("v1.44", tc.max, tc.min); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func fakeEngine(t *testing.T, versionBody string, versionStatus int) *dockerClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/version" {
			w.WriteHeader(versionStatus)
			_, _ = w.Write([]byte(versionBody))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	d, err := newDockerClient("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNegotiate_FollowsTheEnginesRange(t *testing.T) {
	d := fakeEngine(t, `{"ApiVersion":"1.43","MinAPIVersion":"1.24"}`, http.StatusOK)
	d.negotiate(context.Background())
	if got := d.urlFor("/containers/json"); !strings.Contains(got, "/v1.43/containers/json") {
		t.Fatalf("old engine: %s", got)
	}

	d = fakeEngine(t, `{"ApiVersion":"1.52","MinAPIVersion":"1.44"}`, http.StatusOK)
	d.negotiate(context.Background())
	if got := d.urlFor("/containers/json"); !strings.Contains(got, "/v1.44/containers/json") {
		t.Fatalf("Docker 29: %s", got)
	}
	// The raw attach path must use the same version as everything else.
	if d.version() != "v1.44" {
		t.Fatalf("version() = %s", d.version())
	}
}

func TestNegotiate_NeverFailsTheCaller(t *testing.T) {
	// A socket proxy that blocks /version, or garbage back: keep the preferred
	// version rather than refusing to start.
	for name, d := range map[string]*dockerClient{
		"blocked": fakeEngine(t, `forbidden`, http.StatusForbidden),
		"garbage": fakeEngine(t, `<html>`, http.StatusOK),
	} {
		d.negotiate(context.Background())
		if d.version() != dockerAPIVersion {
			t.Errorf("%s: version %s, want the default %s", name, d.version(), dockerAPIVersion)
		}
	}
}
