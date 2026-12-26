package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/agenttale/shared/pkg/nodeupgrade"
)

// RouterConfig configures DashboardRouter (Plan §6.1, §8 F-GW-04..10).
type RouterConfig struct {
	Assistant        ChatModel
	NotificationRead NotificationReadStore // nil = in memory
	License          *nodelicense.Guard
	RequireLivePorts bool // Refuse unwired subsystem routes in the node process.
	RequesterOnly    bool // Local execution is intentionally disabled.
	Auth             *WalletAuthGuard
	Resolver         *NodeRoleResolver
	Ports            Ports
	Audit            AuditSink
	HealthMonitor    *HealthMonitor           // Optional live HealthMonitor (F-GW-06)
	SetupWizard      *SetupWizard             // Optional cold-start SetupWizard (F-GW-08)
	DungeonMaster    *embassydb.DungeonMaster // Dungeon Master conversations; nil = unavailable
	EventsHandler    http.Handler             // Optional custom SSE handler (F-GW-05)
	PushNotifier     *ApprovalPushNotifier    // Optional zero-data push notifier (F-GW-10)
	DevicePairing    *DevicePairingManager    // Optional mobile QR pairing & device lifecycle manager (F-MOB-01)
	AdminMCPHandler  http.Handler             // Optional custom /admin/mcp handler (F-GW-09)
}

