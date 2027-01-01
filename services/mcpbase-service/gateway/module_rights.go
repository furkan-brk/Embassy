// Refuses a request when the node's licence does not cover its module.

package gateway

import (
	"net/http"
	"strings"

	"github.com/agenttale/shared/pkg/nodelicense"
)

func (dr *DashboardRouter) checkModule(method, path string) error {
	group, _, _ := strings.Cut(strings.TrimPrefix(path, "/api/v1/"), "/")
	module := nodelicense.EmbassyNode
	switch group {
	case "jobs", "outbox", "inbound":
		module = nodelicense.EmbassyDelivery
	case "links", "links-v2", "templates", "agreements", "policies":
		module = nodelicense.EmbassyAgreement
	case "mcp", "assignments", "runs", "approvals", "tools", "toolsets":
		module = nodelicense.EmbassyTools
	}
	if path == "/health" || path == "/api/v1/health" || method == http.MethodOptions {
		return nil
	}
	action := nodelicense.Change
	if method == http.MethodGet || method == http.MethodHead || path == chatPath || group == "notifications" || group == "dungeon-master" || strings.HasSuffix(path, "/xlsx/view") {
		action = nodelicense.Read
		if strings.HasSuffix(path, "/export") {
			action = nodelicense.Export
		}
	}
	return dr.license.Check(module, action)
}
