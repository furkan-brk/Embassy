package mcpbase

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// TestRegisterRoutes guards against a gin wildcard conflict panic: /:id/reports
// and /:id/assignments introduce a second parameter segment under an existing
// one, which gin rejects at registration time if the names ever diverge.
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	noop := func(c *gin.Context) { c.Next() }
	RegisterRoutes(r.Group("/api/v1"), NewHandler(nil), noop)

	want := map[string]string{
		"POST /api/v1/mcp-bases/:id/assignments":        "",
		"GET /api/v1/mcp-bases/:id/assignments":         "",
		"PUT /api/v1/mcp-bases/:id/assignments/:aid":    "",
		"DELETE /api/v1/mcp-bases/:id/assignments/:aid": "",
		"GET /api/v1/mcp-bases/:id/reports":             "",
		"GET /api/v1/mcp-bases/:id/reports/:reportId":   "",
		"GET /api/v1/embassy/sync":                      "",
		"POST /api/v1/embassy/reports":                  "",
		"GET /api/v1/mcp-bases/:id/tools":               "",
		"POST /api/v1/mcp-bases/:id/tools/:name/call":   "",
		// Pre-existing routes must survive the additions.
		"GET /api/v1/mcp-bases":            "",
		"POST /api/v1/case-runs":           "",
		"POST /api/v1/mcp-bases/:id/check": "",
		// Pathfinder: the original route the TUI calls plus the new alias.
		"POST /api/v1/mcp-bases/:id/discover":   "",
		"POST /api/v1/mcp-bases/:id/pathfinder": "",
	}
	for _, ri := range r.Routes() {
		delete(want, ri.Method+" "+ri.Path)
	}
	for missing := range want {
		t.Errorf("route not registered: %s", missing)
	}
}
