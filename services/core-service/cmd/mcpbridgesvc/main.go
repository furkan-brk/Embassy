package main

import (
	"log"

	"github.com/agentstore/backend/pkg/cache"
	"github.com/agentstore/backend/pkg/chain"
	"github.com/agentstore/backend/pkg/claude"
	"github.com/agentstore/backend/pkg/config"
	"github.com/agentstore/backend/pkg/database"
	"github.com/agentstore/backend/services/mcpbridge"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	// Async DB connect — HTTP server starts immediately so healthcheck passes.
	go func() {
		database.ConnectWithRetry(cfg.PostgresDSN)
		mcpbridge.Migrate()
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
	hub := mcpbridge.NewConnectorHub()
	exec.SetTunnel(hub)
	svc.StartHealthChecker(exec)

	isAdmin := cfg.IsAdminWallet
	handler := mcpbridge.NewHandler(svc, exec,
		mcpbridge.NewClaudeInference(claude.NewClient(cfg.ClaudeAPIKey)), isAdmin)
	mcpHandler := mcpbridge.NewMCPHandler(svc, exec, isAdmin)
	connHandler := mcpbridge.NewConnectorHandler(hub)
	router := mcpbridge.SetupRouter(handler, mcpHandler, connHandler, isAdmin)

	port := cfg.Port
	log.Printf("MCP Bridge Service starting on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("MCP Bridge Service error: %v", err)
	}
}
