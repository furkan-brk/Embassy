package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/agenttale/embassy-service/embassy"
	"github.com/agenttale/mcpbase-service/mcpbase"
	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/cachex"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/modelusage"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/platformdb"
	"github.com/agenttale/shared/pkg/rbac"
	"github.com/agenttale/shared/pkg/redisx"
	"github.com/agenttale/shared/pkg/safego"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	elog.Setup("embassysvc") // JSON logs with redaction (F-FND-04)
	_ = godotenv.Load()
	cfg := config.Load()
	cfg.WarnStrayChainKey("embassysvc")
	// Needed by the agent-ownership lookup below: agent-service's /internal
	// routes are gated on this shared token (parity with the other svc mains).
	httputil.InternalToken = cfg.InternalServiceToken
	middleware.ConfigureRedis(cfg.RedisRateLimitURL)

	// Async DB connect — HTTP server starts immediately so healthcheck passes.
	// schemaReady gates the McpBase → toolset backfill below.
	schemaReady := make(chan struct{})
	safego.Go("embassysvc-migrate", func() {
		database.ConnectWithRetry(cfg.PostgresDSN)
		if platformdb.AutoMigrateEnabled() {
			embassy.Migrate()
			mcpbase.Migrate()
		} else {
			log.Println("embassysvc: SKIP_AUTOMIGRATE set, schema is owned by the migrate job")
		}
		close(schemaReady)
	})

	// Platform-wide admin AI provider config (v3.80) — slots "mcpbridge.infer"
	// and "mcpbase.case" below. nil db defers to database.DB once the async
	// connect above finishes.

	cacheStore := cache.NewStore()
	svc := embassy.NewService(cacheStore, cfg.ToolsetEncryptionKey, cfg.AllowedToolCIDRs)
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
		log.Printf("[chaintq] chain writes unavailable in embassy: %v", err)
	} else {
		chainWriter = cw
	}

	// Spend gate: on-chain when the credits contract is configured and the chain
	// worker is reachable, local DB ledger otherwise (air-gap installs).
	var spendWriter embassy.SpendWriter
	if chainWriter != nil {
		spendWriter = chainWriter
	}
	gate := embassy.NewSpendGate(cfg, spendWriter, func(c *chain.CreditsClient, err error) {
		if err != nil {
			log.Printf("[embassy] on-chain spend gate unavailable (%v) — using local ledger", err)
		} else {
			log.Printf("[embassy] on-chain spend gate enabled (contract=%s)", cfg.CreditsContract)
		}
	})
	// v3.67: per-agent toolset grants verify agent ownership through
	// agent-service's GET /internal/agents/:id/owner (shared internal token).
	svc.SetAgentOwnerLookup(embassy.NewHTTPAgentOwnerLookup(cfg.AgentServiceURL))
	// stdio_mcp toolsets (v3.86): the server process runs in cmd/stdiorunner,
	// never in this binary. Unset STDIO_RUNNER_URL leaves the runner nil, and
	// stdio toolsets then report that clearly rather than half-working.
	if r := embassy.NewHTTPStdioRunner(cfg.StdioRunnerURL); r != nil {
		svc.SetStdioRunner(r)
		log.Printf("[embassy] stdio MCP runner enabled (%s)", cfg.StdioRunnerURL)
	}

	exec := embassy.NewExecutor(svc, gate)
	// E8: KindLore toolset dispatch, same HTTP-bridge treatment as the agent
	// owner lookup above. Before this existed, a KindLore toolset always
	// returned "lore bridge not available on this deployment" outside the
	// monolith.
	exec.SetLoreBridge(embassy.NewHTTPLoreBridge(cfg.LoreServiceURL))
	// E9 #A1: Kind "embassy_peer" toolsets submit federation jobs through the
	// opt-in embassyjobs worker's internal API. Without that component the
	// rows simply do not exist and nothing here is reachable.
	if cfg.EmbassyJobsServiceURL != "" {
		exec.SetPeerCaller(embassy.NewHTTPPeerCaller(cfg.EmbassyJobsServiceURL))
	}
	svc.StartHealthChecker(exec)

	// Admins: ADMIN_WALLETS + granted roles (shared/pkg/rbac).
	roles := rbac.New(func() *gorm.DB { return database.DB }, cfg.AdminWallets)
	isAdmin := roles.IsAdmin
	handler := embassy.NewHandler(svc, exec, localSchemaInference{}, isAdmin)
	mcpHandler := embassy.NewMCPHandler(svc, exec, isAdmin)

	// Case execution and schema inference stay on the Embassy node's local model.
	mcpBaseSvc := mcpbase.NewService(nil, localCaseModel{}, cfg.ToolsetEncryptionKey)
	mcpBaseSvc.SetIntrospector(mcpbase.NewIntrospector(netguard.New(cfg.AllowedToolCIDRs)))
	// E9 #13: McpBase rows are mirrored as Kind=="embassy" toolsets. Both
	// services live in this binary, so the sync is in-process (same as the
	// monolith); mcpbase.NewHTTPToolSetSync is the adapter for a deployment
	// that hosts mcpbase without embassy-service.
	mcpBaseSvc.SetToolSetSync(svc)
	safego.Go("mcpbase-toolset-backfill", func() {
		<-schemaReady
		mcpBaseSvc.BackfillToolSets(context.Background())
	})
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
	router := embassy.SetupRouterWithExtra(handler, mcpHandler, isAdmin,
		func(v1 *gin.RouterGroup, authMW gin.HandlerFunc) {
			mcpbase.RegisterRoutes(v1, mcpBaseHandler, authMW)
		})
	// /internal/* is never routed by core-service or APISIX; the shared
	// service token is defence in depth.
	internal := router.Group("/internal", middleware.InternalServiceAuth(cfg.InternalServiceToken))
	embassy.RegisterInternalRoutes(internal, handler)

	port := cfg.Port
	log.Printf("MCP Bridge Service starting on :%s", port)
	if err := httpserver.Run(httpserver.New(":"+port, elog.HTTP(router))); err != nil {
		log.Fatalf("MCP Bridge Service error: %v", err)
	}
}

func completeEmbassyLocal(ctx context.Context, purpose, system, prompt string) (string, error) {
	workspace := strings.TrimSpace(os.Getenv("PLATFORM_NODE_ID"))
	if workspace == "" {
		workspace = "embassy-node"
	}
	request := aiconfig.ModelRequest{
		Caller: "service:embassy", Workspace: workspace, Product: "embassy", Purpose: purpose,
		DataClass: aiconfig.ModelDataLocal, Capability: aiconfig.CapabilityChat,
	}
	registration, local, _, err := aiconfig.OpenLocalModel(request)
	if err != nil {
		return "", err
	}
	return modelusage.CompleteLocal(ctx, database.DB, request, registration, local, system, prompt)
}

type localSchemaInference struct{}

func (localSchemaInference) Complete(ctx context.Context, system, prompt string) (string, error) {
	return completeEmbassyLocal(ctx, "schema-inference", system, prompt)
}

type localCaseModel struct{}

func (localCaseModel) Complete(ctx context.Context, prompt string) (string, error) {
	return completeEmbassyLocal(ctx, "case", "Return only valid JSON.", prompt)
}
