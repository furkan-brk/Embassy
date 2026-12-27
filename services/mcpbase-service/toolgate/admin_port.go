// Catalogue management behind embassyports.IMCPAdminService.

package toolgate

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
)

// AdminPort is the SDD-shaped IMCPAdminService (Table 16) over a Gate. The
// dashboard keeps its map-shaped MCPAdminPort (the same Gate); this port is
// the typed cross-subsystem contract.
//
// Deviations (embassyports/README "SDD'den sapmalar"):
//   - ClassifyTool never enables a Confidential tool for agents
//     (agentAllowed=true on a Confidential tool is ErrToolNotAllowed); the
//     operator lowers the class first, which is audited.
//   - TestTool cannot confirm a Confidential tool (no parameter for it): the
//     dashboard's confirm_confidential flow is the only way to test one.
//   - ImportOpenAPISpec imports every operation of a NEW service with its
//     suggested class (the dashboard previews and lets the operator pick);
//     for an existing service it records a pending resync and returns the
//     diff without applying it. ServiceAuth.SecretRef names a secret already
//     sealed with the dashboard's auth endpoint.
type AdminPort struct {
	Gate  *Gate
	Actor string // audit actor ("" = "admin-port")
}

var _ embassyports.IMCPAdminService = (*AdminPort)(nil)

func (p *AdminPort) actor() string {
	if p.Actor != "" {
		return p.Actor
	}
	return "admin-port"
}

// ImportOpenAPISpec imports source as the service at baseURI.
func (p *AdminPort) ImportOpenAPISpec(ctx context.Context, source embassyports.SpecSource, baseURI string,
	auth embassyports.ServiceAuth) (embassyports.ImportResult, error) {
	req := map[string]any{"base_uri": baseURI}
	switch {
	case len(source.Body) > 0:
		req["spec_base64"] = base64.StdEncoding.EncodeToString(source.Body)
	case source.URL != "":
		req["spec_url"] = source.URL
	default:
		return embassyports.ImportResult{}, ErrSpecMissing
	}
	out, err := p.Gate.ImportService(ctx, p.actor(), req)
	if err != nil {
		return embassyports.ImportResult{}, err
	}
	res := embassyports.ImportResult{Added: []string{}, Changed: []string{}, Removed: []string{}, Skipped: map[string]string{}}
	if rep, ok := out["report"].(ImportReport); ok {
		for _, s := range rep.Skipped {
			res.Skipped[s.Where] = s.Reason
		}
	}
	if out["mode"] == "resync" {
		if d, ok := out["pending"].(*Diff); ok && d != nil {
			for _, ch := range d.Changes {
				switch ch.Kind {
				case "added":
					res.Added = append(res.Added, ch.Name)
				case "changed":
					res.Changed = append(res.Changed, ch.Name)
				case "removed":
					res.Removed = append(res.Removed, ch.Name)
				}
			}
		}
		return res, nil
	}
	confirmed, err := p.Gate.ConfirmImport(ctx, p.actor(), map[string]any{"preview_id": out["preview_id"]})
	if err != nil {
		return embassyports.ImportResult{}, err
	}
	if added, ok := confirmed["applied"].([]string); ok {
		res.Added = append(res.Added, added...)
	}
	if auth.Kind != "" {
		id, _ := confirmed["service_id"].(string)
		if err := p.Gate.Catalog.SetServiceAuth(ctx, id, auth, p.actor()); err != nil {
			return res, err
		}
	}
	return res, nil
}

// DiscoverServices proposes candidates inside ALLOWED_TOOL_CIDRS.
func (p *AdminPort) DiscoverServices(ctx context.Context, cidrs []string, useDocker bool) ([]embassyports.CandidateSpec, error) {
	if p.Gate.Discover == nil {
		return nil, errors.New("toolgate: discovery is not enabled on this node")
	}
	return p.Gate.Discover(ctx, DiscoverRequest{CIDRs: cidrs, Docker: useDocker})
}

// ListTools lists the catalogue with its data class and agent flag.
func (p *AdminPort) ListTools(_ context.Context, filter embassyports.ToolFilter) ([]embassyports.ToolDefinition, error) {
	class := DataClass(filter.DataClass)
	if class != "" && !class.Valid() {
		return nil, ErrBadClass
	}
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	out := []embassyports.ToolDefinition{}
	for _, e := range p.Gate.Catalog.Entries(class, filter.AgentAllowed) {
		if q != "" && !strings.Contains(strings.ToLower(e.Name+" "+e.Def.Description), q) {
			continue
		}
		out = append(out, toolDefinition(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ClassifyTool sets the data class and the agent flag.
func (p *AdminPort) ClassifyTool(ctx context.Context, toolID string, dataClass embassyports.DataClass,
	agentAllowed bool) (embassyports.ToolDefinition, error) {
	class := DataClass(dataClass)
	e, err := p.Gate.Catalog.Update(ctx, toolID, p.actor(), &class, &agentAllowed)
	if err != nil {
		return embassyports.ToolDefinition{}, err
	}
	return toolDefinition(e), nil
}

// TestTool returns status, latency and the masked 2 KiB preview.
func (p *AdminPort) TestTool(ctx context.Context, toolID string, sampleArgs json.RawMessage) (embassyports.ToolTestResult, error) {
	args := map[string]any{}
	if len(sampleArgs) > 0 && strings.TrimSpace(string(sampleArgs)) != "null" {
		if err := json.Unmarshal(sampleArgs, &args); err != nil {
			return embassyports.ToolTestResult{}, errors.New("toolgate: sample arguments must be a JSON object")
		}
	}
	pv, err := p.Gate.testTool(ctx, p.actor(), toolID, args, false)
	if err != nil {
		return embassyports.ToolTestResult{}, err
	}
	if len(pv.InvalidArgs) > 0 {
		return embassyports.ToolTestResult{}, &ArgsError{Violations: pv.InvalidArgs}
	}
	if pv.Error != "" {
		if pv.Error == "timeout" {
			return embassyports.ToolTestResult{LatencyMs: pv.LatencyMs}, ErrUpstreamTimeout
		}
		return embassyports.ToolTestResult{LatencyMs: pv.LatencyMs}, newPortError(pv.Error, embassyports.ErrUpstream)
	}
	return embassyports.ToolTestResult{Status: pv.Status, LatencyMs: pv.LatencyMs, Preview: pv.Preview,
		Truncated: pv.Truncated, Bytes: pv.Bytes}, nil
}

// ArgsError lists the schema violations of test arguments (paths and kinds).
type ArgsError struct{ Violations []ArgViolation }

func (e *ArgsError) Error() string {
	parts := make([]string, 0, len(e.Violations))
	for _, v := range e.Violations {
		parts = append(parts, v.Path+": "+v.Kind)
	}
	return "toolgate: arguments do not match the input schema (" + strings.Join(parts, ", ") + ")"
}

func toolDefinition(e Entry) embassyports.ToolDefinition {
	t := mcpTool(e)
	return embassyports.ToolDefinition{ToolID: e.Name, Name: e.Name, Description: t.Description,
		InputSchema: t.InputSchema, DataClass: embassyports.DataClass(e.DataClass),
		AgentAllowed: e.AgentEnabled && e.DataClass != ClassConfidential}
}
