// HTTP routes of the panel API. This file serves report templates and agreements.

package gateway

import (
	"context"
	"net/http"
)

// routeAgreements serves report templates and agreements.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeAgreements(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	// TEMPLATES (§6.1)
	if cleanPath == "/api/v1/templates/workspace" && (method == http.MethodGet || method == http.MethodPost) {
		port, ok := dr.ports.Agreement.(interface {
			TemplateWorkspace(context.Context, string, map[string]any) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return true
		}
		var req map[string]any
		if method == http.MethodPost {
			req, ok = decodeJSONMap(w, r)
			if !ok || req == nil {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return true
			}
		}
		res, err := port.TemplateWorkspace(r.Context(), actor, req)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if cleanPath == templateFileRoute && method == http.MethodPost {
		dr.templateFromFile(w, r)
		return true
	}
	if cleanPath == "/api/v1/templates" {
		if method == http.MethodGet {
			res, err := dr.ports.Agreement.ListTemplates(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Agreement.CreateTemplate(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}
	if id, ok := extractSingleParam("/api/v1/templates/{id}/versions", cleanPath); ok {
		if method == http.MethodGet {
			res, err := dr.ports.Agreement.ListTemplateVersions(r.Context(), id)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Agreement.CreateTemplateVersion(r.Context(), actor, id, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}

	// AGREEMENTS (§6.1)
	if cleanPath == "/api/v1/agreements" {
		if method == http.MethodGet {
			q := r.URL.Query()
			res, err := dr.ports.Agreement.ListAgreements(r.Context(), q.Get("status"), q.Get("counterparty"), q.Get("page"))
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return true
			}
			res, err := dr.ports.Agreement.ProposeAgreement(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return true
		}
	}
	if cleanPath == "/api/v1/agreements/drafts" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.CreateAgreementDraft(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Agreement.GetAgreement(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.DecideAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/withdraw", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.WithdrawAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/cancel-request", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.RequestCancelAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/change-request", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.RequestChangeAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/lore", cleanPath); ok && method == http.MethodPatch {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return true
		}
		res, err := dr.ports.Agreement.SetAgreementLore(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return true
	}

	return false
}
