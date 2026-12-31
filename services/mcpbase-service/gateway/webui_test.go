package gateway

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func testWebFS() fstest.MapFS {
	now := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	return fstest.MapFS{
		"index.html": {
			Data:    []byte(`<!DOCTYPE html><html><body><script src="flutter_bootstrap.0123456789ab.js" async></script></body></html>`),
			ModTime: now,
		},
		"flutter_bootstrap.0123456789ab.js": {
			Data:    []byte(`/* bootstrap */`),
			ModTime: now,
		},
		"main.a1b2c3d4e5f6.dart.js": {
			Data:    []byte(`/* dart2js */`),
			ModTime: now,
		},
		"wallet_bridge.deadbeef0123.js": {
			Data:    []byte(`window.agentTaleWallet={};`),
			ModTime: now,
		},
		"canvaskit/canvaskit.wasm": {
			Data:    []byte("\x00asm\x01\x00\x00\x00"),
			ModTime: now,
		},
		"assets/fonts/MaterialIcons-Regular.otf": {
			Data:    []byte("OTTO"),
			ModTime: now,
		},
		"manifest.json": {
			Data:    []byte(`{"name":"Agent Tale Embassy"}`),
			ModTime: now,
		},
		"push_sw.js": {
			Data:    []byte(`self.addEventListener('push', ()=>{});`),
			ModTime: now,
		},
		"favicon.png": {
			Data:    []byte("\x89PNG\r\n\x1a\n"),
			ModTime: now,
		},
		".last_build_id": {
			Data:    []byte("secret-build-id"),
			ModTime: now,
		},
		"assets/.hidden": {
			Data:    []byte("nope"),
			ModTime: now,
		},
	}
}

