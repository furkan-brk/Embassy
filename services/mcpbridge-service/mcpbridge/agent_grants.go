package mcpbridge

// agent_grants.go is the CRUD half of the agent authority model (the read/
// enforcement half is authority.go): which toolsets a wallet has explicitly
// handed to one of its agents, and with which tools narrowed further.
//
// A grant NEVER widens reach. Creating one requires the toolset to already be
// visible to the calling wallet, and every read path re-checks visibility, so
// un-publishing a toolset revokes agents' access to it without touching a
// single grant row.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// AgentOwnerLookup resolves an agent's owner wallet without importing
// agent-service — the same bridge pattern LegendToolRunner uses for workspace.
type AgentOwnerLookup interface {
	AgentOwner(ctx context.Context, agentID uint) (wallet string, err error)
}

// HTTPAgentOwnerLookup resolves agent ownership over agent-service's
// GET /internal/agents/:id/owner route, authenticated by the shared internal
// service token (httputil.InternalToken). Keeps mcpbridge free of any
// agent-service import.
type HTTPAgentOwnerLookup struct {
	client *httputil.ServiceClient
}

// NewHTTPAgentOwnerLookup builds the lookup against agent-service's base URL.
func NewHTTPAgentOwnerLookup(agentServiceURL string) *HTTPAgentOwnerLookup {
	return &HTTPAgentOwnerLookup{
		client: httputil.NewServiceClientWithTimeout(agentServiceURL, 10*time.Second),
	}
}

// AgentOwner returns the agent's creator wallet.
func (l *HTTPAgentOwnerLookup) AgentOwner(ctx context.Context, agentID uint) (string, error) {
	var resp struct {
		OwnerWallet string `json:"owner_wallet"`
	}
	if err := l.client.Get(ctx, fmt.Sprintf("/internal/agents/%d/owner", agentID), &resp); err != nil {
		return "", err
	}
	return resp.OwnerWallet, nil
}

// SetAgentOwnerLookup wires agent-ownership verification after construction so
// NewService's signature stays stable. Leaving it nil is safe but restrictive:
// see assertAgentOwnership.
func (s *Service) SetAgentOwnerLookup(l AgentOwnerLookup) { s.agentOwner = l }

// assertAgentOwnership refuses unless callerWallet may grant tools to agentID.
//
// With a lookup wired, the answer is exactly "does this wallet own the agent".
// Without one (standalone mcpbridgesvc before the agent-service internal route
// exists), we cannot answer that — so we fail safe and require the caller to at
// least own the toolset being granted. That is strictly narrower than the real
// rule for published toolsets and identical for private ones.
func (s *Service) assertAgentOwnership(ctx context.Context, callerWallet string, agentID uint, ts *models.ToolSet) error {
	if agentID == 0 {
		return fmt.Errorf("agent_id is required")
	}
	if s.agentOwner == nil {
		if ts.OwnerWallet != callerWallet {
			return ErrForbidden
		}
		return nil
	}
	owner, err := s.agentOwner.AgentOwner(ctx, agentID)
	if err != nil {
		return fmt.Errorf("agent ownership lookup failed: %w", err)
	}
	if owner == "" || owner != callerWallet {
		return ErrForbidden
	}
	return nil
}

// marshalTools encodes a narrowing list; empty means "no extra narrowing".
func marshalTools(tools []string) (json.RawMessage, error) {
	if len(tools) == 0 {
		return nil, nil
	}
	return json.Marshal(tools)
}

// resolveGrantTarget loads the toolset by slug and runs both authority checks
// shared by every mutating grant operation.
func (s *Service) resolveGrantTarget(ctx context.Context, callerWallet string, agentID uint, slug string) (*models.ToolSet, error) {
	ts, _, err := s.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	// A grant can only be given for a toolset the wallet can already see.
	if !canSeeToolSet(ts, callerWallet) {
		return nil, ErrForbidden
	}
	if err := s.assertAgentOwnership(ctx, callerWallet, agentID, ts); err != nil {
		return nil, err
	}
	return ts, nil
}

