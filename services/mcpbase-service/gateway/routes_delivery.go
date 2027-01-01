// HTTP routes of the panel API. This file serves report approvals, the outbox and received reports.

package gateway

import (
	"net/http"
	"strconv"
	"strings"
)

// routeDelivery serves report approvals, the outbox and received reports.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeDelivery(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// APPROVALS (§6.1 + Layer 2 ApprovalServiceGuard from F-GW-03)

	if cleanPath == "/api/v1/approvals" && method == http.MethodGet {
		q := r.URL.Query()
		var res map[string]any
		var err error
		if pager, ok := dr.ports.Approval.(approvalPager); ok && (q.Get("page") != "" || q.Get("size") != "" || q.Get("status") != "") {
			page := 1
			if raw := strings.TrimSpace(q.Get("page")); raw != "" {
				v, perr := strconv.Atoi(raw)
				if perr != nil || v < 1 {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return true
				}
				page = v
			}
			size := 20
			if raw := strings.TrimSpace(q.Get("size")); raw != "" {
				v, serr := strconv.Atoi(raw)
				if serr != nil || v < 1 {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return true
				}
				size = v
			}
			status := q.Get("status")
			if status == "" || status == "pending" {
				res, err = pager.ListApprovalsPage(r.Context(), page, size)
			} else if port, ok := pager.(*embassyApprovalPort); ok && (status == "approved" || status == "rejected") {
				res, err = port.approvalHistory(page, size, status)
			} else {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return true
			}
		} else {
			res, err = dr.ports.Approval.ListApprovals(r.Context())
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if reportID, ok := extractSingleParam("/api/v1/approvals/{reportId}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Approval.GetApproval(r.Context(), reportID)
		dr.respond(w, r, http.StatusOK, dr.withOffice(res), err)
		return true
	}
	if reportID, ok := extractSingleParam("/api/v1/approvals/{reportId}/decision", cleanPath); ok && method == http.MethodPost {
		if dr.resolver != nil {
			if err := dr.approvalGuard.AuthorizeApprovalDecision(r.Context(), actor, reportID); err != nil {
				WriteError(w, r, err)
				return true
			}
		}
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Approval.SubmitApprovalDecision(r.Context(), actor, reportID, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	// OUTBOX (§6.1)
	if cleanPath == "/api/v1/outbox" && method == http.MethodGet {
		res, err := dr.ports.Delivery.ListOutbox(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/outbox/{id}/retry", cleanPath); ok && method == http.MethodPost {
		res, err := dr.ports.Delivery.RetryOutbox(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	// INBOUND (§6.1)
	if cleanPath == "/api/v1/inbound" && method == http.MethodGet {
		res, err := dr.ports.Delivery.ListInbound(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == "/api/v1/inbound/lore/search" && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.SearchInboundLore(r.Context(), r.URL.Query().Get("q"))
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Delivery.GetInbound(r.Context(), id)
		dr.respond(w, r, http.StatusOK, dr.withOffice(res), err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/preview", cleanPath); ok && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.PreviewInbound(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/download", cleanPath); ok && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.DownloadInbound(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/dispute", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Delivery.DisputeInbound(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/lore", cleanPath); ok {
		if method == http.MethodPost {
			res, err := dr.ports.Delivery.AddInboundLore(r.Context(), actor, id)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodDelete {
			res, err := dr.ports.Delivery.RemoveInboundLore(r.Context(), actor, id)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}

	return false
}
