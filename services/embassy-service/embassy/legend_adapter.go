// Lets a Legend agent node list and call toolset tools.

package embassy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/claude"
)

// legendToolSeparator namespaces tool names per toolset so two toolsets with
// the same operationId can't collide inside one Claude tools array: the model
// sees "<slug>__<tool>" and CallTool routes it back.
const legendToolSeparator = "__"

// LegendToolRunner exposes MCP toolsets to Legend agent nodes. It
// structurally satisfies workspace.NodeToolRunner — workspace defines the
// interface and never imports this package (bridge pattern). It is the
// in-process form; workspacesvc uses workspace.HTTPToolRunner instead.
type LegendToolRunner struct {
	svc  *Service
	exec *Executor
}

// NewLegendToolRunner wires the Legend-side adapter.
func NewLegendToolRunner(svc *Service, exec *Executor) *LegendToolRunner {
	return &LegendToolRunner{svc: svc, exec: exec}
}

// ListTools returns Claude tool definitions for every toolset slug the wallet
// may use (its own or published ones). Unknown/forbidden slugs are skipped —
// a stale node reference shouldn't fail the whole workflow. agentID > 0
// additionally requires an enabled grant for that agent; 0 means no agent
// context and behaves exactly as before.
func (r *LegendToolRunner) ListTools(ctx context.Context, wallet string, agentID uint, slugs []string) ([]claude.Tool, error) {
	var tools []claude.Tool
	for _, slug := range slugs {
		ts, defs, err := r.svc.GetBySlug(slug)
		if err != nil {
			continue
		}
		if !r.svc.CanAccess(ts, wallet, agentID) {
			continue
		}
		for _, d := range defs {
			if d.Status != "active" {
				continue
			}
			schema := d.InputSchema
			if schema == "" {
				schema = `{"type":"object","properties":{}}`
			}
			desc := d.Description
			if ts.SpendCost > 0 && ts.OwnerWallet != wallet {
				desc = strings.TrimSpace(desc + fmt.Sprintf(" (costs %d credit(s) per call)", ts.SpendCost))
			}
			tools = append(tools, claude.Tool{
				Name:        ts.Slug + legendToolSeparator + d.Name,
				Description: desc,
				InputSchema: json.RawMessage(schema),
			})
		}
	}
	return tools, nil
}

// CallTool routes a namespaced tool call back to its toolset and executes it
// through the spend-gated executor with source="legend".
func (r *LegendToolRunner) CallTool(ctx context.Context, wallet string, agentID uint, name string, args map[string]any) (string, bool, error) {
	slug, toolName, ok := strings.Cut(name, legendToolSeparator)
	if !ok {
		return "", false, fmt.Errorf("malformed tool name %q", name)
	}
	ts, defs, err := r.svc.GetBySlug(slug)
	if err != nil {
		return "", false, fmt.Errorf("toolset %q not found", slug)
	}
	if !r.svc.CanAccess(ts, wallet, agentID) {
		return "", false, fmt.Errorf("toolset %q not accessible", slug)
	}
	res, err := r.exec.Call(ctx, ts, defs, wallet, "legend", toolName, args, agentID)
	if err != nil {
		return "", false, err
	}
	var sb strings.Builder
	for _, b := range res.Content {
		sb.WriteString(b.Text)
	}
	return sb.String(), res.IsError, nil
}
