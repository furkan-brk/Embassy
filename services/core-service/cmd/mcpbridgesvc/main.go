package main

import (
	"context"
	"log"

	"github.com/agenttale/backend/pkg/cache"
	"github.com/agenttale/backend/pkg/chain"
	"github.com/agenttale/backend/pkg/claude"
	"github.com/agenttale/backend/pkg/config"
	"github.com/agenttale/backend/pkg/database"
	"github.com/agenttale/backend/pkg/netguard"
	"github.com/agenttale/backend/services/aipipeline"
	"github.com/agenttale/backend/services/mcpbase"
	"github.com/agenttale/backend/services/mcpbridge"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	// Async DB connect — HTTP server starts immediately so healthcheck passes.
	go func() {
		database.ConnectWithRetry(cfg.PostgresDSN)
		mcpbridge.Migrate()
		mcpbase.Migrate()
	}()

	cacheStore := cache.NewStore()
	svc := mcpbridge.NewService(cacheStore, cfg.ToolsetEncryptionKey, cfg.AllowedToolCIDRs)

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
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("MCP Bridge Service error: %v", err)
	}
}

type geminiAdapter struct {
	g *aipipeline.GeminiService
}

func (a *geminiAdapter) Complete(ctx context.Context, prompt string) (string, error) {
	return a.g.Chat("Sen verilen girdileri analiz eden ve sadece geçerli JSON döndüren bir asistansın.", prompt)
}