// CreateAgentGrant binds a toolset to an agent, or updates the binding if it
// already exists ((agent_id, tool_set_id) is unique).
func (s *Service) CreateAgentGrant(ctx context.Context, callerWallet string, agentID uint, toolSetSlug string, enabledTools []string) (*models.AgentToolSetGrant, error) {
	ts, err := s.resolveGrantTarget(ctx, callerWallet, agentID, toolSetSlug)
	if err != nil {
		return nil, err
	}
	raw, err := marshalTools(enabledTools)
	if err != nil {
		return nil, err
	}

	var grant models.AgentToolSetGrant
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("agent_id = ? AND tool_set_id = ?", agentID, ts.ID).First(&grant).Error
		switch {
		case err == nil:
			return tx.Model(&grant).Updates(map[string]any{
				"owner_wallet":  callerWallet,
				"tool_set_slug": ts.Slug,
				"enabled_tools": rawOrNil(raw),
				"enabled":       true,
			}).Error
		case errors.Is(err, gorm.ErrRecordNotFound):
			grant = models.AgentToolSetGrant{
				OwnerWallet:  callerWallet,
				AgentID:      agentID,
				ToolSetID:    ts.ID,
				ToolSetSlug:  ts.Slug,
				EnabledTools: raw,
				Enabled:      true,
			}
			return tx.Create(&grant).Error
		default:
			return err
		}
	})
	if err != nil {
		return nil, err
	}
	return &grant, nil
}

// rawOrNil keeps a nil allow-list nil in a column map (GORM would otherwise
// write an empty JSON value that decodeToolNames reads as "present but empty",
// i.e. fail-closed).
func rawOrNil(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	// []byte, not string: the column scans back into json.RawMessage.
	return []byte(raw)
}

// ListAgentGrants returns the grants recorded for one agent. Only the agent's
// owner may read them.
func (s *Service) ListAgentGrants(ctx context.Context, callerWallet string, agentID uint) ([]models.AgentToolSetGrant, error) {
	if agentID == 0 {
		return nil, fmt.Errorf("agent_id is required")
	}
	if s.agentOwner != nil {
		owner, err := s.agentOwner.AgentOwner(ctx, agentID)
		if err != nil {
			return nil, fmt.Errorf("agent ownership lookup failed: %w", err)
		}
		if owner == "" || owner != callerWallet {
			return nil, ErrForbidden
		}
	}
	var grants []models.AgentToolSetGrant
	q := database.DB.Where("agent_id = ?", agentID)
	if s.agentOwner == nil {
		// Without ownership verification, scope the read to rows this wallet
		// created rather than exposing another wallet's grants.
		q = q.Where("owner_wallet = ?", callerWallet)
	}
	return grants, q.Order("id").Find(&grants).Error
}

// UpdateAgentGrant narrows/re-enables an existing grant. Nil fields are left
// untouched; passing an empty enabledTools slice does NOT clear the list (use
// nil semantics via the handler's pointer field).
func (s *Service) UpdateAgentGrant(ctx context.Context, callerWallet string, agentID uint, toolSetSlug string, enabledTools []string, enabled *bool) error {
	ts, err := s.resolveGrantTarget(ctx, callerWallet, agentID, toolSetSlug)
	if err != nil {
		return err
	}
	var grant models.AgentToolSetGrant
	if err := database.DB.Where("agent_id = ? AND tool_set_id = ?", agentID, ts.ID).
		First(&grant).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	updates := map[string]any{}
	if enabledTools != nil {
		raw, merr := marshalTools(enabledTools)
		if merr != nil {
			return merr
		}
		updates["enabled_tools"] = rawOrNil(raw)
	}
	if enabled != nil {
		updates["enabled"] = *enabled
	}
	if len(updates) == 0 {
		return nil
	}
	return database.DB.Model(&grant).Updates(updates).Error
}

// DeleteAgentGrant revokes a grant outright; the agent loses the toolset.
func (s *Service) DeleteAgentGrant(ctx context.Context, callerWallet string, agentID uint, toolSetSlug string) error {
	ts, err := s.resolveGrantTarget(ctx, callerWallet, agentID, toolSetSlug)
	if err != nil {
		return err
	}
	return database.DB.Where("agent_id = ? AND tool_set_id = ?", agentID, ts.ID).
		Delete(&models.AgentToolSetGrant{}).Error
}
