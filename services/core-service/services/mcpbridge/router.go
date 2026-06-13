package mcpbridge

import (
	"net/http"
	"time"

	"github.com/agentstore/backend/pkg/database"
	"github.com/agentstore/backend/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes mounts the toolset REST + MCP endpoints on an existing
// router group structure. Shared between the monolith (PRIMARY mode) and the
// standalone mcpbridgesvc so the surface can't drift.
//
//   - v1: the authenticated /api/v1 group (dbReady applied by caller's group)
//   - root: the engine root for /mcp/:slug
func RegisterRoutes(v1 *gin.RouterGroup, root gin.IRouter, h *Handler, mh *MCPHandler,
	ch *ConnectorHandler, authMW, optionalAuth gin.HandlerFunc, isAdmin func(string) bool) {

	createRL := middleware.NewRateLimiter(10, 1*time.Hour)
	callRL := middleware.NewRateLimiter(120, 1*time.Minute)

	toolsets := v1.Group("/toolsets")
	toolsets.GET("", optionalAuth, h.ListToolSets)
	toolsets.GET("/:slug", optionalAuth, h.GetToolSet)
	toolsets.POST("", authMW, middleware.AdminOnly(isAdmin), createRL.WalletMiddleware(), h.CreateToolSet)
	toolsets.POST("/infer", authMW, middleware.AdminOnly(isAdmin), createRL.WalletMiddleware(), h.InferToolSet)
	toolsets.POST("/:slug/publish", authMW, h.PublishToolSet)
	toolsets.POST("/:slug/tools/:toolId/approve", authMW, h.ApproveTool)
	toolsets.POST("/:slug/validate", authMW, h.ValidateToolSet)
	toolsets.PUT("/:slug/credential", authMW, h.UpdateCredential)
	toolsets.PUT("/:slug/quota", authMW, h.UpdateQuota)
	toolsets.DELETE("/:slug", authMW, h.DeleteToolSet)
	toolsets.GET("/:slug/calls", authMW, h.ListCallLogs)
	toolsets.GET("/:slug/metrics", authMW, h.ToolSetMetrics)

	// Connector tunnels (v3.19) — admin-managed customer-side agents.
	connectors := v1.Group("/connectors", authMW, middleware.AdminOnly(isAdmin))
	connectors.POST("", ch.CreateConnector)
	connectors.GET("", ch.ListConnectors)
	connectors.DELETE("/:id", ch.DeleteConnector)

	// MCP wire endpoint. Auth is optional at the middleware layer (JWT context
	// or API key when present); tools/call enforces identity in the handler.
	root.POST("/mcp/:slug", middleware.OptionalAPIKeyAuth(), callRL.Middleware(), mh.Serve)

	// Connector WS endpoint — token-authenticated inside ServeWS.
	root.GET("/connector/ws", ch.ServeWS)
}

// SetupRouter creates the Gin engine for the standalone MCP Bridge Service
// (microservices mode, :8086).
func SetupRouter(h *Handler, mh *MCPHandler, ch *ConnectorHandler, isAdmin func(string) bool) *gin.Engine {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Next()
	})

	dbReady := func(c *gin.Context) {
		if !database.IsReady() {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "database not ready"})
			return
		}
		c.Next()
	}

	auth := middleware.InternalAuth()
	optionalAuth := middleware.OptionalInternalAuth()

	v1 := r.Group("/api/v1")
	v1.Use(dbReady)
	mcpRoot := r.Group("", dbReady)
	RegisterRoutes(v1, mcpRoot, h, mh, ch, auth, optionalAuth, isAdmin)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "mcpbridgesvc", "db_ready": database.IsReady()})
	})

	return r
}
