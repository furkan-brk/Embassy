package embassyjobs

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler is the jobs HTTP surface (wallet identity from the repo's internal
// auth: core-service validates the JWT and forwards X-Wallet + the internal
// token; see middleware.InternalAuth).
type Handler struct {
	Svc     *JobsService
	IsAdmin func(wallet string) bool
}

// RegisterRoutes mounts /embassy/jobs on an authenticated /api/v1 group.
//
//	POST /embassy/jobs               submit {peer, tool, args, wait_seconds?}
//	GET  /embassy/jobs               list (?direction=out|in)
//	GET  /embassy/jobs/:id           one job (+ result for its requester)
//	POST /embassy/jobs/:id/cancel    cancel (only while not accepted)
//	POST /embassy/jobs/:id/approve   operator: approve an inbound job (admin)
//	POST /embassy/jobs/:id/reject    operator: reject {reason_code?} (admin)
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, authMW gin.HandlerFunc) {
	g := v1.Group("/embassy/jobs", authMW)
	g.POST("", h.submit)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.POST("/:id/cancel", h.cancel)
	g.POST("/:id/approve", h.decide(true))
	g.POST("/:id/reject", h.decide(false))
}

func (h *Handler) admin(c *gin.Context) bool {
	return h.IsAdmin != nil && h.IsAdmin(c.GetString("wallet"))
}

type submitRequest struct {
	Peer        string         `json:"peer" binding:"required"`
	Tool        string         `json:"tool" binding:"required"`
	Args        map[string]any `json:"args"`
	WaitSeconds int            `json:"wait_seconds"` // >0: wait (≤120 s) for the result
}

func (h *Handler) submit(c *gin.Context) {
	var req submitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "peer and tool are required"})
		return
	}
	wallet := c.GetString("wallet")
	if req.WaitSeconds > 0 {
		wait := time.Duration(min(req.WaitSeconds, 120)) * time.Second
		v, err := h.Svc.CallRemote(c.Request.Context(), wallet, req.Peer, req.Tool, req.Args, wait)
		if err != nil {
			writeErr(c, err)
			return
		}
		c.JSON(http.StatusOK, v)
		return
	}
	row, err := h.Svc.Submit(c.Request.Context(), wallet, req.Peer, req.Tool, req.Args)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusAccepted, row)
}

func (h *Handler) list(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	rows, err := h.Svc.List(c.Request.Context(), c.GetString("wallet"), c.Query("direction"), h.admin(c), limit)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"jobs": rows})
}

func (h *Handler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, err := h.Svc.Get(c.Request.Context(), c.GetString("wallet"), id, h.admin(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) cancel(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	row, err := h.Svc.Cancel(c.Request.Context(), c.GetString("wallet"), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"id": row.ID, "status": "cancel requested"})
}

type decideRequest struct {
	ReasonCode uint8 `json:"reason_code"`
}

func (h *Handler) decide(approve bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !h.admin(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "operator only"})
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		var req decideRequest
		_ = c.ShouldBindJSON(&req) // body optional
		row, err := h.Svc.Decide(c.Request.Context(), c.GetString("wallet"), id, approve, req.ReasonCode)
		if err != nil {
			writeErr(c, err)
			return
		}
		c.JSON(http.StatusAccepted, gin.H{"id": row.ID, "status": "decision sent"})
	}
}

func parseID(c *gin.Context) (uint, bool) {
	n, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return 0, false
	}
	return uint(n), true
}

func writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrBadRequest):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
	case errors.Is(err, ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "job is not in a state that allows this"})
	case errors.Is(err, ErrUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "job engine unavailable"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
