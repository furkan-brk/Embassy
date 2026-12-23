package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/aiconfig"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/nodelicense"
)

// Node dashboard API wiring (EPIC 3, F-GW-01..10). The gateway package holds
// the guards; this file connects them to the binary from the environment:
//
//	EMBASSY_NODE_ADDR         this node's wallet address (bound into the login
//	                          message and JWT; Plan §7)
//	STATE_DIR/node/           keyring.vault (every node key, F-STO-05) and
//	                          setup.json (SetupWizard progress, F-GW-08)
//	EMBASSY_KEYRING_PASSPHRASE dev only (EMBASSY_DEV_KEYS=true, not prod):
//	                          unlock — or create — the vault at start. In
//	                          production the vault is opened with POST
//	                          /setup/init or /setup/unlock, never from env.
//	EMBASSY_JWT_SECRET        static HS256 key (>= 32 bytes) — dev only and
//	                          refused in production. Empty: the key derived
//	                          from the vault; while the vault is locked a dev
//	                          node falls back to a random per-process key,
//	                          a production node refuses logins (fail closed).
//	EMBASSY_OWNER_WALLET      owner wallet       } seeded into the in-memory
//	EMBASSY_OFFICER_WALLETS   comma-separated    } chain projection until the
//	                                               chain listener (F-CHN-01) lands
//	EMBASSY_OPERATOR_WALLETS  comma-separated local operators (Admin)
//	EMBASSY_AUDITOR_WALLETS   comma-separated read-only auditors
//	EMBASSY_DEV_KEYS          "true" enables the legacy ADMIN_WALLETS fallback (K-14)
//	EMBASSY_RATE_PER_SEC      edge per-IP token rate (default 20)
//	EMBASSY_RATE_BURST        edge per-IP burst (default 40)
//	EMBASSY_CORS_ORIGINS      dashboard app origins allowed cross-origin (comma list, exact; empty = none)
//	EMBASSY_WEB_DIR           directory containing the built Embassy Flutter web UI served at "/" on :8443
//	                          (default: auto-detect /app/web when index.html is present; "none" disables)
//	EMBASSY_CSP_CONNECT_SRC   extra exact origins (http/https/ws/wss) appended to CSP connect-src alongside
//	                          'self' and MONAD_RPC_URL / EMBASSY_RPC_URLS (F-UI-19, NFR-K4)
//	EMBASSY_PUBLIC_API_URL    optional external base URL encoded into mobile QR pairing codes (F-MOB-01)
//	EMBASSY_TLS_PIN_SHA256    optional explicit SHA-256 fingerprint pinned by mobile QR pairing;
//	                          defaults to the leaf certificate SHA-256 from EMBASSY_TLS_CERT (F-MOB-01)
//	EMBASSY_FCM_*             push sender, see shared/pkg/notify (F-GW-10)

const (
	minJWTSecretBytes     = 32
	defaultEmbeddedWebDir = "/app/web"
)

// nodeAPI bundles what the dashboard edge needs; one audit recorder is shared
// by every edge, guard, the health monitor and the SSE stream.
type nodeAPI struct {
	audit   *gateway.MemoryAuditRecorder
	limiter *gateway.IPRateLimiter
	push    *gateway.ApprovalPushNotifier

	// Set by attachRunner when the runner is enabled; the dashboard ports
	// then read this store instead of the mocks (F-GW-04 Step 2).
	store  embassy.Store
	runner gateway.AssignmentRunner
	// tools backs /api/v1/mcp/* with the real catalogue (EPIC 4); nil = mock.
	tools gateway.MCPAdminPort

	// wizard owns the keyring vault (openKeys); creds is the vault-sealed
	// upstream credential store. Both nil until openKeys runs.
	wizard *gateway.SetupWizard
	creds  *toolgate.CredentialStore

	// auditLog is the hash-chained log (openAuditLog); nil = in-memory only.
	auditLog *embassydb.AuditLog
	db       *gorm.DB // the node database (EMBASSY_DB_DSN); nil = none

	// binder backs agreement binding / rerun (wireRunner); nil = mock.
	binder gateway.AgentBinder
	// decider backs signed Officer decisions (wireDelivery); nil = mock.
	decider gateway.ReportDecider
	// stateDir is the node state directory (openKeys).
	stateDir string

	// Federation (startFederation); nil when off.
	fed        *embassyfed.Service
	peerServer *embassyfed.Server
	peerClient *embassyfed.Client
	jobs       *nodeJobs // tool links + remote jobs (F-FED-12..16); nil = off
	gate       *toolgate.Gate

	// Concrete embassyports adapters & role cache invalidation (F-CHN-05/09).
	chain        *chainSetup
	registryPort embassyports.IChainRegistry
	checkpoints  embassyports.IChainCheckpoints
	eventBus     *chaintq.EventBus
	anchorSvc    embassyports.IChainAnchorService
	roleCache    *gateway.RegistryChainRoles

	// hold is why report delivery is paused ("" = deliver); set by the
	// integrity monitor (F-STO-07).
	pendingRotation uint32
	rotationMu      sync.Mutex
	settingsMu      sync.Mutex
	proposals       *officerProposalStore
	holdMu          sync.Mutex
	hold            string
}

