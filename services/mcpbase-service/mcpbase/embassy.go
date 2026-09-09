package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Embassy sentinels.
var (
	// ErrRunnerKeyMismatch fires when a base already bound to one API key is
	// handed a report signed by a different key (409). The binding is written on
	// first use and is the only thing standing between a stolen wallet-scoped
	// key and forged reports on every base that wallet owns.
	ErrRunnerKeyMismatch = errors.New("this base is bound to a different runner api key")
	// ErrReportTooLarge maps to 413.
	ErrReportTooLarge = errors.New("report exceeds size limits")
	// ErrReportTimestamp maps to 400.
	ErrReportTimestamp = errors.New("finished_at is in the future")
	// ErrReportInvalid maps to 400.
	ErrReportInvalid = errors.New("invalid report payload")
)

// Report size limits. The runner is on someone else's hardware; these caps are
// the only backpressure the platform has.
const (
	maxReportSummaryBytes   = 8 * 1024
	maxReportOutputBytes    = 256 * 1024
	maxReportToolCallsBytes = 64 * 1024
	maxReportToolCalls      = 50
)

// embassySyncIntervalSec is the poll cadence the platform asks runners to keep.
const embassySyncIntervalSec = 300

// clockSkewGrace absorbs an on-prem clock running slightly ahead of ours; only
// a meaningfully future finished_at is a forgery signal.
const clockSkewGrace = 2 * time.Minute

