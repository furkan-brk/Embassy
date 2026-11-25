package apierr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func run(t *testing.T, h gin.HandlerFunc) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	h(c)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return rec.Code, body
}

func TestCatalogueShapes(t *testing.T) {
	st, b := run(t, func(c *gin.Context) { JSON(c, 404, "toolset not found") })
	if st != 404 || b["code"] != "NOT_FOUND" || b["error"] != "toolset not found" || b["request_id"] == "" || b["next_step"] == "" {
		t.Fatalf("JSON: %d %v", st, b)
	}
	st, b = run(t, func(c *gin.Context) { JSON(c, 500, "dial tcp 10.0.0.5:5432: refused") })
	if st != 500 || b["code"] != "INTERNAL" || b["error"] == "dial tcp 10.0.0.5:5432: refused" {
		t.Fatalf("500 leaked: %v", b)
	}
	st, b = run(t, func(c *gin.Context) {
		Coded(c, 409, "scope_mismatch", "list does not hash", map[string]any{"tx_hash": "0xabc"})
	})
	if st != 409 || b["code"] != "scope_mismatch" || b["tx_hash"] != "0xabc" || b["message"] == "" {
		t.Fatalf("Coded: %v", b)
	}
	st, b = run(t, func(c *gin.Context) { Abort(c, 403, "operator only") })
	if st != 403 || b["code"] != "FORBIDDEN" {
		t.Fatalf("Abort: %v", b)
	}
}
