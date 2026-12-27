// Tool catalogue actions of the panel.

package main

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/pathfinder"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/embassyports"
)

// mcpAdminPort serves the dashboard's /api/v1/mcp/* with the real tool gate
// and turns its typed errors into error-catalogue codes (NFR-U4): an SSRF
// refusal is SSRF_BLOCKED, a parser error SPEC_PARSE with the line, and so
// on — never a 500 for an operator mistake.
type mcpAdminPort struct{ g *toolgate.Gate }

var _ gateway.MCPAdminPort = mcpAdminPort{}

// ImportService reads an API description and returns the tools found;
// nothing is added yet.
func (p mcpAdminPort) ImportService(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	out, err := p.g.ImportService(ctx, actor, req)
	return out, toolErr(err)
}

// ConfirmImport adds the tools the operator chose from the preview.
func (p mcpAdminPort) ConfirmImport(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	out, err := p.g.ConfirmImport(ctx, actor, req)
	return out, toolErr(err)
}

// DiscoverServices looks for services on the allowed network ranges.
func (p mcpAdminPort) DiscoverServices(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	out, err := p.g.DiscoverServices(ctx, actor, req)
	return out, toolErr(err)
}

// ResyncService reads a service's description again and returns the
// differences.
func (p mcpAdminPort) ResyncService(ctx context.Context, actor, serviceID string) (map[string]any, error) {
	out, err := p.g.ResyncService(ctx, actor, serviceID)
	return out, toolErr(err)
}

// SetServiceAuth stores a service's credential, encrypted.
func (p mcpAdminPort) SetServiceAuth(ctx context.Context, actor, serviceID string, req map[string]any) (map[string]any, error) {
	out, err := p.g.SetServiceAuth(ctx, actor, serviceID, req)
	return out, toolErr(err)
}

// ListTools lists the tools by data class and agent access.
func (p mcpAdminPort) ListTools(ctx context.Context, dataClass, agentAllowed string) (map[string]any, error) {
	out, err := p.g.ListTools(ctx, dataClass, agentAllowed)
	return out, toolErr(err)
}

// UpdateTool changes a tool's data class or agent access.
func (p mcpAdminPort) UpdateTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	out, err := p.g.UpdateTool(ctx, actor, toolID, req)
	return out, toolErr(err)
}

// TestTool calls a tool once and returns a masked preview.
func (p mcpAdminPort) TestTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	out, err := p.g.TestTool(ctx, actor, toolID, req)
	return out, toolErr(err)
}

// toolErr maps a tool-layer error to the gateway's error catalogue.
func toolErr(err error) error {
	if err == nil {
		return nil
	}
	var cat *gateway.CatalogError
	if errors.As(err, &cat) {
		return err
	}
	pub := func(code string) error { return gateway.NewPublicCatalogError(code, err.Error()) }
	switch {
	case errors.Is(err, embassyports.ErrSSRFBlocked), errors.Is(err, embassyports.ErrRangeNotAllowed):
		return pub(gateway.ErrCodeSSRFBlocked)
	case errors.Is(err, embassyports.ErrSpecParse):
		return pub(gateway.ErrCodeSpecParse)
	case errors.Is(err, toolgate.ErrSpecTooLarge):
		return pub(gateway.ErrCodePayloadTooLarge)
	case errors.Is(err, toolgate.ErrConfirmConfidential), errors.Is(err, embassyports.ErrToolNotAllowed):
		return pub(gateway.ErrCodeToolConfidential)
	case errors.Is(err, embassyports.ErrToolDenied):
		return pub(gateway.ErrCodeToolDenied)
	case errors.Is(err, embassyports.ErrToolNotFound), errors.Is(err, embassyports.ErrNotFound):
		return pub(gateway.ErrCodeNotFound)
	case errors.Is(err, embassyports.ErrConflict):
		return pub(gateway.ErrCodeConflict)
	case errors.Is(err, embassyports.ErrUpstreamTimeout):
		return pub(gateway.ErrCodeUpstreamTimeout)
	case errors.Is(err, embassyports.ErrUpstream):
		return pub(gateway.ErrCodeUpstreamFailed)
	case errors.Is(err, toolgate.ErrNoCredentialKey):
		return gateway.NewCatalogError(gateway.ErrCodeVaultLocked, err.Error())
	case errors.Is(err, pathfinder.ErrDockerOff):
		return pub(gateway.ErrCodeBadRequest)
	case strings.HasPrefix(err.Error(), "toolgate:") || strings.HasPrefix(err.Error(), "pathfinder:"):
		// Validation messages of the tool layer (bad class, missing
		// base_uri, nothing selected …) name fields, never values.
		return pub(gateway.ErrCodeBadRequest)
	}
	return err
}

// assignmentLookup reads an assignment's allow-list and agreement from the
// runner store (IMCPToolCaller.ListAllowedTools).
func assignmentLookup(store embassy.Store) toolgate.AssignmentLookup {
	return func(_ context.Context, id string) ([]string, string, error) {
		n, err := strconv.ParseUint(strings.TrimSpace(id), 10, 64)
		if err != nil {
			return nil, "", embassyports.ErrAssignmentNotFound
		}
		list, err := store.LoadAssignments()
		if err != nil {
			return nil, "", err
		}
		for _, a := range list {
			if uint64(a.ID) == n {
				return a.AllowList, a.AgreementID, nil
			}
		}
		return nil, "", embassyports.ErrAssignmentNotFound
	}
}

// wireToolCaller routes every tool call of the runner through
// IMCPToolCaller (F-MCP-07): the node's ScopeVerifier confirms each call and
// the trace comes back as digests. Built-in tools (describe_project,
// pathfinder) stay reachable through the local handler.
func wireToolCaller(r *embassy.Runner, store embassy.Store, g *toolgate.Gate, local *baseHandler, jobs func() embassyports.IToolScopeVerifier) *toolgate.Caller {
	c := &toolgate.Caller{
		Gate:        g,
		Scope:       embassy.ScopeVerifier{Runner: r, Jobs: lazyScope(jobs)},
		Assignments: assignmentLookup(store),
		Local:       local,
		LocalTools:  []string{"describe_project", pathfinderToolName, legacyDiscoverToolName},
	}
	r.ToolCaller = c
	return c
}

// lazyScope answers job-context scope checks once remote jobs are on (they
// start after the tool caller is wired); until then a job call is refused.
type lazyScope func() embassyports.IToolScopeVerifier

// IsToolInScope checks a tool against the assignment's allow-list.
func (f lazyScope) IsToolInScope(ctx context.Context, c embassyports.CallerContext, toolID string) (embassyports.ScopeDecision, error) {
	if f != nil {
		if v := f(); v != nil {
			return v.IsToolInScope(ctx, c, toolID)
		}
	}
	return embassyports.ScopeDecision{Reason: "remote jobs are not run on this node"}, nil
}
