// HTTP routes of the panel API. This file serves partner nodes, tool links, remote jobs and job policies.

package gateway

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// routeFederation serves partner nodes, tool links, remote jobs and job policies.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeFederation(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	if peer, ok := extractSingleParam("/api/v1/jobs/{id}", cleanPath); ok && method == http.MethodGet {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return true
		}
		id := uint(num)
		res, err := dr.ports.Federation.Job(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if peer, ok := extractSingleParam("/api/v1/jobs/{id}/cancel", cleanPath); ok && method == http.MethodPost {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return true
		}
		id := uint(num)
		res, err := dr.ports.Federation.CancelJob(r.Context(), actor, id)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "JOB_CANCEL_REQUESTED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if peer, ok := extractSingleParam("/api/v1/links/{id}/scope", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.AttachScope(r.Context(), actor, peer, body)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "LINK_SCOPE_ATTACHED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/policies" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListPolicies(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/policies" && method == http.MethodPut {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.PutPolicy(r.Context(), actor, body)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "POLICY_UPDATED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if peer, ok := extractSingleParam("/api/v1/policies/{id}", cleanPath); ok && method == http.MethodDelete {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return true
		}
		id := uint(num)
		res, err := dr.ports.Federation.DeletePolicy(r.Context(), actor, id)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "POLICY_DELETED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	// PEERS & DIRECTORY (§6.1)
	if cleanPath == "/api/v1/peers" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListPeers(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/peers/pair" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.PairPeer(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if peer, ok := extractSingleParam("/api/v1/peers/{wallet}/confirm", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.ConfirmPeer(r.Context(), actor, peer, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if peer, ok := extractSingleParam("/api/v1/peers/{wallet}/revoke", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.RevokePeer(r.Context(), actor, peer, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/directory" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListDirectory(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	// FEDERATION LINKS & JOBS (§6.1)
	if id, ok := extractSingleParam("/api/v1/links-v2/{id}/capabilities", cleanPath); ok && method == http.MethodGet {
		port, ok := dr.ports.Federation.(interface {
			LinkCapabilities(context.Context, string) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return true
		}
		res, err := port.LinkCapabilities(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if method == http.MethodPost && (cleanPath == "/api/v1/links-v2" || strings.HasPrefix(cleanPath, "/api/v1/links-v2/")) {
		id, decision := extractSingleParam("/api/v1/links-v2/{id}/decision", cleanPath)
		if !decision && cleanPath != "/api/v1/links-v2" {
			http.NotFound(w, r)
			return true
		}
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		if body["terms"] == nil {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return true
		}
		var res map[string]any
		var err error
		if decision {
			res, err = dr.ports.Federation.DecideLink(r.Context(), actor, id, body)
		} else {
			res, err = dr.ports.Federation.CreateLink(r.Context(), actor, body)
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/links" {
		if method == http.MethodGet {
			res, err := dr.ports.Federation.ListLinks(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Federation.CreateLink(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.DecideLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/grant", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.GrantLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/revoke", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.RevokeLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/jobs" || cleanPath == "/api/v1/jobs/approvals/pending" {
		if method == http.MethodGet {
			q := r.URL.Query()
			var before, limit uint64
			var err error
			if q.Has("before") {
				before, err = strconv.ParseUint(q.Get("before"), 10, 32)
			}
			if err == nil && q.Has("limit") {
				limit, err = strconv.ParseUint(q.Get("limit"), 10, 16)
			}
			if err != nil || limit > 200 {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return true
			}
			if cleanPath == "/api/v1/jobs/approvals/pending" {
				var summary bool
				if q.Has("summary") {
					summary, err = strconv.ParseBool(q.Get("summary"))
				}
				if err != nil || (q.Has("limit") && limit == 0) {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return true
				}
				res, err := dr.ports.Federation.PendingJobs(r.Context(), actor, uint(before), int(limit), summary)
				dr.respond(w, r, http.StatusOK, res, err)
				return true
			}
			res, err := dr.ports.Federation.ListJobs(r.Context(), actor, q.Get("direction"), uint(before), int(limit))
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPost && cleanPath == "/api/v1/jobs" {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Federation.CreateJob(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}

	if id, ok := extractSingleParam("/api/v1/jobs/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Federation.DecideJob(r.Context(), actor, id, body)
		if err == nil && res["status"] != nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "JOB_STATUS_CHANGED", Actor: actor, PayloadRefs: map[string]string{"row_id": id}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	return false
}
