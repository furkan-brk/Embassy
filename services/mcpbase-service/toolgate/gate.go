package toolgate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
)

// Gate is the node's tool layer wired together: the catalogue decides what
// agents may call, the executor makes the call, Import/Resync feed the
// catalogue. One Gate per upstream service.
type Gate struct {
	ServiceID string
	Catalog   *Catalog
	Exec      *Executor
	Guard     *netguard.Guard
	// SpecSource re-reads the spec for a resync ("" source = not configured).
	SpecSource func(ctx context.Context) ([]byte, error)
	// Discover backs DiscoverServices (pathfinder); nil = not available here.
	Discover func(ctx context.Context) (any, error)
	// OnTest receives the metadata of every test call (audit: tool, ok, bytes).
	OnTest func(ctx context.Context, actor, tool string, ok bool, bytes int)

	mu      sync.Mutex
	lastRep *ImportReport
}

// Bootstrap imports raw (the spec the node started with) into the catalogue:
// the first run fills it, later runs record a pending diff when the spec changed.
func (g *Gate) Bootstrap(ctx context.Context, raw []byte, actor string) (ImportReport, *Diff, error) {
	doc, rep, err := Import(raw)
	if err != nil {
		return ImportReport{}, nil, err
	}
	d, err := g.Catalog.Sync(ctx, doc, actor)
	g.mu.Lock()
	g.lastRep = &rep
	g.mu.Unlock()
	return rep, d, err
}

// AgentTools are the MCP tools agents see: enabled, non-Confidential entries.
func (g *Gate) AgentTools() []mcp.Tool {
	enabled := true
	entries := g.Catalog.Entries("", &enabled)
	out := make([]mcp.Tool, 0, len(entries))
	for _, e := range entries {
		if e.DataClass == ClassConfidential {
			continue
		}
		schema, err := json.Marshal(e.Def.InputSchema)
		if err != nil || len(e.Def.InputSchema) == 0 {
			schema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		desc := e.Def.Description
		if desc == "" {
			desc = e.Def.HTTPMethod + " " + e.Def.PathTemplate
		}
		out = append(out, mcp.Tool{Name: e.Name, Description: desc, InputSchema: schema})
	}
	return out
}

// Call runs an agent's tool call: only enabled, non-Confidential tools.
func (g *Gate) Call(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	def, err := g.Catalog.AgentTool(name)
	switch {
	case errors.Is(err, ErrUnknownTool):
		return mcp.TextResult("unknown tool: "+name, true), nil
	case err != nil:
		return mcp.TextResult("tool "+name+" is not enabled for agents on this node", true), nil
	}
	res, err := g.Exec.Call(ctx, def, args)
	if err != nil {
		return mcp.TextResult(err.Error(), true), nil
	}
	text := string(res.Body)
	if res.IsError() {
		text = fmt.Sprintf("HTTP %d\n%s", res.Status, text)
	}
	if res.Truncated {
		text += "\n[truncated]"
	}
	return mcp.TextResult(text, res.IsError()), nil
}

// ── gateway.MCPAdminPort (dashboard /api/v1/mcp/*) ─────────────────────────

// ImportService previews an import: {spec_url} (fetched through the guard) or
// {spec} (inline text). The catalogue does not change until ConfirmImport.
func (g *Gate) ImportService(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	raw, err := g.specFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	rep, d, err := g.Bootstrap(ctx, raw, actor)
	if err != nil {
		return nil, err
	}
	return map[string]any{"service_id": g.ServiceID, "report": rep, "pending": d}, nil
}

// ConfirmImport approves the pending diff {diff_id}.
func (g *Gate) ConfirmImport(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	id, _ := req["diff_id"].(string)
	if err := g.Catalog.ApproveResync(ctx, strings.TrimSpace(id), actor); err != nil {
		return nil, err
	}
	return map[string]any{"service_id": g.ServiceID, "applied": id, "tools": len(g.Catalog.Entries("", nil))}, nil
}

// DiscoverServices runs the pathfinder when configured.
func (g *Gate) DiscoverServices(ctx context.Context, _ string, _ map[string]any) (map[string]any, error) {
	if g.Discover == nil {
		return nil, errors.New("toolgate: discovery is not enabled on this node")
	}
	res, err := g.Discover(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"candidates": res}, nil
}

// ResyncService re-reads the spec and returns the pending diff (nil = no change).
func (g *Gate) ResyncService(ctx context.Context, actor, serviceID string) (map[string]any, error) {
	if serviceID != g.ServiceID {
		return nil, fmt.Errorf("%w: service %q", ErrUnknownTool, serviceID)
	}
	if g.SpecSource == nil {
		return nil, errors.New("toolgate: no spec source configured for resync")
	}
	raw, err := g.SpecSource(ctx)
	if err != nil {
		return nil, err
	}
	rep, d, err := g.Bootstrap(ctx, raw, actor)
	if err != nil {
		return nil, err
	}
	return map[string]any{"service_id": g.ServiceID, "report": rep, "pending": d}, nil
}

// ListTools lists the catalogue; class "" = all, agent "true"/"false"/"" = filter.
func (g *Gate) ListTools(_ context.Context, dataClass, agentAllowed string) (map[string]any, error) {
	class := DataClass(strings.ToLower(strings.TrimSpace(dataClass)))
	if class != "" && !class.Valid() {
		return nil, ErrBadClass
	}
	var agent *bool
	switch strings.ToLower(strings.TrimSpace(agentAllowed)) {
	case "true", "1":
		v := true
		agent = &v
	case "false", "0":
		v := false
		agent = &v
	}
	entries := g.Catalog.Entries(class, agent)
	items := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		items = append(items, entryView(e))
	}
	return map[string]any{"service_id": g.ServiceID, "tools": items, "pending": g.Catalog.Pending()}, nil
}

