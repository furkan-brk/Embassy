package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenttale/shared/pkg/apperr"
	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func serve(h gin.HandlerFunc) *httptest.ResponseRecorder {
	r := gin.New()
	r.GET("/x", h, func(c *gin.Context) {
		if !c.IsAborted() && !c.Writer.Written() {
			c.String(http.StatusTeapot, "reached")
		}
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	return w
}

// The body must be byte-identical to what handlers wrote before with
// c.JSON(status, gin.H{"error": msg}) — the frontend reads it.
func TestJSONMatchesLegacyBody(t *testing.T) {
	legacy := serve(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
	})
	got := serve(func(c *gin.Context) { JSON(c, http.StatusNotFound, "agent not found") })
	if got.Code != legacy.Code || got.Body.String() != legacy.Body.String() {
		t.Fatalf("got %d %q, legacy %d %q", got.Code, got.Body, legacy.Code, legacy.Body)
	}
	if got.Body.String() != `{"error":"agent not found"}` {
		t.Fatalf("body = %q", got.Body)
	}
}

func TestAbortStopsChain(t *testing.T) {
	legacy := serve(func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	})
	got := serve(func(c *gin.Context) { Abort(c, http.StatusForbidden, "forbidden") })
	if got.Code != legacy.Code || got.Body.String() != legacy.Body.String() {
		t.Fatalf("got %d %q, legacy %d %q", got.Code, got.Body, legacy.Code, legacy.Body)
	}
}

func TestErrorClassified(t *testing.T) {
	cases := []struct {
		err      error
		wantCode int
		wantBody string
	}{
		{apperr.NotFoundf("agent not found"), 404, `{"error":"agent not found"}`},
		{fmt.Errorf("svc: %w", apperr.InvalidInput("name required")), 400, `{"error":"name required"}`},
		{apperr.New(apperr.Conflict, ""), 409, `{"error":"Conflict"}`},
		{apperr.Wrap(apperr.Unavailable, "chain unavailable", errors.New("dial tcp")), 503, `{"error":"chain unavailable"}`},
		// Internal never shows its message or cause.
		{apperr.Wrap(apperr.Internal, "pq: relation missing", errors.New("x")), 500, `{"error":"internal server error"}`},
		{errors.New("pq: password authentication failed"), 500, `{"error":"internal server error"}`},
	}
	for _, tc := range cases {
		err := tc.err
		w := serve(func(c *gin.Context) { Error(c, err) })
		if w.Code != tc.wantCode || w.Body.String() != tc.wantBody {
			t.Errorf("Error(%v) = %d %q, want %d %q", err, w.Code, w.Body, tc.wantCode, tc.wantBody)
		}
	}
}

func TestErrorNilWritesNothing(t *testing.T) {
	w := serve(func(c *gin.Context) { Error(c, nil) })
	if w.Code != http.StatusTeapot {
		t.Fatalf("nil error should not respond, got %d", w.Code)
	}
}

func TestAbortErrorStopsChain(t *testing.T) {
	w := serve(func(c *gin.Context) { AbortError(c, apperr.Forbid("no")) })
	if w.Code != http.StatusForbidden || w.Body.String() != `{"error":"no"}` {
		t.Fatalf("got %d %q", w.Code, w.Body)
	}
}
