// Decides which toolsets a wallet or agent can see and which tools it may
// call.

package embassy

// authority.go is the single place that answers "may this wallet — optionally
// acting as this agent — see and call this toolset?".
//
// Two independent layers, neither of which relaxes the other:
//
//  1. Visibility: a toolset is reachable when it is published or owned by the
//     caller (canSeeToolSet). This was previously an inline
//     `ts.Visibility != "published" && ts.OwnerWallet != wallet` check repeated
//     in three places; it now lives here only.
//  2. Grant: when a call is made *on behalf of an agent* (agentID > 0), the
//     wallet must additionally have recorded an enabled AgentToolSetGrant for
//     that (agent, toolset) pair — UNLESS the toolset is a platform default
//     (ts.IsDefault, v3.85), in which case a missing grant row means "usable"
//     rather than "refused". An explicit grant row always wins over the
//     default, in either direction: an enabled row keeps a non-default
//     toolset reachable, and a disabled row lets a wallet opt an agent out of
//     a default toolset it would otherwise inherit. A grant can only ever
//     NARROW a *non-default* toolset — it never makes an invisible toolset
//     reachable, so layer 1 is re-checked after loading a grant (the toolset
//     may have been un-published since the grant was made).
//
// agentID == 0 means "no agent context" and reproduces the pre-grant behaviour
// exactly, which every existing call path relies on.

