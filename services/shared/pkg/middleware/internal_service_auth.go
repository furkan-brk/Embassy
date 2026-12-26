// Package middleware exposes Gin handlers shared across services.
//
// internal_service_auth.go adds defense-in-depth to /internal/* routes.
// Those routes (cross-service calls like credit deduction, agent lookup)
// carry no JWT/API-key auth of their own — they have always relied solely on
// network isolation: microservice ports are meant to be reachable only from
// the gateway/monolith over a private network, never from the public
// internet. That assumption has no enforcement inside the Go code itself; a
// misconfigured deployment (a port accidentally published, a proxy rule
// change) would leave credit deduction/grant and agent data open to anyone.
//
// InternalServiceAuth closes that gap with a shared-secret header, checked in
// constant time, so a network-isolation failure alone is not enough to reach
// these routes.
package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/gin-gonic/gin"
)

// InternalServiceTokenHeader is the header inter-service HTTP clients set
// with the shared INTERNAL_SERVICE_TOKEN value (see
// shared/pkg/httputil.InternalToken and shared/pkg/config.Config.InternalServiceToken).
const InternalServiceTokenHeader = "X-Internal-Service-Token"

// InternalServiceAuth returns a Gin middleware that rejects any request whose
// X-Internal-Service-Token header doesn't match token. Mount this on every
// /internal route group.
//
// token is expected to always be non-empty in practice: config.Load() fails
// fast in production if INTERNAL_SERVICE_TOKEN is left at its dev default,
// and every environment (including local dev) gets at least that shared dev
// default — so callers and this middleware are never out of sync.
func InternalServiceAuth(token string) gin.HandlerFunc {
	tokenBytes := []byte(token)
	return func(c *gin.Context) {
		got := c.GetHeader(InternalServiceTokenHeader)
		if got == "" || subtle.ConstantTimeCompare([]byte(got), tokenBytes) != 1 {
			httpx.Abort(c, http.StatusUnauthorized, "invalid internal service token")
			return
		}
		c.Next()
	}
}
