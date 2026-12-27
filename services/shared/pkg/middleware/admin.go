// Lets only admin wallets through.

package middleware

import (
	"net/http"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/gin-gonic/gin"
)

// AdminOnly gates a route to the ADMIN_WALLETS allowlist. There is no role
// column on User — env config is the single source of truth, so the check is
// injected as a predicate (config.Config.IsAdminWallet style) to keep this
// package free of a config import.
//
// Must run AFTER an auth middleware that sets "wallet" in the gin context;
// an unauthenticated request gets 401, a non-admin wallet 403.
func AdminOnly(isAdmin func(wallet string) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("wallet")
		wallet, _ := v.(string)
		if !ok || wallet == "" {
			httpx.Abort(c, http.StatusUnauthorized, "authentication required")
			return
		}
		if isAdmin == nil || !isAdmin(wallet) {
			httpx.Abort(c, http.StatusForbidden, "admin wallet required")
			return
		}
		c.Next()
	}
}
