// mcpbase is the on-prem "elçilik" (embassy) binary: a single static server a
// customer runs next to one project. It parses the project's OpenAPI spec (from
// SPEC_FILE / SPEC_URL, or by probing UPSTREAM_BASE_URL's well-known paths) and
// exposes the API as an MCP server at POST /mcp — tools/list from the spec,
// tools/call forwarded to the upstream, plus a built-in `describe_project`
// tool. In that mode it needs no database; the platform's /check endpoint
// probes liveness from the other side.
//
// With the EMBASSY_LISTEN_* addresses set, the same binary is a full Embassy
// node: the panel API, the partner listener, the database, the vault and the
// chain client. node_api.go puts these together and the node_*.go files connect
// each panel area to its business rules.
//
// Env:
//
//	PROJECT_NAME       display name reported via describe_project (default: spec title)
//	UPSTREAM_BASE_URL  the local API to expose (required unless a PATHFINDER_* source is on)
//	SPEC_FILE          path to an OpenAPI JSON/YAML file (optional)
//	SPEC_URL           URL of the spec (optional; wins over probing)
//	MCP_TOKEN          bearer token the platform must present (optional)
//	PORT               listen port (default 8090)
//
// Pathfinder discovery (all opt-in; any one enables the pathfinder_discover MCP
// tool, also callable by its pre-rename name discover_services). Each variable
// is read under its PATHFINDER_* name first, then the legacy DISCOVER_* name:
//
//	PATHFINDER_DOCKER               "true" scans the Docker Engine API for containers
//	PATHFINDER_DOCKER_HOST          docker endpoint (unix://, npipe://, tcp://; default per-OS)
//	PATHFINDER_DOCKER_HOST_GATEWAY  host for a container's published port (default localhost)
//	PATHFINDER_SCAN_CIDRS           comma-separated CIDRs to network-scan; each must lie inside
//	                                ALLOWED_TOOL_CIDRS (NFR-X7) or the node refuses to start
//	PATHFINDER_SCAN_PORTS           comma-separated ports to sweep (default common web ports)
//	PATHFINDER_PROJECT_DIR          directory to walk for OpenAPI/Swagger spec files
//	PATHFINDER_ALLOW_CIDRS          deprecated: extra discovery allow-list ranges (use ALLOWED_TOOL_CIDRS)
//	PATHFINDER_CONCURRENCY          parallel probe/dial cap (default 32)
//
// Runner: configure all three PLATFORM_* values for platform sync, or
// opt into local agreement execution and report delivery with an LLM.
//
//	EMBASSY_AGREEMENT_RUNNER  "true" enables the standalone runner
//	PLATFORM_BASE_URL   platform API root, e.g. https://api.agenttale.io
//	PLATFORM_API_KEY    agst_ key scoped read:assignments + submit:report
//	PLATFORM_BASE_ID    this embassy's McpBase id on the platform
//	STATE_DIR           report/assignment store (default ./mcpbase-state)
//	SYNC_INTERVAL       assignment poll cadence (default 5m)
//	SCHEDULE_TICK       how often the schedule loop checks for due assignments (default 30s)
//	LLM_PROVIDER/LLM_BASE_URL/LLM_MODEL/LLM_API_KEY  see shared/pkg/llm.NodeLocalTextFromEnv
//	MAX_TOOL_TURNS      tool-use turns per run (default 5)
//	MCP_ADMIN_TOKEN     bearer token for the local approval surface at
//	                    POST /admin/mcp; empty means that route is not mounted
//	RUNNER_AUTO_APPROVE "true" skips local approval — dangerous, off by default
//	RUNNER_MAX_CONCURRENT reserved for future concurrent runs (default 1)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/agenttale/shared/pkg/elog"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/pathfinder"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
)

// runnerVersion is reported to the platform on every sync (X-Runner-Version)
// and surfaced back through McpBase.RunnerVersion for the TUI/web "runner
// connected" indicator. Derived from gateway.NodeVersion so the node binary
// and /health stay aligned.
var runnerVersion = "mcpbase-embassy/" + gateway.NodeVersion

