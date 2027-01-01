// Entry point of the panel API: checks the module and the live ports, then
// hands over to a routes_*.go file.

package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/agenttale/shared/pkg/nodeupgrade"
)

// RouterConfig configures DashboardRouter (Plan §6.1, §8 F-GW-04..10).
type RouterConfig struct {
	External             *ExternalMCP  // nil = external MCP is off
	ExternalSetup        ExternalSetup // Shown on the dashboard's External MCP page
	Assistant            ChatModel
	NotificationRead     NotificationReadStore       // nil = in memory
	NotificationSettings func() NotificationSettings // nil = all in-panel categories enabled (FR-W5)
	Push                 *PushService                // nil = browser push is off
	License              *nodelicense.Guard
	RequireLivePorts     bool // Refuse unwired subsystem routes in the node process.
	RequesterOnly        bool // Local execution is intentionally disabled.
	Auth                 *WalletAuthGuard
	Resolver             *NodeRoleResolver
	Ports                Ports
	Audit                AuditSink
	HealthMonitor        *HealthMonitor           // Optional live HealthMonitor (F-GW-06)
	SetupWizard          *SetupWizard             // Optional cold-start SetupWizard (F-GW-08)
	DungeonMaster        *embassydb.DungeonMaster // Dungeon Master conversations; nil = unavailable
	EventsHandler        http.Handler             // Optional custom SSE handler (F-GW-05)
	AdminMCPHandler      http.Handler             // Optional custom /admin/mcp handler (F-GW-09)
	Office               *OfficeViewer            // Excel viewer; nil = download only
}

// DashboardRouter implements the Plan §6.1 REST facade over subsystem ports,
// guarded by RBACAuthorizer and ApprovalServiceGuard.
type DashboardRouter struct {
	external          *ExternalMCP
	externalSetup     ExternalSetup
	assistant         ChatModel
	dungeonMaster     *embassydb.DungeonMaster
	dungeonMasterBusy sync.Map // wallet -> turn in flight
	notifications     *notificationFeed
	push              *PushService
	license           *nodelicense.Guard
	livePorts         *Ports
	requesterOnly     bool
	auth              *WalletAuthGuard
	resolver          *NodeRoleResolver
	rbac              *RBACAuthorizer
	approvalGuard     *ApprovalServiceGuard
	ports             Ports
	audit             AuditSink
	healthMonitor     *HealthMonitor
	setupWizard       *SetupWizard
	eventsHandler     http.Handler
	adminMCP          http.Handler
	office            *OfficeViewer
	handler           http.Handler
}

// NewDashboardRouter constructs a DashboardRouter with contract-first mock
// fallbacks for any unconfigured subsystem port.
func NewDashboardRouter(cfg RouterConfig) *DashboardRouter {
	memAudit, ok := cfg.Audit.(*MemoryAuditRecorder)
	if !ok || memAudit == nil {
		memAudit = NewMemoryAuditRecorder()
	}
	audit := cfg.Audit
	if audit == nil {
		audit = memAudit
	}
	ports := cfg.Ports.withDefaults(memAudit)
	rbac := NewRBACAuthorizer(RBACConfig{
		Auth:     cfg.Auth,
		Resolver: cfg.Resolver,
		Matrix:   DefaultRouteMatrix,
		Audit:    audit,
	})
	setupWiz := cfg.SetupWizard
	if setupWiz == nil {
		// Production default uses full Plan §7 Argon2id parameters (t=3, m=64MiB, p=2).
		setupWiz, _ = NewSetupWizard(SetupWizardConfig{
			Audit: audit,
		})
	}
	dr := &DashboardRouter{
		external:      cfg.External,
		externalSetup: cfg.ExternalSetup,
		assistant:     cfg.Assistant,
		dungeonMaster: cfg.DungeonMaster,
		notifications: newNotificationFeed(memAudit, cfg.NotificationRead, cfg.NotificationSettings),
		license:       cfg.License,
		auth:          cfg.Auth,
		resolver:      cfg.Resolver,
		rbac:          rbac,
		approvalGuard: NewApprovalServiceGuard(cfg.Resolver, audit),
		ports:         ports,
		audit:         audit,
		healthMonitor: cfg.HealthMonitor,
		setupWizard:   setupWiz,
		eventsHandler: cfg.EventsHandler,
		adminMCP:      cfg.AdminMCPHandler,
		office:        cfg.Office,
	}
	if cfg.Push != nil {
		dr.push = cfg.Push
		dr.push.bind(dr.notifications, cfg.Resolver)
	}
	if cfg.RequireLivePorts {
		dr.livePorts = &cfg.Ports
		dr.requesterOnly = cfg.RequesterOnly && cfg.Ports.Execution == nil
	}
	dr.handler = RecoverAndCatalogMiddleware(rbac.Wrap(http.HandlerFunc(dr.dispatch)))
	return dr
}

