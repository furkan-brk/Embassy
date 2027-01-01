package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "secret-device-token"

func testBridge(endpoint string, client *http.Client) *bridge {
	return &bridge{http: client, endpoint: endpoint, client: "claude-code", token: testToken}
}

func explainCall(t *testing.T, b *bridge) string {
	t.Helper()
	_, err := b.request(context.Background(), "tools/call", map[string]any{"name": "get", "arguments": map[string]any{"sku": "private-argument"}})
	if err == nil {
		t.Fatal("expected an error")
	}
	got := explain(err)
	for _, secret := range []string{testToken, "private-argument"} {
		if strings.Contains(got, secret) {
			t.Errorf("message leaks %q: %s", secret, got)
		}
	}
	if !strings.Contains(got, "Check operation state before retrying a write.") {
		t.Errorf("retry warning missing: %s", got)
	}
	return got
}

func TestExplainNodeAnswers(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
		want                    []string
	}{
		{"mismatch", "application/json", `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"header does not match"}}`, 400, []string{"HTTP 400: header does not match", "update the bridge"}},
		{"device", "text/plain; charset=utf-8", "invalid device\n", 401, []string{"HTTP 401", "identity"}},
		{"not ready", "text/plain; charset=utf-8", "node not initialized\n", 503, []string{"HTTP 503", "not ready"}},
		{"rpc error", "application/json", `{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"unknown tool"}}`, 200, []string{"refused", "HTTP 200: unknown tool"}},
		{"garbage", "application/json", `{`, 200, []string{"unreadable answer"}},
		{"empty", "application/json", `{"jsonrpc":"2.0","id":1}`, 200, []string{"unreadable answer"}},
		{"other", "text/plain", "slow  down\n" + testToken + strings.Repeat("ş", 500), 429, []string{"HTTP 429: slow down [redacted]", "…"}},
		{"html is not shown", "text/html", "<html>proxy</html>", 502, []string{"(HTTP 502)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			got := explainCall(t, testBridge(srv.URL, srv.Client()))
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("got %q, want it to contain %q", got, want)
				}
			}
			if len([]rune(got)) > 500 {
				t.Errorf("message too long: %d", len([]rune(got)))
			}
		})
	}
}

func TestExplainTransportErrors(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()

	untrusted := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool()}}}
	if got := explainCall(t, testBridge(srv.URL, untrusted)); !strings.Contains(got, "--ca") {
		t.Errorf("TLS: %s", got)
	}
	slow := *srv.Client()
	slow.Timeout = 200 * time.Millisecond
	if got := explainCall(t, testBridge(srv.URL, &slow)); !strings.Contains(got, "in time") {
		t.Errorf("timeout: %s", got)
	}
	close(release)
	srv.Close()
	if got := explainCall(t, testBridge(srv.URL, srv.Client())); !strings.Contains(got, "Could not reach") {
		t.Errorf("closed: %s", got)
	}
}
