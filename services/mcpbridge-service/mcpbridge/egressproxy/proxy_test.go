package egressproxy

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/netguard"
)

func quietProxy(g *netguard.Guard) *Proxy {
	p := New(g)
	p.Logf = func(string, ...any) {}
	return p
}

func proxyClient(t *testing.T, p *Proxy) (*http.Client, string) {
	t.Helper()
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}}, srv.Listener.Addr().String()
}

// The point of the whole package: a sandbox must not be able to reach anything
// of ours through the proxy.
func TestProxy_RefusesPrivateAndMetadataDestinations(t *testing.T) {
	// A real local server stands in for "an internal service": if the proxy
	// connected to it the request would succeed.
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "SECRET")
	}))
	defer internal.Close()
	_, internalPort, _ := net.SplitHostPort(internal.Listener.Addr().String())

	p := quietProxy(netguard.New(nil)) // no allow-list: nothing private is reachable
	client, proxyAddr := proxyClient(t, p)

	// Plain HTTP to loopback / metadata / RFC1918, on an allowed port and not.
	for _, target := range []string{
		"http://127.0.0.1:" + internalPort + "/",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/",
		"http://192.168.0.1/",
		"http://localhost/",
		"http://[::1]:8080/",
	} {
		resp, err := client.Get(target)
		if err != nil {
			continue // refusing the connection outright is also a pass
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode < 400 || strings.Contains(string(body), "SECRET") {
			t.Fatalf("GET %s through the proxy => %d %q; must be refused", target, resp.StatusCode, body)
		}
	}

	// CONNECT tunnels, including to a port that is not on the allow-list.
	for _, target := range []string{
		"127.0.0.1:443", "169.254.169.254:80", "10.0.0.5:443", "127.0.0.1:" + internalPort,
		"example.com:22", "example.com:25", "example.com:5432",
	} {
		code := connectStatus(t, proxyAddr, target)
		if code != http.StatusForbidden {
			t.Fatalf("CONNECT %s => %d, want 403", target, code)
		}
	}
}

func connectStatus(t *testing.T, proxyAddr, target string) int {
	t.Helper()
	c, err := net.Dial("tcp", proxyAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target)
	resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("CONNECT %s: %v", target, err)
	}
	return resp.StatusCode
}

// With the destination explicitly allow-listed (as a stand-in for "a public
// host"), forwarding and tunnelling must actually work — otherwise the refusals
// above prove nothing.
func TestProxy_ForwardsAndTunnelsAllowedDestinations(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Seen-Proxy-Connection", r.Header.Get("Proxy-Connection"))
		_, _ = io.WriteString(w, "hello from origin")
	}))
	defer origin.Close()
	_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())

	old := allowedPorts
	allowedPorts = map[int]bool{}
	for _, p := range []int{80, 443} {
		allowedPorts[p] = true
	}
	var portNum int
	fmt.Sscanf(port, "%d", &portNum)
	allowedPorts[portNum] = true
	defer func() { allowedPorts = old }()

	p := quietProxy(netguard.New([]string{"127.0.0.0/8"}))
	client, proxyAddr := proxyClient(t, p)

	resp, err := client.Get(origin.URL + "/x")
	if err != nil {
		t.Fatalf("forward: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "hello from origin" {
		t.Fatalf("forward => %d %q", resp.StatusCode, body)
	}

	// CONNECT tunnel carries a raw HTTP exchange end to end.
	c, err := net.Dial("tcp", proxyAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	target := "127.0.0.1:" + port
	fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target)
	br := bufio.NewReader(c)
	cr, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil || cr.StatusCode != 200 {
		t.Fatalf("CONNECT => %v %v", cr, err)
	}
	fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", target)
	tr, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatalf("tunnelled read: %v", err)
	}
	tb, _ := io.ReadAll(tr.Body)
	if string(tb) != "hello from origin" {
		t.Fatalf("tunnelled body = %q", tb)
	}
}

func TestProxy_RejectsNonProxyRequestsAndServesHealth(t *testing.T) {
	srv := httptest.NewServer(quietProxy(netguard.New(nil)))
	defer srv.Close()
	if r, _ := http.Get(srv.URL + "/health"); r == nil || r.StatusCode != 200 {
		t.Fatalf("/health = %v", r)
	}
	if r, _ := http.Get(srv.URL + "/anything"); r == nil || r.StatusCode != 400 {
		t.Fatalf("a non-proxy request must be refused, got %v", r)
	}
}
