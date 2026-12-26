package httputil

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A failing (5xx) call is logged at WARN with method, status and duration.
func TestServiceCallLoggedAtWarnOn5xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	defer slog.SetDefault(prev)

	c := NewServiceClient(srv.URL)
	if err := c.Get(context.Background(), "/down", nil); err == nil {
		t.Fatal("want error for 503")
	}
	line := buf.String()
	for _, want := range []string{"level=WARN", "service call", "method=GET", "status=503", "duration_ms="} {
		if !strings.Contains(line, want) {
			t.Fatalf("log %q missing %q", line, want)
		}
	}
}
