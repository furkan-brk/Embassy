// HTTP API of the stdio runner: start a session, call a tool, drop the
// session.

package stdiorunner

// api.go is the runner's entire externally reachable surface: three routes,
// all under /internal, all gated by the shared internal-service token. There
// are deliberately NO public routes — embassy-service is the only intended
// caller, and the binary should additionally be bound to an internal-only
// address (see cmd/stdiorunner/main.go).

import (
	"errors"
	"github.com/agenttale/embassy-service/apierr"
	"net/http"

	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// API adapts Manager to HTTP.
type API struct {
	mgr *Manager
}

// NewAPI returns the HTTP API of mgr.
func NewAPI(mgr *Manager) *API { return &API{mgr: mgr} }

// SessionRequest is the POST /internal/stdio/sessions payload.
type SessionRequest struct {
	ToolSetID string            `json:"toolset_id" binding:"required"`
	Command   string            `json:"command" binding:"required"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

// ToolPreview mirrors mcp.Tool on the wire so the import dry-run preview and
// the MCP tools/list shape stay identical.
type ToolPreview struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	InputSchema any    `json:"input_schema"`
}

// SessionResponse is returned by the warm-or-create route.
type SessionResponse struct {
	ToolSetID  string        `json:"toolset_id"`
	ServerName string        `json:"server_name,omitempty"`
	Tools      []ToolPreview `json:"tools"`
}

// CallRequest is the POST /internal/stdio/sessions/:toolsetID/call payload.
type CallRequest struct {
	ToolName string         `json:"tool_name" binding:"required"`
	Args     map[string]any `json:"args"`
	// Spec lets a cold call warm the session in the same round-trip. Optional:
	// when omitted the session must already exist.
	Spec *SessionRequest `json:"spec,omitempty"`
}

// RegisterRoutes mounts the internal API on r. token is the shared
// INTERNAL_SERVICE_TOKEN; the middleware rejects a missing or wrong header
// with 401 before any handler runs.
func RegisterRoutes(r *gin.Engine, api *API, token string) {
	g := r.Group("/internal/stdio", middleware.InternalServiceAuth(token))
	g.POST("/sessions", api.EnsureSession)
	g.POST("/sessions/:toolsetID/call", api.CallTool)
	g.DELETE("/sessions/:toolsetID", api.DropSession)
}

// EnsureSession handles POST /internal/stdio/sessions: validate, warm-or-
// create the sandbox, and return its tool list. Idempotent — calling it for a
// toolset that already has a session returns that session's current tools
// without touching Docker, which is what makes the dry-run preview cheap.
func (a *API) EnsureSession(c *gin.Context) {
	var req SessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	s, err := a.mgr.Ensure(c.Request.Context(), Spec{
		ToolSetID: req.ToolSetID,
		Command:   req.Command,
		Args:      req.Args,
		Env:       req.Env,
	})
	if err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, SessionResponse{
		ToolSetID:  s.toolSetID,
		ServerName: s.serverName,
		Tools:      previewTools(s.tools),
	})
}

// CallTool handles POST /internal/stdio/sessions/:toolsetID/call. When the
// body carries a spec, the session is warmed first, so the executor's cold
// path is a single request.
func (a *API) CallTool(c *gin.Context) {
	toolSetID := c.Param("toolsetID")
	var req CallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.Spec != nil {
		// The path parameter is authoritative: a spec may not redirect the
		// call to another toolset's sandbox.
		spec := Spec{
			ToolSetID: toolSetID,
			Command:   req.Spec.Command,
			Args:      req.Spec.Args,
			Env:       req.Spec.Env,
		}
		if _, err := a.mgr.Ensure(c.Request.Context(), spec); err != nil {
			apierr.JSON(c, statusFor(err), err.Error())
			return
		}
	}
	res, err := a.mgr.CallTool(c.Request.Context(), toolSetID, req.ToolName, req.Args)
	if err != nil {
		// A tool-level JSON-RPC error is the server's answer, not a runner
		// failure: hand it back as an isError result so it flows through
		// embassy's normal charge/log tail.
		var rerr *rpcError
		if errors.As(err, &rerr) {
			c.JSON(http.StatusOK, mcp.TextResult(rerr.Error(), true))
			return
		}
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

// DropSession handles DELETE /internal/stdio/sessions/:toolsetID — an explicit
// tear-down for toolset deletion and cancelled imports, so a container never
// waits out the idle timeout after its toolset is gone.
func (a *API) DropSession(c *gin.Context) {
	dropped := a.mgr.Drop(c.Param("toolsetID"))
	c.JSON(http.StatusOK, gin.H{"dropped": dropped})
}

// statusFor maps runner errors onto HTTP status codes. A disallowed command is
// the caller's fault (400); a reaped session is a retryable conflict (409);
// everything else is a runner-side failure (502 — the sandbox is "upstream").
func statusFor(err error) int {
	var notAllowed *ErrCommandNotAllowed
	var invalid *ErrInvalidSpec
	switch {
	case errors.As(err, &notAllowed), errors.As(err, &invalid):
		return http.StatusBadRequest
	case errors.Is(err, ErrNoSession):
		return http.StatusConflict
	default:
		return http.StatusBadGateway
	}
}

func previewTools(tools []mcp.Tool) []ToolPreview {
	out := make([]ToolPreview, 0, len(tools))
	for _, t := range tools {
		var schema any
		if len(t.InputSchema) > 0 {
			schema = t.InputSchema
		}
		out = append(out, ToolPreview{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: schema,
		})
	}
	return out
}
