// HTTP routes of the panel API. This file serves the audit log, Dungeon Master, notifications, live events and the admin JSON-RPC.

package gateway

import (
	"net/http"
	"strconv"
	"strings"
)

// routeAudit serves the audit log, Dungeon Master, notifications, live events and the admin JSON-RPC.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeAudit(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// AUDIT (§6.1 + §16.2 EXPORT_CREATED event; GET is read-only so refresh/polling does not mutate the audit trail)
	if cleanPath == "/api/v1/audit" && method == http.MethodGet {
		q := r.URL.Query()
		var res map[string]any
		var err error
		objFilter := q.Get("agreement")
		if objFilter == "" {
			objFilter = q.Get("object")
		}
		order := q.Get("order")
		if order != "" && order != "asc" && order != "desc" {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return true
		}
		search, serr := newAuditSearch(q.Get("q"), q.Get("q_types"))
		if serr != nil {
			dr.respond(w, r, http.StatusOK, nil, serr)
			return true
		}
		if pager, ok := dr.ports.Audit.(auditPager); ok && (search.Text != "" || order == "desc" || q.Get("after") != "" || q.Get("limit") != "") {
			after, aerr := strconv.ParseInt(strings.TrimSpace("0"+q.Get("after")), 10, 64)
			limit, lerr := strconv.Atoi(strings.TrimSpace("0" + q.Get("limit")))
			if aerr != nil || lerr != nil || after < 0 || limit < 0 {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return true
			}
			if descending, ok := pager.(orderedAuditPager); ok && (order == "desc" || search.Text != "") {
				res, err = descending.queryPage(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"), after, limit, order == "desc", search)
			} else {
				res, err = pager.QueryEntriesPage(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"), after, limit)
			}
		} else {
			res, err = dr.ports.Audit.QueryEntries(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"))
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/audit/view" && method == http.MethodPost {
		// FR-U1: explicitly record when a user opens the audit screen once,
		// keeping GET /api/v1/audit read-only for automatic refreshes and paging.
		if dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{
				EventType: AuditEventAuditViewed,
				Actor:     actor,
				PayloadRefs: map[string]string{
					"request_id": RequestIDFromRequest(r),
					"source":     "panel",
				},
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"recorded": true})
		return true
	}
	if cleanPath == "/api/v1/audit/verify" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Audit.VerifyIntegrity(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/audit/export" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		if dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{
				EventType: AuditEventExportCreated,
				Actor:     actor,
				PayloadRefs: map[string]string{
					"request_id": RequestIDFromRequest(r),
				},
			})
		}
		res, err := dr.ports.Audit.ExportSigned(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	if strings.HasPrefix(cleanPath, dungeonMasterPrefix) {
		dr.handleDungeonMaster(w, r, cleanPath)
		return true
	}

	if strings.HasPrefix(cleanPath, "/api/v1/notifications") {
		dr.handleNotifications(w, r, cleanPath)
		return true
	}

	// EVENTS (SSE, §6.1 & §6.2)
	if cleanPath == "/api/v1/events" && method == http.MethodGet {
		if dr.eventsHandler != nil {
			dr.eventsHandler.ServeHTTP(w, r)
			return true
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		return true
	}

	// ADMIN JSON-RPC (§6.1 /admin/mcp)
	if cleanPath == "/admin/mcp" && method == http.MethodPost {
		if dr.adminMCP != nil {
			dr.adminMCP.ServeHTTP(w, r)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"status": "ok"}})
		return true
	}

	return false
}
