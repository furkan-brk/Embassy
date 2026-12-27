// HTTP handlers for the approved package catalogue and its admin decisions.

package embassy

import (
	"github.com/agenttale/embassy-service/apierr"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// StdioCapabilities handles GET /api/v1/toolsets/capabilities. The frontend
// uses it to hide the "local command" UI on deployments with no runner (prod
// today), so it never offers an option that has no backend.
func (h *Handler) StdioCapabilities(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"stdio_enabled": h.svc.StdioRunnerConfigured(),
		"commands":      []string{"npx", "uvx", "deno"},
	})
}

type resolveEntry struct {
	Key     string   `json:"key"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// ResolveStdioEntries handles POST /api/v1/toolsets/stdio/resolve: batch
// resolution of `.mcp.json` entries against the approved-package catalog.
func (h *Handler) ResolveStdioEntries(c *gin.Context) {
	var req struct {
		Entries []resolveEntry `json:"entries" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Entries) > 50 {
		apierr.JSON(c, http.StatusBadRequest, "at most 50 entries per request")
		return
	}
	out := make([]gin.H, 0, len(req.Entries))
	for _, e := range req.Entries {
		r := h.svc.ResolveStdio(e.Command, e.Args)
		out = append(out, gin.H{"key": e.Key, "resolution": r})
	}
	c.JSON(http.StatusOK, gin.H{"results": out})
}

// RequestStdioPackage handles POST /api/v1/toolsets/stdio/requests.
func (h *Handler) RequestStdioPackage(c *gin.Context) {
	var req struct {
		Command string   `json:"command" binding:"required"`
		Args    []string `json:"args"`
		Note    string   `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	row, err := h.svc.RequestStdioPackage(c.GetString("wallet"), req.Command, req.Args, req.Note)
	if err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"package": row})
}

// ListStdioCatalog handles GET /api/v1/toolsets/stdio/catalog (admin).
func (h *Handler) ListStdioCatalog(c *gin.Context) {
	rows, err := h.svc.ListStdioPackages(c.Query("status"))
	if err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"packages": rows})
}

// DecideStdioPackage handles POST /api/v1/toolsets/stdio/catalog/:id/(approve|reject)
// (admin). decide is bound per route.
func (h *Handler) DecideStdioPackage(approve bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			apierr.JSON(c, http.StatusBadRequest, "invalid id")
			return
		}
		var up StdioPackageUpdate
		if c.Request.ContentLength != 0 {
			if err := c.ShouldBindJSON(&up); err != nil {
				apierr.JSON(c, http.StatusBadRequest, err.Error())
				return
			}
		}
		row, err := h.svc.DecideStdioPackage(c.GetString("wallet"), uint(id), approve, up)
		if err != nil {
			apierr.JSON(c, statusFor(err), err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"package": row})
	}
}
