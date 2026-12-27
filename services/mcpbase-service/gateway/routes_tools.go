// HTTP routes of the panel API. This file serves the MCP tool catalogue: import, class and test call.

package gateway

import (
	"net/http"
)

// routeTools serves the MCP tool catalogue: import, class and test call.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeTools(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// MCP TOOLS (§6.1)
	if cleanPath == "/api/v1/mcp/services/import" && method == http.MethodPost {
		body, ok := decodeImportRequest(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.ImportService(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/mcp/services/import/confirm" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.ConfirmImport(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/mcp/services/discover" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.DiscoverServices(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/mcp/services/{id}/auth", cleanPath); ok && method == http.MethodPut {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.SetServiceAuth(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/mcp/services/{id}/resync", cleanPath); ok && method == http.MethodPost {
		res, err := dr.ports.MCPAdmin.ResyncService(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/mcp/tools" && method == http.MethodGet {
		q := r.URL.Query()
		res, err := dr.ports.MCPAdmin.ListTools(r.Context(), q.Get("class"), q.Get("agent"))
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/mcp/tools/{id}", cleanPath); ok && method == http.MethodPatch {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.UpdateTool(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/mcp/tools/{id}/test", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.MCPAdmin.TestTool(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	return false
}
