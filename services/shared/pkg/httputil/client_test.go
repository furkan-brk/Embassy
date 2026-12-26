package httputil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenttale/shared/pkg/elog"
)

// A ServiceClient call made while serving a request carries that request's
// id, so the downstream service logs the same request_id.
func TestServiceClientForwardsRequestID(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get(elog.HeaderRequestID)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewServiceClient(srv.URL)
	ctx := elog.WithRequestID(context.Background(), "req-abc")
	if err := c.Get(ctx, "/x", nil); err != nil {
		t.Fatal(err)
	}
	if got != "req-abc" {
		t.Fatalf("X-Request-Id = %q, want req-abc", got)
	}

	got = "unset"
	if err := c.Get(context.Background(), "/x", nil); err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("no id in context should send none, got %q", got)
	}
}
