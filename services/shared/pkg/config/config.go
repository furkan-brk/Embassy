// Package config reads the settings shared by all services from the
// environment.
package config

import (
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Config holds all shared configuration for microservices.
type Config struct {
	Port           string
	PostgresDSN    string
	JWTSecret      string
	GoogleClientID string // OAuth 2.0 Web client ID — audience for /auth/google ID token verification
	GeminiAPIKey   string
	ClaudeAPIKey   string
	AllowedOrigins string
	// PublicBaseURL is the externally visible origin of the API edge (APISIX),
	// e.g. https://agenttale.com.tr. The MCP OAuth surface derives its issuer
	// and the /mcp/agenttale resource identifier from it, so it must be the
	// exact URL clients like Claude Code are configured with.
	PublicBaseURL string
	// WebBaseURL is the origin serving the Flutter SPA, where the OAuth consent
	// screen (/oauth/consent) lives. Same-origin deployments (on-prem nginx)
	// set it equal to PUBLIC_BASE_URL.
	WebBaseURL string
	// EdgeHandlesCORS: when an edge gateway (APISIX) in front already applies
	// the `cors` plugin, the in-process CORSMiddleware would double the
	// Access-Control-Allow-Origin header and browsers reject the response.
	// Set EDGE_HANDLES_CORS=true for APISIX-fronted deployments. Default false
	// keeps Railway / Dokploy-Traefik (no APISIX) working unchanged.
	EdgeHandlesCORS bool
	MonadRPCURL     string
	CreditsContract string
	TreasuryWallet  string

	// InternalServiceToken authenticates server-to-server calls to /internal/*
	// routes (see shared/pkg/middleware.InternalServiceAuth). Those routes have
	// no JWT/API-key auth of their own — they rely on network isolation
	// (microservice ports are never meant to be reachable from outside the
	// private network) plus this shared secret as defense in depth. Every
	// service that owns an /internal group AND every inter-service HTTP client
	// (shared/pkg/httputil.InternalToken) reads the same env var, so they stay
	// in sync automatically without manual coordination — same idiom as
	// JWTSecret.
	InternalServiceToken string

	// RedisURL enables distributed rate limiting (shared/pkg/middleware.
	// ConfigureRedis) so limits are enforced across replicas instead of each
	// process counting in isolation. Empty disables it — every RateLimiter
	// falls back to its in-process counter, same "empty config disables the
	// feature" contract as MinioEndpoint/OpenSearchURL below.
	RedisURL string
	// RedisRateLimitURL optionally separates rate-limit counters from cache
	// memory/eviction pressure. Empty falls back to RedisURL for local/dev.
	RedisRateLimitURL string
	// RedisCacheDB reserves a separate logical Redis DB for the future L2 cache.
	// Rate limiting keeps using the DB selected by RedisURL (normally db 0), so
	// this setting does not change existing rate-limit behavior.
	RedisCacheDB int

	// isProduction is computed once by Load and exposed via IsProduction() —
	// the single source of truth for "am I running in production", replacing
	// ad-hoc os.Getenv("RAILWAY_ENVIRONMENT") checks scattered across handlers.
	isProduction bool

	// On-chain provenance (AgentRegistry) — sigil hashes are anchored on the
	// Monad testnet when both the contract address and registrar key are set.
	// RegistryPrivateKey is parsed once at wiring time and MUST never be logged.
	RegistryContract   string
	RegistryPrivateKey string
	MonadChainID       int64

	// CaseBridgeConsensus — on-chain dual-signature consensus for case agreements.
	// When CaseBridgeConsensusAddress is set, the service registers and relays
	// signatures to the Monad contract. RegistryPrivateKey is reused as the
	// registrar key (same deployer account).
	CaseBridgeConsensusAddress string

	// Embassy federation contracts (docs/mimari/rfc/zincir-federasyonu.md §3). The
	// chain.EmbassyRegistryClient / chain.EmbassyJobsClient sign with
	// RegistryPrivateKey through the shared process-wide signer. Empty = the
	// client is not constructed (no consumer is wired yet).
	EmbassyRegistryAddress string
	EmbassyJobsAddress     string
	// EmbassyAgreementsAddress is EmbassyAgreements v1 (F-CHN-09). Empty = no
	// agreement writes and no agreement/role projection listener.
	EmbassyAgreementsAddress string
	// EmbassyListenerStartBlock seeds the chain log listener on its first run
	// (set to the EmbassyJobs deploy block so it does not scan from genesis).
	EmbassyListenerStartBlock int
	// Embassy payload store + encryption (ADR §6, E9 #16, shared/pkg/
	// embassyblob + embassycrypto). Durations take Go syntax ("168h").
	EmbassyBlobBucket   string        // EMBASSY_BLOB_BUCKET — keep versioning OFF (ADR §10)
	EmbassyBlobTTL      time.Duration // EMBASSY_BLOB_TTL — sent blobs, after the job's terminal state (7d)
	EmbassyInboundTTL   time.Duration // EMBASSY_INBOUND_TTL — decrypted inbound input (7d)
	EmbassyKeyGrace     time.Duration // EMBASSY_KEY_GRACE — old X25519 key after a normal rotation (24h, + BlobTTL)
	EmbassyMaxBlobBytes int           // EMBASSY_MAX_BLOB_BYTES (8 MiB)
	// EmbassyKeyEncryptionKey seals the X25519 private keys at rest. It must
	// come from env/secret, never from the database (ADR §6.3).
	EmbassyKeyEncryptionKey string
	// Embassy cross-node jobs worker (E9 #17, embassy-service/cmd/embassyjobs).
	EmbassyNodeAddress     string        // EMBASSY_NODE_ADDRESS — this node's wallet ADDRESS (public; the key stays in chainworker)
	EmbassyJobsQueue       string        // TEMPORAL_EMBASSY_JOBS_TQ (embassy-jobs-tq)
	EmbassyJobsPort        string        // EMBASSY_JOBS_PORT — internal jobs API (trusts X-Wallet-Address; never publish) (8097)
	EmbassyBlobPort        string        // EMBASSY_BLOB_PORT — the public, signed /v1/blobs endpoint only (8098)
	EmbassyBlobDir         string        // EMBASSY_BLOB_DIR — disk fallback when MINIO_ENDPOINT is empty
	EmbassyJobOpenTimeout  time.Duration // EMBASSY_JOB_OPEN_TIMEOUT — sender cancels a still-Open job after this (1h)
	EmbassyJobTimeout      time.Duration // EMBASSY_JOB_TIMEOUT — sender gives up locally (expired) after this (24h)
	EmbassyApprovalTimeout time.Duration // EMBASSY_APPROVAL_TIMEOUT — receiver rejects an unapproved job after this (24h)
	// Embassy inbound abuse limits (E9 #19, ADR §8). Breaching any → reject(2) before any blob fetch.
	EmbassyLinkRPM             int    // EMBASSY_LINK_RPM — JobCreated per peer per sliding minute (30)
	EmbassyMaxOpenPerPeer      int    // EMBASSY_MAX_OPEN_PER_PEER — admitted, unfinished inbound jobs per peer (8)
	EmbassyMaxOpenInbound      int    // EMBASSY_MAX_OPEN_INBOUND — admitted, unfinished inbound jobs, all peers (64)
	EmbassyPeerBytesPerHour    int64  // EMBASSY_PEER_BYTES_PER_HOUR — admitted payload bytes per peer per hour (256 MiB)
	EmbassyJobsMaxActivities   int    // EMBASSY_JOBS_MAX_ACTIVITIES — embassy-jobs-tq concurrent activities (16)
	EmbassyJobsMaxWorkflowTask int    // EMBASSY_JOBS_MAX_WORKFLOW_TASKS — embassy-jobs-tq concurrent workflow tasks (16)
	EmbassyBlobGuard           string // EMBASSY_BLOB_GUARD — blob endpoint replay guard + rate limit backend: memory|db|redis (memory)
	EmbassyBlobRPM             int    // EMBASSY_BLOB_RPM — signed blob fetches per wallet per minute (120)
	// Node registration + gas UX (E9 #20, embassyjobs GET/POST /embassy/node).
	EmbassyGasLowWei        string        // EMBASSY_GAS_LOW_WEI — balance below this = "low" (empty = derived from gas price × gas limits)
	EmbassyGasCriticalWei   string        // EMBASSY_GAS_CRITICAL_WEI — balance below this = "critical" (empty = derived)
	EmbassyKeyCheckInterval time.Duration // EMBASSY_KEY_CHECK_INTERVAL — on-chain vs local X25519 key alarm (10m; 0 = off)

	// Circle Developer-Controlled Wallets — auto-provisioned identity wallet
	// for Google-only accounts, created on Monad testnet (Circle supports
	// MONAD-TESTNET as a first-class chain). Address/identity only for now —
	// not wired into the existing DB-tracked credit economy or treasury flow.
	// Empty CircleAPIKey disables the feature entirely (best-effort, checked
	// at wiring time).
	CircleAPIKey       string
	CircleEntitySecret string // 32-byte hex, parsed once at client construction, never logged
	CircleWalletSetID  string // created once via Circle console/API, reused for every wallet
	CircleBlockchain   string // Circle chain identifier the wallet lives on (default "MONAD-TESTNET")

	// Agent Sigil image pipeline
	ImageValidate      bool   // run Gemini Vision policy validation loop
	ImageMaxAttempts   int    // max generate+validate attempts per image
	SigilPolicyVersion string // active sigil policy version (e.g. "sigil-v1")
	// ImageEngineURL is image-engine's online mode (E9 #22/#23). Empty = the
	// in-process Gemini/Imagen generator renders Sigils as before.
	ImageEngineURL   string
	ImageEngineToken string // bearer for IMAGE_ENGINE_ONLINE_TOKEN, optional
	// ImageEngineFallback: when image-engine is unreachable / 5xx, render with
	// the in-process generator instead of failing the attempt (default true).
	ImageEngineFallback bool
	// ImagePendingTimeoutMin bounds how long a row may sit at
	// image_status='pending' before the reaper calls it failed. Guards the
	// cases where the generator never reports back at all — a dead Temporal
	// worker, a lost enqueue — which otherwise strand the agent forever.
	ImagePendingTimeoutMin int

	// LoreRetentionIntervalMin is how often the Lore memory retention sweeper
	// runs (RFC §2.5 — caps Kind=="memory" Lores at Lore.MemoryMaxChunks L1
	// atoms per session). 0 disables the sweeper entirely.
	LoreRetentionIntervalMin int

	// EmbassyWalletOrigins lists the panel origins that may use Google sign-in
	// and signing for Embassy (EMBASSY_WALLET_ORIGINS, comma list, exact).
	// Empty turns the feature off.
	EmbassyWalletOrigins string

	// Vertex AI — when GoogleCloudProject is set, Gemini/Imagen calls go through
	// Vertex AI (OAuth2 ADC bearer) instead of the Generative Language API key.
	GoogleCloudProject  string
	GoogleCloudLocation string

	// Temporal — durable AI orchestration (workflows + worker).
	TemporalHostPort      string // Temporal frontend gRPC address
	TemporalNamespace     string // Temporal namespace
	TemporalPlatformQueue string // platform-tq: workflows + fast DB/index activities
	TemporalAIHeavyQueue  string // ai-heavy-tq: LLM/image activities (rate-limited)
	TemporalLegacyQueue   string // pre-split single queue, drained by a legacy worker (empty = off)
	TemporalChainQueue    string // chain-tq: every on-chain write; its one worker owns the wallet key
	// AIHeavyActivitiesPerMinute caps ai-heavy-tq activity starts (0 = unlimited);
	// defaults to IMAGEN_RPM so the scarcest provider quota sets the pace.
	AIHeavyActivitiesPerMinute int
	UseTemporal                bool // route AI orchestration through Temporal (rollout flag)

	// MCP Bridge — discovered HTTP APIs surfaced as MCP toolsets.
	// AdminWallets gate toolset management when no role concept exists (the
	// platform is otherwise wallet-ownership only). ToolsetEncryptionKey is the
	// master key for AES-GCM credential storage (pkg/crypto). AllowedToolCIDRs
	// is the SSRF allowlist for outbound tool calls (empty = deny private ranges
	// only, public allowed).
	AdminWallets         []string
	ToolsetEncryptionKey string
	// SigilAutoGenerate makes a Sigil image for every new agent. Set
	// SIGIL_AUTO_GENERATE=false where the web app is built with FORGE=true.
	SigilAutoGenerate bool
	// DiscoverHiddenWallets keeps test/probe accounts' agents out of the
	// public Discover listing (DISCOVER_HIDDEN_WALLETS, comma separated,
	// lower-cased). A creator's own listing (?creator_wallet=) still shows them.
	DiscoverHiddenWallets []string
	AllowedToolCIDRs      []string

	// Inter-service URLs
	AuthServiceURL       string
	AgentServiceURL      string
	AIPipelineServiceURL string
	GuildServiceURL      string
	WorkspaceServiceURL  string
	EmbassyServiceURL    string
	AssistantServiceURL  string
	LoreServiceURL       string
	// EmbassyJobsServiceURL is the internal jobs API of the opt-in embassyjobs
	// component (:8097). core-service proxies /api/v1/embassy/{jobs,links,
	// policies,audit,node} there (E9 #20). Microservice mode only.
	EmbassyJobsServiceURL string
	// FinterServiceURL is the opt-in Finter Tail service (:8090). Empty by
	// default: core-service then answers /api/v1/finter/* with 503
	// FINTER_NOT_ENABLED. The render tool sets it only for profiles that include
	// the fintersvc component.
	FinterServiceURL string
	// StdioRunnerURL points at cmd/stdiorunner, the isolated binary that runs
	// stdio MCP servers as sandboxed containers. Empty disables stdio_mcp
	// toolsets entirely (every other kind is unaffected) — which is the right
	// default for deployments that do not want to hand any component a Docker
	// socket.
	StdioRunnerURL string
	// ForeignRunnerURL points at cmd/foreignrunner, the isolated binary that
	// runs user Python for Legend "python" nodes in disposable, network-less
	// sandboxes. Empty disables the component: it is not registered, so a
	// workflow that uses it fails validation instead of running anywhere else.
	// Unsetting it is the kill switch.
	ForeignRunnerURL string

	// MinIO / S3-compatible object storage for generated agent images. When
	// MinioEndpoint is empty, ImageService falls back to local disk storage
	// (dev-friendly, opt-in). The bucket is private and never contacted by a
	// browser: images are read back by the core API and served from
	// /api/v1/images/*, so no public base URL is needed.
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string

	// OpenSearch — full-text search for the Agent/Workflow/Mission
	// marketplace (Faz 1: BM25 lexical only). Empty OpenSearchURL disables
	// the feature entirely; every caller falls back to the pre-existing SQL
	// search path (same "empty = disabled" contract as MinioEndpoint above).
	OpenSearchURL      string
	OpenSearchUser     string
	OpenSearchPassword string
	OpenSearchIndex    string

	// Search embedding provider (aipipeline.NewSearchEmbedder). Empty
	// provider = Gemini/Vertex as before. "nvidia" (build.nvidia.com) or
	// "openai_compat" (Ollama, vLLM, …) replace it; the model must answer at
	// exactly 768 dimensions, the OpenSearch index's fixed size.
	SearchEmbedProvider string
	SearchEmbedModel    string
	SearchEmbedBaseURL  string
	SearchEmbedAPIKey   string
}

// IsProductionEnvironment reports whether the process is running in
// production, using the same RAILWAY_ENVIRONMENT/GO_ENV precedence as Load.
// This is the single source of truth for "am I in production" — use it
// instead of ad-hoc os.Getenv("RAILWAY_ENVIRONMENT") checks, which have
// drifted before (e.g. checking only RAILWAY_ENVIRONMENT != "" instead of
// == "production", which left a dev-only endpoint live on any non-Railway
// production deployment).
func IsProductionEnvironment() bool {
	return getEnv("RAILWAY_ENVIRONMENT", getEnv("GO_ENV", "development")) == "production"
}

// Load reads environment variables and returns a populated Config.
func Load() *Config {
	jwtSecret := getEnv("JWT_SECRET", "dev_secret_change_me")
	internalServiceToken := getEnv("INTERNAL_SERVICE_TOKEN", "dev_internal_token_change_me")

	env := getEnv("RAILWAY_ENVIRONMENT", getEnv("GO_ENV", "development"))
	isProd := env == "production"
	if isProd && jwtSecret == "dev_secret_change_me" {
		log.Fatal("FATAL: JWT_SECRET must be set in production; refusing to start with default value")
	}
	if isProd && internalServiceToken == "dev_internal_token_change_me" {
		log.Fatal("FATAL: INTERNAL_SERVICE_TOKEN must be set in production; refusing to start with default value")
	}

	postgresDSN, postgresInsecure := buildDSN()
	if isProd && postgresInsecure {
		log.Fatal("FATAL: POSTGRES_SSLMODE=disable (the default) is not allowed in production; set POSTGRES_SSLMODE=require (or provide DATABASE_URL) and restart")
	}

	minioSecretKey := getEnv("MINIO_SECRET_KEY", "agent_tale_minio_dev_pw")
	minioEndpoint := getEnv("MINIO_ENDPOINT", "")
	if isProd && minioEndpoint != "" && minioSecretKey == "agent_tale_minio_dev_pw" {
		log.Fatal("FATAL: MINIO_SECRET_KEY must be set to a real secret in production when MINIO_ENDPOINT is configured; refusing to start with default value")
	}

	// Empty (not a dev-default string, since there's no safe placeholder for a
	// master encryption key) fails every toolset-credential encrypt/decrypt at
	// request time rather than at boot — MCP toolset credentials are a core
	// platform feature, not an optional one, so a missing key in production
	// should fail loud at startup rather than as a wall of per-request 500s.
	toolsetEncryptionKey := getEnv("TOOLSET_ENCRYPTION_KEY", "")
	if isProd && toolsetEncryptionKey == "" {
		log.Fatal("FATAL: TOOLSET_ENCRYPTION_KEY must be set in production; refusing to start with toolset credential storage silently broken")
	}

	redisURL := strings.TrimSpace(getEnvAllowEmpty("REDIS_URL", redisDefault()))

	defaultAllowedOrigins := "http://localhost:80,http://localhost:3000"
	if env == "production" {
		defaultAllowedOrigins = "https://agenttale.com.tr,https://www.agenttale.com.tr"
	}

	// Production splits the SPA (Cloudflare, agenttale.com.tr) from the API
	// edge (api.agenttale.com.tr); dev runs APISIX on :9080, the SPA on :3000.
	defaultPublicBaseURL, defaultWebBaseURL := "http://localhost:9080", "http://localhost:3000"
	if env == "production" {
		defaultPublicBaseURL, defaultWebBaseURL = "https://api.agenttale.com.tr", "https://agenttale.com.tr"
	}
	publicBaseURL := strings.TrimRight(getEnv("PUBLIC_BASE_URL", defaultPublicBaseURL), "/")

	return &Config{
		Port:                 getEnv("PORT", "8080"),
		PostgresDSN:          postgresDSN,
		JWTSecret:            jwtSecret,
		InternalServiceToken: internalServiceToken,
		isProduction:         isProd,
		GoogleClientID:       getEnv("GOOGLE_CLIENT_ID", ""),
		GeminiAPIKey:         getEnv("GEMINI_API_KEY", ""),
		ClaudeAPIKey:         getEnv("CLAUDE_API_KEY", ""),
		AllowedOrigins:       getEnv("ALLOWED_ORIGINS", defaultAllowedOrigins),
		PublicBaseURL:        publicBaseURL,
		WebBaseURL:           strings.TrimRight(getEnv("WEB_BASE_URL", defaultWebBaseURL), "/"),
		EdgeHandlesCORS:      getEnvBool("EDGE_HANDLES_CORS", false),
		MonadRPCURL:          getEnv("MONAD_RPC_URL", "https://testnet-rpc.monad.xyz"),
		CreditsContract:      getEnv("CREDITS_CONTRACT_ADDRESS", ""),
		TreasuryWallet:       getEnv("TREASURY_WALLET", ""),

		RegistryContract:   getEnv("REGISTRY_CONTRACT_ADDRESS", ""),
		RegistryPrivateKey: getEnv("REGISTRY_PRIVATE_KEY", ""),
		MonadChainID:       int64(getEnvInt("MONAD_CHAIN_ID", 10143)),

		CaseBridgeConsensusAddress: getEnv("CASEBRIDGE_CONSENSUS_ADDRESS", ""),
		EmbassyRegistryAddress:     getEnv("EMBASSY_REGISTRY_ADDRESS", ""),
		EmbassyJobsAddress:         getEnv("EMBASSY_JOBS_ADDRESS", ""),
		EmbassyAgreementsAddress:   getEnv("EMBASSY_AGREEMENTS_ADDRESS", ""),
		EmbassyListenerStartBlock:  getEnvInt("EMBASSY_LISTENER_START_BLOCK", 0),
		EmbassyBlobBucket:          getEnv("EMBASSY_BLOB_BUCKET", "agent-tale-embassy"),
		EmbassyBlobTTL:             getEnvDuration("EMBASSY_BLOB_TTL", 7*24*time.Hour),
		EmbassyInboundTTL:          getEnvDuration("EMBASSY_INBOUND_TTL", 7*24*time.Hour),
		EmbassyKeyGrace:            getEnvDuration("EMBASSY_KEY_GRACE", 24*time.Hour),
		EmbassyMaxBlobBytes:        getEnvInt("EMBASSY_MAX_BLOB_BYTES", 8<<20),
		EmbassyKeyEncryptionKey:    getEnv("EMBASSY_KEY_ENCRYPTION_KEY", ""),
		EmbassyNodeAddress:         getEnv("EMBASSY_NODE_ADDRESS", ""),
		EmbassyJobsQueue:           getEnv("TEMPORAL_EMBASSY_JOBS_TQ", "embassy-jobs-tq"),
		EmbassyJobsPort:            getEnv("EMBASSY_JOBS_PORT", "8097"),
		EmbassyBlobPort:            getEnv("EMBASSY_BLOB_PORT", "8098"),
		EmbassyBlobDir:             getEnv("EMBASSY_BLOB_DIR", "/data/embassy-blobs"),
		EmbassyJobOpenTimeout:      getEnvDuration("EMBASSY_JOB_OPEN_TIMEOUT", time.Hour),
		EmbassyJobTimeout:          getEnvDuration("EMBASSY_JOB_TIMEOUT", 24*time.Hour),
		EmbassyApprovalTimeout:     getEnvDuration("EMBASSY_APPROVAL_TIMEOUT", 24*time.Hour),
		EmbassyLinkRPM:             getEnvInt("EMBASSY_LINK_RPM", 30),
		EmbassyMaxOpenPerPeer:      getEnvInt("EMBASSY_MAX_OPEN_PER_PEER", 8),
		EmbassyMaxOpenInbound:      getEnvInt("EMBASSY_MAX_OPEN_INBOUND", 64),
		EmbassyPeerBytesPerHour:    int64(getEnvInt("EMBASSY_PEER_BYTES_PER_HOUR", 256<<20)),
		EmbassyJobsMaxActivities:   getEnvInt("EMBASSY_JOBS_MAX_ACTIVITIES", 16),
		EmbassyJobsMaxWorkflowTask: getEnvInt("EMBASSY_JOBS_MAX_WORKFLOW_TASKS", 16),
		EmbassyBlobGuard:           getEnv("EMBASSY_BLOB_GUARD", "memory"),
		EmbassyBlobRPM:             getEnvInt("EMBASSY_BLOB_RPM", 120),
		EmbassyGasLowWei:           getEnv("EMBASSY_GAS_LOW_WEI", ""),
		EmbassyGasCriticalWei:      getEnv("EMBASSY_GAS_CRITICAL_WEI", ""),
		EmbassyKeyCheckInterval:    getEnvDuration("EMBASSY_KEY_CHECK_INTERVAL", 10*time.Minute),

		CircleAPIKey:       getEnv("CIRCLE_API_KEY", ""),
		CircleEntitySecret: getEnv("CIRCLE_ENTITY_SECRET", ""),
		CircleWalletSetID:  getEnv("CIRCLE_WALLET_SET_ID", ""),
		CircleBlockchain:   getEnv("CIRCLE_BLOCKCHAIN", "MONAD-TESTNET"),

		ImageValidate:            getEnvBool("IMAGE_VALIDATE", true),
		ImageMaxAttempts:         getEnvInt("IMAGE_MAX_ATTEMPTS", 3),
		SigilPolicyVersion:       getEnv("SIGIL_POLICY_VERSION", "sigil-v1"),
		ImageEngineURL:           getEnv("IMAGE_ENGINE_URL", ""),
		ImageEngineToken:         getEnv("IMAGE_ENGINE_TOKEN", ""),
		ImageEngineFallback:      getEnvBool("IMAGE_ENGINE_FALLBACK", true),
		ImagePendingTimeoutMin:   getEnvInt("IMAGE_PENDING_TIMEOUT_MIN", 15),
		LoreRetentionIntervalMin: getEnvInt("LORE_RETENTION_INTERVAL_MIN", 10),

		EmbassyWalletOrigins: getEnv("EMBASSY_WALLET_ORIGINS", ""),

		GoogleCloudProject:  getEnv("GOOGLE_CLOUD_PROJECT", ""),
		GoogleCloudLocation: getEnv("GOOGLE_CLOUD_LOCATION", "us-central1"),

		TemporalHostPort:           getEnv("TEMPORAL_HOSTPORT", temporalDefault()),
		TemporalNamespace:          getEnv("TEMPORAL_NAMESPACE", "default"),
		TemporalPlatformQueue:      getEnv("TEMPORAL_PLATFORM_TQ", "platform-tq"),
		TemporalAIHeavyQueue:       getEnv("TEMPORAL_AI_HEAVY_TQ", "ai-heavy-tq"),
		TemporalLegacyQueue:        getEnv("TEMPORAL_LEGACY_TQ", "ai-pipeline-tq"),
		TemporalChainQueue:         getEnv("TEMPORAL_CHAIN_TQ", "chain-tq"),
		AIHeavyActivitiesPerMinute: getEnvInt("AI_HEAVY_ACTIVITIES_PER_MINUTE", getEnvInt("IMAGEN_RPM", 5)),
		UseTemporal:                getEnvBool("USE_TEMPORAL", false),

		AdminWallets:          lowerCSV(getEnv("ADMIN_WALLETS", "")),
		SigilAutoGenerate:     getEnv("SIGIL_AUTO_GENERATE", "true") != "false",
		DiscoverHiddenWallets: lowerCSV(getEnv("DISCOVER_HIDDEN_WALLETS", "")),
		ToolsetEncryptionKey:  toolsetEncryptionKey,
		AllowedToolCIDRs:      splitCSV(getEnv("ALLOWED_TOOL_CIDRS", "")),

		// Service URLs — on Railway use .railway.internal, else Docker service names.
		AuthServiceURL:       getEnv("AUTH_SERVICE_URL", svcDefault("auth", "8081")),
		AgentServiceURL:      getEnv("AGENT_SERVICE_URL", svcDefault("agent", "8082")),
		AIPipelineServiceURL: getEnv("AIPIPELINE_SERVICE_URL", svcDefault("aipipeline", "8083")),
		GuildServiceURL:      getEnv("GUILD_SERVICE_URL", svcDefault("guild", "8084")),
		WorkspaceServiceURL:  getEnv("WORKSPACE_SERVICE_URL", svcDefault("workspace", "8085")),
		EmbassyServiceURL:    getEnv("EMBASSY_SERVICE_URL", getEnv("MCP_BRIDGE_SERVICE_URL", svcDefault("embassy", "8086"))),
		AssistantServiceURL:  getEnv("ASSISTANT_SERVICE_URL", svcDefault("assistant", "8087")),
		LoreServiceURL:       getEnv("LORE_SERVICE_URL", svcDefault("lore", "8089")),
		// The compose service is "embassyjobs" (not "<name>svc"), hence no svcDefault.
		EmbassyJobsServiceURL: getEnvAllowEmpty("EMBASSY_JOBS_SERVICE_URL", "http://embassyjobs:8097"),
		FinterServiceURL:      getEnv("FINTER_SERVICE_URL", ""),
		StdioRunnerURL:        getEnv("STDIO_RUNNER_URL", ""),
		ForeignRunnerURL:      getEnv("FOREIGN_RUNNER_URL", ""),

		// Object storage — empty endpoint = disabled (disk fallback).
		MinioEndpoint:  minioEndpoint,
		MinioAccessKey: getEnv("MINIO_ACCESS_KEY", "agent_tale_minio"),
		MinioSecretKey: minioSecretKey,
		MinioBucket:    getEnv("MINIO_BUCKET", "agent-tale"),

		// Search — empty endpoint = disabled (SQL fallback).
		OpenSearchURL:      getEnv("OPENSEARCH_URL", ""),
		OpenSearchUser:     getEnv("OPENSEARCH_USER", ""),
		OpenSearchPassword: getEnv("OPENSEARCH_PASSWORD", ""),
		OpenSearchIndex:    getEnv("OPENSEARCH_INDEX", "agent-tale"),

		SearchEmbedProvider: getEnv("SEARCH_EMBED_PROVIDER", ""),
		SearchEmbedModel:    getEnv("SEARCH_EMBED_MODEL", ""),
		SearchEmbedBaseURL:  getEnv("SEARCH_EMBED_BASE_URL", ""),
		SearchEmbedAPIKey:   getEnv("SEARCH_EMBED_API_KEY", ""),

		// Redis (cache L2 + SSE tickets/Pub/Sub + distributed rate limiting).
		// Unset = the Docker Compose `redis` service; explicitly set to an
		// empty value = disabled (L1-only cache, in-process rate limiting).
		// Railway auto-injects REDIS_URL when a Redis plugin is attached.
		RedisURL:          redisURL,
		RedisRateLimitURL: getEnvAllowEmpty("REDIS_RATE_LIMIT_URL", redisURL),
		// DB 0 remains the current rate-limit DB. Cachex will use DB 1 unless
		// explicitly configured otherwise.
		RedisCacheDB: getEnvInt("REDIS_CACHE_DB", 1),
	}
}

// IsProduction reports whether this Config was loaded for a production
// environment. Prefer this over IsProductionEnvironment() when a *Config is
// already in hand — same value, computed once at Load time.
func (c *Config) IsProduction() bool {
	return c.isProduction
}

// IsAdminWallet reports whether wallet is in the ADMIN_WALLETS allow-list.
// Matching is case-insensitive (AdminWallets is stored lower-cased). Passed as
// the predicate to middleware.AdminOnly so that package stays config-free.
func (c *Config) IsAdminWallet(wallet string) bool {
	w := strings.ToLower(strings.TrimSpace(wallet))
	if w == "" {
		return false
	}
	return slices.Contains(c.AdminWallets, w)
}

// splitCSV splits a comma-separated env value into trimmed, non-empty entries.
func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// lowerCSV is splitCSV with each entry lower-cased — used for wallet addresses
// so admin matching is case-insensitive (EIP-55 checksums vary by case).
func lowerCSV(v string) []string {
	parts := splitCSV(v)
	for i := range parts {
		parts[i] = strings.ToLower(parts[i])
	}
	return parts
}

// buildDSN returns the Postgres connection string and whether it was built
// from POSTGRES_SSLMODE defaulting to "disable" — the second value is false
// whenever a managed DATABASE_URL-style var is supplied, since that URL's TLS
// posture isn't ours to control or second-guess (e.g. Railway's own Postgres
// plugin URL, which runs over its private network).
func buildDSN() (string, bool) {
	if url := firstEnv("DATABASE_URL", "DATABASE_PRIVATE_URL", "DATABASE_PUBLIC_URL", "POSTGRES_URL"); url != "" {
		return url, false
	}

	host := firstEnv("POSTGRES_HOST", "PGHOST")
	if host == "" {
		host = "localhost"
	}
	port := firstEnv("POSTGRES_PORT", "PGPORT")
	if port == "" {
		port = "5432"
	}
	user := firstEnv("POSTGRES_USER", "PGUSER")
	if user == "" {
		user = "agent_user"
	}
	password := firstEnv("POSTGRES_PASSWORD", "PGPASSWORD")
	if password == "" {
		password = "agent_pass"
	}
	dbName := firstEnv("POSTGRES_DB", "PGDATABASE")
	if dbName == "" {
		dbName = "agent_tale"
	}
	sslMode := getEnv("POSTGRES_SSLMODE", "disable")

	dsn := "host=" + host +
		" port=" + port +
		" user=" + user +
		" password=" + password +
		" dbname=" + dbName +
		" sslmode=" + sslMode + " TimeZone=UTC"
	return dsn, sslMode == "disable"
}

// svcDefault returns the default URL for an internal service.
// On Railway: <name>service.railway.internal  (e.g. authservice.railway.internal)
// In Docker Compose: <name>svc  (e.g. authsvc)
func svcDefault(name, port string) string {
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
		return "http://" + name + "service.railway.internal:" + port
	}
	return "http://" + name + "svc:" + port
}