// DashboardRouter implements the Plan §6.1 REST facade over subsystem ports,
// guarded by RBACAuthorizer and ApprovalServiceGuard.
type DashboardRouter struct {
	assistant         ChatModel
	dungeonMaster     *embassydb.DungeonMaster
	dungeonMasterBusy sync.Map // wallet -> turn in flight
	notifications     *notificationFeed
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
	pushNotifier      *ApprovalPushNotifier
	devicePairing     *DevicePairingManager
	adminMCP          http.Handler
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
	pushNotif := cfg.PushNotifier
	if pushNotif == nil {
		pushNotif = NewApprovalPushNotifier(nil, audit)
	}
	devicePairing := cfg.DevicePairing
	if devicePairing == nil {
		devicePairing, _ = NewDevicePairingManager(DevicePairingConfig{
			Auth:     cfg.Auth,
			Resolver: cfg.Resolver,
			Push:     pushNotif,
			Audit:    audit,
		})
	}
	if cfg.Auth != nil && devicePairing != nil {
		cfg.Auth.SetDeviceRevokedCheck(devicePairing.IsDeviceRevoked)
	}
	dr := &DashboardRouter{
		assistant:     cfg.Assistant,
		dungeonMaster: cfg.DungeonMaster,
		notifications: newNotificationFeed(memAudit, cfg.NotificationRead),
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
		pushNotifier:  pushNotif,
		devicePairing: devicePairing,
		adminMCP:      cfg.AdminMCPHandler,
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

	// 0. SETUP / COLD-START ONBOARDING (UC-01 / UC-B1 / F-GW-08)
	if (cleanPath == "/setup/init" || cleanPath == "/api/v1/setup/init") && method == http.MethodPost {
		dr.setupWizard.HandleInit(w, r)
		return
	}
	if (cleanPath == "/setup/keys" || cleanPath == "/api/v1/setup/keys") && method == http.MethodPost {
		dr.setupWizard.HandleKeys(w, r)
		return
	}
	if (cleanPath == "/setup/owner-typed-data" || cleanPath == "/api/v1/setup/owner-typed-data") && method == http.MethodGet {
		dr.setupWizard.HandleOwnerTypedData(w, r)
		return
	}
	if (cleanPath == "/setup/register" || cleanPath == "/api/v1/setup/register") && method == http.MethodPost {
		dr.setupWizard.HandleRegister(w, r)
		return
	}
	if (cleanPath == "/setup/unlock" || cleanPath == "/api/v1/setup/unlock") && method == http.MethodPost {
		dr.setupWizard.HandleUnlock(w, r)
		return
	}
	if (cleanPath == "/setup/status" || cleanPath == "/api/v1/setup/status") && method == http.MethodGet {
		dr.setupWizard.HandleStatus(w, r)
		return
	}

	// 1. AUTH (§6.1)
	if cleanPath == "/api/v1/auth/nonce" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleNonce(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"nonce": "mock-nonce"})
		return
	}
	if cleanPath == "/api/v1/auth/verify" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleVerify(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "mock-jwt", "role": "officer"})
		return
	}
	if cleanPath == "/api/v1/auth/refresh" && method == http.MethodPost {
		if dr.auth != nil {
			dr.auth.HandleRefresh(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "mock-jwt-refreshed"})
		return
	}

	// 2. HEALTH & NODE (§6.1, F-GW-06)
	if (cleanPath == "/health" || cleanPath == "/api/v1/health") && method == http.MethodGet {
		if dr.healthMonitor != nil {
			dr.healthMonitor.ServeHTTP(w, r)
			return
		}
		res, err := dr.ports.Node.GetHealth(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node" && method == http.MethodGet {
		res, err := dr.ports.Node.GetNode(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node/register" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.RegisterNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node/rotate-key" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.RotateNodeKey(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node/deregister" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.DeregisterNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/jobs/{id}", cleanPath); ok && method == http.MethodGet {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		id := uint(num)
		res, err := dr.ports.Federation.Job(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/jobs/{id}/cancel", cleanPath); ok && method == http.MethodPost {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		id := uint(num)
		res, err := dr.ports.Federation.CancelJob(r.Context(), actor, id)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "JOB_CANCEL_REQUESTED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/links/{id}/scope", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.AttachScope(r.Context(), actor, peer, body)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "LINK_SCOPE_ATTACHED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/policies" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListPolicies(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/policies" && method == http.MethodPut {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.PutPolicy(r.Context(), actor, body)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "POLICY_UPDATED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/policies/{id}", cleanPath); ok && method == http.MethodDelete {
		num, parseErr := strconv.ParseUint(peer, 10, 32)
		if parseErr != nil || num == 0 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		id := uint(num)
		res, err := dr.ports.Federation.DeletePolicy(r.Context(), actor, id)
		if err == nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "POLICY_DELETED", Actor: actor, PayloadRefs: map[string]string{"path": cleanPath}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node/update" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.UpdateNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/node/freeze" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.FreezeNode(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 3. SETTINGS & OFFICERS (§6.1)
	if cleanPath == "/api/v1/settings" {
		if method == http.MethodGet {
			res, err := dr.ports.Node.GetSettings(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPut {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Node.UpdateSettings(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}
	if cleanPath == "/api/v1/settings/llm/test" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Node.TestLLM(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/officers" {
		if method == http.MethodGet {
			res, err := dr.ports.Node.ListOfficers(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPut {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Node.UpdateOfficers(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}

	// 4. MCP TOOLS (§6.1)
	if cleanPath == "/api/v1/mcp/services/import" && method == http.MethodPost {
		body, ok := decodeImportRequest(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.ImportService(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/mcp/services/import/confirm" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.ConfirmImport(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/mcp/services/discover" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.DiscoverServices(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/mcp/services/{id}/auth", cleanPath); ok && method == http.MethodPut {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.SetServiceAuth(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/mcp/services/{id}/resync", cleanPath); ok && method == http.MethodPost {
		res, err := dr.ports.MCPAdmin.ResyncService(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/mcp/tools" && method == http.MethodGet {
		q := r.URL.Query()
		res, err := dr.ports.MCPAdmin.ListTools(r.Context(), q.Get("class"), q.Get("agent"))
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/mcp/tools/{id}", cleanPath); ok && method == http.MethodPatch {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.UpdateTool(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/mcp/tools/{id}/test", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.MCPAdmin.TestTool(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 5. PEERS & DIRECTORY (§6.1)
	if cleanPath == "/api/v1/peers" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListPeers(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/peers/pair" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.PairPeer(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/peers/{wallet}/confirm", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.ConfirmPeer(r.Context(), actor, peer, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if peer, ok := extractSingleParam("/api/v1/peers/{wallet}/revoke", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.RevokePeer(r.Context(), actor, peer, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/directory" && method == http.MethodGet {
		res, err := dr.ports.Federation.ListDirectory(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 6. TEMPLATES (§6.1)
	if cleanPath == "/api/v1/templates/workspace" && (method == http.MethodGet || method == http.MethodPost) {
		port, ok := dr.ports.Agreement.(interface {
			TemplateWorkspace(context.Context, string, map[string]any) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return
		}
		var req map[string]any
		if method == http.MethodPost {
			req, ok = decodeJSONMap(w, r)
			if !ok || req == nil {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
		}
		res, err := port.TemplateWorkspace(r.Context(), actor, req)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/templates" {
		if method == http.MethodGet {
			res, err := dr.ports.Agreement.ListTemplates(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Agreement.CreateTemplate(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}
	if id, ok := extractSingleParam("/api/v1/templates/{id}/versions", cleanPath); ok {
		if method == http.MethodGet {
			res, err := dr.ports.Agreement.ListTemplateVersions(r.Context(), id)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Agreement.CreateTemplateVersion(r.Context(), actor, id, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}

	// 7. AGREEMENTS (§6.1)
	if cleanPath == "/api/v1/agreements" {
		if method == http.MethodGet {
			q := r.URL.Query()
			res, err := dr.ports.Agreement.ListAgreements(r.Context(), q.Get("status"), q.Get("counterparty"), q.Get("page"))
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Agreement.ProposeAgreement(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}
	if cleanPath == "/api/v1/agreements/drafts" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.CreateAgreementDraft(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Agreement.GetAgreement(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.DecideAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/withdraw", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.WithdrawAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/cancel-request", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.RequestCancelAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/change-request", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.RequestChangeAgreement(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/lore", cleanPath); ok && method == http.MethodPatch {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Agreement.SetAgreementLore(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 8. ASSIGNMENTS & RUNS (§6.1)
	if id, ok := extractSingleParam("/api/v1/agreements/{id}/assignments", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Execution.CreateAssignment(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/assignments/{id}/trigger", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Execution.TriggerAssignment(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/assignments/{id}", cleanPath); ok && method == http.MethodDelete {
		res, err := dr.ports.Execution.RemoveAssignment(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/runs" && method == http.MethodGet {
		res, err := dr.ports.Execution.ListRuns(r.Context(), r.URL.Query().Get("assignment"))
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/runs/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Execution.GetRun(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 9. APPROVALS (§6.1 + Layer 2 ApprovalServiceGuard from F-GW-03)
	if cleanPath == "/api/v1/node/overview" && method == http.MethodGet {
		port, ok := dr.ports.Node.(interface {
			Overview(context.Context) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return
		}
		res, err := port.Overview(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/assignments" && method == http.MethodGet {
		port, ok := dr.ports.Execution.(interface {
			ListAssignments(context.Context) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return
		}
		res, err := port.ListAssignments(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/approvals" && method == http.MethodGet {
		q := r.URL.Query()
		var res map[string]any
		var err error
		if pager, ok := dr.ports.Approval.(approvalPager); ok && (q.Get("page") != "" || q.Get("size") != "" || q.Get("status") != "") {
			page := 1
			if raw := strings.TrimSpace(q.Get("page")); raw != "" {
				v, perr := strconv.Atoi(raw)
				if perr != nil || v < 1 {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return
				}
				page = v
			}
			size := 20
			if raw := strings.TrimSpace(q.Get("size")); raw != "" {
				v, serr := strconv.Atoi(raw)
				if serr != nil || v < 1 {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return
				}
				size = v
			}
			status := q.Get("status")
			if status == "" || status == "pending" {
				res, err = pager.ListApprovalsPage(r.Context(), page, size)
			} else if port, ok := pager.(*embassyApprovalPort); ok && (status == "approved" || status == "rejected") {
				res, err = port.approvalHistory(page, size, status)
			} else {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
		} else {
			res, err = dr.ports.Approval.ListApprovals(r.Context())
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if reportID, ok := extractSingleParam("/api/v1/approvals/{reportId}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Approval.GetApproval(r.Context(), reportID)
		if err == nil && res != nil && shouldOmitRawReportContent(r) {
			res = stripRawReportContent(res)
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if reportID, ok := extractSingleParam("/api/v1/approvals/{reportId}/decision", cleanPath); ok && method == http.MethodPost {
		if dr.resolver != nil {
			if err := dr.approvalGuard.AuthorizeApprovalDecision(r.Context(), actor, reportID); err != nil {
				WriteError(w, r, err)
				return
			}
		}
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		claims := AuthClaimsFromContext(r.Context())
		reqDeviceID, _ := body["device_id"].(string)
		reqDeviceID = strings.TrimSpace(reqDeviceID)
		effectiveDeviceID := reqDeviceID
		if claims != nil && claims.DeviceID != "" {
			if reqDeviceID != "" && reqDeviceID != claims.DeviceID {
				WriteCatalogError(w, r, ErrCodeDeviceMismatch)
				return
			}
			effectiveDeviceID = claims.DeviceID
			body["device_id"] = effectiveDeviceID
		}
		if effectiveDeviceID != "" && dr.devicePairing != nil && dr.devicePairing.IsDeviceExplicitlyRevoked(effectiveDeviceID) {
			WriteCatalogError(w, r, ErrCodeDeviceRevoked)
			return
		}
		res, err := dr.ports.Approval.SubmitApprovalDecision(r.Context(), actor, reportID, body)
		if err == nil && effectiveDeviceID != "" {
			if dr.devicePairing != nil {
				dr.devicePairing.TouchLastSeen(effectiveDeviceID)
			}
			needsSig, _ := res["needsSignature"].(bool)
			sig, _ := body["signature"].(string)
			if sig == "" {
				sig, _ = body["officer_sig"].(string)
			}
			if !needsSig && strings.TrimSpace(sig) != "" {
				out := make(map[string]any, len(res)+1)
				for k, v := range res {
					out[k] = v
				}
				out["device_id"] = effectiveDeviceID
				res = out
				if dr.audit != nil {
					decisionStr, _ := body["decision"].(string)
					eventType := AuditEventReportApproved
					if strings.HasPrefix(strings.ToLower(strings.TrimSpace(decisionStr)), "reject") {
						eventType = AuditEventReportRejected
					}
					dr.audit.RecordAudit(r.Context(), AuditEvent{
						EventType: eventType,
						Actor:     actor,
						PayloadRefs: map[string]string{
							"report_id":  reportID,
							"decision":   strings.TrimSpace(decisionStr),
							"device_id":  effectiveDeviceID,
							"channel":    "mobile",
							"request_id": RequestIDFromRequest(r),
						},
					})
				}
			}
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 10. OUTBOX (§6.1)
	if cleanPath == "/api/v1/outbox" && method == http.MethodGet {
		res, err := dr.ports.Delivery.ListOutbox(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/outbox/{id}/retry", cleanPath); ok && method == http.MethodPost {
		res, err := dr.ports.Delivery.RetryOutbox(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 11. INBOUND (§6.1)
	if cleanPath == "/api/v1/inbound" && method == http.MethodGet {
		res, err := dr.ports.Delivery.ListInbound(r.Context())
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/inbound/lore/search" && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.SearchInboundLore(r.Context(), r.URL.Query().Get("q"))
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}", cleanPath); ok && method == http.MethodGet {
		res, err := dr.ports.Delivery.GetInbound(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/preview", cleanPath); ok && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.PreviewInbound(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/download", cleanPath); ok && method == http.MethodGet {
		w.Header().Set("Cache-Control", "no-store")
		res, err := dr.ports.Delivery.DownloadInbound(r.Context(), actor, id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/dispute", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Delivery.DisputeInbound(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/inbound/{id}/lore", cleanPath); ok {
		if method == http.MethodPost {
			res, err := dr.ports.Delivery.AddInboundLore(r.Context(), actor, id)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodDelete {
			res, err := dr.ports.Delivery.RemoveInboundLore(r.Context(), actor, id)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}

	// 12. FEDERATION LINKS & JOBS (§6.1)
	if id, ok := extractSingleParam("/api/v1/links-v2/{id}/capabilities", cleanPath); ok && method == http.MethodGet {
		port, ok := dr.ports.Federation.(interface {
			LinkCapabilities(context.Context, string) (map[string]any, error)
		})
		if !ok {
			WriteCatalogError(w, r, ErrCodeServiceUnavailable)
			return
		}
		res, err := port.LinkCapabilities(r.Context(), id)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if method == http.MethodPost && (cleanPath == "/api/v1/links-v2" || strings.HasPrefix(cleanPath, "/api/v1/links-v2/")) {
		id, decision := extractSingleParam("/api/v1/links-v2/{id}/decision", cleanPath)
		if !decision && cleanPath != "/api/v1/links-v2" {
			http.NotFound(w, r)
			return
		}
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		if body["terms"] == nil {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		var res map[string]any
		var err error
		if decision {
			res, err = dr.ports.Federation.DecideLink(r.Context(), actor, id, body)
		} else {
			res, err = dr.ports.Federation.CreateLink(r.Context(), actor, body)
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/links" {
		if method == http.MethodGet {
			res, err := dr.ports.Federation.ListLinks(r.Context())
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPost {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Federation.CreateLink(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.DecideLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/grant", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.GrantLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if id, ok := extractSingleParam("/api/v1/links/{id}/revoke", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.RevokeLink(r.Context(), actor, id, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/jobs" || cleanPath == "/api/v1/jobs/approvals/pending" {
		if method == http.MethodGet {
			q := r.URL.Query()
			var before, limit uint64
			var err error
			if q.Has("before") {
				before, err = strconv.ParseUint(q.Get("before"), 10, 32)
			}
			if err == nil && q.Has("limit") {
				limit, err = strconv.ParseUint(q.Get("limit"), 10, 16)
			}
			if err != nil || limit > 200 {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
			if cleanPath == "/api/v1/jobs/approvals/pending" {
				var summary bool
				if q.Has("summary") {
					summary, err = strconv.ParseBool(q.Get("summary"))
				}
				if err != nil || (q.Has("limit") && limit == 0) {
					WriteCatalogError(w, r, ErrCodeBadRequest)
					return
				}
				res, err := dr.ports.Federation.PendingJobs(r.Context(), actor, uint(before), int(limit), summary)
				dr.respond(w, r, http.StatusOK, res, err)
				return
			}
			res, err := dr.ports.Federation.ListJobs(r.Context(), actor, q.Get("direction"), uint(before), int(limit))
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
		if method == http.MethodPost && cleanPath == "/api/v1/jobs" {
			body, ok := decodeJSONMap(w, r)
			if !ok {
				return
			}
			res, err := dr.ports.Federation.CreateJob(r.Context(), actor, body)
			dr.respond(w, r, http.StatusOK, res, err)
			return
		}
	}

	if id, ok := extractSingleParam("/api/v1/jobs/{id}/decision", cleanPath); ok && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Federation.DecideJob(r.Context(), actor, id, body)
		if err == nil && res["status"] != nil && dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{EventType: "JOB_STATUS_CHANGED", Actor: actor, PayloadRefs: map[string]string{"row_id": id}})
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	// 13. AUDIT (§6.1 + §16.2 EXPORT_CREATED event; GET is read-only so refresh/polling does not mutate the audit trail)
	if cleanPath == "/api/v1/audit" && method == http.MethodGet {
		q := r.URL.Query()
		var res map[string]any
		var err error
		objFilter := q.Get("agreement")
		if objFilter == "" {
			objFilter = q.Get("object")
		}
		order := q.Get("order")
		if order != "" && order != "asc" && order != "desc" {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		if pager, ok := dr.ports.Audit.(auditPager); ok && (order == "desc" || q.Get("after") != "" || q.Get("limit") != "") {
			after, aerr := strconv.ParseInt(strings.TrimSpace("0"+q.Get("after")), 10, 64)
			limit, lerr := strconv.Atoi(strings.TrimSpace("0" + q.Get("limit")))
			if aerr != nil || lerr != nil || after < 0 || limit < 0 {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
			if descending, ok := pager.(orderedAuditPager); ok && order == "desc" {
				res, err = descending.queryPage(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"), after, limit, true)
			} else {
				res, err = pager.QueryEntriesPage(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"), after, limit)
			}
		} else {
			res, err = dr.ports.Audit.QueryEntries(r.Context(), q.Get("type"), q.Get("actor"), objFilter, q.Get("from"), q.Get("to"))
		}
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/audit/verify" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		res, err := dr.ports.Audit.VerifyIntegrity(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}
	if cleanPath == "/api/v1/audit/export" && method == http.MethodPost {
		body, ok := decodeJSONMap(w, r)
		if !ok {
			return
		}
		if dr.audit != nil {
			dr.audit.RecordAudit(r.Context(), AuditEvent{
				EventType: AuditEventExportCreated,
				Actor:     actor,
				PayloadRefs: map[string]string{
					"request_id": RequestIDFromRequest(r),
				},
			})
		}
		res, err := dr.ports.Audit.ExportSigned(r.Context(), actor, body)
		dr.respond(w, r, http.StatusOK, res, err)
		return
	}

	if strings.HasPrefix(cleanPath, dungeonMasterPrefix) {
		dr.handleDungeonMaster(w, r, cleanPath)
		return
	}

	if strings.HasPrefix(cleanPath, "/api/v1/notifications") {
		dr.handleNotifications(w, r, cleanPath)
		return
	}

	// 14. EVENTS (SSE, §6.1 & §6.2)
	if cleanPath == "/api/v1/events" && method == http.MethodGet {
		if dr.eventsHandler != nil {
			dr.eventsHandler.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		return
	}

	// 15. PUSH & PAIRED MOBILE DEVICES (F-GW-10, F-MOB-01)
	if cleanPath == "/api/v1/devices/register" && method == http.MethodPost {
		dr.handleRegisterDevice(w, r)
		return
	}
	if cleanPath == "/api/v1/devices/pair/code" && method == http.MethodPost {
		dr.devicePairing.HandleCreatePairCode(w, r)
		return
	}
	if cleanPath == "/api/v1/devices/pair/redeem" && method == http.MethodPost {
		dr.devicePairing.HandleRedeemPairCode(w, r)
		return
	}
	if cleanPath == "/api/v1/devices" && method == http.MethodGet {
		dr.devicePairing.HandleListDevices(w, r)
		return
	}
	if id, ok := extractSingleParam("/api/v1/devices/{id}", cleanPath); ok && method == http.MethodDelete {
		dr.devicePairing.HandleRevokeDevice(w, r, id)
		return
	}
	if id, ok := extractSingleParam("/api/v1/devices/{id}/test-push", cleanPath); ok && method == http.MethodPost {
		dr.devicePairing.HandleTestPush(w, r, id)
		return
	}

	// 16. ADMIN JSON-RPC (§6.1 /admin/mcp)
	if cleanPath == "/admin/mcp" && method == http.MethodPost {
		if dr.adminMCP != nil {
			dr.adminMCP.ServeHTTP(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"status": "ok"}})
		return
	}

	WriteCatalogError(w, r, ErrCodeNotFound)
}

func (dr *DashboardRouter) handleRegisterDevice(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeJSONMap(w, r)
	if !ok {
		return
	}
	deviceID, _ := body["device_id"].(string)
	if dr.devicePairing != nil && dr.devicePairing.IsDeviceExplicitlyRevoked(deviceID) {
		WriteCatalogError(w, r, ErrCodeDeviceRevoked)
		return
	}
	rawBytes, err := json.Marshal(body)
	if err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	r2 := r.Clone(r.Context())
	r2.Body = io.NopCloser(strings.NewReader(string(rawBytes)))
	dr.pushNotifier.HandleRegisterDevice(w, r2)

	if dr.devicePairing != nil {
		wallet, _ := body["wallet"].(string)
		if claims := AuthClaimsFromContext(r.Context()); claims != nil && claims.Wallet != "" {
			wallet = claims.Wallet
		}
		fcmTok, _ := body["fcm_token"].(string)
		webPush, _ := body["webpush_endpoint"].(string)
		dr.devicePairing.RecordPushRegistration(deviceID, wallet, strings.TrimSpace(fcmTok) != "" || strings.TrimSpace(webPush) != "")
	}
}

// shouldOmitRawReportContent enforces EPIC 9 §4 / F-MOB-03 privacy: paired
// mobile approver JWTs (claims.DeviceID != "") and explicit ?view=summary
// requests receive ONLY summary metadata, validation badges, and reportHash —
// raw report bodies (summary / outputJson) never leave the node.
func shouldOmitRawReportContent(r *http.Request) bool {
	if r == nil {
		return false
	}
	if claims := AuthClaimsFromContext(r.Context()); claims != nil && claims.DeviceID != "" {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("view")), "summary")
}

func stripRawReportContent(src map[string]any) map[string]any {
	out := make(map[string]any, len(src)+2)
	for k, v := range src {
		switch k {
		case "summary", "outputJson", "rawContent", "raw_content", "body", "body_canonical", "content":
			continue
		default:
			out[k] = v
		}
	}
	out["contentOmitted"] = true
	out["view"] = "mobile_summary"
	return out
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
	queryPage(ctx context.Context, eventType, actor, agreement, from, to string, after int64, limit int, desc bool) (map[string]any, error)
}

// approvalPager is the optional paging extension of ApprovalPort (F-DLV-01, F-UI-13).
type approvalPager interface {
	ListApprovalsPage(ctx context.Context, page, size int) (map[string]any, error)
}
