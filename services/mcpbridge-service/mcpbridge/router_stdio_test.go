package mcpbridge

import "testing"

// gin panics at registration time on conflicting wildcard/static routes. The
// stdio catalog adds static segments (/capabilities, /stdio/...) beside
// /:slug, so building the real router is the regression test.
func TestRouter_StdioCatalogRoutesDoNotConflict(t *testing.T) {
	svc, _ := newStdioTestService(t)
	r := SetupRouter(&Handler{svc: svc}, &MCPHandler{}, func(string) bool { return false })
	want := map[string]bool{
		"GET /api/v1/toolsets/capabilities":                 false,
		"POST /api/v1/toolsets/stdio/resolve":               false,
		"POST /api/v1/toolsets/stdio/requests":              false,
		"GET /api/v1/toolsets/stdio/catalog":                false,
		"POST /api/v1/toolsets/stdio/catalog/:id/approve":   false,
		"POST /api/v1/toolsets/stdio/catalog/:id/reject":    false,
		"GET /api/v1/toolsets/:slug":                        false,
		"POST /api/v1/toolsets/:slug/tools/:toolId/approve": false,
	}
	for _, ri := range r.Routes() {
		k := ri.Method + " " + ri.Path
		if _, ok := want[k]; ok {
			want[k] = true
		}
	}
	for k, seen := range want {
		if !seen {
			t.Errorf("route not registered: %s", k)
		}
	}
}
