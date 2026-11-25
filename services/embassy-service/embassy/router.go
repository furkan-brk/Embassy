package embassy

import (
	"github.com/agenttale/embassy-service/apierr"
	"net/http"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the toolset REST + MCP endpoints on an existing
// router group structure. Shared between the monolith (PRIMARY mode) and the
// standalone embassysvc so the surface can't drift.
//
//   - v1: the authenticated /api/v1 group (dbReady applied by caller's group)
//   - root: the engine root for /mcp/:slug
func RegisterRoutes(v1 *gin.RouterGroup, root gin.IRouter, h *Handler, mh *MCPHandler,
	authMW, optionalAuth gin.HandlerFunc, isAdmin func(string) bool) {

	createRL := middleware.NewRateLimiter("toolset-create", 10, 1*time.Hour)
	callRL := middleware.NewRateLimiter("mcp-call", 120, 1*time.Minute)
	credRL := middleware.NewRateLimiter("foreign-credential", 30, 1*time.Hour)

	toolsets := v1.Group("/toolsets")
	toolsets.GET("", optionalAuth, h.ListToolSets)
	toolsets.GET("/:slug", optionalAuth, h.GetToolSet)
	// OpenAPI/MCP-server import is open to any authenticated wallet (v3.85) —
	// rate-limited (createRL, 10/hour/wallet) rather than admin-gated. SSRF
	// protection (netguard) and quota/spend-gate are already caller-agnostic,
	// so opening this up adds no new attack surface beyond "unlimited toolset
	// count per wallet", which the rate limit bounds per hour.
	toolsets.POST("", authMW, createRL.WalletMiddleware(), h.CreateToolSet)
	toolsets.POST("/import-mcp", authMW, createRL.WalletMiddleware(), h.ImportMCPToolSet)
	toolsets.POST("/import-lore", authMW, createRL.WalletMiddleware(), h.ImportLoreToolSet)
	// "Local command" (stdio) hardening: every stdio entry must resolve to an
	// admin-approved, version-pinned package (stdio_catalog.go). Resolving and
	// requesting are open to any wallet; approving is admin-only.
	toolsets.GET("/capabilities", authMW, h.StdioCapabilities)
	toolsets.POST("/stdio/resolve", authMW, h.ResolveStdioEntries)
	toolsets.POST("/stdio/requests", authMW, createRL.WalletMiddleware(), h.RequestStdioPackage)
	toolsets.GET("/stdio/catalog", authMW, middleware.AdminOnly(isAdmin), h.ListStdioCatalog)
	toolsets.POST("/stdio/catalog/:id/approve", authMW, middleware.AdminOnly(isAdmin), h.DecideStdioPackage(true))
	toolsets.POST("/stdio/catalog/:id/reject", authMW, middleware.AdminOnly(isAdmin), h.DecideStdioPackage(false))
	toolsets.POST("/infer", authMW, middleware.AdminOnly(isAdmin), createRL.WalletMiddleware(), h.InferToolSet)
	toolsets.POST("/:slug/publish", authMW, h.PublishToolSet)
	toolsets.POST("/:slug/tools/:toolId/approve", authMW, h.ApproveTool)
	toolsets.POST("/:slug/validate", authMW, h.ValidateToolSet)
	toolsets.POST("/:slug/resync", authMW, h.ResyncToolSet)
	toolsets.PUT("/:slug/tools", authMW, h.UpdateEnabledTools)
	toolsets.PUT("/:slug/credential", authMW, h.UpdateCredential)
	toolsets.PUT("/:slug/quota", authMW, h.UpdateQuota)
	// Platform-default marking (v3.85) — admin-only: a default toolset is
	// implicitly usable by every agent that hasn't explicitly opted out (see
	// authority.go).
	toolsets.PUT("/:slug/default", authMW, middleware.AdminOnly(isAdmin), h.UpdateDefault)
	toolsets.DELETE("/:slug", authMW, h.DeleteToolSet)
	toolsets.GET("/:slug/calls", authMW, h.ListCallLogs)
	toolsets.GET("/:slug/metrics", authMW, h.ToolSetMetrics)

	// Secrets for imported components (a Langflow node's API key). Owner-only by
	// construction: every call is for the signed-in wallet, and values are
	// write-only (the list shows names and a masked tail).
	creds := v1.Group("/foreign-credentials")
	creds.GET("", authMW, h.ListForeignCredentials)
	creds.PUT("/:name", authMW, credRL.WalletMiddleware(), h.PutForeignCredential)
	creds.DELETE("/:name", authMW, h.DeleteForeignCredential)

	// Agent → toolset grants (v3.67). Auth only: ownership is enforced in the
	// service layer, so no admin gate here. The wildcard is ":id" to match
	// agent-service's /agents/:id tree — gin panics on a name clash and both
	// mount on the same engine in monolith mode.
	agents := v1.Group("/agents")
	agents.GET("/:id/toolsets", authMW, h.ListAgentGrants)
	agents.POST("/:id/toolsets", authMW, h.CreateAgentGrant)
	agents.PATCH("/:id/toolsets/:slug", authMW, h.UpdateAgentGrant)
	agents.DELETE("/:id/toolsets/:slug", authMW, h.DeleteAgentGrant)

	// MCP wire endpoint. Auth is optional at the middleware layer (JWT context
	// or API key when present); tools/call enforces identity in the handler.
	root.POST("/mcp/:slug", middleware.OptionalAPIKeyAuth(), callRL.Middleware(), mh.Serve)
}

// SetupRouter creates the Gin engine for the standalone MCP Bridge Service
// (microservices mode, :8086).
func SetupRouter(h *Handler, mh *MCPHandler, isAdmin func(string) bool) *gin.Engine {
	return SetupRouterWithExtra(h, mh, isAdmin, nil)
}

// SetupRouterWithExtra creates the Gin engine and allows adjacent features to
// mount routes on the same authenticated /api/v1 group without making
// embassy import those packages.
func SetupRouterWithExtra(h *Handler, mh *MCPHandler, isAdmin func(string) bool,
	registerExtra func(v1 *gin.RouterGroup, authMW gin.HandlerFunc)) *gin.Engine {
	r := gin.New()
	middleware.ApplyTrustedProxies(r)
	r.Use(middleware.SecureLogger(), gin.Recovery())

	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Next()
	})

	dbReady := func(c *gin.Context) {
		if !database.IsReady() {
			apierr.Abort(c, http.StatusServiceUnavailable, "database not ready")
			return
		}
		c.Next()
	}

	auth := middleware.InternalAuth()
	optionalAuth := middleware.OptionalInternalAuth()

	v1 := r.Group("/api/v1")
	v1.Use(dbReady)
	mcpRoot := r.Group("", dbReady)
	RegisterRoutes(v1, mcpRoot, h, mh, auth, optionalAuth, isAdmin)
	if registerExtra != nil {
		registerExtra(v1, auth)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "embassysvc", "db_ready": database.IsReady()})
	})

	return r
}