// devKeysAllowed: key material may come from the environment only on a
// non-production node with EMBASSY_DEV_KEYS=true (ADR-K01 §5, ADR-K14).
func devKeysAllowed() bool { return envTrue("EMBASSY_DEV_KEYS") && !productionEnv() }

func productionEnv() bool {
	for _, key := range []string{"EMBASSY_ENV", "APP_ENV", "MCP_ENV"} {
		switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
		case "prod", "production":
			return true
		}
	}
	return false
}

// openKeys opens the node keyring under stateDir/node and the sealed
// upstream credential store (F-STO-05, F-MCP-04, F-GW-08). The vault stays
// locked unless the dev passphrase is allowed and set.
func (n *nodeAPI) openKeys(ctx context.Context, stateDir string) error {
	n.stateDir = stateDir
	n.proposals.attachDir(stateDir)
	chainCfg, err := chainSetupFromEnv()
	if err != nil {
		return err
	}
	cfg := gateway.SetupWizardConfig{
		StateDir:         filepath.Join(stateDir, "node"),
		RegistryContract: strings.TrimSpace(os.Getenv("EMBASSY_REGISTRY_ADDRESS")),
		Audit:            n.audit,
		OnUnlock:         n.onVaultUnlocked,
		// A production node never fakes the registry write (mock registrar).
		RequireChain: productionEnv(),
	}
	var registrar *vaultRegistrar
	if chainCfg != nil {
		n.chain = chainCfg
		n.registryPort = chainCfg.RegistryPort()
		cfg.ChainID = chainCfg.chainID
		cfg.OwnerNonce = chainCfg.ownerNonce
		registrar = &vaultRegistrar{chain: chainCfg,
			vault:  func() *keyring.Vault { return n.wizard.Vault() },
			wizard: func() *gateway.SetupWizard { return n.wizard }}
		cfg.Registrar = registrar
		log.Printf("embassy: node registration goes to EmbassyRegistry %s (chain %d), signed by the vault wallet", chainCfg.registry, chainCfg.chainID)
	}
	wiz, err := gateway.NewSetupWizard(cfg)
	if err != nil {
		return err
	}
	if registrar != nil {
		n.wizard = wiz
		registrar.resumePending(ctx)
	}
	creds, err := toolgate.OpenCredentialStore(stateDir, toolgate.KeyringCredentialKey(wiz.Vault()))
	if err != nil {
		return fmt.Errorf("credential store: %w", err)
	}
	n.wizard, n.creds = wiz, creds

	pass := os.Getenv("EMBASSY_KEYRING_PASSPHRASE")
	if pass == "" {
		log.Printf("embassy: keyring vault is locked — open it with POST /setup/init (new node) or /setup/unlock")
		return nil
	}
	if !devKeysAllowed() {
		return errors.New("EMBASSY_KEYRING_PASSPHRASE is only honoured with EMBASSY_DEV_KEYS=true on a non-production node; unlock with POST /setup/unlock instead")
	}
	v := wiz.Vault()
	if !v.Exists() {
		if err := v.Create(ctx, []byte(pass)); err != nil {
			return fmt.Errorf("create dev keyring vault: %w", err)
		}
		log.Printf("embassy: dev keyring vault created from EMBASSY_KEYRING_PASSPHRASE")
		n.onVaultUnlocked(ctx)
		return nil
	}
	if err := wiz.UnlockWith(ctx, []byte(pass)); err != nil {
		return fmt.Errorf("unlock keyring vault: %w", err)
	}
	log.Printf("embassy: dev keyring vault unlocked from EMBASSY_KEYRING_PASSPHRASE")
	return nil
}

