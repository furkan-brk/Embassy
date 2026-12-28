package gateway

import (
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

// F-FND-02: every IDashboardAPI endpoint of SDD v4 Table 14 is routed in DefaultRouteMatrix.
func TestDashboardEndpointsOfSDDAreRouted(t *testing.T) {
	for _, e := range embassyports.DashboardEndpoints {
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
