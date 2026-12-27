// Serves one toolset as an MCP server at /mcp/:slug.

package embassy

import (
	"context"
	"encoding/json"
	"github.com/agenttale/embassy-service/apierr"
	"io"
	"net/http"

	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
)

// mcpBodyLimit caps a single JSON-RPC request body.
const mcpBodyLimit = 1 << 20 // 1 MiB

// codeAuthRequired is the implementation-defined JSON-RPC error for
// unauthenticated tools/call attempts (-32000..-32099 is the spec's
// server-error range).
const codeAuthRequired = -32001

// MCPHandler serves the streamable-HTTP MCP endpoint POST /mcp/:slug.
type MCPHandler struct {
	svc     *Service
	exec    *Executor
	isAdmin func(wallet string) bool
}

// NewMCPHandler wires the MCP wire-protocol handler.
func NewMCPHandler(svc *Service, exec *Executor, isAdmin func(string) bool) *MCPHandler {
	return &MCPHandler{svc: svc, exec: exec, isAdmin: isAdmin}
}

// Serve handles one JSON-RPC request for the toolset named by :slug.
//
// Access model:
//   - published toolset → initialize / tools/list are public; tools/call
//     requires an authenticated wallet (JWT or API key) for the spend gate.
//   - private toolset   → owner/admin only, all methods (404 otherwise so
//     slugs aren't probeable).
func (h *MCPHandler) Serve(c *gin.Context) {
	slug := c.Param("slug")
	ts, defs, err := h.svc.GetBySlug(slug)
	if err != nil {
		apierr.JSON(c, http.StatusNotFound, "toolset not found")
		return
	}

	wallet := c.GetString("wallet")
	admin := h.isAdmin != nil && h.isAdmin(wallet)
	if ts.Visibility != "published" && wallet != ts.OwnerWallet && !admin {
		apierr.JSON(c, http.StatusNotFound, "toolset not found")
		return
	}

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, mcpBodyLimit))
	if err != nil {
		apierr.JSON(c, http.StatusBadRequest, "unreadable body")
		return
	}

	var req mcp.Request
	if err := json.Unmarshal(body, &req); err != nil {
		c.JSON(http.StatusOK, &mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.Error{Code: mcp.CodeParseError, Message: "invalid JSON"},
		})
		return
	}

	if req.Method == "tools/call" && wallet == "" {
		c.JSON(http.StatusOK, &mcp.Response{
			JSONRPC: "2.0", ID: req.ID,
			Error: &mcp.Error{Code: codeAuthRequired, Message: "authentication required: provide an Agent Tale API key (X-API-Key header)"},
		})
		return
	}

	session := &toolsetSession{ts: ts, defs: defs, exec: h.exec, wallet: wallet}
	resp := mcp.Handle(c.Request.Context(), &req, session)
	if resp == nil {
		c.Status(http.StatusAccepted) // notification — nothing to send back
		return
	}
	c.JSON(http.StatusOK, resp)
}

// toolsetSession adapts one ToolSet to the pkg/mcp Handler interface.
type toolsetSession struct {
	ts     *models.ToolSet
	defs   []models.ToolDef
	exec   *Executor
	wallet string
}

func (s *toolsetSession) ServerName() string { return "agenttale-" + s.ts.Slug }

func (s *toolsetSession) ListTools(ctx context.Context) ([]mcp.Tool, error) {
	tools := make([]mcp.Tool, 0, len(s.defs))
	for _, d := range s.defs {
		if d.Status != "active" || !toolEnabled(s.ts, d.Name) {
			continue
		}
		schema := d.InputSchema
		if schema == "" {
			schema = `{"type":"object","properties":{}}`
		}
		tools = append(tools, mcp.Tool{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: json.RawMessage(schema),
		})
	}
	return tools, nil
}

func (s *toolsetSession) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	// TODO(agent-grants): this HTTP surface has no agent context yet, so 0 keeps
	// the pre-grant behaviour. When external MCP clients need to act as a
	// specific agent, carry the id here (query param or header) and thread it
	// through toolsetSession.
	return s.exec.Call(ctx, s.ts, s.defs, s.wallet, "mcp", name, args, 0)
}