// ServeHTTP dispatches the request through RBACAuthorizer to the thin port facade.
func (dr *DashboardRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch normalizeRoutePath(r.URL.Path) {
	case "/health", "/api/v1/health":
	default:
		release, err := nodeupgrade.FromEnv().Enter()
		if err != nil {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return
		}
		defer release()
	}
	dr.handler.ServeHTTP(w, r)
}

func (p *Ports) routeAvailable(path string) bool {
	group, rest, _ := strings.Cut(strings.TrimPrefix(path, "/api/v1/"), "/")
	switch group {
	case "node", "settings", "officers":
		return p.Node != nil
	case "mcp":
		return p.MCPAdmin != nil
	case "peers", "directory", "links", "links-v2", "jobs", "policies":
		return p.Federation != nil
	case "templates":
		return p.Agreement != nil
	case "agreements":
		if strings.HasSuffix(rest, "/assignments") {
			return p.Execution != nil
		}
		return p.Agreement != nil
	case "assignments", "runs":
		return p.Execution != nil
	case "approvals":
		return p.Approval != nil
	case "outbox", "inbound":
		return p.Delivery != nil
	case "audit":
		return p.Audit != nil
	default:
		return true
	}
}

func (dr *DashboardRouter) dispatch(w http.ResponseWriter, r *http.Request) {
	cleanPath := normalizeRoutePath(r.URL.Path)
	method := r.Method
	actor := actorFromRequest(r)
	if err := dr.checkModule(method, cleanPath); err != nil {
		if errors.Is(err, nodelicense.ErrUnavailable) {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
		} else {
			WriteCatalogError(w, r, ErrCodeForbidden)
		}
		return
	}
	if id, ok := extractSingleParam("/office/{ticket}", cleanPath); ok && method == http.MethodGet {
		dr.office.serve(w, r, id, false)
		return
	}
	if id, ok := extractSingleParam("/office/{ticket}/file", cleanPath); ok && method == http.MethodGet {
		dr.office.serve(w, r, id, true)
		return
	}
	if cleanPath == chatPath && method == http.MethodPost {
		dr.chat(w, r)
		return
	}
	if dr.livePorts != nil && !dr.livePorts.routeAvailable(cleanPath) {
		// RBAC has already checked the caller. Only these three reads have
		// an empty requester view. Never fall through to the mock ports.
		if dr.requesterOnly && method == http.MethodGet {
			switch cleanPath {
			case "/api/v1/runs":
				assignment := r.URL.Query().Get("assignment")
				if _, err := parseRunFilter(assignment); err != nil {
					dr.respond(w, r, http.StatusOK, nil, err)
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"runs": []any{}, "total": 0, "assignment": assignment, "executionEnabled": false,
				})
				return
			case "/api/v1/assignments":
				writeJSON(w, http.StatusOK, map[string]any{"assignments": []any{}, "executionEnabled": false})
				return
			case "/api/v1/approvals":
				writeJSON(w, http.StatusOK, map[string]any{
					"items": []any{}, "total": 0, "hasMore": false, "executionEnabled": false,
				})
				return
			}
		}
		WriteCatalogError(w, r, ErrCodeServiceUnavailable)
		return
	}

	// Each group lives in its own routes_*.go file; the first match answers.
	if cleanPath == externalPanel {
		dr.externalMCP(w, r, actor)
		return
	}
	if dr.routeSetup(w, r, cleanPath, method) ||
		dr.routeNode(w, r, cleanPath, method, actor) ||
		dr.routeTools(w, r, cleanPath, method, actor) ||
		dr.routeAgreements(w, r, cleanPath, method, actor) ||
		dr.routeExecution(w, r, cleanPath, method, actor) ||
		dr.routeWorkbook(w, r, cleanPath, method, actor) ||
		dr.routeDelivery(w, r, cleanPath, method, actor) ||
		dr.routeFederation(w, r, cleanPath, method, actor) ||
		dr.routeAudit(w, r, cleanPath, method, actor) {
		return
	}

	WriteCatalogError(w, r, ErrCodeNotFound)
}