// onVaultUnlocked seals an environment upstream credential into the vault
// store the first time the vault is open, so the secret can leave the
// environment afterwards (F-MCP-04). A stored credential is never replaced.
func (n *nodeAPI) onVaultUnlocked(ctx context.Context) {
	cred := upstreamCredential()
	if n.creds == nil || cred.Empty() {
		return
	}
	stored, err := n.creds.Get(ctx, upstreamServiceID)
	if err != nil {
		log.Printf("embassy: credential store: %v", err)
		return
	}
	if !stored.Empty() {
		return
	}
	if err := n.creds.Put(ctx, upstreamServiceID, cred); err != nil {
		log.Printf("embassy: sealing the upstream credential failed: %v", err)
		return
	}
	log.Printf("embassy: upstream credential sealed into the keyring store — remove EMBASSY_UPSTREAM_* from the environment")
}

func newNodeAPI() (*nodeAPI, error) {
	limiter, err := rateLimiterFromEnv()
	if err != nil {
		return nil, err
	}
	audit := gateway.NewMemoryAuditRecorder()
	push := gateway.NewApprovalPushNotifier(nil, audit)
	push.SetEnabled(dashboardPushEnabled())
	return &nodeAPI{
		audit:   audit,
		limiter: limiter,
		// A nil sender reads EMBASSY_FCM_* itself; with no key and no devices a
		// push is a no-op.
		push:      push,
		proposals: newOfficerProposalStore(),
	}, nil
}

// attachRunner connects the runner's report store to the dashboard ports and
// sends the content-free "approval pending" push whenever a report starts
// waiting (F-GW-10). Reminders (24 h / 72 h per draft) run in the approval
// loop (wireDelivery, F-DLV-01).
func (n *nodeAPI) attachRunner(_ context.Context, store embassy.Store, runner *embassy.Runner) {
	n.store = store
	n.runner = runner
	runner.OnReportPending = func(ctx context.Context, pending int) {
		if _, err := n.push.NotifyApprovalPending(ctx, "", pending); err != nil {
			log.Printf("embassy: approval push failed: %v", err)
		}
	}
}

// edgeConfig returns the EdgeReverseProxy config for one listener surface.
func (n *nodeAPI) edgeConfig(surface gateway.Surface) gateway.EdgeConfig {
	return gateway.EdgeConfig{
		Surface:      surface,
		MaxBodyBytes: maxRequestBody,
		RateLimiter:  n.limiter,
		Audit:        n.audit,
		// The node dashboard app's origin(s) when it is served elsewhere
		// (F-UI-01); empty keeps the listener same-origin only.
		AllowedOrigins: gateway.NormalizeOrigins(os.Getenv("EMBASSY_CORS_ORIGINS")),
	}
}