import (
	"encoding/json"
	"errors"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// canSeeToolSet is the visibility rule. Empty wallet sees published only.
func canSeeToolSet(ts *models.ToolSet, wallet string) bool {
	if ts == nil {
		return false
	}
	return ts.Visibility == "published" || (wallet != "" && ts.OwnerWallet == wallet)
}

// VisibleToolSets returns published toolsets plus the caller's own (wallet may
// be empty for anonymous browsing). This is the query form of canSeeToolSet.
func (s *Service) VisibleToolSets(wallet string) ([]models.ToolSet, error) {
	var sets []models.ToolSet
	q := database.DB.Order("created_at DESC")
	if wallet != "" {
		q = q.Where("visibility = ? OR owner_wallet = ?", "published", wallet)
	} else {
		q = q.Where("visibility = ?", "published")
	}
	return sets, q.Find(&sets).Error
}

// AgentToolSets returns the toolsets an agent may use. agentID == 0 falls back
// to VisibleToolSets (no agent context — unchanged behaviour). Otherwise the
// result is the union of (a) toolsets with an enabled grant row for that
// agent and (b) visible platform-default toolsets that don't have a disabled
// grant row for that agent (v3.85 — see the file doc comment). Each is still
// run through canSeeToolSet so a revoked/un-published toolset drops out even
// though its grant row survives.
func (s *Service) AgentToolSets(wallet string, agentID uint) ([]models.ToolSet, error) {
	if agentID == 0 {
		return s.VisibleToolSets(wallet)
	}
	var grants []models.AgentToolSetGrant
	if err := database.DB.Where("agent_id = ?", agentID).Find(&grants).Error; err != nil {
		return nil, err
	}
	enabledIDs := make(map[uint]bool, len(grants))
	disabledIDs := make(map[uint]bool, len(grants))
	for _, g := range grants {
		if g.Enabled {
			enabledIDs[g.ToolSetID] = true
		} else {
			disabledIDs[g.ToolSetID] = true
		}
	}

	// VisibleToolSets is already ordered (created_at DESC) — preserve that
	// order in the result rather than rebuilding it from an unordered map.
	visible, err := s.VisibleToolSets(wallet)
	if err != nil {
		return nil, err
	}

	seen := make(map[uint]bool, len(visible))
	out := make([]models.ToolSet, 0, len(visible))
	for _, ts := range visible {
		if enabledIDs[ts.ID] || (ts.IsDefault && !disabledIDs[ts.ID]) {
			out = append(out, ts)
			seen[ts.ID] = true
		}
	}
	// An explicitly-enabled grant may reference a toolset the wallet doesn't
	// otherwise see in VisibleToolSets (e.g. it's private but was published
	// when the grant was made, then unpublished) — canSeeToolSet re-checks
	// each below so that case still drops out rather than leaking.
	for id := range enabledIDs {
		if seen[id] {
			continue
		}
		var ts models.ToolSet
		if err := database.DB.First(&ts, id).Error; err != nil {
			continue
		}
		if canSeeToolSet(&ts, wallet) {
			out = append(out, ts)
		}
	}
	return out, nil
}

// GetAgentGrant loads the grant binding agentID to toolSetID. Returns
// (nil, nil) when no grant row exists — callers decide what that means (a
// refusal for a non-default toolset, an implicit allow for a platform
// default — see CanAccess).
func (s *Service) GetAgentGrant(wallet string, agentID, toolSetID uint) (*models.AgentToolSetGrant, error) {
	if agentID == 0 {
		return nil, nil
	}
	var g models.AgentToolSetGrant
	err := database.DB.Where("agent_id = ? AND tool_set_id = ?", agentID, toolSetID).First(&g).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &g, nil
}

// CanAccess answers visibility + grant for one toolset in one call. When no
// grant row exists for (agentID, ts), a platform-default toolset (v3.85) is
// implicitly usable; any other toolset is refused, matching the pre-v3.85
// behaviour every existing call path relies on.
func (s *Service) CanAccess(ts *models.ToolSet, wallet string, agentID uint) bool {
	if !canSeeToolSet(ts, wallet) {
		return false
	}
	if agentID == 0 {
		return true
	}
	g, err := s.GetAgentGrant(wallet, agentID, ts.ID)
	if err != nil {
		return false
	}
	if g == nil {
		return ts.IsDefault
	}
	return g.Enabled
}

// decodeToolNames parses an EnabledTools allow-list. ok=false marks a corrupt
// list, which must fail closed rather than silently opening the toolset up
// (same rule as toolEnabled in mcp_import.go).
func decodeToolNames(raw models.EnabledToolsJSON) (names []string, present bool, ok bool) {
	if len(raw) == 0 {
		return nil, false, true
	}
	if err := json.Unmarshal([]byte(raw), &names); err != nil || len(names) == 0 {
		return nil, true, false
	}
	return names, true, true
}

// EffectiveTools returns the intersection of the toolset's allow-list and the
// grant's. nil means "no explicit restriction" (both sides empty → every tool
// the toolset exposes). A corrupt list on either side yields an empty non-nil
// slice, which CanCallTool treats as "nothing allowed".
func EffectiveTools(ts *models.ToolSet, grant *models.AgentToolSetGrant) []string {
	var tsNames, gNames []string
	tsPresent, gPresent := false, false

	if ts != nil {
		var ok bool
		tsNames, tsPresent, ok = decodeToolNames(ts.EnabledTools)
		if !ok {
			return []string{}
		}
	}
	if grant != nil {
		var ok bool
		gNames, gPresent, ok = decodeToolNames(grant.EnabledTools)
		if !ok {
			return []string{}
		}
	}

	switch {
	case !tsPresent && !gPresent:
		return nil
	case tsPresent && !gPresent:
		return tsNames
	case !tsPresent && gPresent:
		return gNames
	}

	allowed := make(map[string]bool, len(tsNames))
	for _, n := range tsNames {
		allowed[n] = true
	}
	out := make([]string, 0, len(gNames))
	for _, n := range gNames {
		if allowed[n] {
			out = append(out, n)
		}
	}
	return out
}

// CanCallTool reports whether toolName survives both allow-lists. It is the
// agent-level companion to toolEnabled, never a replacement for it — the
// executor checks both.
func CanCallTool(ts *models.ToolSet, grant *models.AgentToolSetGrant, toolName string) bool {
	eff := EffectiveTools(ts, grant)
	if eff == nil {
		return true
	}
	for _, n := range eff {
		if n == toolName {
			return true
		}
	}
	return false
}
