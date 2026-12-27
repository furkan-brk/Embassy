// HTTP routes of the panel API. This file serves agent assignments and their runs.

package gateway

import (
	"context"
	"net/http"
)

// routeExecution serves agent assignments and their runs.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeExecution(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// ASSIGNMENTS & RUNS (§6.1)
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/assignments", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Execution.CreateAssignment(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/assignments/{id}/trigger", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Execution.TriggerAssignment(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/assignments/{id}", cleanPath); ok && method == http.MethodDelete {
		res, err := dr.ports.Execution.RemoveAssignment(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/runs" && method == http.MethodGet {
		res, err := dr.ports.Execution.ListRuns(r.Context(), r.URL.Query().Get("assignment"))
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/runs/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Execution.GetRun(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	if cleanPath == "/api/v1/assignments" && method == http.MethodGet {
		port, ok := dr.ports.Execution.(interface {
			ListAssignments(context.Context) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return true
		}
		res, err := port.ListAssignments(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	return false
}