// dashboardRouter builds the §6.1 router with real auth, RBAC, health, SSE and
// push. Subsystem ports stay contract-first mocks until their EPICs land
// (F-GW-04 Step 2).
func (n *nodeAPI) dashboardRouter(ctx context.Context, admin *embassy.AdminHandler, provider llm.Provider, rcfg embassy.Config) (*gateway.DashboardRouter, error) {
	envNodeAddr := strings.TrimSpace(os.Getenv("EMBASSY_NODE_ADDR"))
	nodeAddr := envNodeAddr
	if nodeAddr == "" && n.wizard != nil {
		nodeAddr = strings.TrimSpace(n.wizard.Status().OperatorAddr)
	}

	secret, jwtProvider, err := n.jwtKeys()
	if err != nil {
		return nil, err
	}

	chain, err := chainRoles(nodeAddr)
	if err != nil {
		return nil, err
	}
	if rc, ok := chain.(*gateway.RegistryChainRoles); ok {
		n.roleCache = rc
	}
	if mem, ok := chain.(*gateway.InMemoryChainProjection); ok && n.wizard != nil && !productionEnv() {
		n.wizard.SetProjection(mem)
	}
	resolver := gateway.NewNodeRoleResolver(gateway.RoleResolverConfig{
		NodeAddr:        nodeAddr,
		Chain:           chain,
		OperatorWallets: splitList(os.Getenv("EMBASSY_OPERATOR_WALLETS")),
		AuditorWallets:  splitList(os.Getenv("EMBASSY_AUDITOR_WALLETS")),
		DevMode:         envTrue("EMBASSY_DEV_KEYS"),
		DevAdminWallets: splitList(os.Getenv("ADMIN_WALLETS")),
	})

	auth := gateway.NewWalletAuthGuard(gateway.WalletAuthConfig{
		NodeAddr:       nodeAddr,
		JWTSecret:      secret,
		SecretProvider: jwtProvider,
		RoleResolver:   resolver.AuthRoleResolver(),
		Audit:          n.audit,
	})

	var health *gateway.HealthMonitor
	health = gateway.NewHealthMonitor(gateway.HealthMonitorConfig{
		Probes: n.withChainProbes(n.withDBProbe(nodeHealthProbes(provider))),
		Audit:  n.audit,
		Push:   n.healthPush(func() int { return len(health.Snapshot().ActiveAlarms) }),
	})
	health.Start(ctx)

	events := gateway.NewSSEEventBroker(gateway.SSEBrokerConfig{
		Source:   n.audit,
		Resolver: resolver,
	})

	// Expose live node ports according to the configured subsystems.
	pc := gateway.EmbassyPortsConfig{
		Store:     n.store,
		Runner:    n.runner,
		Audit:     n.audit,
		MCPAdmin:  n.tools,
		Integrity: n.integrity(),
		Binder:    n.binder,
		Decider:   n.decider,
	}
	if n.binder != nil {
		if src := n.bindSource(); src != nil {
			pc.BindSource = src
		}
	}
	if n.fed != nil {
		pc.Inbound = n.fed
		pc.PeerOutbox = n.fed
	}
	ports := gateway.NewEmbassyPorts(pc)
	ports.Node = &dashboardNodePort{node: n, health: health, config: rcfg}
	if n.fed != nil {
		fp := newFedPorts(n.fed, &n.jobs)
		ports.Federation, ports.Agreement = fp, fp
	}
	var adminFacade http.Handler
	if admin != nil {
		adminFacade = gateway.NewAdminMCPFacade(admin, &ports, n.audit, admin.IsProductionMode())
	}

	pairingStateFile := ""
	if strings.TrimSpace(n.stateDir) != "" {
		pairingStateFile = filepath.Join(n.stateDir, "node", "paired_devices.json")
	}
	certPin, err := resolveNodeTLSCertPin()
	if err != nil {
		return nil, err
	}
	devicePairing, err := gateway.NewDevicePairingManager(gateway.DevicePairingConfig{
		Auth:       auth,
		Resolver:   resolver,
		Push:       n.push,
		Audit:      n.audit,
		NodeAddr:   nodeAddr,
		NodeURL:    strings.TrimSpace(os.Getenv("EMBASSY_PUBLIC_API_URL")),
		CertSHA256: certPin,
		StateFile:  pairingStateFile,
	})
	if err != nil {
		return nil, err
	}
	auth.SetDeviceRevokedCheck(devicePairing.IsDeviceRevoked)
	if n.wizard != nil {
		n.wizard.SetOnIdentity(func(opAddr, _ string) {
			if envNodeAddr == "" && opAddr != "" {
				resolver.SetNodeAddr(opAddr)
				auth.SetNodeAddr(opAddr)
				devicePairing.SetNodeAddr(opAddr)
			}
			if n.roleCache != nil {
				n.roleCache.Invalidate()
			}
		})
	}

	var reads gateway.NotificationReadStore
	var dungeonMaster *embassydb.DungeonMaster
	if n.db != nil {
		reads = embassydb.NewNotificationReads(n.db)
		dungeonMaster = embassydb.NewDungeonMaster(n.db)
	}
	return gateway.NewDashboardRouter(gateway.RouterConfig{
		NotificationRead: reads,
		DungeonMaster:    dungeonMaster,
		Assistant:        nodeChatModel(nodeAddr),
		RequireLivePorts: true,
		License:          nodelicense.FromEnv(os.Getenv),
		RequesterOnly:    envTrue("EMBASSY_REQUESTER_ONLY"),
		Auth:             auth,
		Resolver:         resolver,
		Ports:            ports,
		Audit:            n.audit,
		HealthMonitor:    health,
		EventsHandler:    events,
		PushNotifier:     n.push,
		DevicePairing:    devicePairing,
		AdminMCPHandler:  adminFacade,
		SetupWizard:      n.wizard,
	}), nil
}

