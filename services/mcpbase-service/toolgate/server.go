// Serves the agent-enabled tools as an MCP server.

package toolgate

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/agenttale/shared/pkg/mcp"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCP server of the node (F-MCP-06, FR-M3, NFR-I4): the official Go SDK's
// Streamable HTTP handler instead of the hand-written shared/pkg/mcp wire.
// It negotiates every revision the SDK knows — 2025-06-18 included, back to
// 2024-11-05 — validates MCP-Protocol-Version, answers initialize, ping,
// tools/list and tools/call. Stateless + JSON responses: no session store,
// each POST stands alone, so existing JSON-RPC clients keep working.
//
// The tool list is read from h on every request, so catalogue changes
// (enable/disable, approved resync) are visible immediately. Bearer auth is
// enforced by the caller (cmd/mcpbase) before this handler runs.

// ServerVersion is reported in initialize.
const ServerVersion = "1.0.0"

// NewMCPHandler serves h over MCP Streamable HTTP.
func NewMCPHandler(h mcp.Handler, maxBody int64) http.Handler {
	return sdkmcp.NewStreamableHTTPHandler(func(r *http.Request) *sdkmcp.Server {
		return newSDKServer(r.Context(), h)
	}, &sdkmcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: maxBody})
}

func newSDKServer(ctx context.Context, h mcp.Handler) *sdkmcp.Server {
	srv := sdkmcp.NewServer(&sdkmcp.Implementation{Name: h.ServerName(), Version: ServerVersion}, nil)
	tools, err := h.ListTools(ctx)
	if err != nil {
		return srv // an empty tool list; tools/call of anything then fails as unknown
	}
	for _, t := range tools {
		name := t.Name
		srv.AddTool(&sdkmcp.Tool{Name: t.Name, Description: t.Description, InputSchema: objectSchema(t.InputSchema)},
			func(ctx context.Context, req *sdkmcp.CallToolRequest) (*sdkmcp.CallToolResult, error) {
				args := map[string]any{}
				if raw := req.Params.Arguments; len(raw) > 0 && string(raw) != "null" {
					if err := json.Unmarshal(raw, &args); err != nil {
						return errorResult("arguments must be a JSON object"), nil
					}
				}
				res, err := h.CallTool(ctx, name, args)
				if err != nil {
					return errorResult(err.Error()), nil
				}
				out := &sdkmcp.CallToolResult{IsError: res.IsError}
				for _, c := range res.Content {
					out.Content = append(out.Content, &sdkmcp.TextContent{Text: c.Text})
				}
				return out, nil
			})
	}
	return srv
}

func errorResult(msg string) *sdkmcp.CallToolResult {
	return &sdkmcp.CallToolResult{IsError: true, Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: msg}}}
}

// objectSchema guarantees the "type":"object" root the SDK requires.
func objectSchema(raw json.RawMessage) json.RawMessage {
	var m map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil || m == nil {
		return json.RawMessage(`{"type":"object","properties":{}}`)
	}
	if m["type"] != "object" {
		m["type"] = "object"
		if _, ok := m["properties"]; !ok {
			m["properties"] = map[string]any{}
		}
		b, _ := json.Marshal(m)
		return b
	}
	return raw
}
