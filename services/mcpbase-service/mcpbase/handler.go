package mcpbase

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler adapts HTTP requests to the mcp-base service.
type Handler struct {
	svc *Service
}

// NewHandler wires the mcp-base HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// writeErr maps service sentinel errors to HTTP status codes.
func writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrBaseNotFound), errors.Is(err, ErrRunNotFound),
		errors.Is(err, ErrAssignmentNotFound), errors.Is(err, ErrAgentNotFound),
		errors.Is(err, ErrReportNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInsufficientCredits):
		c.JSON(http.StatusPaymentRequired, gin.H{"error": err.Error()})
	case errors.Is(err, ErrRunnerKeyMismatch):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrReportTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
	case errors.Is(err, ErrUnknownCase), errors.Is(err, ErrBaseCount), errors.Is(err, ErrRunNotFinished),
		errors.Is(err, ErrReportTimestamp), errors.Is(err, ErrReportInvalid),
		errors.Is(err, ErrInvalidSchedule):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInputUnavailable):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrChainDisabled):
		c.JSON(http.StatusNotImplemented, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

func parseUintParam(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return uint(v), true
}

// CreateBase handles POST /mcp-bases.
func (h *Handler) CreateBase(c *gin.Context) {
	var body BaseInput
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	base, err := h.svc.CreateBase(c.Request.Context(), c.GetString("wallet"), body)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, base)
}

// ListBases handles GET /mcp-bases.
func (h *Handler) ListBases(c *gin.Context) {
	bases, err := h.svc.ListBases(c.Request.Context(), c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"bases": bases})
}

// GetBase handles GET /mcp-bases/:id.
func (h *Handler) GetBase(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.GetBase(c.Request.Context(), id, c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

// UpdateBase handles PUT /mcp-bases/:id.
func (h *Handler) UpdateBase(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body BaseInput
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	base, err := h.svc.UpdateBase(c.Request.Context(), id, c.GetString("wallet"), body)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, base)
}

// DeleteBase handles DELETE /mcp-bases/:id.
func (h *Handler) DeleteBase(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteBase(c.Request.Context(), id, c.GetString("wallet")); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

// CheckBase handles POST /mcp-bases/:id/check — introspect + liveness probe.
func (h *Handler) CheckBase(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.CheckBase(c.Request.Context(), id, c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

// Discover handles POST /mcp-bases/:id/discover and its /pathfinder alias —
// calls the base's Pathfinder tool and returns the candidate services it
// found as {"candidates": [...]}. Nothing is registered.
func (h *Handler) Discover(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	candidates, err := h.svc.Discover(c.Request.Context(), id, c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"candidates": candidates})
}

// CreateCaseRun handles POST /case-runs.
func (h *Handler) CreateCaseRun(c *gin.Context) {
	var body struct {
		CaseNo    int    `json:"case_no" binding:"required"`
		BaseIDs   []uint `json:"base_ids" binding:"required"`
		InputJSON string `json:"input_json"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	run, err := h.svc.RunCase(c.Request.Context(), c.GetString("wallet"), body.CaseNo, body.BaseIDs, body.InputJSON)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusAccepted, run)
}

// ListCaseRuns handles GET /case-runs?case_no=.
func (h *Handler) ListCaseRuns(c *gin.Context) {
	caseNo, _ := strconv.Atoi(c.Query("case_no")) // 0 = all
	runs, err := h.svc.ListCaseRuns(c.Request.Context(), c.GetString("wallet"), caseNo)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"runs": runs})
}

// GetCaseRun handles GET /case-runs/:id.
func (h *Handler) GetCaseRun(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	run, err := h.svc.GetCaseRun(c.Request.Context(), id, c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, run)
}

// AttestRun handles POST /case-runs/:id/attest.
func (h *Handler) AttestRun(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	run, err := h.svc.AttestRun(c.Request.Context(), id, c.GetString("wallet"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, run)
}