const (
	maxRequestBody  = 2 << 20   // 2 MiB inbound JSON-RPC body
	maxUpstreamBody = 256 << 10 // 256 KiB of upstream response text
)

func main() {
	elog.Setup("mcpbase") // JSON logs with redaction (F-FND-04)
	// EMBASSY_CONFIG (YAML) fills in whatever the environment leaves unset;
	// then the whole configuration is checked before anything starts (F-FND-03).
	if applied, err := embassy.ApplyConfigFile(); err != nil {
		log.Fatalf("embassy: %v", err)
	} else if len(applied) > 0 {
		log.Printf("embassy: %d settings from %s", len(applied), os.Getenv("EMBASSY_CONFIG"))
	}
	if err := loadDashboardOverrides(); err != nil {
		log.Fatalf("embassy: dashboard settings: %v", err)
	}
	if err := embassy.ValidateEnv(); err != nil {
		log.Fatalf("embassy: %v", err)
	}
	upstream := strings.TrimRight(strings.TrimSpace(os.Getenv("UPSTREAM_BASE_URL")), "/")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	disc, err := buildPathfinderEngine()
	if err != nil {
		log.Fatalf("embassy: CONFIG_INVALID: %v", err)
	}
	rcfg := embassy.ConfigFromEnv()
	if err := rcfg.Validate(productionEnv()); err != nil {
		log.Fatalf("embassy: %v", err)
	}

	// UPSTREAM_BASE_URL is required only when this embassy proxies a project.
	// A discovery-only, requester-only, or AI-enabled embassy (no upstream) is valid.
	if upstream == "" && !disc.Enabled() && !rcfg.AIEnabled() && !envTrue("EMBASSY_REQUESTER_ONLY") {
		log.Fatal("UPSTREAM_BASE_URL is required (or enable a PATHFINDER_* or LLM_* source)")
	}

	doc := &openapi.Doc{}
	guard := toolGuard(upstream)
	var specRaw []byte
	if upstream != "" {
		raw, err := loadSpecRaw(context.Background(), upstream, guard)
		if err != nil {
			log.Fatalf("spec load failed: %v", err)
		}
		loaded, rep, err := toolgate.Import(raw)
		if err != nil {
			log.Fatalf("spec load failed: %v", err)
		}
		for _, sk := range rep.Skipped {
			log.Printf("embassy: spec import skipped %s — %s", sk.Where, sk.Reason)
		}
		doc, specRaw = loaded, raw
	}

	name := strings.TrimSpace(os.Getenv("PROJECT_NAME"))
	if name == "" {
		name = doc.Title
	}
	if name == "" {
		if upstream != "" {
			name = upstream
		} else {
			name = "discovery-embassy"
		}
	}

	h := &baseHandler{
		name:     name,
		upstream: upstream,
		doc:      doc,
		disc:     disc,
		http:     &http.Client{Timeout: 30 * time.Second},
	}
	mcpToken := os.Getenv("MCP_TOKEN")

	// Both platform sync and the standalone agreement runner are opt-in.
	// Structured AI can also run independently of either runner.
	var (
		runnerStore  embassy.Store
		provider     llm.Provider
		adminHandler *embassy.AdminHandler
	)
	if rcfg.AIEnabled() || os.Getenv("MANAGED_MODEL_CATALOG_JSON") != "" {
		var err error
		provider, err = nodeLocalModel(rcfg)
		if err != nil {
			log.Printf("embassy: local AI unavailable: %v", err)
		} else {
			log.Printf("embassy: structured AI endpoint enabled at POST /ai/structured (provider=%s model=%s)",
				provider.Name(), provider.Model())
		}
	}
	if err := applyChainEnv(); err != nil {
		log.Fatalf("embassy: %v", err)
	}
	node, err := newNodeAPI()
	if err != nil {
		log.Fatalf("embassy: %v", err)
	}
	if err := node.openKeys(context.Background(), rcfg.StateDir); err != nil {
		log.Fatalf("embassy: keyring: %v", err)
	}
	if err := node.openAuditLog(context.Background()); err != nil {
		log.Fatalf("embassy: audit: %v", err)
	}
	node.startAnchoring(context.Background())
	node.startIntegrityMonitor(context.Background())
	if upstream != "" {
		gate, err := newToolGate(context.Background(), upstream, rcfg.StateDir, specRaw, guard, node.audit, node.creds)
		if err != nil {
			log.Fatalf("embassy: %v", err)
		}
		gate.Discover = discoverFunc(disc)
		h.gate = gate
		node.tools = mcpAdminPort{g: gate}
		node.gate = gate
	}
	// Approval reconciliation reads node.fed immediately on its first pass.
	// Finish federation setup before starting any runner goroutines.
	if err := node.startFederation(context.Background()); err != nil {
		log.Fatalf("embassy: federation: %v", err)
	}

	// An agreement-only node (no platform) runs the runner with
	// EMBASSY_AGREEMENT_RUNNER=true and an LLM configured (EPIC 6/7).
	agreementRunner := envTrue("EMBASSY_AGREEMENT_RUNNER") && provider != nil
	if envTrue("EMBASSY_REQUESTER_ONLY") && (rcfg.Enabled() || envTrue("EMBASSY_AGREEMENT_RUNNER")) {
		log.Fatal("embassy: requester-only mode conflicts with a configured runner")
	}
	if rcfg.Enabled() || agreementRunner {
		var err error
		runnerStore, err = embassy.NewFileStore(rcfg.StateDir)
		if err != nil {
			log.Fatalf("embassy: state store: %v", err)
		}
		runner := embassy.NewRunner(provider, h, runnerStore, rcfg.MaxToolTurns, rcfg.RunnerAutoApprove)
		node.wireRunner(runnerStore, runner, false)
		if runner.Documents, err = documentSandbox(); err != nil {
			log.Fatalf("embassy: document sandbox: %v", err)
		}
		if err := runner.RecoverInterrupted(context.Background()); err != nil {
			log.Fatalf("embassy: recover interrupted runs: %v", err)
		}
		if node.gate != nil {
			wireToolCaller(runner, runnerStore, node.gate, h, node.jobScope)
		}
		node.attachRunner(context.Background(), runnerStore, runner)
		// The pump stays; only the target is routed (F-DLV-06): agreement
		// reports to the counterparty node, platform reports to the platform.
		var platform embassy.ReportSubmitter
		if rcfg.Enabled() {
			client := embassy.NewPlatformClient(rcfg.PlatformBaseURL, rcfg.PlatformAPIKey, rcfg.PlatformBaseID)
			platform = client
			go runner.SyncLoop(context.Background(), client, rcfg.SyncInterval, runnerVersion)
		}
		deliverer := embassy.NewDeliverer(runnerStore, embassy.RoutingSubmitter{Peer: node.reportDeliverer, Platform: platform}, 0)
		deliverer.Hold = node.deliveryHold
		node.wireDelivery(context.Background(), deliverer, runner)
		node.decider = runnerDecider{r: runner, n: node}

		go runner.ScheduleLoop(context.Background(), rcfg.ScheduleTick)
		go deliverer.Run(context.Background())

		if rcfg.AdminEnabled() {
			adminHandler = embassy.NewAdminHandler(runnerStore, runner, provider.Name(), provider.Model())
			log.Printf("embassy: local approval surface mounted at POST /admin/mcp")
		} else {
			log.Printf("embassy: MCP_ADMIN_TOKEN is empty — local /admin/mcp disabled")
		}
		if rcfg.Enabled() {
			log.Printf("embassy: runner enabled (provider=%s model=%s), syncing %s from %s every %s",
				provider.Name(), provider.Model(), rcfg.PlatformBaseID, rcfg.PlatformBaseURL, rcfg.SyncInterval)
		} else {
			log.Printf("embassy: agreement runner enabled (provider=%s model=%s), no platform sync",
				provider.Name(), provider.Model())
		}
	}

	node.wireAdminAudit(adminHandler)
	mux := newMux(h, mcpToken, adminHandler, rcfg.MCPAdminToken, runnerStore, provider)
	if envTrue("EMBASSY_EXTERNAL_MCP") {
		if node.db == nil || os.Getenv("EMBASSY_LISTEN_API") == "" || os.Getenv("EMBASSY_TLS_CERT") == "" || os.Getenv("EMBASSY_TLS_KEY") == "" {
			log.Fatal("external MCP requires node DB, dashboard and TLS")
		}
		node.external = &gateway.ExternalMCP{DB: node.db, Gate: node.gate}
		mux.Handle("/external/mcp", node.external)
	}
	edgeHandler := gateway.NewEdgeReverseProxy(mux, node.edgeConfig(gateway.SurfaceDashboard))

	if err := startOptionalNodeEdges(context.Background(), node, adminHandler, provider, rcfg); err != nil {
		log.Fatalf("embassy: %v", err)
	}

	listenAddr := normalizeListenAddr(os.Getenv("EMBASSY_LISTEN_MCP"), ":"+port)
	log.Printf("mcpbase %q serving %d tools for %s on %s", name, len(doc.Tools), upstream, listenAddr)
	if err := listenAndServeMaybeTLS(listenAddr, edgeHandler); err != nil {
		log.Fatalf("mcpbase error: %v", err)
	}
}

