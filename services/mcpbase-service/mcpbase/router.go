// Registers the HTTP routes of the MCP registry.

package mcpbase

import (
	"time"

	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// proxyCallRL limits POST .../tools/:name/call per wallet — this route makes
// an outbound call to a customer's own base on the caller's behalf, so it
// gets its own budget separate from the platform's other rate limits.
// Created once at router registration, matching embassy's callRL.
var proxyCallRL = middleware.NewRateLimiter("mcpbase-proxy-call", 60, time.Minute)

// RegisterRoutes mounts the mcp-base endpoints. The /mcp-bases and /case-runs
// groups require a verified wallet (authMW); there is no consensus gate — runs
// work as soon as two bases exist.
//
// /embassy is the one group authenticated by API key instead: it is called by
// the on-prem runner, which holds an agst_ key rather than a wallet session.
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, authMW gin.HandlerFunc) {
	bases := v1.Group("/mcp-bases", authMW)
	{
		bases.POST("", h.CreateBase)
		bases.GET("", h.ListBases)
		bases.GET("/:id", h.GetBase)
		bases.PUT("/:id", h.UpdateBase)
		bases.DELETE("/:id", h.DeleteBase)
		bases.POST("/:id/check", h.CheckBase)
		// Pathfinder (E9 #12). /discover is the original path the TUI calls and
		// stays; /pathfinder is an alias with the identical response shape.
		bases.POST("/:id/discover", h.Discover)
		bases.POST("/:id/pathfinder", h.Discover)

		bases.POST("/:id/assignments", h.CreateAssignment)
		bases.GET("/:id/assignments", h.ListAssignments)
		bases.PUT("/:id/assignments/:aid", h.UpdateAssignment)
		bases.DELETE("/:id/assignments/:aid", h.DeleteAssignment)

		bases.GET("/:id/reports", h.ListReports)
		bases.GET("/:id/reports/:reportId", h.GetReport)

		// Server-side MCP proxy: the base's decrypted auth_token is used here
		// and only here — it never reaches the caller (see proxy.go).
		bases.GET("/:id/tools", h.ProxyListTools)
		bases.POST("/:id/tools/:name/call", proxyCallRL.WalletMiddleware(), h.ProxyCallTool)
	}
	runs := v1.Group("/case-runs", authMW)
	{
		runs.POST("", h.CreateCaseRun)
		runs.GET("", h.ListCaseRuns)
		runs.GET("/:id", h.GetCaseRun)
		runs.POST("/:id/attest", h.AttestRun)
	}
	emb := v1.Group("/embassy")
	{
		emb.GET("/sync", middleware.APIKeyAuth("read:assignments"), h.EmbassySync)
		emb.POST("/reports", middleware.APIKeyAuth("submit:report"), h.EmbassySubmitReport)
	}
}
