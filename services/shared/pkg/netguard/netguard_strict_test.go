package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// F-MCP-01 / SDD 3.2.2: the node's guard restricts dials strictly to
// ALLOWED_TOOL_CIDRS; every refusal matches ErrBlocked.
func TestStrictAllowList_RefusesPublicOutsideList(t *testing.T) {
	g := New([]string{"10.20.0.0/16"}).WithStrictAllowList()
	if err := g.Check("http://10.20.1.5/x"); err != nil {
		t.Fatalf("allow-listed address refused: %v", err)
	}
	for _, u := range []string{
		"http://93.184.216.34/",   // public, outside the list
		"http://10.21.0.1/",       // private, outside the list
		"http://169.254.169.254/", // metadata
		"http://[::1]/",
		"http://2130706433/", // decimal IP
		"ftp://10.20.1.5/",
	} {
		err := g.Check(u)
		if err == nil || !errors.Is(err, ErrBlocked) {
			t.Errorf("%s: err = %v, want ErrBlocked", u, err)
		}
	}
	// The default (non-strict) guard keeps letting public addresses through.
	if err := New(nil).Check("http://93.184.216.34/"); err != nil {
		t.Errorf("non-strict guard refused a public address: %v", err)
	}
}

func TestStrictAllowList_DialTimeRebindingRefused(t *testing.T) {
	calls := 0
	g := New([]string{"10.20.0.0/16"}).WithStrictAllowList().WithLookup(func(string) ([]net.IP, error) {
		calls++
		if calls == 1 {
			return []net.IP{net.ParseIP("10.20.0.7")}, nil
		}
		return []net.IP{net.ParseIP("8.8.8.8")}, nil
	})
	_, err := g.dialIP("svc.internal")
	if err != nil {
		t.Fatalf("first answer: %v", err)
	}
	if _, err := g.dialIP("svc.internal"); !errors.Is(err, ErrBlocked) {
		t.Fatalf("rebound answer: err = %v, want ErrBlocked", err)
	}
}

func TestBlockedErrorKeepsMessage(t *testing.T) {
	err := New(nil).Check("http://169.254.169.254/latest")
	if !errors.Is(err, ErrBlocked) || !strings.Contains(err.Error(), "resolves to a blocked address") {
		t.Fatalf("err = %v", err)
	}
}

func TestCoversCIDR(t *testing.T) {
	g := New([]string{"10.20.0.0/16", "fd00::/8"})
	cases := map[string]bool{
		"10.20.0.0/16":   true,
		"10.20.4.0/24":   true,
		"10.20.4.9/32":   true,
		"10.0.0.0/8":     false, // wider than the allowed range
		"10.21.0.0/24":   false,
		"fd00:1::/64":    true,
		"192.168.0.0/24": false,
	}
	for c, want := range cases {
		got, err := g.CoversCIDR(c)
		if err != nil || got != want {
			t.Errorf("CoversCIDR(%s) = %v, %v; want %v", c, got, err, want)
		}
	}
	if _, err := g.CoversCIDR("not-a-cidr"); err == nil {
		t.Error("invalid CIDR accepted")
	}
}

func TestWithBodyLimitError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	}))
	defer srv.Close()
	allow := []string{"127.0.0.0/8"}
	// Default: cut silently (platform callers keep that behaviour).
	body, err := New(allow).Fetch(nil, srv.URL, 10)
	if err != nil || len(body) != 10 {
		t.Fatalf("default fetch = %d bytes, %v", len(body), err)
	}
	if _, err := New(allow).WithBodyLimitError().Fetch(nil, srv.URL, 10); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("fetch over limit: err = %v, want ErrBodyTooLarge", err)
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	if _, _, err := New(allow).WithBodyLimitError().Do(nil, req, 10); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("do over limit: err = %v, want ErrBodyTooLarge", err)
	}
	if body, err := New(allow).WithBodyLimitError().Fetch(nil, srv.URL, 100); err != nil || len(body) != 100 {
		t.Fatalf("fetch at limit = %d bytes, %v", len(body), err)
	}
}
