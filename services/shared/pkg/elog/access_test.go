package elog

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withDefault(t *testing.T, l *slog.Logger) {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(l)
	t.Cleanup(func() { slog.SetDefault(prev) })
}

func TestAccessLog_LineCarriesStatusAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	withDefault(t, New(&buf, Options{Subsystem: "agent"}))
	h := HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hello"))
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents?token=secret", nil)
	req.Header.Set(HeaderRequestID, "req-9")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("not one JSON line: %q", buf.String())
	}
	if line["msg"] != "http request" || line["status"] != float64(201) || line["bytes"] != float64(5) ||
		line["method"] != "POST" || line["path"] != "/api/v1/agents" || line["request_id"] != "req-9" {
		t.Fatalf("line = %v", line)
	}
	if strings.Contains(buf.String(), "secret") {
		t.Fatal("query string must not be logged")
	}
	if rec.Header().Get(HeaderRequestID) != "req-9" {
		t.Fatal("request id not echoed")
	}
}

func TestAccessLog_DefaultStatusAndLevels(t *testing.T) {
	var buf bytes.Buffer
	withDefault(t, New(&buf, Options{Level: slog.LevelInfo}))

	// No explicit WriteHeader → 200.
	AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	if !strings.Contains(buf.String(), `"status":200`) {
		t.Fatalf("want status 200, got %q", buf.String())
	}

	// /health is debug → filtered at info.
	buf.Reset()
	AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))
	if buf.Len() != 0 {
		t.Fatalf("health probe should log at debug, got %q", buf.String())
	}

	// 5xx is error level.
	buf.Reset()
	AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/y", nil))
	if !strings.Contains(buf.String(), `"level":"ERROR"`) {
		t.Fatalf("5xx should log at error, got %q", buf.String())
	}
}

// SSE handlers type-assert http.Flusher; the wrapper must keep it.
func TestAccessLog_KeepsFlusher(t *testing.T) {
	withDefault(t, New(&bytes.Buffer{}, Options{}))
	flushed := false
	AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("wrapper lost http.Flusher")
		}
		f.Flush()
		flushed = true
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/events", nil))
	if !flushed {
		t.Fatal("handler did not run")
	}
}