// WarnStrayChainKey logs a loud warning when a process other than the chain
// worker holds the wallet key. Compose gives every container the whole .env, so
// a key left there silently defeats the single-signer rule (E9 #8); this makes
// that visible at boot instead of only in a security review.
func (c *Config) WarnStrayChainKey(binary string) {
	if c.RegistryPrivateKey != "" {
		log.Printf("[security] WARNING: REGISTRY_PRIVATE_KEY is set in %s. Only cmd/chainworker may hold the wallet key — move it from .env to .env.chain (see dev/deployment/env/chain.example.env). %s never uses it.", binary, binary)
	}
}

// ProvenanceChainQueue is the queue a Sigil workflow should route its on-chain
// provenance write to: chain-tq when the AgentRegistry contract is configured,
// "" otherwise. Empty keeps the activity local, where a nil registrar makes it a
// no-op — so a deployment with no chain never waits on a chain worker.
func (c *Config) ProvenanceChainQueue() string {
	if c.RegistryContract == "" {
		return ""
	}
	return c.TemporalChainQueue
}

// temporalDefault returns the default Temporal frontend address.
// On Railway: temporal.railway.internal:7233; in Docker Compose: temporal:7233.
func temporalDefault() string {
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
		return "temporal.railway.internal:7233"
	}
	return "temporal:7233"
}

// redisDefault returns the Docker Compose Redis service address. On Railway,
// REDIS_URL is expected to come from the platform itself when a Redis plugin
// is attached (checked first) — an empty return here just means no plugin is
// attached, which correctly disables Redis (L1 cache, in-process limiting).
func redisDefault() string {
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
		return ""
	}
	return "redis://redis:6379"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvAllowEmpty is getEnv for settings where an explicitly empty value is
// meaningful ("disabled") and must not fall back to the default.
func getEnvAllowEmpty(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return ""
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

// getEnvDuration parses a Go duration ("168h"); invalid or non-positive
// values fall back.
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
