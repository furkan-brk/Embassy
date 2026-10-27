package embassy

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
)

// Handler exposes the toolset management REST surface.
type Handler struct {
	svc     *Service
	exec    *Executor
	infer   InferenceClient
	isAdmin func(wallet string) bool
}

// NewHandler wires the REST handler. isAdmin is the ADMIN_WALLETS predicate
// from config — toolset creation is admin-gated, ownership operations are not.
// infer may be nil (schema inference endpoints return 503).
func NewHandler(svc *Service, exec *Executor, infer InferenceClient, isAdmin func(string) bool) *Handler {
	return &Handler{svc: svc, exec: exec, infer: infer, isAdmin: isAdmin}
}

func (h *Handler) admin(c *gin.Context) bool {
	return h.isAdmin != nil && h.isAdmin(c.GetString("wallet"))
}

// statusFor maps service errors to HTTP codes.
func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrCredentialNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrForbidden), errors.Is(err, ErrStdioNotApproved):
		return http.StatusForbidden
	case errors.Is(err, ErrManagedByBase):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

// CreateToolSet handles POST /api/v1/toolsets (admin only — enforced by the
// AdminOnly middleware on the route).
func (h *Handler) CreateToolSet(c *gin.Context) {
	var req ImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, defs, warnings, err := h.svc.ImportFromSpec(c.GetString("wallet"), req)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	for _, w := range warnings {
		log.Printf("[embassy] import warning (toolset=%s): %s", ts.Slug, w)
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs, "warnings": warnings})
}

// ImportMCPRequest is the POST /api/v1/toolsets/import-mcp payload.
type ImportMCPRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	// McpURL wraps a REMOTE MCP server (Kind=="native_mcp"). Command/Args/Env
	// instead register a `.mcp.json`-style stdio entry the platform RUNS
	// itself (Kind=="stdio_mcp"). Exactly one of McpURL / Command is required
	// — validated in ImportMCPToolSet, which is why neither carries
	// binding:"required" any more.
	McpURL string `json:"mcp_url"`
	// Command must be npx, uvx or deno, and the entry must resolve to an
	// admin-approved, version-pinned catalog package (stdio_catalog.go). The
	// runner's own allowlist (embassy/stdiorunner) is a second, independent
	// check before any container is created.
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	// AuthParamName is the header carrying AuthToken (default Authorization);
	// AuthToken is sent verbatim, so a bearer token includes the "Bearer "
	// prefix. Stored AES-GCM encrypted, never returned.
	AuthParamName string `json:"auth_param_name"`
	AuthToken     string `json:"auth_token"`
	// EnabledTools optionally restricts which upstream tools are callable.
	// Omitted/empty exposes all of them.
	EnabledTools []string `json:"enabled_tools"`
	// DryRun previews the upstream's tools without persisting anything —
	// nothing reaches the database, and the response is 200, not 201.
	DryRun bool `json:"dry_run"`

	// Non-interactive OAuth (v3.68): the admin pastes credentials they already
	// hold. Mutually exclusive with AuthToken — either a static token or the
	// refresh-token flow, never both. No authorization-code/consent flow exists.
	TokenEndpoint string `json:"token_endpoint,omitempty"`
	ClientID      string `json:"client_id,omitempty"`
	ClientSecret  string `json:"client_secret,omitempty"`
	RefreshToken  string `json:"refresh_token,omitempty"`
}

// oauth returns the OAuth config carried by the request, or nil when the
// caller supplied none of its fields.
func (r *ImportMCPRequest) oauth() *MCPOAuthConfig {
	cfg := &MCPOAuthConfig{
		TokenEndpoint: r.TokenEndpoint,
		ClientID:      r.ClientID,
		ClientSecret:  r.ClientSecret,
		RefreshToken:  r.RefreshToken,
	}
	if !cfg.filled() {
		return nil
	}
	return cfg
}

