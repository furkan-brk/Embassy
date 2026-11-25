package embassyjobs

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// NodeHandler is the node registration surface (E9 #20). Identity is the
// gateway-injected wallet (middleware.InternalAuth), like the jobs API; every
// mutating call is operator-only (ADMIN_WALLETS).
type NodeHandler struct {
	Svc     *NodeService
	IsAdmin func(wallet string) bool
}

// RegisterNodeRoutes mounts /embassy/node on an authenticated /api/v1 group.
//
//	GET    /embassy/node             node state + gas + key alarm (any signed-in wallet)
//	GET    /embassy/node/register-typed-data?owner=0x…  operator: installs the key, returns the RegisterNode typed data
//	POST   /embassy/node/register    operator: {displayName, blobEndpoint, owner, ownerDeadline, ownerSig}
//	PUT    /embassy/node             operator: {displayName?, blobEndpoint?}
//	POST   /embassy/node/rotate-key  operator: {compromised}
//	DELETE /embassy/node             operator: {confirm: "<node address>"}
func RegisterNodeRoutes(v1 *gin.RouterGroup, h *NodeHandler, authMW gin.HandlerFunc) {
	g := v1.Group("/embassy/node", authMW)
	g.GET("", h.get)
	op := g.Group("", h.operatorOnly)
	op.GET("/register-typed-data", h.registerTypedData)
	op.POST("/register", h.register)
	op.PUT("", h.update)
	op.POST("/rotate-key", h.rotate)
	op.DELETE("", h.deregister)
}

func (h *NodeHandler) operatorOnly(c *gin.Context) {
	if h.IsAdmin == nil || !h.IsAdmin(c.GetString("wallet")) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "operator only", "code": "forbidden"})
		return
	}
	c.Next()
}

func (h *NodeHandler) get(c *gin.Context) {
	c.JSON(http.StatusOK, h.Svc.Status(c.Request.Context()))
}

type registerNodeRequest struct {
	DisplayName  string `json:"displayName"`
	BlobEndpoint string `json:"blobEndpoint"`
	OwnerSignature
}

func (h *NodeHandler) register(c *gin.Context) {
	var req registerNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "displayName and blobEndpoint are required", "code": "invalid_body"})
		return
	}
	res, err := h.Svc.Register(c.Request.Context(), c.GetString("wallet"), req.DisplayName, req.BlobEndpoint, req.OwnerSignature)
	writeNodeResult(c, res, err)
}

// registerTypedData returns the RegisterNode EIP-712 data the owner signs (ADR-K01).
func (h *NodeHandler) registerTypedData(c *gin.Context) {
	td, err := h.Svc.PrepareRegister(c.Request.Context(), c.Query("owner"))
	if err != nil {
		var ne *NodeError
		if errors.As(err, &ne) {
			c.JSON(ne.Status, gin.H{"error": ne.Msg, "code": ne.Code})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "prepare failed", "code": "internal"})
		return
	}
	c.JSON(http.StatusOK, td)
}

type updateNodeRequest struct {
	DisplayName  *string `json:"displayName"`
	BlobEndpoint *string `json:"blobEndpoint"`
}

func (h *NodeHandler) update(c *gin.Context) {
	var req updateNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body", "code": "invalid_body"})
		return
	}
	res, err := h.Svc.Update(c.Request.Context(), c.GetString("wallet"), req.DisplayName, req.BlobEndpoint)
	writeNodeResult(c, res, err)
}

type rotateKeyRequest struct {
	Compromised bool `json:"compromised"`
}

func (h *NodeHandler) rotate(c *gin.Context) {
	var req rotateKeyRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body", "code": "invalid_body"})
			return
		}
	}
	res, err := h.Svc.RotateKey(c.Request.Context(), c.GetString("wallet"), req.Compromised)
	writeNodeResult(c, res, err)
}

type deregisterRequest struct {
	Confirm string `json:"confirm"`
}

func (h *NodeHandler) deregister(c *gin.Context) {
	var req deregisterRequest
	_ = c.ShouldBindJSON(&req) // a missing body fails the confirmation check below
	res, err := h.Svc.Deregister(c.Request.Context(), c.GetString("wallet"), req.Confirm)
	writeNodeResult(c, res, err)
}

func writeNodeResult(c *gin.Context, res WriteResult, err error) {
	if err != nil {
		var ne *NodeError
		if errors.As(err, &ne) {
			body := gin.H{"error": ne.Msg, "code": ne.Code}
			if ne.TxHash != "" {
				body["txHash"] = ne.TxHash
			}
			c.JSON(ne.Status, body)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error", "code": "internal"})
		return
	}
	status := http.StatusOK
	if res.Status == "pending" {
		status = http.StatusAccepted
	}
	c.JSON(status, res)
}
