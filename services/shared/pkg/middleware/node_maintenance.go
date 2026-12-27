// Refuses new work while the node is being upgraded.

package middleware

import (
	"net/http"

	"github.com/agenttale/shared/pkg/nodeupgrade"
	"github.com/gin-gonic/gin"
)

// NodeMaintenance keeps probe endpoints available while admission is closed.
func NodeMaintenance() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.URL.Path {
		case "/health", "/health/full", "/api/v1/finter/health":
			c.Next()
			return
		}
		release, err := nodeupgrade.FromEnv().Enter()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"code": "NODE_UPGRADE_IN_PROGRESS"})
			return
		}
		defer release()
		c.Next()
	}
}
