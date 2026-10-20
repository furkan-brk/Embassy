package pathfinder

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/agenttale/shared/pkg/netguard"
)

// loopbackDialer is a transport whose dialer ignores the address it is asked
// for and always reaches srv. It stands in for "the network": whatever the
// engine resolves a name to, the bytes land on srv. Only the guard's own
// checks (URL, redirect, dial-time re-resolution) can stop a request, which is
// exactly what these tests pin down.
func loopbackDialer(srv *httptest.Server) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		},
	}}
}

func serverPort(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

// publicLookup resolves every name to a public address, so the starting URL
// always passes Check and only a redirect can steer the request elsewhere.
func publicLookup(string) ([]net.IP, error) { return []net.IP{net.ParseIP("8.8.8.8")}, nil }

func TestProbe_RefusesRedirectToBlockedAddress(t *testing.T) {
	targets := []string{
		"http://127.0.0.1/internal",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/internal",
		"http://172.16.0.9/internal",
		"http://192.168.1.1/internal",
		"http://[::1]/internal",
	}
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			var reachedTarget atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/internal" || r.URL.Path == "/latest/meta-data/" {
					reachedTarget.Store(true)
					w.WriteHeader(http.StatusOK)
					return
				}
				http.Redirect(w, r, target, http.StatusFound)
			}))
			defer srv.Close()

			eng := New(Config{}, netguard.New(nil).WithLookup(publicLookup))
			eng.http = loopbackDialer(srv)
			start := "http://public.test:" + serverPort(t, srv)

			// The MCP step (shared mcp.Client → guard.DoResponse) is covered
			// in shared/pkg/mcp + netguard; it is not driven here because its
			// client has no injectable dialer and would dial 8.8.8.8 for real.
			if eng.alive(context.Background(), start) {
				t.Fatalf("liveness GET followed a redirect to %s", target)
			}
			if c, ok := eng.probeOpenAPI(context.Background(), "network", "", start); ok {
				t.Fatalf("OpenAPI probe returned a candidate via redirect to %s: %+v", target, c)
			}
			if reachedTarget.Load() {
				t.Fatalf("a request reached the redirect target %s", target)
			}
		})
	}
}

func TestProbe_RefusesDNSRebindingAtDialTime(t *testing.T) {
	// Every path answers 200 with a valid OpenAPI doc, so reaching the server
	// at all would yield a candidate from either step.
	const spec = `{"openapi":"3.0.0","info":{"title":"Internal","version":"1"},
	  "paths":{"/x":{"get":{"operationId":"x"}}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(spec))
	}))
	defer srv.Close()

	start := "http://rebind.test:" + serverPort(t, srv)

	// newEngine returns an engine whose name resolves public on the first
	// lookup (the guard's URL Check) and to loopback on every later one (the
	// dial-time re-resolution), plus the lookup counter.
	newEngine := func() (*Engine, *atomic.Int32) {
		calls := &atomic.Int32{}
		rebind := func(string) ([]net.IP, error) {
			if calls.Add(1) == 1 {
				return []net.IP{net.ParseIP("8.8.8.8")}, nil
			}
			return []net.IP{net.ParseIP("127.0.0.1")}, nil
		}
		eng := New(Config{}, netguard.New(nil).WithLookup(rebind))
		eng.http = loopbackDialer(srv)
		return eng, calls
	}

	eng, calls := newEngine()
	if eng.alive(context.Background(), start) {
		t.Fatal("liveness GET reached a host that rebound to loopback after Check")
	}
	if calls.Load() < 2 {
		t.Fatalf("lookups = %d, want a dial-time re-resolution after Check", calls.Load())
	}

	eng, _ = newEngine()
	if c, ok := eng.probeOpenAPI(context.Background(), "network", "", start); ok {
		t.Fatalf("OpenAPI probe returned a candidate for a rebinding host: %+v", c)
	}
}

func TestProbe_AllowListedLivenessStillWorks(t *testing.T) {
	// Control: the same liveness path succeeds when the range is allow-listed,
	// so the refusals above are the guard, not a broken request.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	eng := New(Config{}, loopbackGuard())
	c, ok := eng.probe(context.Background(), "network", "", srv.URL)
	if !ok || c.Kind != "http" {
		t.Fatalf("probe = %+v, %v; want an http liveness candidate", c, ok)
	}
}
