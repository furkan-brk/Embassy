package httpserver

import (
	"net/http"
	"testing"
	"time"
)

func TestNewAppliesConnectionTimeouts(t *testing.T) {
	srv := New(":8080", http.NewServeMux())

	checks := map[string]struct {
		got  time.Duration
		want time.Duration
	}{
		"read header": {srv.ReadHeaderTimeout, readHeaderTimeout},
		"read":        {srv.ReadTimeout, readTimeout},
		"write":       {srv.WriteTimeout, writeTimeout},
		"idle":        {srv.IdleTimeout, idleTimeout},
	}
	for name, check := range checks {
		if check.got != check.want {
			t.Errorf("%s timeout = %s, want %s", name, check.got, check.want)
		}
	}
	if srv.MaxHeaderBytes != maxHeaderBytes {
		t.Errorf("MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, maxHeaderBytes)
	}
}