func TestNormalizeConnectOrigins(t *testing.T) {
	got := NormalizeConnectOrigins(
		"https://testnet-rpc.monad.xyz/v2/SUPER_SECRET_KEY?foo=bar",
		"wss://RPC.MONAD.XYZ:8546/ws, http://127.0.0.1:8545",
		"https://testnet-rpc.monad.xyz",      // duplicate
		"https://*.monad.xyz",                // wildcard rejected
		"https://user:pass@rpc.example.com",  // userinfo rejected
		"https://evil.example; script-src *", // CSP injection rejected
		"ftp://files.example.com",            // unsupported scheme rejected
		"not-a-url",                          // invalid rejected
	)
	want := []string{
		"http://127.0.0.1:8545",
		"https://testnet-rpc.monad.xyz",
		"wss://rpc.monad.xyz:8546",
	}
	if len(got) != len(want) {
		t.Fatalf("NormalizeConnectOrigins = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("NormalizeConnectOrigins[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestBuildWebCSP_GoogleOnlyWhenEnabled(t *testing.T) {
	if csp := BuildWebCSP(nil, false); strings.Contains(csp, "google") || !strings.Contains(csp, "frame-src 'none'") {
		t.Errorf("wallet-only panel must not reach Google: %q", csp)
	}
	csp := BuildWebCSP([]string{"https://api.example"}, true)
	for _, want := range []string{
		"script-src 'self' 'wasm-unsafe-eval' https://accounts.google.com/gsi/client;",
		"frame-src https://accounts.google.com/gsi/;",
		"connect-src 'self' https://api.example https://accounts.google.com/gsi/",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP misses %q: %q", want, csp)
		}
	}
}

func TestBuildWebCSP(t *testing.T) {
	csp := BuildWebCSP([]string{"https://testnet-rpc.monad.xyz/v1/key"}, false)

	directives := map[string]string{}
	for _, part := range strings.Split(csp, ";") {
		part = strings.TrimSpace(part)
		name, val, _ := strings.Cut(part, " ")
		directives[name] = val
	}

	if directives["default-src"] != "'self'" {
		t.Errorf("default-src = %q, want 'self'", directives["default-src"])
	}
	if directives["script-src"] != "'self' 'wasm-unsafe-eval'" {
		t.Errorf("script-src = %q, want 'self' 'wasm-unsafe-eval'", directives["script-src"])
	}
	if strings.Contains(directives["script-src"], "unsafe-inline") || strings.Contains(directives["script-src"], "'unsafe-eval'") {
		t.Errorf("script-src must not allow unsafe-inline or unsafe-eval: %q", directives["script-src"])
	}
	if directives["connect-src"] != "'self' https://testnet-rpc.monad.xyz" {
		t.Errorf("connect-src = %q, want 'self' https://testnet-rpc.monad.xyz", directives["connect-src"])
	}
	if directives["frame-ancestors"] != "'none'" {
		t.Errorf("frame-ancestors = %q, want 'none'", directives["frame-ancestors"])
	}
	if directives["object-src"] != "'none'" {
		t.Errorf("object-src = %q, want 'none'", directives["object-src"])
	}
	if strings.Contains(csp, "gstatic.com") || strings.Contains(csp, "googleapis.com") || strings.Contains(csp, "v1/key") {
		t.Errorf("CSP leaked external CDN or RPC path: %q", csp)
	}
}

func TestNewWebUIHandlerValidation(t *testing.T) {
	if _, err := NewWebUIHandler(nil, WebUIConfig{}); err == nil {
		t.Fatal("expected error for empty WebUIConfig")
	}
	emptyDir := t.TempDir()
	if _, err := NewWebUIHandler(nil, WebUIConfig{Dir: emptyDir}); err == nil {
		t.Fatal("expected error when index.html is missing")
	}
	if err := os.WriteFile(filepath.Join(emptyDir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWebUIHandler(nil, WebUIConfig{Dir: emptyDir}); err != nil {
		t.Fatalf("valid dir rejected: %v", err)
	}
}

func TestWebUIHandlerHeadersCachingAndMIME(t *testing.T) {
	apiHit := 0
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiHit++
		w.WriteHeader(http.StatusTeapot)
	})
	h, err := NewWebUIHandler(api, WebUIConfig{
		FS:             testWebFS(),
		ConnectOrigins: []string{"https://testnet-rpc.monad.xyz"},
	})
	if err != nil {
		t.Fatalf("NewWebUIHandler: %v", err)
	}

	cases := []struct {
		name      string
		path      string
		wantCode  int
		wantCT    string
		wantCache string
	}{
		{"root html", "/", http.StatusOK, "text/html; charset=utf-8", CacheControlNoCache},
		{"spa dashboard route", "/dashboard", http.StatusOK, "text/html; charset=utf-8", CacheControlNoCache},
		{"spa deep route", "/agreements/ag-42", http.StatusOK, "text/html; charset=utf-8", CacheControlNoCache},
		{"spa setup wizard", "/setup", http.StatusOK, "text/html; charset=utf-8", CacheControlNoCache},
		{"spa setup trailing slash", "/setup/", http.StatusOK, "text/html; charset=utf-8", CacheControlNoCache},
		{"hashed main dart js", "/main.a1b2c3d4e5f6.dart.js", http.StatusOK, "application/javascript; charset=utf-8", CacheControlImmutable},
		{"hashed bootstrap js", "/flutter_bootstrap.0123456789ab.js", http.StatusOK, "application/javascript; charset=utf-8", CacheControlImmutable},
		{"hashed wallet bridge js", "/wallet_bridge.deadbeef0123.js", http.StatusOK, "application/javascript; charset=utf-8", CacheControlImmutable},
		{"local canvaskit wasm", "/canvaskit/canvaskit.wasm", http.StatusOK, "application/wasm", CacheControlImmutable},
		{"bundled font otf", "/assets/fonts/MaterialIcons-Regular.otf", http.StatusOK, "font/otf", CacheControlImmutable},
		{"manifest no-cache", "/manifest.json", http.StatusOK, "application/json; charset=utf-8", CacheControlNoCache},
		{"push sw no-cache", "/push_sw.js", http.StatusOK, "application/javascript; charset=utf-8", CacheControlNoCache},
		{"unhashed favicon", "/favicon.png", http.StatusOK, "image/png", CacheControlShortAsset},
		{"missing js 404", "/main.000000000000.dart.js", http.StatusNotFound, "", "no-store"},
		{"missing wasm 404", "/canvaskit/missing.wasm", http.StatusNotFound, "", "no-store"},
		{"dotfile root 404", "/.last_build_id", http.StatusNotFound, "", "no-store"},
		{"dotfile nested 404", "/assets/.hidden", http.StatusNotFound, "", "no-store"},
		{"path traversal 404", "/../etc/passwd", http.StatusNotFound, "", "no-store"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("GET %s = %d, want %d (body=%q)", tc.path, rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCT != "" && rec.Header().Get("Content-Type") != tc.wantCT {
				t.Errorf("Content-Type = %q, want %q", rec.Header().Get("Content-Type"), tc.wantCT)
			}
			if rec.Header().Get("Cache-Control") != tc.wantCache {
				t.Errorf("Cache-Control = %q, want %q", rec.Header().Get("Cache-Control"), tc.wantCache)
			}
			if rec.Header().Get("Content-Security-Policy") != h.CSP() {
				t.Errorf("CSP mismatch: %q", rec.Header().Get("Content-Security-Policy"))
			}
			if rec.Header().Get("X-Frame-Options") != "DENY" {
				t.Errorf("X-Frame-Options = %q, want DENY", rec.Header().Get("X-Frame-Options"))
			}
			if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", rec.Header().Get("X-Content-Type-Options"))
			}
			if rec.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Errorf("Referrer-Policy = %q, want no-referrer", rec.Header().Get("Referrer-Policy"))
			}
			if rec.Header().Get("Strict-Transport-Security") != "" {
				t.Errorf("HSTS must not be set on plain HTTP")
			}
		})
	}
	if apiHit != 0 {
		t.Fatalf("expected 0 API hits for UI paths, got %d", apiHit)
	}

	// TLS requests receive HSTS and index.html honors If-None-Match (304).
	tlsReq := httptest.NewRequest(http.MethodGet, "/", nil)
	tlsReq.TLS = &tls.ConnectionState{}
	tlsRec := httptest.NewRecorder()
	h.ServeHTTP(tlsRec, tlsReq)
	if hsts := tlsRec.Header().Get("Strict-Transport-Security"); !strings.Contains(hsts, "max-age=31536000") {
		t.Errorf("TLS HSTS = %q, want max-age=31536000", hsts)
	}
	etag := tlsRec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag on index.html")
	}
	condReq := httptest.NewRequest(http.MethodGet, "/", nil)
	condReq.Header.Set("If-None-Match", etag)
	condRec := httptest.NewRecorder()
	h.ServeHTTP(condRec, condReq)
	if condRec.Code != http.StatusNotModified {
		t.Errorf("conditional GET / = %d, want 304", condRec.Code)
	}
}

