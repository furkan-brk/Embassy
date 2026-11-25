package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/llm"
)

// Node dashboard API wiring (EPIC 3, F-GW-01..10). The gateway package holds
// the guards; this file connects them to the binary from the environment:
//
//	EMBASSY_NODE_ADDR         this node's wallet address (bound into the login
//	                          message and JWT; Plan §7)
//	EMBASSY_JWT_SECRET        HS256 key, at least 32 bytes. Empty: a random
//	                          per-process key (tokens do not survive a restart)
//	                          until KeyringVault (F-STO-05) holds it.
//	EMBASSY_OWNER_WALLET      owner wallet       } seeded into the in-memory
//	EMBASSY_OFFICER_WALLETS   comma-separated    } chain projection until the
//	                                               chain listener (F-CHN-01) lands
//	EMBASSY_OPERATOR_WALLETS  comma-separated local operators (Admin)
//	EMBASSY_AUDITOR_WALLETS   comma-separated read-only auditors
//	EMBASSY_DEV_KEYS          "true" enables the legacy ADMIN_WALLETS fallback (K-14)
//	EMBASSY_RATE_PER_SEC      edge per-IP token rate (default 20)
//	EMBASSY_RATE_BURST        edge per-IP burst (default 40)
//	EMBASSY_FCM_*             push sender, see shared/pkg/notify (F-GW-10)

const minJWTSecretBytes = 32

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
}

// reminderTick is how often the approval-pending reminder cadence is checked;
// the sender itself enforces the F-DLV-01 reminder interval.
const reminderTick = time.Minute

func newNodeAPI() (*nodeAPI, error) {
	limiter, err := rateLimiterFromEnv()
	if err != nil {
		return nil, err
	}
	audit := gateway.NewMemoryAuditRecorder()
	return &nodeAPI{
		audit:   audit,
		limiter: limiter,
		// A nil sender reads EMBASSY_FCM_* itself; with no key and no devices a
		// push is a no-op.
		push: gateway.NewApprovalPushNotifier(nil, audit),
	}, nil
}

// attachRunner connects the runner's report store to the dashboard ports and
// sends the content-free "approval pending" push whenever a report starts
// waiting (F-GW-10), plus periodic reminders while any are still pending.
func (n *nodeAPI) attachRunner(ctx context.Context, store embassy.Store, runner *embassy.Runner) {
	n.store = store
	n.runner = runner
	runner.OnReportPending = func(ctx context.Context, pending int) {
		if _, err := n.push.NotifyApprovalPending(ctx, "", pending); err != nil {
			log.Printf("embassy: approval push failed: %v", err)
		}
	}
	go func() {
		t := time.NewTicker(reminderTick)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				pending, err := store.ListReports(func(r embassy.Report) bool {
					return r.State == embassy.StateReportPendingApproval
				})
				if err != nil || len(pending) == 0 {
					continue
				}
				if _, _, err := n.push.MaybeSendReminder(ctx, len(pending)); err != nil {
					log.Printf("embassy: approval reminder failed: %v", err)
				}
			}
		}
	}()
}

// edgeConfig returns the EdgeReverseProxy config for one listener surface.
func (n *nodeAPI) edgeConfig(surface gateway.Surface) gateway.EdgeConfig {
	return gateway.EdgeConfig{
		Surface:      surface,
		MaxBodyBytes: maxRequestBody,
		RateLimiter:  n.limiter,
		Audit:        n.audit,
	}
}

// dashboardRouter builds the §6.1 router with real auth, RBAC, health, SSE and
// push. Subsystem ports stay contract-first mocks until their EPICs land
// (F-GW-04 Step 2).
func (n *nodeAPI) dashboardRouter(ctx context.Context, admin *embassy.AdminHandler, provider llm.Provider, rcfg embassy.Config) (*gateway.DashboardRouter, error) {
	nodeAddr := strings.TrimSpace(os.Getenv("EMBASSY_NODE_ADDR"))

	secret, err := jwtSecretFromEnv()
	if err != nil {
		return nil, err
	}

	chain, err := chainRoles(nodeAddr)
	if err != nil {
		return nil, err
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
		NodeAddr:     nodeAddr,
		JWTSecret:    secret,
		RoleResolver: resolver.AuthRoleResolver(),
		Audit:        n.audit,
	})

	health := gateway.NewHealthMonitor(gateway.HealthMonitorConfig{
		Probes: nodeHealthProbes(provider, rcfg),
		Audit:  n.audit,
	})
	health.Start(ctx)

	events := gateway.NewSSEEventBroker(gateway.SSEBrokerConfig{
		Source:   n.audit,
		Resolver: resolver,
	})

	var adminFacade http.Handler
	if admin != nil {
		adminFacade = gateway.NewAdminMCPFacade(admin, nil, n.audit, admin.IsProductionMode())
	}

	return gateway.NewDashboardRouter(gateway.RouterConfig{
		Auth:     auth,
		Resolver: resolver,
		// Execution, Approval (read side), Delivery (outbox) and Audit query
		// are real when the runner is on; the rest stay mocks (F-GW-04).
		Ports: gateway.NewEmbassyPorts(gateway.EmbassyPortsConfig{
			Store:    n.store,
			Runner:   n.runner,
			Audit:    n.audit,
			MCPAdmin: n.tools,
		}),
		Audit:           n.audit,
		HealthMonitor:   health,
		EventsHandler:   events,
		PushNotifier:    n.push,
		AdminMCPHandler: adminFacade,
	}), nil
}

// nodeHealthProbes reports the subsystems this binary actually has. Components
// that do not exist on the node yet (DB, chain RPC, peers, chain worker,
// listener) report "disabled" instead of a misleading "ok".
func nodeHealthProbes(provider llm.Provider, rcfg embassy.Config) gateway.HealthProbes {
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
	if base := localLLMBaseURL(provider, rcfg); base != "" {
		client := &http.Client{Timeout: 3 * time.Second}
		probes.LLM = func(ctx context.Context) gateway.HealthStatus {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
			if err != nil {
				return gateway.HealthStatusDown
			}
			resp, err := client.Do(req)
			if err != nil {
				return gateway.HealthStatusDown
			}
			resp.Body.Close()
			if resp.StatusCode >= 500 {
				return gateway.HealthStatusDegraded
			}
			return gateway.HealthStatusOK
		}
	}
	return probes
}

// localLLMBaseURL returns the OpenAI-compatible endpoint the provider talks to,
// mirroring llm.FromNodeEnv's defaults; empty for cloud and stub providers.
func localLLMBaseURL(provider llm.Provider, rcfg embassy.Config) string {
	if provider.Name() != "openai-compat" {
		return ""
	}
	if rcfg.LLMBaseURL != "" {
		return strings.TrimRight(rcfg.LLMBaseURL, "/")
	}
	switch strings.ToLower(rcfg.LLMProvider) {
	case "foundry", "foundry-local", "foundry_local":
		return llm.DefaultFoundryBaseURL
	}
	return llm.DefaultOllamaBaseURL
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
	log.Printf("embassy: EMBASSY_JWT_SECRET is empty — using a random per-process key; dashboard sessions end on restart")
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
