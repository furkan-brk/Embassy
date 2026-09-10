package main

import (
	"context"
	"log"

	"github.com/agenttale/aipipeline-service/aipipeline"
	"github.com/agenttale/mcpbase-service/mcpbase"
	"github.com/agenttale/mcpbridge-service/mcpbridge"
	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/cachex"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/claude"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/httpserver"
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
	middleware.ConfigureRedis(cfg.RedisRateLimitURL)

	// Async DB connect — HTTP server starts immediately so healthcheck passes.
	safego.Go("mcpbridgesvc-migrate", func() {
		database.ConnectWithRetry(cfg.PostgresDSN)
		mcpbridge.Migrate()
		mcpbase.Migrate()
	})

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

	// Spend gate: on-chain when the credits contract + minter key are
	// configured, local DB ledger otherwise (air-gap installs).
	gate := mcpbridge.NewSpendGate(cfg, func(c *chain.CreditsClient, err error) {
		if err != nil {
			log.Printf("[mcpbridge] on-chain spend gate unavailable (%v) — using local ledger", err)
		} else {
			log.Printf("[mcpbridge] on-chain spend gate enabled (contract=%s)", cfg.CreditsContract)
		}
	})
	exec := mcpbridge.NewExecutor(svc, gate)
	svc.StartHealthChecker(exec)

	isAdmin := cfg.IsAdminWallet
	handler := mcpbridge.NewHandler(svc, exec,
		mcpbridge.NewClaudeInference(claude.NewClient(cfg.ClaudeAPIKey)), isAdmin)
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

	mcpBaseSvc := mcpbase.NewService(nil, mcpBaseAIClient, cfg.ToolsetEncryptionKey)
	mcpBaseSvc.SetIntrospector(mcpbase.NewIntrospector(netguard.New(cfg.AllowedToolCIDRs)))
	if addr := cfg.CaseBridgeConsensusAddress; addr != "" {
		cc, err := chain.NewCaseBridgeClient(cfg.MonadRPCURL, addr, cfg.RegistryPrivateKey, cfg.MonadChainID)
		if err != nil {
			log.Printf("[mcpbase] on-chain attest init failed: %v — attestation disabled", err)
		} else {
			mcpBaseSvc.SetOnchain(cc)
			log.Printf("[mcpbase] on-chain attestation enabled (contract=%s)", addr)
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
