package netguard

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCheck_BlocksPrivateAndBadSchemes(t *testing.T) {
	g := New(nil)
	blocked := []string{
		"http://127.0.0.1/x",
		"http://localhost/x",       // resolves to loopback
		"http://10.1.2.3/x",        // 10.0.0.0/8
		"http://192.168.1.1/x",     // 192.168.0.0/16
		"http://169.254.169.254/x", // link-local metadata endpoint
		"ftp://example.com/x",      // bad scheme
		"http:///nohost",           // empty host
	}
	for _, u := range blocked {
		if err := g.Check(u); err == nil {
			t.Errorf("Check(%q) = nil, want blocked", u)
		}
	}
}

func TestCheck_AllowsPublicLiteralIP(t *testing.T) {
	g := New(nil)
	if err := g.Check("https://8.8.8.8/health"); err != nil {
		t.Errorf("Check(public IP) = %v, want allowed", err)
	}
}

func TestCheck_AllowlistRepermitsPrivate(t *testing.T) {
	g := New([]string{"10.0.0.0/8"})
	if err := g.Check("http://10.1.2.3/x"); err != nil {
		t.Errorf("allow-listed private range should pass, got %v", err)
	}
	// A range outside the allow-list is still blocked.
	if err := g.Check("http://192.168.0.5/x"); err == nil {
		t.Error("non-allow-listed private range should still be blocked")
	}
}

func TestFetch_RejectsPrivateRedirectTarget(t *testing.T) {
	g := New(nil)
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header: http.Header{
					"Location": []string{"http://127.0.0.1/private"},
				},
				Body:    io.NopCloser(strings.NewReader("")),
				Request: req,
			}, nil
		}),
	}

	if _, err := g.Fetch(client, "https://8.8.8.8/start", 1024); err == nil {
		t.Fatal("Fetch followed a redirect to a private address")
	}
}

func TestFetch_RejectsDNSRebindingAtDialTime(t *testing.T) {
	// The host answers public when Check resolves it and loopback when the
	// transport resolves it again just before dialing.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("internal"))
	}))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())

	var calls atomic.Int32
	g := New(nil).WithLookup(func(string) ([]net.IP, error) {
		if calls.Add(1) == 1 {
			return []net.IP{net.ParseIP("8.8.8.8")}, nil
		}
		return []net.IP{net.ParseIP("127.0.0.1")}, nil
	})
	// The base dialer stands in for the network: whatever address it is given,
	// it reaches the loopback server. Only the guard's dial-time re-check can
	// stop the request.
	client := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		},
	}}

	body, err := g.Fetch(client, "http://rebind.test:"+port+"/", 1024)
	if err == nil {
		t.Fatalf("Fetch reached the rebound loopback target (body %q)", body)
	}
	if !strings.Contains(err.Error(), "ssrf") {
		t.Fatalf("err = %v, want an ssrf refusal", err)
	}
}

func TestDialContext_RefusesBlockedDestinationsBeforeConnecting(t *testing.T) {
	g := New(nil)
	for _, addr := range []string{
		"127.0.0.1:80", "10.1.2.3:443", "169.254.169.254:80", "192.168.1.1:22",
		"172.16.0.5:80", "100.64.0.1:80", "[::1]:80", "[fd00::1]:80", "localhost:80",
	} {
		conn, err := g.DialContext(context.Background(), "tcp", addr)
		if err == nil {
			conn.Close()
			t.Fatalf("DialContext(%q) connected; it must refuse blocked ranges", addr)
		}
	}
	if _, err := g.DialContext(context.Background(), "tcp", "no-port"); err == nil {
		t.Fatal("an address without a port was accepted")
	}
}
