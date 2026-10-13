package main

import (
	"context"
	"log"

	"github.com/agenttale/aipipeline-service/aipipeline"
	"github.com/agenttale/mcpbase-service/mcpbase"
	"github.com/agenttale/mcpbridge-service/mcpbridge"
	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/cachex"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/claude"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/redisx"
	"github.com/agenttale/shared/pkg/safego"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	cfg.WarnStrayChainKey("mcpbridgesvc")
	// Needed by the agent-ownership lookup below: agent-service's /internal
	// routes are gated on this shared token (parity with the other svc mains).
	httputil.InternalToken = cfg.InternalServiceToken
	middleware.ConfigureRedis(cfg.RedisRateLimitURL)

	// Async DB connect — HTTP server starts immediately so healthcheck passes.
	safego.Go("mcpbridgesvc-migrate", func() {
		database.ConnectWithRetry(cfg.PostgresDSN)
		mcpbridge.Migrate()
		mcpbase.Migrate()
	})

	// Platform-wide admin AI provider config (v3.80) — slots "mcpbridge.infer"
	// and "mcpbase.case" below. nil db defers to database.DB once the async
	// connect above finishes.
	aiRes := aiconfig.NewResolver(nil, cfg.ToolsetEncryptionKey)

	cacheStore := cache.NewStore()
	svc := mcpbridge.NewService(cacheStore, cfg.ToolsetEncryptionKey, cfg.AllowedToolCIDRs)
	if redisClient, redisErr := redisx.NewClient(cfg.RedisURL, &cfg.RedisCacheDB); redisErr != nil {
		log.Printf("[cachex] Redis config invalid, continuing MCP Bridge L1-only: %v", redisErr)
	} else if redisClient != nil {
		bridgeCache := cachex.NewWithRedisClient(cacheStore, redisClient)
		svc.SetCacheX(bridgeCache)
		_ = bridgeCache.StartSubscriber(context.Background())
		log.Printf("[cachex] MCP Bridge L2 enabled (Redis DB %d)", cfg.RedisCacheDB)
	}

	// Every on-chain WRITE goes to the chain worker over Temporal (E9 #8): this
	// process holds no wallet key. Without Temporal there are no chain writes.
	var chainWriter *chaintq.Client
	if cw, err := chaintq.Dial(cfg); err != nil {
		log.Printf("[chaintq] chain writes unavailable in mcpbridge: %v", err)
	} else {
		chainWriter = cw
	}

	// Spend gate: on-chain when the credits contract is configured and the chain
	// worker is reachable, local DB ledger otherwise (air-gap installs).
	var spendWriter mcpbridge.SpendWriter
	if chainWriter != nil {
		spendWriter = chainWriter
	}
	gate := mcpbridge.NewSpendGate(cfg, spendWriter, func(c *chain.CreditsClient, err error) {
		if err != nil {
			log.Printf("[mcpbridge] on-chain spend gate unavailable (%v) — using local ledger", err)
		} else {
			log.Printf("[mcpbridge] on-chain spend gate enabled (contract=%s)", cfg.CreditsContract)
		}
	})
	// v3.67: per-agent toolset grants verify agent ownership through
	// agent-service's GET /internal/agents/:id/owner (shared internal token).
	svc.SetAgentOwnerLookup(mcpbridge.NewHTTPAgentOwnerLookup(cfg.AgentServiceURL))
	// stdio_mcp toolsets (v3.86): the server process runs in cmd/stdiorunner,
	// never in this binary. Unset STDIO_RUNNER_URL leaves the runner nil, and
	// stdio toolsets then report that clearly rather than half-working.
	if r := mcpbridge.NewHTTPStdioRunner(cfg.StdioRunnerURL); r != nil {
		svc.SetStdioRunner(r)
		log.Printf("[mcpbridge] stdio MCP runner enabled (%s)", cfg.StdioRunnerURL)
	}

	exec := mcpbridge.NewExecutor(svc, gate)
	// E8: KindLore toolset dispatch, same HTTP-bridge treatment as the agent
	// owner lookup above. Before this existed, a KindLore toolset always
	// returned "lore bridge not available on this deployment" outside the
	// monolith.
	exec.SetLoreBridge(mcpbridge.NewHTTPLoreBridge(cfg.LoreServiceURL))
	svc.StartHealthChecker(exec)

	isAdmin := cfg.IsAdminWallet
	handler := mcpbridge.NewHandler(svc, exec,
		mcpbridge.ResolvedInference(aiRes, mcpbridge.NewClaudeInference(claude.NewClient(cfg.ClaudeAPIKey))), isAdmin)
	mcpHandler := mcpbridge.NewMCPHandler(svc, exec, isAdmin)

	// MCP Base "elçilik" (v3.29): registered on-prem MCP servers + N-way case runs.
	geminiSvc := aipipeline.NewGeminiService(cfg.GeminiAPIKey, cfg.GoogleCloudProject, cfg.GoogleCloudLocation)
	var mcpBaseAIClient mcpbase.ClaudeClient
	if cfg.GoogleCloudProject != "" || cfg.GeminiAPIKey != "" {
		mcpBaseAIClient = &geminiAdapter{g: geminiSvc}
		log.Printf("[mcpbase] using Gemini/Vertex AI for case execution")
	} else {
		mcpBaseAIClient = mcpbase.NewClaudeAdapter(claude.NewClient(cfg.ClaudeAPIKey))
		log.Printf("[mcpbase] using Claude for case execution")
	}

	mcpBaseSvc := mcpbase.NewService(nil, mcpbase.ResolvedClaudeClient(aiRes, mcpBaseAIClient), cfg.ToolsetEncryptionKey)
	mcpBaseSvc.SetIntrospector(mcpbase.NewIntrospector(netguard.New(cfg.AllowedToolCIDRs)))
	// E8: inject the agent's Lore context into embassy assignments at sync and
	// capture returned reports as L0 memory. Off when LORE_SERVICE_URL is unset.
	if cfg.LoreServiceURL != "" {
		loreClient := mcpbase.NewHTTPLoreClient(cfg.LoreServiceURL)
		mcpBaseSvc.SetLoreContext(loreClient)
		mcpBaseSvc.SetMemorySink(loreClient)
		// Full report as a Lore document. Needs the agent's CREATOR wallet,
		// which the embassy caller wallet is not when the assignment runs a
		// purchased agent — resolve it over agent-service's internal route.
		mcpBaseSvc.SetDocumentSink(loreClient)
		mcpBaseSvc.SetAgentOwnerLookup(mcpbase.NewHTTPAgentOwnerLookup(cfg.AgentServiceURL))
	}
	if addr := cfg.CaseBridgeConsensusAddress; addr != "" {
		if chainWriter == nil {
			log.Printf("[mcpbase] on-chain attestation disabled — chain writes unavailable (needs USE_TEMPORAL=true + chainworker)")
		} else {
			mcpBaseSvc.SetOnchain(chainWriter)
			log.Printf("[mcpbase] on-chain attestation enabled via chain-tq (contract=%s)", addr)
		}
	}
	mcpBaseHandler := mcpbase.NewHandler(mcpBaseSvc)
	router := mcpbridge.SetupRouterWithExtra(handler, mcpHandler, isAdmin,
		func(v1 *gin.RouterGroup, authMW gin.HandlerFunc) {
			mcpbase.RegisterRoutes(v1, mcpBaseHandler, authMW)
		})

	port := cfg.Port
	log.Printf("MCP Bridge Service starting on :%s", port)
	if err := httpserver.New(":"+port, router).ListenAndServe(); err != nil {
		log.Fatalf("MCP Bridge Service error: %v", err)
	}
}

type geminiAdapter struct {
	g *aipipeline.GeminiService
}

func (a *geminiAdapter) Complete(ctx context.Context, prompt string) (string, error) {
	return a.g.Chat("Sen verilen girdileri analiz eden ve sadece geçerli JSON döndüren bir asistansın.", prompt)
}
