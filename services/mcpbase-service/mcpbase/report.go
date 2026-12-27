// Lists and shows reports the nodes sent.

package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ErrReportNotFound is returned for a missing or foreign-owned report.
var ErrReportNotFound = errors.New("report not found")

// reportListColumns omits output_json and tool_calls: a single report may carry
// 256 KiB of output, so a 50-row page would otherwise be a multi-megabyte
// response. The detail endpoint serves those fields.
var reportListColumns = []string{
	"id", "owner_wallet", "base_id", "report_uid", "assignment_id", "agent_id",
	"prompt_version", "status", "summary", "provider", "model", "approved_by",
	"approved_at", "started_at", "finished_at", "received_at", "created_at", "updated_at",
}

// ReportDetail is one report with tool_calls expanded from its stored JSON text
// so clients get a real array instead of an escaped string.
type ReportDetail struct {
	models.BaseReport
	ToolCalls json.RawMessage `json:"tool_calls"`
}

// ListReports pages an owned base's delivered reports, newest received first.
// status filters on success|failed when non-empty. The returned rows carry no
// output_json/tool_calls — see reportListColumns.
func (s *Service) ListReports(ctx context.Context, ownerWallet string, baseID uint, status string, limit, offset int) ([]models.BaseReport, int64, error) {
	if _, err := s.ownedBase(ctx, baseID, ownerWallet); err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	q := s.gdb().WithContext(ctx).Model(&models.BaseReport{}).
		Where("base_id = ? AND owner_wallet = ?", baseID, ownerWallet)
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var out []models.BaseReport
	if err := q.Select(reportListColumns).
		Order("received_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&out).Error; err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// GetReport returns one owned report in full.
func (s *Service) GetReport(ctx context.Context, ownerWallet string, baseID, reportID uint) (*ReportDetail, error) {
	if _, err := s.ownedBase(ctx, baseID, ownerWallet); err != nil {
		return nil, err
	}
	var r models.BaseReport
	err := s.gdb().WithContext(ctx).
		Where("id = ? AND base_id = ? AND owner_wallet = ?", reportID, baseID, ownerWallet).
		First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrReportNotFound
	}
	if err != nil {
		return nil, err
	}

	calls := json.RawMessage(r.ToolCallsJSON)
	if !json.Valid(calls) {
		calls = json.RawMessage("[]")
	}
	return &ReportDetail{BaseReport: r, ToolCalls: calls}, nil
}

// ListReports handles GET /mcp-bases/:id/reports?status=&limit=&offset=.
func (h *Handler) ListReports(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	status := c.Query("status")
	if status != "" && status != "success" && status != "failed" {
		httpx.JSON(c, http.StatusBadRequest, "status must be success or failed")
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))

	reports, total, err := h.svc.ListReports(c.Request.Context(), c.GetString("wallet"), baseID, status, limit, offset)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"reports": reports, "total": total})
}

// GetReport handles GET /mcp-bases/:id/reports/:reportId.
func (h *Handler) GetReport(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	reportID, ok := parseUintParam(c, "reportId")
	if !ok {
		return
	}
	detail, err := h.svc.GetReport(c.Request.Context(), c.GetString("wallet"), baseID, reportID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}
