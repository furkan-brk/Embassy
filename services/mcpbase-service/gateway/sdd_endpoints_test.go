package gateway

import (
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

// F-FND-02: every IDashboardAPI endpoint of SDD Table 14 is in the route
// matrix, except POST /api/v1/admin/mcp, which the node mounts at
// /admin/mcp outside the dashboard (embassyports README "SDD'den sapmalar").
func TestDashboardEndpointsOfSDDAreRouted(t *testing.T) {
	for _, e := range embassyports.DashboardEndpoints {
		if e.Path == "/api/v1/admin/mcp" {
			continue
		}
		found := false
		for _, r := range DefaultRouteMatrix {
			if r.Method == e.Method && r.Pattern == e.Path {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s %s is not in DefaultRouteMatrix", e.Method, e.Path)
		}
	}
}