// UpdateTool sets {data_class?, agent_enabled?}.
func (g *Gate) UpdateTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	var class *DataClass
	if v, ok := req["data_class"].(string); ok {
		c := DataClass(strings.ToLower(strings.TrimSpace(v)))
		class = &c
	}
	var agent *bool
	if v, ok := req["agent_enabled"].(bool); ok {
		agent = &v
	}
	if class == nil && agent == nil {
		return nil, errors.New("toolgate: nothing to update (data_class, agent_enabled)")
	}
	e, err := g.Catalog.Update(ctx, toolID, actor, class, agent)
	if err != nil {
		return nil, err
	}
	return entryView(e), nil
}

// TestTool runs {args, confirm_confidential} and returns the masked preview.
func (g *Gate) TestTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error) {
	args, _ := req["args"].(map[string]any)
	confirm, _ := req["confirm_confidential"].(bool)
	p, err := TestTool(ctx, g.Catalog, g.Exec, toolID, args, confirm, func(tool string, ok bool, n int) {
		if g.OnTest != nil {
			g.OnTest(ctx, actor, tool, ok, n)
		}
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"tool": p.Tool, "ok": p.OK, "status": p.Status, "bytes": p.Bytes,
		"truncated": p.Truncated, "masked": p.Masked, "preview": p.Preview}, nil
}

func entryView(e Entry) map[string]any {
	return map[string]any{"id": e.Name, "name": e.Name, "method": e.Def.HTTPMethod, "path": e.Def.PathTemplate,
		"description": e.Def.Description, "data_class": e.DataClass, "class_source": e.ClassSource,
		"agent_enabled": e.AgentEnabled, "schema_hash": e.SchemaHash, "updated_at": e.UpdatedAt}
}

func (g *Gate) specFromRequest(ctx context.Context, req map[string]any) ([]byte, error) {
	if s, ok := req["spec"].(string); ok && strings.TrimSpace(s) != "" {
		if len(s) > MaxSpecBytes {
			return nil, ErrSpecTooLarge
		}
		return []byte(s), nil
	}
	if u, ok := req["spec_url"].(string); ok && strings.TrimSpace(u) != "" {
		return Fetch(ctx, g.Guard, strings.TrimSpace(u), 0)
	}
	return nil, errors.New("toolgate: spec or spec_url is required")
}

// ReadSpecFile reads a local spec with the 10 MiB cap.
func ReadSpecFile(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Size() > MaxSpecBytes {
		return nil, ErrSpecTooLarge
	}
	return os.ReadFile(path)
}
