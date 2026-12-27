// HTTP handlers for jobs, links and policies.

package embassyjobs

import (
	"errors"
	"github.com/agenttale/embassy-service/apierr"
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
	Svc              *JobsService
	IsAdmin          func(wallet string) bool
	OfficerDecisions *OfficerDecisions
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
//	POST /embassy/jobs/:id/approve   Officer: sign or submit approval of an inbound job
//	POST /embassy/jobs/:id/reject    Officer: sign or submit rejection {reason_code?, note?}
//
// Approve and reject are Officer-only (ADR-K01 / K-14). An admin (node
// operator) who is not an Officer gets 403 ADMIN_CANNOT_APPROVE; any other
// wallet gets 403 NOT_OFFICER — the same split as the node gateway.
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, authMW gin.HandlerFunc) {
	v1.GET("/embassy/me", authMW, h.me)
	g := v1.Group("/embassy/jobs", authMW)
	g.POST("", h.submit)
	g.GET("", h.list)
	g.GET("/:id", h.get)
	g.POST("/:id/cancel", h.cancel)
	g.POST("/:id/approve", h.decide(true))
	g.POST("/:id/reject", h.decide(false))

	// E9 #18/#19 (contract: docs/mimari/genel/EMBASSY_API.md). Reads of links are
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
		apierr.JSON(c, http.StatusBadRequest, "peer and tool are required")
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
	page, err := h.Svc.ListViewsPage(c.Request.Context(), c.GetString("wallet"), c.Query("direction"), c.Query("state"), h.admin(c) || h.officer(c), uint(before), limit)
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
	c.JSON(http.StatusOK, gin.H{"operator": h.admin(c), "officer": h.officer(c)})
}

func (h *Handler) officer(c *gin.Context) bool {
	allowed, _ := h.OfficerDecisions.IsOfficer(c.Request.Context(), c.GetString("wallet"))
	return allowed
}

func (h *Handler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, err := h.Svc.Get(c.Request.Context(), c.GetString("wallet"), id, h.admin(c) || h.officer(c))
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

func (h *Handler) decide(approve bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c)
		if !ok {
			return
		}
		var req OfficerDecisionRequest
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			writeErr(c, ErrBadRequest)
			return
		}
		ctx, actor := c.Request.Context(), c.GetString("wallet")
		allowed, err := h.OfficerDecisions.IsOfficer(ctx, actor)
		if err != nil {
			writeErr(c, ErrUnavailable)
			return
		}
		if !allowed {
			if h.admin(c) {
				writeErr(c, ErrAdminCannotApprove)
				return
			}
			writeErr(c, ErrOfficerRequired)
			return
		}
		job, err := h.Svc.visible(ctx, actor, id, true)
		if err != nil {
			writeErr(c, err)
			return
		}
		challenge, err := h.OfficerDecisions.Verify(ctx, actor, job, approve, req)
		if err != nil {
			writeErr(c, err)
			return
		}
		if challenge != nil {
			c.JSON(http.StatusOK, challenge)
			return
		}
		row, err := h.Svc.DecideSigned(ctx, actor, id, approve, req)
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
		apierr.JSON(c, http.StatusBadRequest, "invalid job id")
		return 0, false
	}
	return uint(n), true
}

func writeErr(c *gin.Context, err error) {
	var le *LinkOpError
	switch {
	case errors.As(err, &le):
		var extra map[string]any
		if le.TxHash != "" {
			extra = map[string]any{"tx_hash": le.TxHash}
		}
		apierr.Coded(c, le.Status, le.Code, le.Msg, extra)
	case errors.Is(err, ErrBadRequest):
		apierr.JSON(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrAdminCannotApprove):
		apierr.Coded(c, http.StatusForbidden, "ADMIN_CANNOT_APPROVE", "an admin or operator cannot decide inbound jobs; a recipient Officer must sign", nil)
	case errors.Is(err, ErrOfficerRequired):
		apierr.Coded(c, http.StatusForbidden, "NOT_OFFICER", "recipient Officer signature required", nil)
	case errors.Is(err, ErrNotFound):
		apierr.JSON(c, http.StatusNotFound, "job not found")
	case errors.Is(err, ErrConflict):
		apierr.JSON(c, http.StatusConflict, "job is not in a state that allows this")
	case errors.Is(err, ErrUnavailable):
		apierr.JSON(c, http.StatusServiceUnavailable, "job engine unavailable")
	default:
		apierr.JSON(c, http.StatusInternalServerError, "internal error")
	}
}

// operator gates a handler on the admin (node operator) role.
func (h *Handler) operator(next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !h.admin(c) {
			apierr.Coded(c, http.StatusForbidden, "forbidden", "operator only", nil)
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
		apierr.Coded(c, http.StatusBadRequest, "bad_request", "address must be a node address", nil)
	case errors.Is(err, ErrPeerNotRegistered):
		apierr.Coded(c, http.StatusNotFound, "peer_not_registered", "no node is registered at this address", nil)
	default:
		apierr.Coded(c, http.StatusServiceUnavailable, "registry_unavailable", "the registry could not be read; try again shortly", nil)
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
			apierr.Coded(c, http.StatusBadRequest, "bad_request", "invalid JSON body", nil)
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
		apierr.Coded(c, http.StatusBadRequest, "bad_request", "invalid JSON body", nil)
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
		apierr.JSON(c, http.StatusBadRequest, "invalid JSON body")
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
		apierr.JSON(c, http.StatusBadRequest, "invalid policy id")
		return
	}
	if err := h.Policies.Delete(c.Request.Context(), c.GetString("wallet"), uint(n)); err != nil {
		if errors.Is(err, ErrNotFound) {
			apierr.JSON(c, http.StatusNotFound, "policy not found")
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
