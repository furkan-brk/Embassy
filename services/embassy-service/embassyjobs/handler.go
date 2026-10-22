package embassyjobs

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/gin-gonic/gin"
)

// Handler is the jobs HTTP surface (wallet identity from the repo's internal
// auth: core-service validates the JWT and forwards X-Wallet + the internal
// token; see middleware.InternalAuth).
type Handler struct {
	Svc     *JobsService
	IsAdmin func(wallet string) bool
	// Links / Policies back the #18 link + policy surface (nil = not mounted).
	Links    *LinksService
	Policies *PolicyService
	// Peers backs GET /embassy/peers/:address (nil = not mounted).
	Peers *PeerDirectory
}

// RegisterRoutes mounts /embassy/jobs on an authenticated /api/v1 group.
//
//	POST /embassy/jobs               submit {peer, tool, args, wait_seconds?}
//	GET  /embassy/jobs               list (?direction=out|in&state=&limit=&before=<id>)
//	GET  /embassy/jobs/:id           one job (+ result for its requester)
//	GET  /embassy/me                 {operator} for the signed-in wallet
//	POST /embassy/jobs/:id/cancel    cancel (only while not accepted)
//	POST /embassy/jobs/:id/approve   operator: approve an inbound job (admin)
//	POST /embassy/jobs/:id/reject    operator: reject {reason_code?} (admin)
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, authMW gin.HandlerFunc) {
	v1.GET("/embassy/me", authMW, h.me)
	g := v1.Group("/embassy/jobs", authMW)
	g.POST("", h.submit)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.POST("/:id/cancel", h.cancel)
	g.POST("/:id/approve", h.decide(true))
	g.POST("/:id/reject", h.decide(false))

	// E9 #18/#19 (contract: docs/mimari/EMBASSY_API.md). Reads of links are
	// open to any authenticated wallet (remote-node pickers need them);
	// every write, policies and the audit trail are operator (admin) only.
	if h.Links != nil {
		l := v1.Group("/embassy/links", authMW)
		l.GET("", h.listLinks)
		l.POST("", h.operator(h.linkOp(chaintq.LinkOpPropose, true)))
		for _, op := range []string{chaintq.LinkOpAccept, chaintq.LinkOpCounter, chaintq.LinkOpAcceptCounter,
			chaintq.LinkOpReject, chaintq.LinkOpRevoke, chaintq.LinkOpGrant} {
			l.POST("/:peer/"+op, h.operator(h.linkOp(op, false)))
		}
		l.POST("/:peer/scope", h.operator(h.attachScope))
	}
	if h.Peers != nil {
		// A lookup costs a chain read for an address the caller chose, so it is
		// operator-only like the link writes it serves.
		v1.GET("/embassy/peers/:address", authMW, h.operator(h.lookupPeer))
	}
	if h.Policies != nil {
		p := v1.Group("/embassy/policies", authMW)
		p.GET("", h.operator(h.listPolicies))
		p.POST("", h.operator(h.putPolicy))
		p.DELETE("/:id", h.operator(h.deletePolicy))
		v1.GET("/embassy/audit", authMW, h.operator(h.listAudit))
	}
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
	before, _ := strconv.ParseUint(c.Query("before"), 10, 32)
	page, err := h.Svc.ListViewsPage(c.Request.Context(), c.GetString("wallet"), c.Query("direction"), c.Query("state"), h.admin(c), uint(before), limit)
	if err != nil {
		writeErr(c, err)
		return
	}
	body := gin.H{"jobs": page.Jobs}
	if page.NextBefore > 0 {
		body["next_before"] = page.NextBefore
	}
	c.JSON(http.StatusOK, body)
}

// me tells a client what the signed-in wallet may do on this node, so screens
// need not probe an operator-only endpoint and read the 403.
func (h *Handler) me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"operator": h.admin(c)})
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
	ReasonCode uint8  `json:"reason_code"`
	Note       string `json:"note"`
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
		row, err := h.Svc.DecideNote(c.Request.Context(), c.GetString("wallet"), id, approve, req.ReasonCode, req.Note)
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
	var le *LinkOpError
	switch {
	case errors.As(err, &le):
		body := gin.H{"error": le.Msg, "code": le.Code}
		if le.TxHash != "" {
			body["tx_hash"] = le.TxHash
		}
		c.JSON(le.Status, body)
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

// operator gates a handler on the admin (node operator) role.
func (h *Handler) operator(next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !h.admin(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "operator only", "code": "forbidden"})
			return
		}
		next(c)
	}
}

func (h *Handler) lookupPeer(c *gin.Context) {
	info, err := h.Peers.Lookup(c.Request.Context(), c.Param("address"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, info)
	case errors.Is(err, ErrBadRequest):
		c.JSON(http.StatusBadRequest, gin.H{"error": "address must be a node address", "code": "bad_request"})
	case errors.Is(err, ErrPeerNotRegistered):
		c.JSON(http.StatusNotFound, gin.H{"error": "no node is registered at this address", "code": "peer_not_registered"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "the registry could not be read; try again shortly", "code": "registry_unavailable"})
	}
}

func (h *Handler) listLinks(c *gin.Context) {
	links, err := h.Links.List(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"self": h.Links.Self.Hex(), "links": links})
}

type proposeRequest struct {
	To string `json:"to"`
	LinkRequest
}

func (h *Handler) linkOp(op string, propose bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proposeRequest
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body", "code": "bad_request"})
			return
		}
		peer := c.Param("peer")
		if propose {
			peer = req.To
		}
		res, err := h.Links.Do(c.Request.Context(), c.GetString("wallet"), op, peer, req.LinkRequest)
		if err != nil {
			writeErr(c, err)
			return
		}
		status := http.StatusOK
		if res.Pending {
			status = http.StatusAccepted
		}
		c.JSON(status, res)
	}
}

func (h *Handler) attachScope(c *gin.Context) {
	var req LinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body", "code": "bad_request"})
		return
	}
	v, err := h.Links.AttachScope(c.Request.Context(), c.GetString("wallet"), c.Param("peer"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) listPolicies(c *gin.Context) {
	rows, err := h.Policies.List(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"policies": rows})
}

func (h *Handler) putPolicy(c *gin.Context) {
	var req PolicyInputRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	row, err := h.Policies.Put(c.Request.Context(), c.GetString("wallet"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, row)
}

func (h *Handler) deletePolicy(c *gin.Context) {
	n, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid policy id"})
		return
	}
	if err := h.Policies.Delete(c.Request.Context(), c.GetString("wallet"), uint(n)); err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "policy not found"})
			return
		}
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listAudit(c *gin.Context) {
	before, _ := strconv.ParseUint(c.Query("before"), 10, 32)
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := ListAudit(c.Request.Context(), h.Policies.DB, uint(before), limit, c.Query("action"), c.Query("peer"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
