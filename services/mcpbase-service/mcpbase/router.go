package mcpbase

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the mcp-base endpoints. All routes require a verified
// wallet (authMW); there is no consensus gate — runs work as soon as two bases
// exist.
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, authMW gin.HandlerFunc) {
	bases := v1.Group("/mcp-bases", authMW)
	{
		bases.POST("", h.CreateBase)
		bases.GET("", h.ListBases)
		bases.GET("/:id", h.GetBase)
		bases.PUT("/:id", h.UpdateBase)
		bases.DELETE("/:id", h.DeleteBase)
		bases.POST("/:id/check", h.CheckBase)
		bases.POST("/:id/discover", h.Discover)
	}
	runs := v1.Group("/case-runs", authMW)
	{
		runs.POST("", h.CreateCaseRun)
		runs.GET("", h.ListCaseRuns)
		runs.GET("/:id", h.GetCaseRun)
		runs.POST("/:id/attest", h.AttestRun)
	}
}