// ImportMCPToolSet handles POST /api/v1/toolsets/import-mcp (admin only —
// enforced by the AdminOnly middleware on the route). Sibling of CreateToolSet
// for upstreams that already speak MCP; same response shape.
func (h *Handler) ImportMCPToolSet(c *gin.Context) {
	var req ImportMCPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hasURL := strings.TrimSpace(req.McpURL) != ""
	hasCmd := strings.TrimSpace(req.Command) != ""
	switch {
	case hasURL && hasCmd:
		c.JSON(http.StatusBadRequest, gin.H{"error": "mcp_url and command are mutually exclusive"})
		return
	case !hasURL && !hasCmd:
		c.JSON(http.StatusBadRequest, gin.H{"error": "one of mcp_url or command is required"})
		return
	case hasCmd:
		h.importStdioToolSet(c, &req)
		return
	}

	oauthCfg := req.oauth()
	if oauthCfg != nil && strings.TrimSpace(req.AuthToken) != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "auth_token and oauth credentials are mutually exclusive"})
		return
	}
	if req.DryRun {
		authParamName, authToken := req.AuthParamName, req.AuthToken
		if oauthCfg != nil {
			// Validate the OAuth credentials up front here too, so the preview
			// exercises the same failure the real import would hit.
			_, tok, oerr := h.svc.prepareOAuth(c.Request.Context(), oauthCfg, "dry-run")
			if oerr != nil {
				c.JSON(statusFor(oerr), gin.H{"error": oerr.Error()})
				return
			}
			authParamName, authToken = defaultAuthHeader, "Bearer "+tok
		}
		profile, err := h.svc.IntrospectMCP(c.Request.Context(), req.McpURL, authParamName, authToken)
		if err != nil {
			c.JSON(statusFor(err), gin.H{"error": err.Error()})
			return
		}
		tools := make([]gin.H, 0, len(profile.Tools))
		for _, t := range profile.Tools {
			tools = append(tools, gin.H{
				"name":         t.Name,
				"description":  t.Description,
				"input_schema": t.InputSchema,
			})
		}
		c.JSON(http.StatusOK, gin.H{
			"name":      profile.Name,
			"transport": profile.Transport,
			"tools":     tools,
		})
		return
	}

	ts, err := h.svc.ImportFromMCP(c.Request.Context(), c.GetString("wallet"),
		req.Name, req.Description, req.McpURL, req.AuthParamName, req.AuthToken, req.EnabledTools, oauthCfg)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	_, defs, err := h.svc.GetBySlug(ts.Slug)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs})
}

// importStdioToolSet is the stdio_mcp half of ImportMCPToolSet: the server is
// a process the platform starts in a sandbox rather than an HTTP endpoint it
// calls. Same response shapes as the remote-MCP path (200 + preview for a dry
// run, 201 + toolset/tools on commit), so the frontend branches on the request
// only.
func (h *Handler) importStdioToolSet(c *gin.Context, req *ImportMCPRequest) {
	if req.DryRun {
		// Keyed by name, not by id: no row exists yet. The runner reaps this
		// preview sandbox on idle if the admin never commits.
		res, err := h.svc.PreviewStdio(c.Request.Context(), "preview:"+c.GetString("wallet")+":"+slugify(req.Name),
			req.Command, req.Args, req.Env)
		if err != nil {
			c.JSON(statusFor(err), gin.H{"error": err.Error()})
			return
		}
		tools := make([]gin.H, 0, len(res.Tools))
		for _, t := range res.Tools {
			tools = append(tools, gin.H{
				"name":         t.Name,
				"description":  t.Description,
				"input_schema": t.InputSchema,
			})
		}
		c.JSON(http.StatusOK, gin.H{
			"name":      res.ServerName,
			"transport": "stdio",
			"tools":     tools,
		})
		return
	}

	ts, err := h.svc.ImportFromStdio(c.Request.Context(), c.GetString("wallet"),
		req.Name, req.Description, req.Command, req.Args, req.Env, req.EnabledTools)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	_, defs, err := h.svc.GetBySlug(ts.Slug)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs})
}

// ImportLoreRequest is the POST /api/v1/toolsets/import-lore payload.
type ImportLoreRequest struct {
	LoreSlug string `json:"lore_slug" binding:"required"`
	Name     string `json:"name"`
}

// ImportLoreToolSet handles POST /api/v1/toolsets/import-lore (E8): registers
// an agent-memory Lore as an MCP toolset (search_lore + list_documents),
// reachable from the TUI, embassy runners and external MCP clients.
func (h *Handler) ImportLoreToolSet(c *gin.Context) {
	var req ImportLoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, err := h.svc.ImportLore(c.Request.Context(), c.GetString("wallet"), req.LoreSlug, req.Name)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	_, defs, err := h.svc.GetBySlug(ts.Slug)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs})
}

