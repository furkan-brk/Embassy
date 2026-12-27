// Agents assigned to an organisation's node: create, edit, list and delete.

package mcpbase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// Assignment sentinels. A foreign-owned row is reported as not-found, matching
// ownedBase — the caller must not be able to probe for existence.
var (
	ErrAssignmentNotFound = errors.New("assignment not found")
	ErrAgentNotFound      = errors.New("agent not found")
	ErrInvalidSchedule    = errors.New("invalid cron expression")
)

// cronParser mirrors embassy/schedule.go's parser exactly — 5 fields, no
// seconds — so a schedule accepted here is guaranteed to also parse on the
// embassy that will actually run it.
var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// validateSchedule accepts an empty schedule: that means manual trigger only.
func validateSchedule(schedule string) error {
	schedule = strings.TrimSpace(schedule)
	if schedule == "" {
		return nil
	}
	if _, err := cronParser.Parse(schedule); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSchedule, err)
	}
	return nil
}

// defaultMaxTurns caps the on-prem tool-use loop when the caller sends none.
const defaultMaxTurns = 5

// maxAssignmentTurns bounds what an operator can request; the runner budget is
// per-turn LLM calls, so an unbounded value is a local cost bomb.
const maxAssignmentTurns = 20

// AssignmentInput is the create payload for a BaseAssignment.
type AssignmentInput struct {
	AgentID  uint   `json:"agent_id" binding:"required"`
	MaxTurns int    `json:"max_turns"`
	Schedule string `json:"schedule"`
}

// AssignmentPatch is the partial update payload. Nil fields are left untouched;
// ResyncPrompt re-snapshots the agent's current prompt and bumps PromptVersion.
type AssignmentPatch struct {
	Enabled      *bool   `json:"enabled"`
	MaxTurns     *int    `json:"max_turns"`
	Schedule     *string `json:"schedule"`
	ResyncPrompt bool    `json:"resync_prompt"`
}