func TestWebUIHandlerAPIPassthrough(t *testing.T) {
	var seen []string
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusAccepted)
	})
	h, err := NewWebUIHandler(api, WebUIConfig{FS: testWebFS()})
	if err != nil {
		t.Fatal(err)
	}

	routes := [][2]string{
		{http.MethodGet, "/api/v1/health"},
		{http.MethodGet, "/api/v1/events"},
		{http.MethodGet, "/setup/status"},
		{http.MethodGet, "/setup/owner-typed-data"},
		{http.MethodPost, "/setup/init"},
		{http.MethodPost, "/admin/mcp"},
		{http.MethodGet, "/health"},
		{http.MethodPost, "/mcp"},
		{http.MethodPost, "/ai/structured"},
		{http.MethodPost, "/dashboard"},
	}
	for _, rt := range routes {
		req := httptest.NewRequest(rt[0], rt[1], nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Errorf("%s %s = %d, want 202 (API passthrough)", rt[0], rt[1], rec.Code)
		}
	}
	if len(seen) != len(routes) {
		t.Fatalf("API received %d routes, want %d", len(seen), len(routes))
	}
}

func TestWebUIInsideEdgeReverseProxyPreservesIsolationAndRBAC(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	router := NewDashboardRouter(RouterConfig{Audit: audit})
	webUI, err := NewWebUIHandler(router, WebUIConfig{
		FS:             testWebFS(),
		ConnectOrigins: []string{"https://testnet-rpc.monad.xyz"},
	})
	if err != nil {
		t.Fatal(err)
	}
	edge := NewEdgeReverseProxy(webUI, EdgeConfig{
		Surface: SurfaceDashboard,
		Audit:   audit,
	})

	// Forbidden routes are still blocked at the edge with 403 + ACCESS_DENIED.
	for _, forbidden := range []string{"/internal/secret", "/peer/v1/ping", "/v1/blobs/abc"} {
		req := httptest.NewRequest(http.MethodGet, forbidden, nil)
		req.RemoteAddr = "198.51.100.10:4000"
		rec := httptest.NewRecorder()
		edge.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("GET %s = %d, want 403", forbidden, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), ErrCodeForbiddenRoute) {
			t.Errorf("GET %s body = %q, want %s", forbidden, rec.Body.String(), ErrCodeForbiddenRoute)
		}
	}

	// Root serves Flutter HTML with CSP and edge X-Request-Id.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "198.51.100.10:4000"
	rec := httptest.NewRecorder()
	edge.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	if rec.Header().Get(HeaderRequestID) == "" {
		t.Error("missing X-Request-Id from EdgeReverseProxy")
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("missing CSP header on /: %q", rec.Header().Get("Content-Security-Policy"))
	}

	// Public API health route still works through DashboardRouter.
	healthReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	healthReq.RemoteAddr = "198.51.100.10:4000"
	healthRec := httptest.NewRecorder()
	edge.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK || !strings.Contains(healthRec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("GET /api/v1/health = %d CT=%q", healthRec.Code, healthRec.Header().Get("Content-Type"))
	}
}