// ListToolSets handles GET /api/v1/toolsets — published plus the caller's own.
// The optional ?agent_id=N narrows the result to what that agent has been
// granted (authority.go); without it the listing is unchanged.
func (h *Handler) ListToolSets(c *gin.Context) {
	wallet := c.GetString("wallet")
	var agentID uint
	if raw := c.Query("agent_id"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad agent_id"})
			return
		}
		agentID = uint(n)
	}
	sets, err := h.svc.AgentToolSets(wallet, agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolsets": sets})
}

// GetToolSet handles GET /api/v1/toolsets/:slug.
func (h *Handler) GetToolSet(c *gin.Context) {
	ts, defs, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	wallet := c.GetString("wallet")
	if ts.Visibility != "published" && ts.OwnerWallet != wallet && !h.admin(c) {
		c.JSON(http.StatusNotFound, gin.H{"error": "toolset not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts, "tools": defs})
}

// PublishToolSet handles POST /api/v1/toolsets/:slug/publish.
func (h *Handler) PublishToolSet(c *gin.Context) {
	ts, err := h.svc.Publish(c.GetString("wallet"), c.Param("slug"), h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts})
}

// UpdateCredential handles PUT /api/v1/toolsets/:slug/credential (owner only).
func (h *Handler) UpdateCredential(c *gin.Context) {
	var req struct {
		Credential    string `json:"credential"`
		AuthType      string `json:"auth_type"`
		AuthLocation  string `json:"auth_location"`
		AuthParamName string `json:"auth_param_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.svc.UpdateCredential(c.GetString("wallet"), c.Param("slug"),
		req.Credential, req.AuthType, req.AuthLocation, req.AuthParamName)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// ResyncToolSet handles POST /api/v1/toolsets/:slug/resync (owner only) —
// re-reads the upstream tools/list for a native_mcp toolset.
func (h *Handler) ResyncToolSet(c *gin.Context) {
	added, deactivated, err := h.svc.ResyncMCP(c.GetString("wallet"), c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"added": added, "deactivated": deactivated})
}

// UpdateEnabledTools handles PUT /api/v1/toolsets/:slug/tools (owner only) —
// replaces the toolset-level allow-list; an empty list clears it.
func (h *Handler) UpdateEnabledTools(c *gin.Context) {
	var req struct {
		EnabledTools []string `json:"enabled_tools"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateEnabledTools(c.GetString("wallet"), c.Param("slug"), req.EnabledTools); err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// agentIDParam parses the agent id path param, replying 400 itself on failure.
// The param is named ":id" to match agent-service's /agents/:id routes — gin
// panics on two different wildcard names at the same tree position, and in
// monolith mode both services mount under the same engine.
func agentIDParam(c *gin.Context) (uint, bool) {
	n, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad agent id"})
		return 0, false
	}
	return uint(n), true
}

// ListAgentGrants handles GET /api/v1/agents/:agentId/toolsets.
func (h *Handler) ListAgentGrants(c *gin.Context) {
	agentID, ok := agentIDParam(c)
	if !ok {
		return
	}
	grants, err := h.svc.ListAgentGrants(c.Request.Context(), c.GetString("wallet"), agentID)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"grants": grants})
}

// CreateAgentGrant handles POST /api/v1/agents/:agentId/toolsets.
func (h *Handler) CreateAgentGrant(c *gin.Context) {
	agentID, ok := agentIDParam(c)
	if !ok {
		return
	}
	var req struct {
		ToolSetSlug  string   `json:"tool_set_slug" binding:"required"`
		EnabledTools []string `json:"enabled_tools"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	grant, err := h.svc.CreateAgentGrant(c.Request.Context(), c.GetString("wallet"),
		agentID, req.ToolSetSlug, req.EnabledTools)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"grant": grant})
}

// UpdateAgentGrant handles PATCH /api/v1/agents/:agentId/toolsets/:slug.
func (h *Handler) UpdateAgentGrant(c *gin.Context) {
	agentID, ok := agentIDParam(c)
	if !ok {
		return
	}
	var req struct {
		EnabledTools []string `json:"enabled_tools"`
		Enabled      *bool    `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.svc.UpdateAgentGrant(c.Request.Context(), c.GetString("wallet"),
		agentID, c.Param("slug"), req.EnabledTools, req.Enabled)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// DeleteAgentGrant handles DELETE /api/v1/agents/:agentId/toolsets/:slug.
func (h *Handler) DeleteAgentGrant(c *gin.Context) {
	agentID, ok := agentIDParam(c)
	if !ok {
		return
	}
	err := h.svc.DeleteAgentGrant(c.Request.Context(), c.GetString("wallet"), agentID, c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "revoked"})
}

// DeleteToolSet handles DELETE /api/v1/toolsets/:slug (owner or admin).
func (h *Handler) DeleteToolSet(c *gin.Context) {
	if err := h.svc.DeleteToolSet(c.GetString("wallet"), c.Param("slug"), h.admin(c)); err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// InferToolSet handles POST /api/v1/toolsets/infer (admin only) — derives
// pending tool definitions from endpoint samples via the LLM.
func (h *Handler) InferToolSet(c *gin.Context) {
	if h.infer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "schema inference requires a configured Claude API key"})
		return
	}
	var req InferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, defs, err := h.svc.InferToolSet(c.Request.Context(), c.GetString("wallet"), req, h.infer)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"toolset": ts, "tools": defs, "note": "tools are pending — approve each before use"})
}

