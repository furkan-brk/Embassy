package elog

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// F-FND-04: a log line written inside a request carries request_id and
// trace_id as JSON fields, taken from X-Request-Id and traceparent.
func TestMiddleware_RequestAndTraceIDFields(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, Options{Subsystem: "test"})
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.InfoContext(r.Context(), "handled", "path", r.URL.Path)
	}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set(HeaderRequestID, "req-123")
	req.Header.Set(HeaderTraceparent, "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("not one JSON line: %q", buf.String())
	}
	if line["request_id"] != "req-123" || line["trace_id"] != "4bf92f3577b34da6a3ce929d0e0e4736" || line["subsystem"] != "test" {
		t.Fatalf("line = %v", line)
	}
	if rec.Header().Get(HeaderRequestID) != "req-123" {
		t.Fatal("request id not echoed")
	}
}

func TestMiddleware_GeneratesWhenMissingOrUnsafe(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, Options{})
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.Log(r.Context(), slog.LevelInfo, "x")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(HeaderRequestID, `bad id"}`)
	req.Header.Set(HeaderTraceparent, "00-00000000000000000000000000000000-00f067aa0ba902b7-01")
	h.ServeHTTP(httptest.NewRecorder(), req)
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	rid, _ := line["request_id"].(string)
	tid, _ := line["trace_id"].(string)
	if len(rid) != 32 || !isLowerHex(rid, 32) {
		t.Fatalf("unsafe request id must be replaced: %q", rid)
	}
	if len(tid) != 32 || tid == "00000000000000000000000000000000" {
		t.Fatalf("all-zero trace id must be replaced: %q", tid)
	}
}

func TestTraceIDFromHeader(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", "4bf92f3577b34da6a3ce929d0e0e4736"},
		{"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", ""},
		{"00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01", ""},
		{"garbage", ""},
	} {
		h := http.Header{}
		h.Set(HeaderTraceparent, tc.in)
		got := TraceIDFromHeader(h)
		if tc.want != "" && got != tc.want {
			t.Errorf("%q → %q, want %q", tc.in, got, tc.want)
		}
		if tc.want == "" && (got == "" || len(got) != 32) {
			t.Errorf("%q → %q, want a fresh id", tc.in, got)
		}
	}
}
