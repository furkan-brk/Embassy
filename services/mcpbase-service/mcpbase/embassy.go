// Node side of the platform: hands out assignments and accepts reports.

package mcpbase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/httpx"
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
	// Digest form sent by runners since F-EXE-03 (no raw data leaves the
	// node): SHA-256 hex and byte counts of the arguments and result.
	ArgsSHA256   string `json:"args_sha256,omitempty"`
	ArgsBytes    int    `json:"args_bytes,omitempty"`
	ResultSHA256 string `json:"result_sha256,omitempty"`
	ResultBytes  int    `json:"result_bytes,omitempty"`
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

	// 06-lore §6.6: only an approved, successful delivery may become a Lore
	// source. A failed or unapproved run is kept as a report, not as memory.
	shareable := status == "success" && req.ApprovedAt != nil && strings.TrimSpace(req.ApprovedBy) != ""

	// E8: capture the report into the agent's layered memory (fire-and-forget).
	if shareable && s.memorySink != nil && row.AgentID > 0 {
		summary := strings.TrimSpace(req.Summary)
		if summary == "" {
			summary = truncate(req.OutputJSON, 4000)
		}
		if summary != "" {
			s.memorySink.Capture(context.Background(), callerWallet, "embassy-"+uid, row.AgentID,
				"Embassy assignment run", summary)
		}
	}

	// v3.87: the memory turn above is a truncated summary. Persist the FULL
	// report as a retrievable Lore document too, so an LLM can later read the
	// actual output and tool calls. Never fails the delivery — the report row
	// is already durably stored at this point.
	if shareable && s.documentSink != nil && row.AgentID > 0 {
		bg := context.Background()
		creatorWallet, werr := s.resolveAgentCreatorWallet(bg, row.AgentID, callerWallet)
		if werr != nil {
			log.Printf("[mcpbase] could not resolve agent creator wallet for document capture (agent=%d): %v",
				row.AgentID, werr)
		} else {
			title := fmt.Sprintf("Embassy report — %s — %s", base.Name, now.UTC().Format(time.RFC3339))
			text := buildReportDocument(req, status, toolCallsJSON)
			if derr := s.documentSink.CaptureDocument(bg, creatorWallet, row.AgentID, title, text); derr != nil {
				log.Printf("[mcpbase] document capture failed (agent=%d): %v", row.AgentID, derr)
			}
		}
	}
	return row.ID, false, nil
}

// buildReportDocument renders the report as structured Markdown. It is read
// back by an LLM through Lore retrieval, so the sections are labelled and the
// JSON is fenced rather than concatenated — and nothing is truncated (the
// request-level size caps above are the only bound).
func buildReportDocument(req EmbassyReportRequest, status, toolCallsJSON string) string {
	var sb strings.Builder
	sb.WriteString("# Embassy assignment run\n\n")
	fmt.Fprintf(&sb, "- Status: %s\n", status)
	if v := strings.TrimSpace(req.Provider); v != "" {
		fmt.Fprintf(&sb, "- Provider: %s\n", v)
	}
	if v := strings.TrimSpace(req.Model); v != "" {
		fmt.Fprintf(&sb, "- Model: %s\n", v)
	}
	if req.FinishedAt != nil {
		fmt.Fprintf(&sb, "- Finished at: %s\n", req.FinishedAt.UTC().Format(time.RFC3339))
	}

	if v := strings.TrimSpace(req.Summary); v != "" {
		sb.WriteString("\n## Summary\n\n")
		sb.WriteString(v)
		sb.WriteString("\n")
	}
	if v := strings.TrimSpace(req.OutputJSON); v != "" {
		sb.WriteString("\n## Output\n\n```json\n")
		sb.WriteString(v)
		sb.WriteString("\n```\n")
	}
	if v := strings.TrimSpace(toolCallsJSON); v != "" && v != "[]" {
		sb.WriteString("\n## Tool calls\n\n```json\n")
		sb.WriteString(v)
		sb.WriteString("\n```\n")
	}
	return sb.String()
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
		httpx.JSON(c, http.StatusBadRequest, "invalid base_id")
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
		httpx.JSON(c, http.StatusBadRequest, err.Error())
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
