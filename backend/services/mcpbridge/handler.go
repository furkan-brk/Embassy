package mcpbridge

import (
	"errors"
	"net/http"

	"github.com/agentstore/backend/pkg/database"
	"github.com/agentstore/backend/pkg/models"
	"github.com/gin-gonic/gin"
)

// Handler exposes the toolset management REST surface.
type Handler struct {
	svc     *Service
	isAdmin func(wallet string) bool
}

// NewHandler wires the REST handler. isAdmin is the ADMIN_WALLETS predicate
// from config — toolset creation is admin-gated, ownership operations are not.
func NewHandler(svc *Service, isAdmin func(string) bool) *Handler {
	return &Handler{svc: svc, isAdmin: isAdmin}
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
	var logs []models.ToolCallLog
	if err := database.DB.Where("tool_set_id = ?", ts.ID).
		Order("created_at DESC").Limit(200).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"calls": logs})
}