// The requester can open this transport without enabling /ai/structured,
// the agreement runner, platform sync or the provider's health probe.
func nodeChatModel(nodeAddr string) gateway.ChatModel {
	if os.Getenv("EMBASSY_CHAT_DISABLED") == "true" {
		return nil
	}
	if endpoint := os.Getenv("EMBASSY_CHAT_BASE_URL"); endpoint != "" && os.Getenv("MANAGED_MODEL_CATALOG_JSON") == "" {
		model, err := llm.NewNodeLocalText(endpoint, os.Getenv("EMBASSY_CHAT_MODEL"), os.Getenv("EMBASSY_CHAT_API_KEY"))
		if err != nil {
			return nil
		}
		return model
	}
	workspace := strings.TrimSpace(os.Getenv("PLATFORM_NODE_ID"))
	if workspace == "" {
		workspace = "embassy-node"
	}
	_, model, _, err := aiconfig.OpenNodeLocalModel(aiconfig.ModelRequest{
		Caller: "service:embassy-node:" + nodeAddr, Workspace: workspace, Product: "embassy", Purpose: "dungeon-chat",
		DataClass: aiconfig.ModelDataLocal, Capability: aiconfig.CapabilityChat,
	})
	if err != nil {
		return nil
	}
	return model
}

// resolveNodeTLSCertPin returns the node's leaf TLS certificate SHA-256
// fingerprint for mobile QR certificate pinning (F-MOB-01): explicit
// EMBASSY_TLS_PIN_SHA256 wins (useful behind a corporate TLS proxy), otherwise
// the fingerprint is computed from EMBASSY_TLS_CERT when configured.
func resolveNodeTLSCertPin() (string, error) {
	if raw := strings.TrimSpace(os.Getenv("EMBASSY_TLS_PIN_SHA256")); raw != "" {
		pin := gateway.NormalizeCertSHA256(raw)
		if pin == "" {
			return "", &embassy.ConfigError{
				Key: "EMBASSY_TLS_PIN_SHA256",
				Msg: "must be a 64-character SHA-256 hex fingerprint (optional sha256: prefix or colons)",
			}
		}
		return pin, nil
	}
	if certFile := strings.TrimSpace(os.Getenv("EMBASSY_TLS_CERT")); certFile != "" {
		pin, err := gateway.CertSHA256FromFile(certFile)
		if err != nil {
			return "", &embassy.ConfigError{Key: "EMBASSY_TLS_CERT", Msg: err.Error()}
		}
		return pin, nil
	}
	return "", nil
}

// dashboardEdgeHandler wraps DashboardRouter with the optional embedded Web UI
// handler (F-UI-19, NFR-K4) inside EdgeReverseProxy so route isolation,
// header stripping, request-ID propagation, and rate limits protect both the
// static UI and the REST/SSE API surface.
func (n *nodeAPI) dashboardEdgeHandler(ctx context.Context, admin *embassy.AdminHandler, provider llm.Provider, rcfg embassy.Config) (http.Handler, error) {
	dashRouter, err := n.dashboardRouter(ctx, admin, provider, rcfg)
	if err != nil {
		return nil, err
	}
	var inner http.Handler = dashRouter
	if webDir, enabled := resolveWebUIDir(defaultEmbeddedWebDir); enabled {
		connectOrigins := webConnectOrigins()
		webUI, err := gateway.NewWebUIHandler(dashRouter, gateway.WebUIConfig{
			Dir:            webDir,
			ConnectOrigins: connectOrigins,
		})
		if err != nil {
			return nil, &embassy.ConfigError{Key: "EMBASSY_WEB_DIR", Msg: err.Error()}
		}
		log.Printf("embassy: serving web UI from %s (CSP connect-src: %v)", webDir, connectOrigins)
		inner = webUI
	}
	return gateway.NewEdgeReverseProxy(inner, n.edgeConfig(gateway.SurfaceDashboard)), nil
}

