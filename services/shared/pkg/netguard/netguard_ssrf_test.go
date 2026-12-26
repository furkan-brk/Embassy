package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// F-MCP-01 acceptance list: every address an SSRF attempt typically uses is
// refused by a guard with an empty allow-list.
func TestCheck_NegativeCatalogue(t *testing.T) {
	g := New(nil).WithLookup(func(host string) ([]net.IP, error) {
		switch host {
		case "metadata.google.internal":
			return []net.IP{net.ParseIP("169.254.169.254")}, nil
		case "localtest.me":
			return []net.IP{net.ParseIP("127.0.0.1")}, nil
		case "mixed.example":
			return []net.IP{net.ParseIP("93.184.216.34"), net.ParseIP("10.0.0.5")}, nil
		}
		return nil, errors.New("nxdomain")
	})
	cases := map[string]string{
		"cloud metadata":            "http://169.254.169.254/latest/meta-data/",
		"metadata via DNS":          "http://metadata.google.internal/computeMetadata/v1/",
		"loopback":                  "http://127.0.0.1:8080/",
		"loopback via DNS":          "http://localtest.me/",
		"ipv6 loopback":             "http://[::1]/",
		"unspecified":               "http://0.0.0.0/",
		"decimal ip":                "http://2130706433/",
		"octal ip":                  "http://0177.0.0.1/",
		"hex ip":                    "http://0x7f000001/",
		"hex dotted":                "http://0x7f.0x0.0x0.0x1/",
		"short form":                "http://127.1/",
		"ipv4-mapped ipv6":          "http://[::ffff:127.0.0.1]/",
		"ipv4-mapped metadata":      "http://[::ffff:a9fe:a9fe]/",
		"link-local ipv6":           "http://[fe80::1]/",
		"zone id":                   "http://[fe80::1%25eth0]/",
		"private 10/8":              "http://10.1.2.3/",
		"private 192.168/16":        "http://192.168.1.10/",
		"private 172.16/12":         "http://172.20.0.1/",
		"unique-local ipv6":         "http://[fd00::1]/",
		"cgnat":                     "http://100.64.0.1/",
		"6to4 wrapping loopback":    "http://[2002:7f00:1::]/",
		"nat64 wrapping private":    "http://[64:ff9b::a00:1]/",
		"one private answer of two": "http://mixed.example/",
		"unresolvable":              "http://nope.invalid/",
		"file scheme":               "file:///etc/passwd",
		"gopher scheme":             "gopher://127.0.0.1:6379/",
		"empty host":                "http:///path",
	}
	if len(cases) < 15 {
		t.Fatalf("acceptance needs >= 15 negative cases, have %d", len(cases))
	}
	for name, raw := range cases {
		if err := g.Check(raw); err == nil {
			t.Errorf("%s: %s was allowed", name, raw)
		}
	}
	// A canonical public address and an explicitly allow-listed range pass.
	if err := g.Check("http://93.184.216.34/"); err != nil {
		t.Errorf("public ip rejected: %v", err)
	}
	if err := New([]string{"10.0.0.0/8"}).Check("http://10.1.2.3/"); err != nil {
		t.Errorf("allow-listed range rejected: %v", err)
	}
	// Numeric spellings stay refused even when the range is allow-listed:
	// the resolver, not the operator, would decide what they mean.
	if err := New([]string{"127.0.0.0/8"}).Check("http://2130706433/"); err == nil {
		t.Error("decimal ip accepted under an allow-list")
	}
}

func TestNumericHost(t *testing.T) {
	for host, want := range map[string]bool{
		"2130706433": true, "0177.0.0.1": true, "0x7f.1": true, "127.1": true, "0x": true,
		"example.com": false, "1password.com": false, "a1.b2": false, "api.v2.example": false, "": false,
		"0xg1": false, "1.2.3.": true,
	} {
		if got := numericHost(host); got != want {
			t.Errorf("numericHost(%q) = %v, want %v", host, got, want)
		}
	}
}

// DNS rebinding: Check sees a public answer, the dial sees a private one.
// The dial re-resolves and refuses, so nothing reaches the private address.
func TestDo_DNSRebindingRefusedAtDial(t *testing.T) {
	var answers atomic.Int32
	g := New(nil).WithLookup(func(string) ([]net.IP, error) {
		if answers.Add(1) == 1 {
			return []net.IP{net.ParseIP("93.184.216.34")}, nil
		}
		return []net.IP{net.ParseIP("127.0.0.1")}, nil
	})
	req, _ := http.NewRequest(http.MethodGet, "http://rebind.example/", nil)
	_, _, err := g.Do(nil, req, 1024)
	if err == nil || !strings.Contains(err.Error(), "blocked address") {
		t.Fatalf("rebinding not refused at dial: %v", err)
	}
}

// redirectServer answers every request with a 302 to target.
func redirectServer(t *testing.T, target string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRedirects_ReCheckedOrBlocked(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("final")) }))
	t.Cleanup(ok.Close)
	okURL, _ := url.Parse(ok.URL)

	// The test servers live on 127.0.0.1; allow exactly that so the first hop works.
	allow := []string{"127.0.0.1/32"}

	// Default (platform) mode: 302 → internal metadata address is refused.
	toInternal := redirectServer(t, "http://169.254.169.254/latest/meta-data/")
	if _, err := New(allow).Fetch(nil, toInternal.URL, 1024); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("302 to metadata followed: %v", err)
	}
	// Default mode: 302 → an allowed address is followed.
	toOK := redirectServer(t, ok.URL)
	if body, err := New(allow).Fetch(nil, toOK.URL, 1024); err != nil || string(body) != "final" {
		t.Fatalf("allowed redirect: %q %v", body, err)
	}

	// Node mode: every redirect is an error, internal or not.
	node := New(allow).WithoutRedirects()
	for name, srv := range map[string]*httptest.Server{"to internal": toInternal, "to allowed": toOK} {
		_, err := node.Fetch(nil, srv.URL, 1024)
		if !errors.Is(err, ErrRedirectBlocked) {
			t.Errorf("%s: err = %v, want ErrRedirectBlocked", name, err)
		}
	}
	// Direct calls still work in node mode.
	if body, err := node.Fetch(nil, "http://"+okURL.Host+"/", 1024); err != nil || string(body) != "final" {
		t.Fatalf("direct call in node mode: %q %v", body, err)
	}
	// WithoutRedirects does not mutate the original guard.
	g := New(allow)
	_ = g.WithoutRedirects()
	if g.noRedirects {
		t.Fatal("WithoutRedirects mutated its receiver")
	}
}

// The response cap is enforced by the caller-supplied limit.
func TestDo_ResponseLimit(t *testing.T) {
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 10_000)))
	}))
	t.Cleanup(big.Close)
	req, _ := http.NewRequest(http.MethodGet, big.URL, nil)
	body, status, err := New([]string{"127.0.0.1/32"}).Do(nil, req, 100)
	if err != nil || status != 200 || len(body) != 100 {
		t.Fatalf("limit: len=%d status=%d err=%v", len(body), status, err)
	}
}