func (dr *DashboardRouter) respond(w http.ResponseWriter, r *http.Request, status int, payload any, err error) {
	if err != nil {
		WriteError(w, r, err)
		return
	}
	writeJSON(w, status, payload)
}

// decodeImportRequest reads the spec import: JSON ({spec | spec_base64 |
// spec_url, service_id?, base_uri?}) or a multipart file upload (field
// "spec" = the file; service_id, base_uri, spec_url as form fields). The
// file reaches the port as spec_base64 (UC-03 step 1: "spec file or URL").
func decodeImportRequest(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if !strings.HasPrefix(ct, "multipart/form-data") {
		return decodeJSONMap(w, r)
	}
	if err := r.ParseMultipartForm(MaxSpecUploadBytes); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return nil, false
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	out := map[string]any{}
	for _, k := range []string{"service_id", "base_uri", "spec_url"} {
		if v := strings.TrimSpace(r.FormValue(k)); v != "" {
			out[k] = v
		}
	}
	f, _, err := r.FormFile("spec")
	if err == nil {
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, 10<<20+1))
		if err != nil {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return nil, false
		}
		if len(raw) > 10<<20 {
			WriteCatalogError(w, r, ErrCodePayloadTooLarge)
			return nil, false
		}
		out["spec_base64"] = base64.StdEncoding.EncodeToString(raw)
	}
	return out, true
}

func decodeJSONMap(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	if r.Body == nil || r.Body == http.NoBody {
		return map[string]any{}, true
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return nil, false
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return map[string]any{}, true
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return nil, false
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, true
}

func extractSingleParam(pattern, cleanPath string) (string, bool) {
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	cSegs := strings.Split(strings.Trim(cleanPath, "/"), "/")
	if len(pSegs) != len(cSegs) {
		return "", false
	}
	var paramVal string
	for i := range pSegs {
		ps := pSegs[i]
		if strings.HasPrefix(ps, "{") && strings.HasSuffix(ps, "}") {
			if cSegs[i] == "" {
				return "", false
			}
			paramVal = cSegs[i]
			continue
		}
		if ps != cSegs[i] {
			return "", false
		}
	}
	return paramVal, paramVal != ""
}

func actorFromRequest(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	if c := AuthClaimsFromContext(r.Context()); c != nil && c.Wallet != "" {
		return c.Wallet
	}
	return ClientIPFromRequest(r)
}

// auditPager is the optional paging extension of AuditPort (F-STO-09).
type auditPager interface {
	QueryEntriesPage(ctx context.Context, eventType, actor, agreement, from, to string, after int64, limit int) (map[string]any, error)
}

type orderedAuditPager interface {
	queryPage(ctx context.Context, eventType, actor, agreement, from, to string, after int64, limit int, desc bool, search auditSearch) (map[string]any, error)
}

// approvalPager is the optional paging extension of ApprovalPort (F-DLV-01, F-UI-13).
type approvalPager interface {
	ListApprovalsPage(ctx context.Context, page, size int) (map[string]any, error)
}