// resolveWebUIDir determines whether the node serves the embedded Web UI and
// from which directory. An explicit EMBASSY_WEB_DIR wins ("none"/"off"/"false"
// disables it); when unset, defaultDir (/app/web) is auto-mounted only if
// defaultDir/index.html exists.
func resolveWebUIDir(defaultDir string) (string, bool) {
	raw := strings.TrimSpace(os.Getenv("EMBASSY_WEB_DIR"))
	if raw != "" {
		switch strings.ToLower(raw) {
		case "none", "off", "false":
			return "", false
		default:
			return raw, true
		}
	}
	if defaultDir == "" {
		return "", false
	}
	info, err := os.Stat(filepath.Join(defaultDir, "index.html"))
	if err != nil || info.IsDir() {
		return "", false
	}
	return defaultDir, true
}

// webConnectOrigins collects the exact RPC and operator-configured origins
// permitted in the Web UI's CSP connect-src directive alongside 'self'.
func webConnectOrigins() []string {
	return gateway.NormalizeConnectOrigins(
		os.Getenv("MONAD_RPC_URL"),
		os.Getenv("EMBASSY_RPC_URLS"),
		os.Getenv("EMBASSY_CSP_CONNECT_SRC"),
	)
}

// nodeHealthProbes reports the subsystems this binary actually has. Components
// that do not exist on the node yet (DB, chain RPC, peers, chain worker,
// listener) report "disabled" instead of a misleading "ok".
func nodeHealthProbes(provider llm.Provider) gateway.HealthProbes {
	disabled := func(context.Context) gateway.HealthStatus { return gateway.HealthStatusDisabled }
	probes := gateway.HealthProbes{
		DB:          disabled,
		RPC:         disabled,
		Peers:       disabled,
		ChainWorker: disabled,
		ListenerLag: disabled,
	}
	if provider == nil {
		probes.LLMDisabled = true // K-12: a pure requester has no local model
		return probes
	}
	if local, ok := provider.(interface {
		ProbeLocal(context.Context) (int, error)
	}); ok {
		probes.LLM = func(ctx context.Context) gateway.HealthStatus {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			status, err := local.ProbeLocal(ctx)
			switch {
			case err != nil:
				return gateway.HealthStatusDown
			case status >= 300:
				return gateway.HealthStatusDegraded
			default:
				return gateway.HealthStatusOK
			}
		}
	}
	return probes
}

// jwtKeys picks the dashboard JWT key (F-GW-02): a static env key (dev),
// else the vault-derived key. Production never takes the env key and never
// falls back to a random key: a locked vault refuses logins.
func (n *nodeAPI) jwtKeys() ([]byte, gateway.SecretProvider, error) {
	if os.Getenv("EMBASSY_JWT_SECRET") != "" {
		if productionEnv() {
			return nil, nil, errors.New("EMBASSY_JWT_SECRET is refused in production — the JWT key comes from the keyring vault")
		}
		if !envTrue("EMBASSY_DEV_KEYS") {
			log.Print("embassy: WARNING EMBASSY_JWT_SECRET is a dev-only setting (EMBASSY_DEV_KEYS=true); the vault key is used in production")
		}
		s, err := jwtSecretFromEnv()
		return s, nil, err
	}
	if n.wizard == nil {
		if productionEnv() {
			return nil, nil, errors.New("no keyring vault configured for the JWT key")
		}
		s, err := jwtSecretFromEnv()
		return s, nil, err
	}
	vaultKey := n.wizard.JWTSecretProvider()
	if productionEnv() {
		return nil, vaultKey, nil
	}
	fallback, err := jwtSecretFromEnv()
	if err != nil {
		return nil, nil, err
	}
	return nil, func() ([]byte, error) {
		if k, err := vaultKey(); err == nil {
			return k, nil
		}
		return fallback, nil
	}, nil
}