func normalizeListenAddr(raw, fallback string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return fallback
	}
	if !strings.Contains(v, ":") {
		return ":" + v
	}
	return v
}

func listenAndServeMaybeTLS(addr string, handler http.Handler) error {
	srv := httpserver.New(addr, handler)
	certFile := strings.TrimSpace(os.Getenv("EMBASSY_TLS_CERT"))
	keyFile := strings.TrimSpace(os.Getenv("EMBASSY_TLS_KEY"))
	if certFile != "" && keyFile != "" {
		tlsCfg, err := gateway.LoadTLSConfig(certFile, keyFile)
		if err != nil {
			return err
		}
		srv.TLSConfig = tlsCfg
		return httpserver.RunWith(srv, func() error { return srv.ListenAndServeTLS("", "") })
	}
	return httpserver.Run(srv)
}

// nodeLocalModel opens the local model runs use, or the stub for demos.
func nodeLocalModel(cfg embassy.Config) (llm.Provider, error) {
	if os.Getenv("MANAGED_MODEL_CATALOG_JSON") == "" &&
		(strings.EqualFold(cfg.LLMProvider, "stub") || strings.EqualFold(os.Getenv("LLM_MODE"), "stub") ||
			strings.EqualFold(os.Getenv("EMBASSY_LLM_MODE"), "stub")) {
		return llm.NewStub(cfg.LLMModel), nil
	}
	workspace := strings.TrimSpace(os.Getenv("PLATFORM_NODE_ID"))
	if workspace == "" {
		workspace = "embassy-node"
	}
	_, local, _, err := aiconfig.OpenNodeLocalModel(aiconfig.ModelRequest{
		Caller: "service:embassy-node", Workspace: workspace, Product: "embassy", Purpose: "node-run",
		DataClass: aiconfig.ModelDataLocal, Capability: aiconfig.CapabilityTools,
	})
	if err != nil {
		return nil, err
	}
	return local.ToolProvider(), nil
}

