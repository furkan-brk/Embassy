// HTTP routes of the panel API. This file serves first-run setup and wallet sign-in.

package gateway

import (
	"net/http"
)

// routeSetup serves first-run setup and wallet sign-in.
// It reports whether the request matched one of its routes.
func (dr *DashboardRouter) routeSetup(w http.ResponseWriter, r *http.Request, cleanPath, method string) bool {
	// SETUP / COLD-START ONBOARDING (UC-01 / UC-B1 / F-GW-08)
	if (cleanPath == "/setup/init" || cleanPath == "/api/v1/setup/init") && method == http.MethodPost {
		dr.setupWizard.HandleInit(w, r)
		return true
	}
	if (cleanPath == "/setup/keys" || cleanPath == "/api/v1/setup/keys") && method == http.MethodPost {
		dr.setupWizard.HandleKeys(w, r)
		return true
	}
	if (cleanPath == "/setup/owner-typed-data" || cleanPath == "/api/v1/setup/owner-typed-data") && method == http.MethodGet {
		dr.setupWizard.HandleOwnerTypedData(w, r)
		return true
	}
	if (cleanPath == "/setup/register" || cleanPath == "/api/v1/setup/register") && method == http.MethodPost {
		dr.setupWizard.HandleRegister(w, r)
		return true
	}
	if (cleanPath == "/setup/unlock" || cleanPath == "/api/v1/setup/unlock") && method == http.MethodPost {
		dr.setupWizard.HandleUnlock(w, r)
		return true
	}
	if (cleanPath == "/setup/status" || cleanPath == "/api/v1/setup/status") && method == http.MethodGet {
		dr.setupWizard.HandleStatus(w, r)
		return true
	}

	// AUTH (§6.1)
	if cleanPath == "/api/v1/auth/nonce" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleNonce(w, r)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"nonce": "mock-nonce"})
		return true
	}
	if cleanPath == "/api/v1/auth/verify" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleVerify(w, r)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "mock-jwt", "role": "officer"})
		return true
	}
	if cleanPath == "/api/v1/auth/refresh" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleRefresh(w, r)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "mock-jwt-refreshed"})
		return true
	}

	return false
}
