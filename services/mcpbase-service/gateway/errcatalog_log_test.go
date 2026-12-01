package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenttale/shared/pkg/elog"
)

// F-FND-04: a 500 written by the catalog is logged as one JSON line with
// request_id and trace_id as fields, and the detail stays server-side.
func TestWriteError_LogsRequestAndTraceIDFields(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(elog.New(&buf, elog.Options{Subsystem: "gateway"}))
	t.Cleanup(func() { slog.SetDefault(prev) })

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req = req.WithContext(elog.WithTraceID(WithRequestID(req.Context(), "req-7"), "4bf92f3577b34da6a3ce929d0e0e4736"))
	rec := httptest.NewRecorder()
	WriteError(rec, req, errors.New("db down"))

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("not one JSON line: %q", buf.String())
	}
	if line["request_id"] != "req-7" || line["trace_id"] != "4bf92f3577b34da6a3ce929d0e0e4736" || line["detail"] != "db down" {
		t.Fatalf("line = %v", line)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("db down")) {
		t.Fatal("internal detail leaked to the client")
	}
}
