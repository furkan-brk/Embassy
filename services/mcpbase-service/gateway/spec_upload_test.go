package gateway

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// F-MCP-02 / UC-03: the spec import route accepts a file upload up to
// 10 MiB; every other route keeps the 2 MiB edge cap.
func TestEdge_SpecUploadRouteHasItsOwnCap(t *testing.T) {
	var got int
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = len(b)
		w.WriteHeader(http.StatusOK)
	})
	edge := NewEdgeReverseProxy(next, EdgeConfig{Surface: SurfaceDashboard})
	send := func(path string, n int) int {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(bytes.Repeat([]byte("a"), n)))
		req.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		edge.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := send("/api/v1/mcp/services/import", 8<<20); code != http.StatusOK || got != 8<<20 {
		t.Fatalf("8 MiB spec upload: %d (%d bytes)", code, got)
	}
	if code := send("/api/v1/mcp/services/import", int(MaxSpecUploadBytes)+1); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("over the upload cap: %d", code)
	}
	if code := send("/api/v1/mcp/tools/x/test", 3<<20); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("3 MiB on another route: %d", code)
	}
}

func TestDecodeImportRequest_Multipart(t *testing.T) {
	spec := `{"openapi":"3.0.0","info":{"title":"t"},"paths":{}}`
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("spec", "openapi.json")
	_, _ = fw.Write([]byte(spec))
	_ = mw.WriteField("service_id", "crm")
	_ = mw.WriteField("base_uri", "http://10.0.0.5:8080")
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/services/import", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	out, ok := decodeImportRequest(httptest.NewRecorder(), req)
	if !ok {
		t.Fatal("multipart refused")
	}
	raw, _ := base64.StdEncoding.DecodeString(out["spec_base64"].(string))
	if string(raw) != spec || out["service_id"] != "crm" || out["base_uri"] != "http://10.0.0.5:8080" {
		t.Fatalf("decoded = %+v", out)
	}
	// JSON keeps working.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/mcp/services/import", strings.NewReader(`{"spec_url":"http://x"}`))
	req.Header.Set("Content-Type", "application/json")
	if out, ok := decodeImportRequest(httptest.NewRecorder(), req); !ok || out["spec_url"] != "http://x" {
		t.Fatalf("json = %+v", out)
	}
}