// CreateAssignment binds an agent to an owned base, snapshotting the agent's
// prompt at assignment time. The snapshot is deliberate: the agent's author may
// edit the prompt afterwards, and the on-prem runner must not silently start
// executing different instructions — promotion is an explicit resync.
func (s *Service) CreateAssignment(ctx context.Context, ownerWallet string, baseID uint, in AssignmentInput) (*models.BaseAssignment, error) {
	base, err := s.ownedBase(ctx, baseID, ownerWallet)
	if err != nil {
		return nil, err
	}
	agent, err := s.ownedOrPurchasedAgent(ctx, in.AgentID, ownerWallet)
	if err != nil {
		return nil, err
	}
	if err := validateSchedule(in.Schedule); err != nil {
		return nil, err
	}

	turns := in.MaxTurns
	if turns <= 0 {
		turns = defaultMaxTurns
	}
	if turns > maxAssignmentTurns {
		turns = maxAssignmentTurns
	}

	a := models.BaseAssignment{
		OwnerWallet:    ownerWallet,
		BaseID:         base.ID,
		AgentID:        agent.ID,
		AgentTitle:     agent.Title,
		PromptSnapshot: agent.Prompt,
		PromptVersion:  1,
		MaxTurns:       turns,
		Schedule:       strings.TrimSpace(in.Schedule),
		Enabled:        true,
	}
	if err := s.gdb().WithContext(ctx).Create(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAssignments returns the base's assignments, newest first.
func (s *Service) ListAssignments(ctx context.Context, ownerWallet string, baseID uint) ([]models.BaseAssignment, error) {
	if _, err := s.ownedBase(ctx, baseID, ownerWallet); err != nil {
		return nil, err
	}
	var out []models.BaseAssignment
	if err := s.gdb().WithContext(ctx).
		Where("base_id = ? AND owner_wallet = ?", baseID, ownerWallet).
		Order("id DESC").
		Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateAssignment applies a partial update. With ResyncPrompt the agent's
// current prompt replaces the snapshot and PromptVersion increments, which is
// how the runner learns it must reload.
func (s *Service) UpdateAssignment(ctx context.Context, ownerWallet string, baseID, assignmentID uint, patch AssignmentPatch) (*models.BaseAssignment, error) {
	a, err := s.ownedAssignment(ctx, ownerWallet, baseID, assignmentID)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if patch.Enabled != nil {
		updates["enabled"] = *patch.Enabled
	}
	if patch.MaxTurns != nil {
		turns := *patch.MaxTurns
		if turns <= 0 {
			turns = defaultMaxTurns
		}
		if turns > maxAssignmentTurns {
			turns = maxAssignmentTurns
		}
		updates["max_turns"] = turns
	}
	if patch.Schedule != nil {
		if err := validateSchedule(*patch.Schedule); err != nil {
			return nil, err
		}
		updates["schedule"] = strings.TrimSpace(*patch.Schedule)
	}
	if patch.ResyncPrompt {
		agent, aerr := s.ownedOrPurchasedAgent(ctx, a.AgentID, ownerWallet)
		if aerr != nil {
			return nil, aerr
		}
		updates["prompt_snapshot"] = agent.Prompt
		updates["agent_title"] = agent.Title
		updates["prompt_version"] = a.PromptVersion + 1
	}
	if len(updates) > 0 {
		if err := s.gdb().WithContext(ctx).Model(&models.BaseAssignment{}).
			Where("id = ?", a.ID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return s.ownedAssignment(ctx, ownerWallet, baseID, assignmentID)
}

// DeleteAssignment removes an owned assignment. Delivered reports keep their
// snapshot data and are not touched.
func (s *Service) DeleteAssignment(ctx context.Context, ownerWallet string, baseID, assignmentID uint) error {
	a, err := s.ownedAssignment(ctx, ownerWallet, baseID, assignmentID)
	if err != nil {
		return err
	}
	return s.gdb().WithContext(ctx).Delete(&models.BaseAssignment{}, a.ID).Error
}

// ownedAssignment loads an assignment scoped to both the wallet and the base.
func (s *Service) ownedAssignment(ctx context.Context, ownerWallet string, baseID, assignmentID uint) (*models.BaseAssignment, error) {
	if _, err := s.ownedBase(ctx, baseID, ownerWallet); err != nil {
		return nil, err
	}
	var a models.BaseAssignment
	err := s.gdb().WithContext(ctx).
		Where("id = ? AND base_id = ? AND owner_wallet = ?", assignmentID, baseID, ownerWallet).
		First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAssignmentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ownedOrPurchasedAgent reads the agent row directly (agents live in the same
// database and the only field this service needs is the prompt, so a bridge
// interface would buy nothing but indirection), then enforces the same
// visibility rule as agent-service's GetAgent: the caller must be the
// creator or a purchaser, otherwise the prompt (via PromptSnapshot) must
// never leave this service. A foreign-owned agent is reported as not-found,
// matching ownedBase/ownedAssignment — existence must not be probeable.
func (s *Service) ownedOrPurchasedAgent(ctx context.Context, id uint, callerWallet string) (*models.Agent, error) {
	var agent models.Agent
	err := s.gdb().WithContext(ctx).Where("id = ?", id).First(&agent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAgentNotFound
	}
	if err != nil {
		return nil, err
	}
	if agent.CreatorWallet == callerWallet {
		return &agent, nil
	}
	var purchase models.PurchasedAgent
	err = s.gdb().WithContext(ctx).
		Where("buyer_wallet = ? AND agent_id = ?", callerWallet, id).
		First(&purchase).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAgentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// CreateAssignment handles POST /mcp-bases/:id/assignments.
func (h *Handler) CreateAssignment(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body AssignmentInput
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	a, err := h.svc.CreateAssignment(c.Request.Context(), c.GetString("wallet"), baseID, body)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

// ListAssignments handles GET /mcp-bases/:id/assignments.
func (h *Handler) ListAssignments(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	list, err := h.svc.ListAssignments(c.Request.Context(), c.GetString("wallet"), baseID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"assignments": list})
}

// UpdateAssignment handles PUT /mcp-bases/:id/assignments/:aid.
func (h *Handler) UpdateAssignment(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	aid, ok := parseUintParam(c, "aid")
	if !ok {
		return
	}
	var body AssignmentPatch
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	a, err := h.svc.UpdateAssignment(c.Request.Context(), c.GetString("wallet"), baseID, aid, body)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// DeleteAssignment handles DELETE /mcp-bases/:id/assignments/:aid.
func (h *Handler) DeleteAssignment(c *gin.Context) {
	baseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	aid, ok := parseUintParam(c, "aid")
	if !ok {
		return
	}
	if err := h.svc.DeleteAssignment(c.Request.Context(), c.GetString("wallet"), baseID, aid); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": aid})
}