func jwtSecretFromEnv() ([]byte, error) {
	if raw := os.Getenv("EMBASSY_JWT_SECRET"); raw != "" {
		if len(raw) < minJWTSecretBytes {
			return nil, fmt.Errorf("EMBASSY_JWT_SECRET must be at least %d bytes", minJWTSecretBytes)
		}
		return []byte(raw), nil
	}
	secret := make([]byte, minJWTSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("generate JWT secret: %w", err)
	}
	log.Printf("embassy: no JWT key from env or an unlocked vault — using a random per-process key; dashboard sessions end on restart")
	return secret, nil
}

func rateLimiterFromEnv() (*gateway.IPRateLimiter, error) {
	rate := gateway.DefaultRatePerSecond
	burst := gateway.DefaultBurst
	if v := strings.TrimSpace(os.Getenv("EMBASSY_RATE_PER_SEC")); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f <= 0 {
			return nil, fmt.Errorf("EMBASSY_RATE_PER_SEC must be a positive number, got %q", v)
		}
		rate = f
	}
	if v := strings.TrimSpace(os.Getenv("EMBASSY_RATE_BURST")); v != "" {
		b, err := strconv.Atoi(v)
		if err != nil || b <= 0 {
			return nil, fmt.Errorf("EMBASSY_RATE_BURST must be a positive integer, got %q", v)
		}
		burst = b
	}
	return gateway.NewIPRateLimiter(rate, burst), nil
}

func envTrue(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "true" || v == "1"
}

// chainRoles picks the owner/officer source (F-GW-03, F-CHN-04). With
// EMBASSY_REGISTRY_ADDRESS + MONAD_RPC_URL the roles are read from
// EmbassyRegistry v2 at the finalized block (no key). Without a registry the
// node falls back to EMBASSY_OWNER_WALLET / EMBASSY_OFFICER_WALLETS, which is
// meant for dev only (ADR-K14): a warning is logged when it is used without
// EMBASSY_DEV_KEYS.
func chainRoles(nodeAddr string) (gateway.ChainRoleReader, error) {
	registry := strings.TrimSpace(os.Getenv("EMBASSY_REGISTRY_ADDRESS"))
	rpcURL := strings.TrimSpace(os.Getenv("MONAD_RPC_URL"))
	if registry != "" && rpcURL != "" {
		reader, err := chainpkg.NewEmbassyNodeReader(rpcURL, registry)
		if err != nil {
			return nil, fmt.Errorf("chain roles: %w", err)
		}
		log.Printf("embassy: roles read from EmbassyRegistry %s at the finalized block", registry)
		return gateway.NewRegistryChainRoles(reader, 0), nil
	}
	owner := strings.TrimSpace(os.Getenv("EMBASSY_OWNER_WALLET"))
	officers := splitList(os.Getenv("EMBASSY_OFFICER_WALLETS"))
	if (owner != "" || len(officers) > 0) && !envTrue("EMBASSY_DEV_KEYS") {
		log.Print("embassy: WARNING roles come from EMBASSY_OWNER_WALLET / EMBASSY_OFFICER_WALLETS (dev only, ADR-K14) — set EMBASSY_REGISTRY_ADDRESS and MONAD_RPC_URL to read them from the chain")
	}
	mem := gateway.NewInMemoryChainProjection()
	if owner != "" {
		if err := mem.SetFinalizedOwner(nodeAddr, owner); err != nil {
			return nil, fmt.Errorf("EMBASSY_OWNER_WALLET: %w", err)
		}
	}
	for _, w := range officers {
		if err := mem.SetFinalizedOfficer(nodeAddr, w, true); err != nil {
			return nil, fmt.Errorf("EMBASSY_OFFICER_WALLETS %q: %w", w, err)
		}
	}
	return mem, nil
}
