// cors_test.go — regression tests for the CORS preflight header allowlist.
//
// The bug: AllowHeaders omitted "If-Match", so every optimistic-concurrency
// write (agent PUT via the Card Editor, legend workflow save, mission save)
// died in the browser preflight with
//
//	"Request header field if-match is not allowed by
//	 Access-Control-Allow-Headers in preflight response"
//
// The request never reached the handler, so no server-side test caught it —
// only a cross-origin browser did. These tests assert the preflight contract
// directly.
package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testOrigin = "https://agenttale.com.tr"

// preflight issues an OPTIONS request the way a browser does before a
// cross-origin PUT carrying the given non-simple request headers.
func preflight(t *testing.T, method, requestHeaders string) *httptest.ResponseRecorder {
	return preflightFromOrigin(t, testOrigin, method, requestHeaders)
}

func preflightFromOrigin(t *testing.T, origin, method, requestHeaders string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(middleware.CORSMiddleware(testOrigin))
	r.PUT("/api/v1/agents/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/agents/3", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", method)
	if requestHeaders != "" {
		req.Header.Set("Access-Control-Request-Headers", requestHeaders)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// allowedHeaders returns the lowercased set advertised by the preflight.
func allowedHeaders(t *testing.T, w *httptest.ResponseRecorder) map[string]bool {
	t.Helper()
	set := map[string]bool{}
	for _, h := range strings.Split(w.Header().Get("Access-Control-Allow-Headers"), ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			set[h] = true
		}
	}
	return set
}

// The actual regression: If-Match must survive the preflight.
func TestCORSPreflight_AllowsIfMatch(t *testing.T) {
	w := preflight(t, http.MethodPut, "content-type,authorization,if-match")

	require.NotEqual(t, http.StatusForbidden, w.Code,
		"preflight rejected outright — origin allowlist regression")

	allowed := allowedHeaders(t, w)
	assert.True(t, allowed["if-match"],
		"If-Match missing from Access-Control-Allow-Headers: every "+
			"optimistic-concurrency write fails cross-origin")
}

// The headers the app actually sends must all be advertised, so a future
// addition to the client can't silently break another write path.
func TestCORSPreflight_AllowsAllClientHeaders(t *testing.T) {
	w := preflight(t, http.MethodPut, "content-type,authorization,if-match")
	allowed := allowedHeaders(t, w)

	for _, h := range []string{"origin", "content-type", "authorization", "accept", "if-match"} {
		assert.True(t, allowed[h], "header %q not allowed by preflight", h)
	}
}

// ETag is exposed so a client can read the revision off the response rather
// than only out of the JSON body.
func TestCORSPreflight_ExposesETag(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CORSMiddleware(testOrigin))
	r.GET("/api/v1/agents/:id", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/3", nil)
	req.Header.Set("Origin", testOrigin)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	exposed := strings.ToLower(w.Header().Get("Access-Control-Expose-Headers"))
	assert.Contains(t, exposed, "etag")
}

// Preflight must still honour the write methods the API serves.
func TestCORSPreflight_AllowsWriteMethods(t *testing.T) {
	w := preflight(t, http.MethodPut, "if-match")
	allowedMethods := strings.ToUpper(w.Header().Get("Access-Control-Allow-Methods"))

	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		assert.Contains(t, allowedMethods, m)
	}
}

// An unrelated origin must not be granted access — guards against a future
// "just allow everything" fix to the If-Match problem.
func TestCORSPreflight_RejectsForeignOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CORSMiddleware(testOrigin))
	r.PUT("/api/v1/agents/:id", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/agents/3", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPut)
	req.Header.Set("Access-Control-Request-Headers", "if-match")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"),
		"foreign origin must not receive an Allow-Origin grant")
}

func TestCORSPreflight_RejectsUntrustedVercelOrigin(t *testing.T) {
	t.Setenv("RAILWAY_ENVIRONMENT", "production")
	t.Setenv("GO_ENV", "production")

	w := preflightFromOrigin(t, "https://fake-agent-tale.vercel.app", http.MethodPut, "if-match")
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"),
		"untrusted Vercel project must not receive an Allow-Origin grant")
}

func TestCORSPreflight_RejectsUntrustedRailwayOrigin(t *testing.T) {
	t.Setenv("RAILWAY_ENVIRONMENT", "production")
	t.Setenv("GO_ENV", "production")

	w := preflightFromOrigin(t, "https://agent-tale-copy.up.railway.app", http.MethodPut, "if-match")
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"),
		"untrusted Railway project must not receive an Allow-Origin grant")
}

func TestCORSPreflight_AllowsLocalhostOnlyOutsideProduction(t *testing.T) {
	t.Setenv("RAILWAY_ENVIRONMENT", "development")
	t.Setenv("GO_ENV", "development")

	w := preflightFromOrigin(t, "http://localhost:5173", http.MethodPut, "if-match")
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))

	w = preflightFromOrigin(t, "http://localhost.example.com:5173", http.MethodPut, "if-match")
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"),
		"lookalike localhost domain must not receive an Allow-Origin grant")
}
