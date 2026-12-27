// Registers the admin routes for model settings.

package aiconfig

import (
	"errors"
	"net/http"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the admin AI-configuration surface on g:
//
//	GET  /ai-config        -> every registered slot + masked active config
//	POST /ai-config        -> save one slot (SaveInput)
//	POST /ai-config/test   -> live-ping a provider (TestInput)
//
// All three sit behind middleware.AdminOnly(isAdmin) — the same generic
// admin gate lore-service's v3.77 admin surface used, no Lore coupling.
func RegisterRoutes(g *gin.RouterGroup, r *Resolver, isAdmin func(string) bool) {
	adm := g.Group("/ai-config", middleware.AdminOnly(isAdmin))
	adm.GET("", func(c *gin.Context) {
		view, err := r.View(c.Request.Context())
		if err != nil {
			httpx.JSON(c, http.StatusInternalServerError, err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"slots": view})
	})
	adm.POST("", func(c *gin.Context) {
		var in SaveInput
		if err := c.ShouldBindJSON(&in); err != nil {
			httpx.JSON(c, http.StatusBadRequest, err.Error())
			return
		}
		wallet := c.GetString("wallet")
		view, err := r.Save(c.Request.Context(), wallet, in)
		if err != nil {
			httpx.JSON(c, statusFor(err), err.Error())
			return
		}
		c.JSON(http.StatusOK, view)
	})
	adm.POST("/test", func(c *gin.Context) {
		var in TestInput
		if err := c.ShouldBindJSON(&in); err != nil {
			httpx.JSON(c, http.StatusBadRequest, err.Error())
			return
		}
		c.JSON(http.StatusOK, r.Test(c.Request.Context(), in))
	})
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrValidation), errors.Is(err, ErrUnknownSlot):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