// startOptionalNodeEdges starts the dedicated dashboard (:8443), peer (:9443),
// and blob (:8098) TLS/HTTP edge listeners when configured via EMBASSY_LISTEN_*
// environment variables (Plan §3.5, §8 F-GW-01/F-GW-04/F-GW-09, §16.3).
func startOptionalNodeEdges(ctx context.Context, node *nodeAPI, adminHandler *embassy.AdminHandler, provider llm.Provider, rcfg embassy.Config) error {
	if apiAddr := strings.TrimSpace(os.Getenv("EMBASSY_LISTEN_API")); apiAddr != "" {
		addr := normalizeListenAddr(apiAddr, gateway.DefaultListenAPI)
		// Auth, RBAC, health and SSE are real (node_api.go); subsystem
		// ports in gateway.Ports stay contract-first MockPorts until EPIC 1..7
		// land, each then wired with a single line (F-GW-04).
		dashEdge, err := node.dashboardEdgeHandler(ctx, adminHandler, provider, rcfg)
		if err != nil {
			return err
		}
		go func() {
			log.Printf("embassy: dashboard edge listening on %s", addr)
			if err := listenAndServeMaybeTLS(addr, dashEdge); err != nil && err != http.ErrServerClosed {
				log.Fatalf("embassy dashboard edge (%s): %v", addr, err)
			}
		}()
	}
	if peerAddr := strings.TrimSpace(os.Getenv("EMBASSY_LISTEN_PEER")); peerAddr != "" {
		addr := normalizeListenAddr(peerAddr, gateway.DefaultListenPeer)
		peerEdge := gateway.NewEdgeReverseProxy(node.peerHandler(), node.edgeConfig(gateway.SurfacePeer))
		go func() {
			log.Printf("embassy: peer edge listening on %s", addr)
			if err := listenAndServeMaybeTLS(addr, peerEdge); err != nil && err != http.ErrServerClosed {
				log.Fatalf("embassy peer edge (%s): %v", addr, err)
			}
		}()
	}
	if blobAddr := strings.TrimSpace(os.Getenv("EMBASSY_LISTEN_BLOB")); blobAddr != "" {
		addr := normalizeListenAddr(blobAddr, gateway.DefaultListenBlob)
		blobEdge := gateway.NewEdgeReverseProxy(node.blobHandler(), node.edgeConfig(gateway.SurfaceBlob))
		go func() {
			log.Printf("embassy: blob edge listening on %s", addr)
			if err := listenAndServeMaybeTLS(addr, blobEdge); err != nil && err != http.ErrServerClosed {
				log.Fatalf("embassy blob edge (%s): %v", addr, err)
			}
		}()
	}
	return nil
}

