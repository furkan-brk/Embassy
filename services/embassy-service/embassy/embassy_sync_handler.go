// Internal endpoints mcpbase-service calls to add or remove a node's
// toolset.

package embassy

import (
	"github.com/agenttale/embassy-service/apierr"
	"net/http"
	"strconv"

	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
)

// EmbassySyncRequest is the POST /internal/embassy-sync payload: the split-mode
// wire form of ToolSetSync.SyncBase (mcpbase-service's HTTPToolSetSync). The
// McpBase is spelled out field by field because models.McpBase hides
// AuthTokenEnc from JSON, and the legacy ciphertext must travel for the
// credential migration (it is moved as is, never decrypted on the wire side).
type EmbassySyncRequest struct {
	BaseID         uint   `json:"base_id"`
	OwnerWallet    string `json:"owner_wallet"`
	Name           string `json:"name"`
	McpURL         string `json:"mcp_url"`
	AuthHeader     string `json:"auth_header"`
	LegacyTokenEnc string `json:"legacy_token_enc,omitempty"`
	Token          string `json:"token,omitempty"`
	Introspect     bool   `json:"introspect"`
}

// RegisterInternalRoutes mounts the McpBase → toolset sync endpoints on an
// /internal group the CALLER has already guarded with
// middleware.InternalServiceAuth. /internal/* is never routed by core-service
// or APISIX, so these are reachable only service-to-service.
func RegisterInternalRoutes(internal gin.IRouter, h *Handler) {
	internal.POST("/embassy-sync", h.InternalSyncBase)
	internal.DELETE("/embassy-sync/:baseID", h.InternalRemoveBase)
	internal.POST("/foreign-credentials/resolve", h.InternalResolveForeignCredentials)
}

// InternalSyncBase handles POST /internal/embassy-sync. A phase-2 (tools/list)
// failure is reported as 502 with synced=false; the row itself is committed.
func (h *Handler) InternalSyncBase(c *gin.Context) {
	var req EmbassySyncRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.BaseID == 0 || req.OwnerWallet == "" {
		apierr.JSON(c, http.StatusBadRequest, "base_id and owner_wallet are required")
		return
	}
	base := &models.McpBase{
		ID:           req.BaseID,
		OwnerWallet:  req.OwnerWallet,
		Name:         req.Name,
		McpURL:       req.McpURL,
		AuthHeader:   req.AuthHeader,
		AuthTokenEnc: req.LegacyTokenEnc,
	}
	if err := h.svc.SyncBase(c.Request.Context(), base, req.Token, req.Introspect); err != nil {
		apierr.Coded(c, http.StatusBadGateway, "", err.Error(), map[string]any{"synced": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{"synced": true})
}

// InternalRemoveBase handles DELETE /internal/embassy-sync/:baseID.
func (h *Handler) InternalRemoveBase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("baseID"), 10, 64)
	if err != nil || id == 0 {
		apierr.JSON(c, http.StatusBadRequest, "invalid base id")
		return
	}
	if err := h.svc.RemoveBase(c.Request.Context(), uint(id)); err != nil {
		apierr.JSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "removed"})
}