// EmbassyAssignmentDTO is one unit of work as the on-prem runner sees it.
type EmbassyAssignmentDTO struct {
	ID            uint      `json:"id"`
	AgentID       uint      `json:"agent_id"`
	AgentTitle    string    `json:"agent_title"`
	Prompt        string    `json:"prompt"`
	PromptVersion int       `json:"prompt_version"`
	MaxTurns      int       `json:"max_turns"`
	Schedule      string    `json:"schedule"`
	Enabled       bool      `json:"enabled"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// EmbassyBaseDTO identifies the base back to its runner.
type EmbassyBaseDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// EmbassySyncResponse is the runner's whole view of the platform.
type EmbassySyncResponse struct {
	Base            EmbassyBaseDTO         `json:"base"`
	ServerTime      time.Time              `json:"server_time"`
	SyncIntervalSec int                    `json:"sync_interval_sec"`
	Assignments     []EmbassyAssignmentDTO `json:"assignments"`
}

// EmbassyToolCall is one tool invocation the local model made, recorded so the
// operator can see what they approved.
type EmbassyToolCall struct {
	Name    string          `json:"name"`
	Args    json.RawMessage `json:"args,omitempty"`
	Result  string          `json:"result,omitempty"`
	IsError bool            `json:"is_error,omitempty"`
}

// EmbassyReportRequest is an approved on-prem run being delivered. ReceivedAt is
// deliberately absent: the server stamps it, so a runner cannot backdate itself
// into the middle of someone else's timeline.
type EmbassyReportRequest struct {
	BaseID        uint              `json:"base_id" binding:"required"`
	ReportUID     string            `json:"report_id" binding:"required"`
	AssignmentID  uint              `json:"assignment_id"`
	AgentID       uint              `json:"agent_id"`
	PromptVersion int               `json:"prompt_version"`
	Status        string            `json:"status"`
	Summary       string            `json:"summary"`
	OutputJSON    string            `json:"output_json"`
	ToolCalls     []EmbassyToolCall `json:"tool_calls"`
	StartedAt     *time.Time        `json:"started_at"`
	FinishedAt    *time.Time        `json:"finished_at"`
	ApprovedBy    string            `json:"approved_by"`
	ApprovedAt    *time.Time        `json:"approved_at"`
	Provider      string            `json:"provider"`
	Model         string            `json:"model"`
}

// EmbassySync serves the runner its enabled assignments and doubles as the
// heartbeat — there is no separate liveness ping, the poll itself is the signal.
func (s *Service) EmbassySync(ctx context.Context, callerWallet string, baseID uint, runnerVersion string) (*EmbassySyncResponse, error) {
	base, err := s.ownedBase(ctx, baseID, callerWallet)
	if err != nil {
		return nil, err
	}

	var rows []models.BaseAssignment
	if err := s.gdb().WithContext(ctx).
		Where("base_id = ? AND owner_wallet = ? AND enabled = ?", base.ID, callerWallet, true).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	updates := map[string]any{"last_sync_at": &now}
	if v := truncate(strings.TrimSpace(runnerVersion), 32); v != "" {
		updates["runner_version"] = v
	}
	if err := s.gdb().WithContext(ctx).Model(&models.McpBase{}).
		Where("id = ?", base.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		ids := make([]uint, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
		if err := s.gdb().WithContext(ctx).Model(&models.BaseAssignment{}).
			Where("id IN ?", ids).Update("last_synced_at", &now).Error; err != nil {
			return nil, err
		}
	}

	out := make([]EmbassyAssignmentDTO, 0, len(rows))
	for _, r := range rows {
		// E8: prepend the agent's auto-bound Lore context so the isolated
		// embassy binary runs with the same memory/knowledge every other
		// agent surface gets. Best-effort — never fails the sync.
		prompt := r.PromptSnapshot
		if s.loreCtx != nil && r.AgentID > 0 {
			if block, berr := s.loreCtx.BuildContext(ctx, callerWallet, r.AgentID, ""); berr == nil && strings.TrimSpace(block) != "" {
				prompt = "Relevant knowledge & memory:\n" + block + "\n---\n" + prompt
			}
		}
		out = append(out, EmbassyAssignmentDTO{
			ID:            r.ID,
			AgentID:       r.AgentID,
			AgentTitle:    r.AgentTitle,
			Prompt:        prompt,
			PromptVersion: r.PromptVersion,
			MaxTurns:      r.MaxTurns,
			Schedule:      r.Schedule,
			Enabled:       r.Enabled,
			UpdatedAt:     r.UpdatedAt,
		})
	}
	return &EmbassySyncResponse{
		Base:            EmbassyBaseDTO{ID: base.ID, Name: base.Name},
		ServerTime:      now,
		SyncIntervalSec: embassySyncIntervalSec,
		Assignments:     out,
	}, nil
}

// EmbassySubmitReport stores an approved on-prem run. Delivery is idempotent on
// (base_id, report_uid): a runner that retries after a lost response gets the
// existing row back with deduped=true rather than a duplicate or an error.
func (s *Service) EmbassySubmitReport(ctx context.Context, callerWallet, keyPrefix string, req EmbassyReportRequest) (uint, bool, error) {
	base, err := s.ownedBase(ctx, req.BaseID, callerWallet)
	if err != nil {
		return 0, false, err
	}

	uid := strings.TrimSpace(req.ReportUID)
	if uid == "" || len(uid) > 64 {
		return 0, false, ErrReportInvalid
	}
	status := strings.TrimSpace(req.Status)
	if status != "success" && status != "failed" {
		return 0, false, ErrReportInvalid
	}

	toolCallsJSON := "[]"
	if len(req.ToolCalls) > 0 {
		if len(req.ToolCalls) > maxReportToolCalls {
			return 0, false, ErrReportTooLarge
		}
		raw, merr := json.Marshal(req.ToolCalls)
		if merr != nil {
			return 0, false, ErrReportInvalid
		}
		if len(raw) > maxReportToolCallsBytes {
			return 0, false, ErrReportTooLarge
		}
		toolCallsJSON = string(raw)
	}
	if len(req.Summary) > maxReportSummaryBytes || len(req.OutputJSON) > maxReportOutputBytes {
		return 0, false, ErrReportTooLarge
	}

	now := time.Now()
	if req.FinishedAt != nil && req.FinishedAt.After(now.Add(clockSkewGrace)) {
		return 0, false, ErrReportTimestamp
	}

	if err := s.bindRunnerKey(ctx, base, keyPrefix); err != nil {
		return 0, false, err
	}

	var existing models.BaseReport
	err = s.gdb().WithContext(ctx).
		Where("base_id = ? AND report_uid = ?", base.ID, uid).
		First(&existing).Error
	if err == nil {
		return existing.ID, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, false, err
	}

	row := models.BaseReport{
		OwnerWallet:   callerWallet,
		BaseID:        base.ID,
		ReportUID:     uid,
		AssignmentID:  req.AssignmentID,
		AgentID:       req.AgentID,
		PromptVersion: req.PromptVersion,
		Status:        status,
		Summary:       req.Summary,
		OutputJSON:    req.OutputJSON,
		ToolCallsJSON: toolCallsJSON,
		Provider:      truncate(req.Provider, 32),
		Model:         truncate(req.Model, 64),
		ApprovedBy:    truncate(req.ApprovedBy, 128),
		ApprovedAt:    req.ApprovedAt,
		StartedAt:     req.StartedAt,
		FinishedAt:    req.FinishedAt,
		ReceivedAt:    now,
	}
	if err := s.gdb().WithContext(ctx).Create(&row).Error; err != nil {
		// A concurrent delivery of the same uid loses the unique-index race;
		// resolve it as the dedupe it is rather than a 500.
		var raced models.BaseReport
		if s.gdb().WithContext(ctx).
			Where("base_id = ? AND report_uid = ?", base.ID, uid).
			First(&raced).Error == nil {
			return raced.ID, true, nil
		}
		return 0, false, err
	}

	// E8: capture the report into the agent's layered memory (fire-and-forget).
	if s.memorySink != nil && row.AgentID > 0 {
		summary := strings.TrimSpace(req.Summary)
		if summary == "" {
			summary = truncate(req.OutputJSON, 4000)
		}
		if summary != "" {
			s.memorySink.Capture(context.Background(), callerWallet, "embassy-"+uid, row.AgentID,
				"Embassy assignment run", summary)
		}
	}
	return row.ID, false, nil
}

// bindRunnerKey pins the base to the first API key that ever submitted for it.
func (s *Service) bindRunnerKey(ctx context.Context, base *models.McpBase, keyPrefix string) error {
	keyPrefix = strings.TrimSpace(keyPrefix)
	if keyPrefix == "" {
		return nil // JWT-authed caller (tests, ops) — nothing to bind.
	}
	if base.RunnerKeyPrefix == "" {
		if err := s.gdb().WithContext(ctx).Model(&models.McpBase{}).
			Where("id = ? AND (runner_key_prefix IS NULL OR runner_key_prefix = ?)", base.ID, "").
			Update("runner_key_prefix", keyPrefix).Error; err != nil {
			return err
		}
		base.RunnerKeyPrefix = keyPrefix
		return nil
	}
	if base.RunnerKeyPrefix != keyPrefix {
		return ErrRunnerKeyMismatch
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// EmbassySync handles GET /embassy/sync?base_id= (API key, read:assignments).
func (h *Handler) EmbassySync(c *gin.Context) {
	baseID, err := strconv.ParseUint(c.Query("base_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base_id"})
		return
	}
	resp, serr := h.svc.EmbassySync(c.Request.Context(), c.GetString("wallet"), uint(baseID), c.GetHeader("X-Runner-Version"))
	if serr != nil {
		writeErr(c, serr)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// EmbassySubmitReport handles POST /embassy/reports (API key, submit:report).
func (h *Handler) EmbassySubmitReport(c *gin.Context) {
	var body EmbassyReportRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, deduped, err := h.svc.EmbassySubmitReport(
		c.Request.Context(), c.GetString("wallet"), c.GetString("api_key_prefix"), body)
	if err != nil {
		writeErr(c, err)
		return
	}
	status := http.StatusCreated
	if deduped {
		status = http.StatusOK
	}
	c.JSON(status, gin.H{"id": id, "report_id": body.ReportUID, "deduped": deduped})
}