// newMux builds the routing table. Split out of main so a test can assert the
// zero-config route set (health + mcp only, no admin route) without an env or
// a live listener — that assertion is the backward-compatibility contract for
// every embassy already deployed without the runner env.
func newMux(h *baseHandler, mcpToken string, admin *embassy.AdminHandler, adminToken string, store embassy.Store, provider llm.Provider) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler(h, store, provider))
	mux.Handle("/mcp", serveSDKMCP(h, mcpToken))
	if admin != nil {
		// Mounting is itself conditional on MCP_ADMIN_TOKEN (embassy.Config.
		// AdminEnabled), so adminToken is never empty here — but serveMCP still
		// enforces it explicitly rather than trusting that invariant blindly.
		mux.HandleFunc("/admin/mcp", serveMCP(admin, adminToken))
	}
	if provider != nil {
		structuredHandler := serveWithToken(embassy.NewStructuredAIHandler(provider, h, embassy.DefaultMaxToolTurns), mcpToken)
		mux.HandleFunc("/ai/structured", structuredHandler)
		mux.HandleFunc("/api/v1/ai/structured", structuredHandler)
	}
	return mux
}

func serveWithToken(next http.HandlerFunc, token string) http.HandlerFunc {
	if token == "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		presented := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !embassy.ConstantTimeTokenEqual(presented, token) {
			// Same catalogue body as the edge's own rejections (F-GW-07).
			gateway.WriteCatalogError(w, r, gateway.ErrCodeAuthFailed)
			return
		}
		next(w, r)
	}
}

// serveMCP wires one mcp.Handler onto the standard JSON-RPC-over-HTTP
// envelope: POST only, an optional constant-time bearer check, a bounded
// body read, mcp.HandleRaw, and a JSON response (or 202 for a notification).
// Used for both the project's /mcp and the operator's /admin/mcp — the only
// difference between the two routes is which Handler and which token they
// carry.
func serveMCP(h mcp.Handler, token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			gateway.WriteCatalogError(w, r, gateway.ErrCodeMethodNotAllowed)
			return
		}
		if token != "" {
			presented := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !embassy.ConstantTimeTokenEqual(presented, token) {
				gateway.WriteCatalogError(w, r, gateway.ErrCodeAuthFailed)
				return
			}
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
		if err != nil {
			gateway.WriteCatalogError(w, r, gateway.ErrCodeBadRequest)
			return
		}
		resp := mcp.HandleRaw(r.Context(), body, h)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted) // notification
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}

