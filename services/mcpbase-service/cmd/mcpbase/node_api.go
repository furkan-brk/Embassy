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
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/notify"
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
}

func newNodeAPI() (*nodeAPI, error) {
	limiter, err := rateLimiterFromEnv()
	if err != nil {
		return nil, err
	}
	return &nodeAPI{audit: gateway.NewMemoryAuditRecorder(), limiter: limiter}, nil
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

	chain := gateway.NewInMemoryChainProjection()
	if owner := strings.TrimSpace(os.Getenv("EMBASSY_OWNER_WALLET")); owner != "" {
		if err := chain.SetFinalizedOwner(nodeAddr, owner); err != nil {
			return nil, fmt.Errorf("EMBASSY_OWNER_WALLET: %w", err)
		}
	}
	for _, w := range splitList(os.Getenv("EMBASSY_OFFICER_WALLETS")) {
		if err := chain.SetFinalizedOfficer(nodeAddr, w, true); err != nil {
			return nil, fmt.Errorf("EMBASSY_OFFICER_WALLETS %q: %w", w, err)
		}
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

	var sender *notify.FCMSender
	if fcm := notify.LoadFCMSenderConfigFromEnv(); fcm.ServerKey != "" || fcm.WebPushFallbackURL != "" {
		sender = notify.NewFCMSender(fcm)
	}
	push := gateway.NewApprovalPushNotifier(sender, n.audit)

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
		Auth:            auth,
		Resolver:        resolver,
		Audit:           n.audit,
		HealthMonitor:   health,
		EventsHandler:   events,
		PushNotifier:    push,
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
