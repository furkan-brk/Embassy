// Local HTTP server for tests.

package testutil

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NewLocalHTTPServer is httptest.NewServer pinned to IPv4 loopback. Some
// sandboxed and CI environments disallow tcp6 [::1]:0 binds, which makes the
// default httptest listener flaky even though the code under test only needs a
// local HTTP endpoint.
func NewLocalHTTPServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("testutil: listen 127.0.0.1:0: %v", err)
	}

	srv := httptest.NewUnstartedServer(handler)
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}
