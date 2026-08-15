package mcpbridge

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
)

// Handler exposes the toolset management REST surface.
type Handler struct {
	svc     *Service
	exec    *Executor
	infer   InferenceClient
	isAdmin func(wallet string) bool
}

// NewHandler wires the REST handler. isAdmin is the ADMIN_WALLETS predicate
// from config — toolset creation is admin-gated, ownership operations are not.
// infer may be nil (schema inference endpoints return 503).
func NewHandler(svc *Service, exec *Executor, infer InferenceClient, isAdmin func(string) bool) *Handler {
	return &Handler{svc: svc, exec: exec, infer: infer, isAdmin: isAdmin}
}

func (h *Handler) admin(c *gin.Context) bool {
	return h.isAdmin != nil && h.isAdmin(c.GetString("wallet"))
}

// statusFor maps service errors to HTTP codes.
func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden
	default:
		return http.StatusBadRequest
	}
}

// CreateToolSet handles POST /api/v1/toolsets (admin only — enforced by the
// AdminOnly middleware on the route).
func (h *Handler) CreateToolSet(c *gin.Context) {
	var req ImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, defs, err := h.svc.ImportFromSpec(c.GetString("wallet"), req)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs})
}

// ImportMCPRequest is the POST /api/v1/toolsets/import-mcp payload.
type ImportMCPRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	McpURL      string `json:"mcp_url" binding:"required"`
	// AuthParamName is the header carrying AuthToken (default Authorization);
	// AuthToken is sent verbatim, so a bearer token includes the "Bearer "
	// prefix. Stored AES-GCM encrypted, never returned.
	AuthParamName string `json:"auth_param_name"`
	AuthToken     string `json:"auth_token"`
	// EnabledTools optionally restricts which upstream tools are callable.
	// Omitted/empty exposes all of them.
	EnabledTools []string `json:"enabled_tools"`
}

// ImportMCPToolSet handles POST /api/v1/toolsets/import-mcp (admin only —
// enforced by the AdminOnly middleware on the route). Sibling of CreateToolSet
// for upstreams that already speak MCP; same response shape.
func (h *Handler) ImportMCPToolSet(c *gin.Context) {
	var req ImportMCPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, err := h.svc.ImportFromMCP(c.Request.Context(), c.GetString("wallet"),
		req.Name, req.Description, req.McpURL, req.AuthParamName, req.AuthToken, req.EnabledTools)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	_, defs, err := h.svc.GetBySlug(ts.Slug)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs})
}

// ListToolSets handles GET /api/v1/toolsets — published plus the caller's own.
func (h *Handler) ListToolSets(c *gin.Context) {
	sets, err := h.svc.ListToolSets(c.GetString("wallet"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolsets": sets})
}

// GetToolSet handles GET /api/v1/toolsets/:slug.
func (h *Handler) GetToolSet(c *gin.Context) {
	ts, defs, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	wallet := c.GetString("wallet")
	if ts.Visibility != "published" && ts.OwnerWallet != wallet && !h.admin(c) {
		c.JSON(http.StatusNotFound, gin.H{"error": "toolset not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts, "tools": defs})
}

// PublishToolSet handles POST /api/v1/toolsets/:slug/publish.
func (h *Handler) PublishToolSet(c *gin.Context) {
	ts, err := h.svc.Publish(c.GetString("wallet"), c.Param("slug"), h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts})
}

// UpdateCredential handles PUT /api/v1/toolsets/:slug/credential (owner only).
func (h *Handler) UpdateCredential(c *gin.Context) {
	var req struct {
		Credential    string `json:"credential"`
		AuthType      string `json:"auth_type"`
		AuthLocation  string `json:"auth_location"`
		AuthParamName string `json:"auth_param_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.svc.UpdateCredential(c.GetString("wallet"), c.Param("slug"),
		req.Credential, req.AuthType, req.AuthLocation, req.AuthParamName)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// DeleteToolSet handles DELETE /api/v1/toolsets/:slug (owner or admin).
func (h *Handler) DeleteToolSet(c *gin.Context) {
	if err := h.svc.DeleteToolSet(c.GetString("wallet"), c.Param("slug"), h.admin(c)); err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// InferToolSet handles POST /api/v1/toolsets/infer (admin only) — derives
// pending tool definitions from endpoint samples via the LLM.
func (h *Handler) InferToolSet(c *gin.Context) {
	if h.infer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "schema inference requires a configured Claude API key"})
		return
	}
	var req InferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, defs, err := h.svc.InferToolSet(c.Request.Context(), c.GetString("wallet"), req, h.infer)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs, "note": "tools are pending — approve each before use"})
}

// ApproveTool handles POST /api/v1/toolsets/:slug/tools/:toolId/approve
// (owner or admin) — activates a pending/broken tool.
func (h *Handler) ApproveTool(c *gin.Context) {
	toolID, err := strconv.ParseUint(c.Param("toolId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad tool id"})
		return
	}
	def, err := h.svc.ApproveTool(c.GetString("wallet"), c.Param("slug"), uint(toolID), h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tool": def})
}

// ValidateToolSet handles POST /api/v1/toolsets/:slug/validate (owner or
// admin) — runs the safe health probe immediately.
func (h *Handler) ValidateToolSet(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	checked, broken, err := h.svc.ValidateToolSet(c.Request.Context(), h.exec, ts.Slug)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"checked": checked, "broken": broken})
}

// ListCallLogs handles GET /api/v1/toolsets/:slug/calls (owner or admin) —
// the audit trail backing abuse triage.
func (h *Handler) ListCallLogs(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	q := database.DB.Where("tool_set_id = ?", ts.ID)
	// Optional status filter for triage. "spend-failed" is a reconciliation
	// view: those rows served ok but their charge missed (status="ok",
	// spend_tx_ref="spend-failed"), so they're filtered on the tx ref column.
	switch st := c.Query("status"); st {
	case "":
		// no filter
	case "spend-failed":
		q = q.Where("spend_tx_ref = ?", "spend-failed")
	default:
		q = q.Where("status = ?", st)
	}
	var logs []models.ToolCallLog
	if err := q.Order("created_at DESC").Limit(200).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"calls": logs})
}

// ToolSetMetrics handles GET /api/v1/toolsets/:slug/metrics (owner or admin) —
// call/error/spend/quota aggregates backing the toolset dashboard.
func (h *Handler) ToolSetMetrics(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	m, err := computeMetrics(c.Request.Context(), ts, time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "metrics query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"metrics": m})
}

// UpdateQuota handles PUT /api/v1/toolsets/:slug/quota (owner or admin) — sets
// the per-period credit budget caps (0 = unlimited).
func (h *Handler) UpdateQuota(c *gin.Context) {
	var req struct {
		DailyCreditQuota   *int64 `json:"daily_credit_quota"`
		MonthlyCreditQuota *int64 `json:"monthly_credit_quota"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, err := h.svc.UpdateQuota(c.GetString("wallet"), c.Param("slug"), req.DailyCreditQuota, req.MonthlyCreditQuota, h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts})
}
