// HTTP routes of the panel API. This file serves node health, identity, settings and Officers.

package gateway

import (
	"context"
	"net/http"
)

// routeNode serves node health, identity, settings and Officers.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeNode(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// HEALTH & NODE (§6.1, F-GW-06)
	if (cleanPath == "/health" || cleanPath == "/api/v1/health") && method == http.MethodGet {
		if dr.healthMonitor != nil {
			dr.healthMonitor.ServeHTTP(w, r)
			return true
		}
		res, err := dr.ports.Node.GetHealth(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/node" && method == http.MethodGet {
		res, err := dr.ports.Node.GetNode(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/node/register" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.RegisterNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/node/rotate-key" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.RotateNodeKey(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/node/deregister" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.DeregisterNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	if cleanPath == "/api/v1/node/update" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.UpdateNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/node/freeze" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.FreezeNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	// SETTINGS & OFFICERS (§6.1)
	if cleanPath == "/api/v1/settings" {
		if method == http.MethodGet {
			res, err := dr.ports.Node.GetSettings(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPut {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Node.UpdateSettings(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}
	if cleanPath == "/api/v1/settings/llm/test" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Node.TestLLM(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/officers" {
		if method == http.MethodGet {
			res, err := dr.ports.Node.ListOfficers(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPut {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Node.UpdateOfficers(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}

	if cleanPath == "/api/v1/node/overview" && method == http.MethodGet {
		port, ok := dr.ports.Node.(interface {
			Overview(context.Context) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return true
		}
		res, err := port.Overview(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	return false
}
