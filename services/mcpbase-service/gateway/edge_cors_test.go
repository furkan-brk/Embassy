package gateway

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// F-UI-01: an allow-listed dashboard origin gets CORS headers and its
// preflight answered at the edge; any other origin, and the peer surface,
// get none and the preflight falls through to the route rules.
func TestEdge_CORSAllowList(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	dash := NewEdgeReverseProxy(next, EdgeConfig{AllowedOrigins: []string{"https://ui.example"}})
	peer := NewEdgeReverseProxy(next, EdgeConfig{Surface: SurfacePeer, AllowedOrigins: []string{"https://ui.example"}})

	pre := func(h http.Handler, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodOptions, "/api/v1/agreements", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("Access-Control-Request-Method", "POST")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := pre(dash, "https://ui.example")
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "https://ui.example" ||
		w.Header().Get("Access-Control-Allow-Headers") == "" || w.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("allowed preflight: %d %v", w.Code, w.Header())
	}
	if w := pre(dash, "https://evil.example"); w.Header().Get("Access-Control-Allow-Origin") != "" || w.Code == http.StatusNoContent {
		t.Fatalf("other origin: %d %v", w.Code, w.Header())
	}
	if w := pre(peer, "https://ui.example"); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("peer surface: %v", w.Header())
	}

	r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	r.Header.Set("Origin", "https://ui.example")
	rec := httptest.NewRecorder()
	dash.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "https://ui.example" ||
		rec.Header().Get("Access-Control-Expose-Headers") == "" {
		t.Fatalf("simple request: %d %v", rec.Code, rec.Header())
	}
}

func TestNormalizeOrigins(t *testing.T) {
	got := NormalizeOrigins(" https://ui.example/ ,*, http://localhost:5173, https://x.example/path, ftp://a, ,https://*.example")
	want := []string{"https://ui.example", "http://localhost:5173"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