// ApproveTool handles POST /api/v1/toolsets/:slug/tools/:toolId/approve
// (owner or admin) — activates a pending/broken tool.
func (h *Handler) ApproveTool(c *gin.Context) {
	toolID, err := strconv.ParseUint(c.Param("toolId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad tool id"})
		return
	}
	def, err := h.svc.ApproveTool(c.GetString("wallet"), c.Param("slug"), uint(toolID), h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tool": def})
}

// ValidateToolSet handles POST /api/v1/toolsets/:slug/validate (owner or
// admin) — runs the safe health probe immediately.
func (h *Handler) ValidateToolSet(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	checked, broken, err := h.svc.ValidateToolSet(c.Request.Context(), h.exec, ts.Slug)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"checked": checked, "broken": broken})
}

// ListCallLogs handles GET /api/v1/toolsets/:slug/calls (owner or admin) —
// the audit trail backing abuse triage.
func (h *Handler) ListCallLogs(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	q := database.DB.Where("tool_set_id = ?", ts.ID)
	// Optional status filter for triage. "spend-failed" is a reconciliation
	// view: those rows served ok but their charge missed (status="ok",
	// spend_tx_ref="spend-failed"), so they're filtered on the tx ref column.
	switch st := c.Query("status"); st {
	case "":
		// no filter
	case "spend-failed":
		q = q.Where("spend_tx_ref = ?", "spend-failed")
	default:
		q = q.Where("status = ?", st)
	}
	var logs []models.ToolCallLog
	if err := q.Order("created_at DESC").Limit(200).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"calls": logs})
}

// ToolSetMetrics handles GET /api/v1/toolsets/:slug/metrics (owner or admin) —
// call/error/spend/quota aggregates backing the toolset dashboard.
func (h *Handler) ToolSetMetrics(c *gin.Context) {
	ts, _, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": "toolset not found"})
		return
	}
	if ts.OwnerWallet != c.GetString("wallet") && !h.admin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "owner or admin required"})
		return
	}
	m, err := computeMetrics(c.Request.Context(), ts, time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "metrics query failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"metrics": m})
}

// UpdateQuota handles PUT /api/v1/toolsets/:slug/quota (owner or admin) — sets
// the per-period credit budget caps (0 = unlimited).
func (h *Handler) UpdateQuota(c *gin.Context) {
	var req struct {
		DailyCreditQuota   *int64 `json:"daily_credit_quota"`
		MonthlyCreditQuota *int64 `json:"monthly_credit_quota"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, err := h.svc.UpdateQuota(c.GetString("wallet"), c.Param("slug"), req.DailyCreditQuota, req.MonthlyCreditQuota, h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts})
}

// UpdateDefault handles PUT /api/v1/toolsets/:slug/default (admin-only,
// enforced by the AdminOnly router middleware ahead of this handler as well
// as inside Service.SetDefault) — marks/unmarks a platform-default toolset.
func (h *Handler) UpdateDefault(c *gin.Context) {
	var req struct {
		IsDefault bool `json:"is_default"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ts, err := h.svc.SetDefault(c.GetString("wallet"), c.Param("slug"), req.IsDefault, h.admin(c))
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"toolset": ts})
}
