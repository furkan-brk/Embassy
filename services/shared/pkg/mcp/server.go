// Minimal MCP server for the services' own tool endpoints.

package mcp

import (
	"context"
	"encoding/json"
)

// Tool is the MCP wire representation of one callable tool.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// ContentBlock is one element of a tools/call result.
type ContentBlock struct {
	Type string `json:"type"` // "text"
	Text string `json:"text"`
}

// CallResult is what a Handler returns from CallTool. IsError signals a tool-
// level failure (upstream 4xx/5xx, validation, ...) which MCP reports inside
// the result rather than as a JSON-RPC error.
type CallResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// TextResult builds a single-text-block CallResult.
func TextResult(text string, isErr bool) *CallResult {
	return &CallResult{Content: []ContentBlock{{Type: "text", Text: text}}, IsError: isErr}
}

// Handler supplies the toolset-specific behaviour behind a /mcp/:slug
// endpoint. Implemented by services/embassy.
type Handler interface {
	// ServerName labels the server in the initialize handshake.
	ServerName() string
	// ListTools returns the tool definitions exposed to the client.
	ListTools(ctx context.Context) ([]Tool, error)
	// CallTool executes one tool. Returning an error maps to a JSON-RPC
	// internal error; tool-level failures should be a CallResult with IsError.
	CallTool(ctx context.Context, name string, args map[string]any) (*CallResult, error)
}

// Handle dispatches one decoded JSON-RPC request. Returns nil for
// notifications (nothing must be written back).
func Handle(ctx context.Context, req *Request, h Handler) *Response {
	if req.JSONRPC != "2.0" || req.Method == "" {
		return newError(req.ID, CodeInvalidRequest, "invalid JSON-RPC 2.0 request")
	}

	switch req.Method {
	case "initialize":
		return newResult(req.ID, map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{
				"name":    h.ServerName(),
				"version": "1.0.0",
			},
		})

	case "notifications/initialized", "notifications/cancelled":
		return nil

	case "ping":
		return newResult(req.ID, map[string]any{})

	case "tools/list":
		tools, err := h.ListTools(ctx)
		if err != nil {
			return newError(req.ID, CodeInternalError, err.Error())
		}
		if tools == nil {
			tools = []Tool{}
		}
		return newResult(req.ID, map[string]any{"tools": tools})

	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return newError(req.ID, CodeInvalidParams, "tools/call requires params.name")
		}
		if params.Arguments == nil {
			params.Arguments = map[string]any{}
		}
		result, err := h.CallTool(ctx, params.Name, params.Arguments)
		if err != nil {
			return newError(req.ID, CodeInternalError, err.Error())
		}
		return newResult(req.ID, result)

	default:
		if req.IsNotification() {
			return nil // unknown notifications are ignored per JSON-RPC 2.0
		}
		return newError(req.ID, CodeMethodNotFound, "method not supported: "+req.Method)
	}
}

// HandleRaw decodes a raw JSON body and dispatches it. A decode failure yields
// a parse-error response (id null).
func HandleRaw(ctx context.Context, body []byte, h Handler) *Response {
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		return newError(nil, CodeParseError, "invalid JSON")
	}
	return Handle(ctx, &req, h)
}