// serveSDKMCP serves h on the official MCP SDK (F-MCP-06): Streamable HTTP,
// every revision the SDK knows (2025-06-18 included, back to 2024-11-05),
// bearer required when MCP_TOKEN is set (401 + WWW-Authenticate otherwise).
func serveSDKMCP(h mcp.Handler, token string) http.Handler {
	inner := toolgate.NewMCPHandler(h, maxRequestBody)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" {
			presented := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !embassy.ConstantTimeTokenEqual(presented, token) {
				w.Header().Set("WWW-Authenticate", `Bearer realm="embassy-mcp"`)
				gateway.WriteCatalogError(w, r, gateway.ErrCodeAuthFailed)
				return
			}
		}
		// Legacy JSON-RPC clients (pre-SDK platform proxies, curl) POST without
		// the Accept pair Streamable HTTP requires. Responses are JSON either
		// way (JSONResponse), so fill it in instead of answering 400.
		if r.Method == http.MethodPost && !strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			r.Header.Set("Accept", "application/json, text/event-stream")
		}
		inner.ServeHTTP(w, r)
	})
}

// healthPayload is additive over the pre-runner shape: Runner is omitted
// entirely (omitempty on a nil pointer) unless the runner env is configured,
// so an existing monitor parsing {"status","project","tools"} keeps working
// unchanged.
type healthPayload struct {
	Status  string        `json:"status"`
	Project string        `json:"project"`
	Tools   int           `json:"tools"`
	Runner  *runnerHealth `json:"runner,omitempty"`
}

