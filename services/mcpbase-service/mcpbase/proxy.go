// Lists and calls a registered server's tools on the user's behalf.

package mcpbase

// proxy.go is the server-side MCP proxy for owned bases: it lets a client
// browse and call an MCP base's tools WITHOUT the base's decrypted
// auth_token ever leaving the platform. The credential is decrypted here,
// used for exactly one upstream call, and discarded — the same shape as
// introspectBase/Discover, just exposed as its own pair of endpoints instead
// of being folded into a check/discover response.
//
// The token comes from the linked embassy ToolSet's CredentialEnc (nodeToken,
// toolset_sync.go). This is what lets a client introspect/call an auth'd base:
// GetBase/ListBases never return the credential (json:"-"), so before this
// existed a client with no way to present the base's own credential could
// only ever talk to an anonymous base.

import (
	"context"
	"errors"
	"net/http"

	"github.com/agenttale/shared/pkg/httpx"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/gin-gonic/gin"
)

// ErrProxyNotConfigured mirrors the message CheckBase/Discover already use
// when no Introspector was wired in (standalone deployments without it).
var ErrProxyNotConfigured = errors.New("introspection is not configured on this deployment")

// ProxyListTools lists an owned base's MCP tools server-side.
func (s *Service) ProxyListTools(ctx context.Context, ownerWallet string, id uint) ([]mcp.Tool, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	if s.introspect == nil {
		return nil, ErrProxyNotConfigured
	}
	token, err := s.nodeToken(ctx, base)
	if err != nil {
		return nil, err
	}
	return s.introspect.ListMCPTools(ctx, base, token)
}

// ProxyCallTool invokes one tool on an owned base server-side. args may be
// nil (a zero-argument tool).
func (s *Service) ProxyCallTool(ctx context.Context, ownerWallet string, id uint, name string, args map[string]any) (*mcp.CallResult, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	if s.introspect == nil {
		return nil, ErrProxyNotConfigured
	}
	token, err := s.nodeToken(ctx, base)
	if err != nil {
		return nil, err
	}
	return s.introspect.CallMCPTool(ctx, base, token, name, args)
}

// ProxyListTools handles GET /mcp-bases/:id/tools.
func (h *Handler) ProxyListTools(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	tools, err := h.svc.ProxyListTools(c.Request.Context(), c.GetString("wallet"), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	if tools == nil {
		tools = []mcp.Tool{}
	}
	c.JSON(http.StatusOK, gin.H{"tools": tools})
}

// proxyCallBody is the tools/call payload. An absent/empty body is a
// zero-argument call, not an error — most describe_project-style tools take
// none.
type proxyCallBody struct {
	Arguments map[string]any `json:"arguments"`
}

// ProxyCallTool handles POST /mcp-bases/:id/tools/:name/call.
func (h *Handler) ProxyCallTool(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	name := c.Param("name")

	var body proxyCallBody
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			httpx.JSON(c, http.StatusBadRequest, err.Error())
			return
		}
	}

	result, err := h.svc.ProxyCallTool(c.Request.Context(), c.GetString("wallet"), id, name, body.Arguments)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