type runnerHealth struct {
	PendingApproval int    `json:"pending_approval"`
	Outbox          int    `json:"outbox"`
	Dead            int    `json:"dead"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
}

func healthHandler(h *baseHandler, store embassy.Store, provider llm.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		payload := healthPayload{Status: "ok", Project: h.name, Tools: len(h.doc.Tools)}
		if store != nil {
			rh := &runnerHealth{}
			if provider != nil {
				rh.Provider = provider.Name()
				rh.Model = provider.Model()
			}
			if reports, err := store.ListReports(nil); err == nil {
				for _, r := range reports {
					switch r.State {
					case embassy.StateReportPendingApproval:
						rh.PendingApproval++
					case embassy.StateReportApproved, embassy.StateReportDelivering:
						rh.Outbox++
					case embassy.StateReportDead:
						rh.Dead++
					}
				}
			}
			payload.Runner = rh
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}
}

// baseHandler implements mcp.Handler over the parsed spec + upstream API.
type baseHandler struct {
	name     string
	upstream string
	doc      *openapi.Doc
	disc     *pathfinder.Engine
	http     *http.Client
	// gate is the catalogue + guarded executor (EPIC 4). When set, agents see
	// and call only the tools the catalogue enables; nil keeps the legacy
	// direct path (tests that build a bare handler).
	gate *toolgate.Gate
}

// pathfinderToolName is the discovery tool's name; legacyDiscoverToolName is
// its pre-rename name, still accepted by CallTool so platforms and node
// configs that call discover_services keep working. Only the new name is
// advertised in tools/list.
const (
	pathfinderToolName     = "pathfinder_discover"
	legacyDiscoverToolName = "discover_services"
)

func (h *baseHandler) ServerName() string { return h.name }

// ListTools exposes every parsed operation plus the well-known
// describe_project self-description tool, and — when any discovery source is
// enabled — the pathfinder_discover tool.
func (h *baseHandler) ListTools(_ context.Context) ([]mcp.Tool, error) {
	tools := make([]mcp.Tool, 0, len(h.doc.Tools)+2)
	emptySchema := json.RawMessage(`{"type":"object","properties":{}}`)
	tools = append(tools, mcp.Tool{
		Name:        "describe_project",
		Description: "Returns this project's name and feature list",
		InputSchema: emptySchema,
	})
	if h.disc != nil && h.disc.Enabled() {
		tools = append(tools, mcp.Tool{
			Name: pathfinderToolName,
			Description: "Pathfinder: scans this embassy's configured sources (Docker/network/project) and returns " +
				"candidate services as JSON. Read-only — it registers nothing; a candidate becomes a McpBase or " +
				"ToolSet only when a user creates it. (Formerly discover_services, still accepted.)",
			InputSchema: emptySchema,
		})
	}
	if h.gate != nil {
		return append(tools, h.gate.AgentTools()...), nil
	}
	for _, t := range h.doc.Tools {
		schema, err := json.Marshal(t.InputSchema)
		if err != nil {
			schema = emptySchema
		}
		desc := t.Description
		if desc == "" {
			desc = t.HTTPMethod + " " + t.PathTemplate
		}
		tools = append(tools, mcp.Tool{Name: t.Name, Description: desc, InputSchema: schema})
	}
	return tools, nil
}

// CallTool serves describe_project locally and forwards every other tool to
// the upstream API using the same x-location convention as the platform
// executor: path-template tokens from same-named args, "body" as JSON body,
// the rest as query parameters.
func (h *baseHandler) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	if name == "describe_project" {
		return h.describeProject()
	}
	if name == pathfinderToolName || name == legacyDiscoverToolName {
		if h.disc == nil || !h.disc.Enabled() {
			return mcp.TextResult("discovery is not enabled on this embassy", true), nil
		}
		out, err := json.Marshal(h.disc.Run(ctx))
		if err != nil {
			return mcp.TextResult("discovery encode failed: "+err.Error(), true), nil
		}
		return mcp.TextResult(string(out), false), nil
	}

	if h.gate != nil {
		return h.gate.Call(ctx, name, args)
	}
	var def *openapi.Tool
	for i := range h.doc.Tools {
		if h.doc.Tools[i].Name == name {
			def = &h.doc.Tools[i]
			break
		}
	}
	if def == nil {
		return mcp.TextResult("unknown tool: "+name, true), nil
	}

	req, err := h.buildRequest(ctx, def, args)
	if err != nil {
		return mcp.TextResult("request build failed: "+err.Error(), true), nil
	}
	resp, err := h.http.Do(req)
	if err != nil {
		return mcp.TextResult("upstream call failed: "+err.Error(), true), nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBody))

	text := string(body)
	isErr := resp.StatusCode >= 400
	if isErr {
		text = fmt.Sprintf("HTTP %d\n%s", resp.StatusCode, text)
	}
	return mcp.TextResult(text, isErr), nil
}

// describeProject reports the project name and a feature list derived from
// tool descriptions.
func (h *baseHandler) describeProject() (*mcp.CallResult, error) {
	seen := map[string]bool{}
	features := make([]string, 0, len(h.doc.Tools))
	for _, t := range h.doc.Tools {
		f := strings.TrimSpace(t.Description)
		if f == "" {
			f = t.Name
		}
		if f != "" && !seen[f] {
			seen[f] = true
			features = append(features, f)
		}
	}
	out, err := json.Marshal(map[string]any{"name": h.name, "features": features})
	if err != nil {
		return nil, err
	}
	return mcp.TextResult(string(out), false), nil
}

// buildRequest assembles the upstream HTTP request from a tool definition via
// the shared openapi.BuildRequest — the same function the platform executor
// uses, so the node and the platform agree on the x-location convention
// (including schema-required argument checks). No auth: the node talks to its
// own operator-configured upstream.
func (h *baseHandler) buildRequest(ctx context.Context, def *openapi.Tool, args map[string]any) (*http.Request, error) {
	return openapi.BuildRequest(ctx, h.upstream, def, args, nil)
}

// buildPathfinderEngine reads the opt-in PATHFINDER_* env (legacy DISCOVER_*
// names as fallback) and constructs the Pathfinder engine behind an SSRF guard
// whose allow-list is widened to the ranges the operator opted in to scan.
// Every source is off unless its env is set, so an unconfigured embassy hides
// the pathfinder_discover tool entirely.
func buildPathfinderEngine() (*pathfinder.Engine, error) {
	cfg := pathfinder.Config{
		Docker:            strings.EqualFold(strings.TrimSpace(pathfinderEnv("DOCKER")), "true"),
		DockerHost:        strings.TrimSpace(pathfinderEnv("DOCKER_HOST")),
		DockerHostGateway: strings.TrimSpace(pathfinderEnv("DOCKER_HOST_GATEWAY")),
		CIDRs:             splitList(pathfinderEnv("SCAN_CIDRS")),
		Ports:             parsePorts(pathfinderEnv("SCAN_PORTS")),
		ProjectDir:        strings.TrimSpace(pathfinderEnv("PROJECT_DIR")),
		Concurrency:       parseInt(pathfinderEnv("CONCURRENCY")),
	}

	// Allow-list (F-MCP-08, NFR-X7): ALLOWED_TOOL_CIDRS — the same ranges
	// tool calls may reach — plus the deprecated PATHFINDER_ALLOW_CIDRS. The
	// scan ranges no longer widen it: each must already lie inside, and the
	// container runtime's addresses are probed only when they do. The guard
	// is strict, so nothing outside the list is dialled, public or not.
	allow := make([]string, 0)
	for _, c := range splitList(os.Getenv("ALLOWED_TOOL_CIDRS")) {
		allow = append(allow, asCIDR(c))
	}
	if extra := splitList(pathfinderEnv("ALLOW_CIDRS")); len(extra) > 0 {
		log.Printf("embassy: PATHFINDER_ALLOW_CIDRS is deprecated — move %v to ALLOWED_TOOL_CIDRS", extra)
		for _, c := range extra {
			allow = append(allow, asCIDR(c))
		}
	}
	guard := netguard.New(allow).WithStrictAllowList()
	eng := pathfinder.New(cfg, guard)
	if err := eng.CheckRanges(cfg.CIDRs); err != nil {
		return nil, fmt.Errorf("PATHFINDER_SCAN_CIDRS: %w — add the range to ALLOWED_TOOL_CIDRS", err)
	}
	return eng, nil
}

// discoverFunc adapts the pathfinder to the dashboard's DiscoverServices:
// an operator request is checked against ALLOWED_TOOL_CIDRS first, and only
// candidates that expose a spec (or MCP) come back — nothing is imported.
func discoverFunc(disc *pathfinder.Engine) func(context.Context, toolgate.DiscoverRequest) ([]embassyports.CandidateSpec, error) {
	return func(ctx context.Context, req toolgate.DiscoverRequest) ([]embassyports.CandidateSpec, error) {
		cands, err := disc.RunRequest(ctx, pathfinder.Request{CIDRs: req.CIDRs, Docker: req.Docker})
		if err != nil {
			return nil, err
		}
		out := make([]embassyports.CandidateSpec, 0, len(cands))
		for _, c := range cands {
			if c.BaseURL == "" {
				continue
			}
			src := c.Source
			if src == "network" {
				src = "cidr"
			}
			out = append(out, embassyports.CandidateSpec{BaseURI: c.BaseURL, SpecURL: c.SpecURL, Title: c.Name, Source: src})
		}
		return out, nil
	}
}

// pathfinderEnv reads PATHFINDER_<suffix>, falling back to the pre-rename
// DISCOVER_<suffix> so embassies deployed with the old names keep working. A
// set-but-empty new name still defers to the old one.
func pathfinderEnv(suffix string) string {
	if v := strings.TrimSpace(os.Getenv("PATHFINDER_" + suffix)); v != "" {
		return v
	}
	return os.Getenv("DISCOVER_" + suffix)
}

// asCIDR turns a bare IP (which the scanner accepts as a single host) into a
// host-length CIDR so the SSRF allow-list covers it too; anything else is
// returned unchanged for netguard.New to parse.
func asCIDR(s string) string {
	if strings.Contains(s, "/") {
		return s
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return s
	}
	if ip.To4() != nil {
		return s + "/32"
	}
	return s + "/128"
}

// splitList parses a comma-separated env value into trimmed, non-empty items.
func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parsePorts parses a comma-separated port list; invalid entries are skipped.
func parsePorts(v string) []int {
	var out []int
	for _, part := range splitList(v) {
		if n, err := strconv.Atoi(part); err == nil && n > 0 && n < 65536 {
			out = append(out, n)
		}
	}
	return out
}

func parseInt(v string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(v))
	return n
}
