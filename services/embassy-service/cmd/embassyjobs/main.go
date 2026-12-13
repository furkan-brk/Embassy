// embassyjobs is the embassy-jobs-tq worker of the chain federation (E9 #17,
// docs/mimari/rfc/zincir-federasyonu.md §5): it runs the outbound/inbound job
// workflows, the outbox relay that starts them, the jobs HTTP API and this
// node's signed blob endpoint (GET /v1/blobs/{id}).
//
// It holds the node's X25519 encryption keyring (sealed at rest with
// EMBASSY_KEY_ENCRYPTION_KEY) but NOT the wallet key: every on-chain write
// and every BlobFetch signature goes to cmd/chainworker over chain-tq.
//
//	embassyjobs                 run the worker + HTTP server
//	embassyjobs -genkey <ver>   create X25519 key <ver> (the keyVersion the
//	                            registry will show after register/rotateKey,
//	                            #20), print its public key, exit
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/agenttale/shared/pkg/elog"
	"log"
	"math/big"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/agenttale/embassy-service/embassy"
	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/embassy-service/embassyjobs/jobwf"
	"github.com/agenttale/shared/pkg/cache"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/objstore"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/agenttale/shared/pkg/rbac"
	"github.com/agenttale/shared/pkg/safego"
	"github.com/agenttale/shared/pkg/temporalclient"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

func main() {
	elog.Setup("embassyjobs") // JSON logs with redaction (F-FND-04)
	genKey := flag.Uint("genkey", 0, "create X25519 key with this keyVersion, print the public key and exit")
	flag.Parse()

	_ = godotenv.Load()
	cfg := config.Load()
	cfg.WarnStrayChainKey("embassyjobs")

	if cfg.EmbassyKeyEncryptionKey == "" {
		log.Fatal("embassyjobs: EMBASSY_KEY_ENCRYPTION_KEY is required (it seals the X25519 keys and decrypted job content at rest; keep it out of the DB)")
	}
	database.ConnectWithRetry(cfg.PostgresDSN)
	migrate()

	keys := &embassyjobs.KeyringStore{DB: database.DB, KEK: cfg.EmbassyKeyEncryptionKey}
	kr, err := keys.Load(context.Background(), cfg.EmbassyKeyGrace, cfg.EmbassyBlobTTL)
	if err != nil {
		log.Fatalf("embassyjobs: keyring: %v", err)
	}
	if *genKey > 0 {
		pub, err := keys.Rotate(context.Background(), kr, uint32(*genKey), false, time.Now())
		if err != nil {
			log.Fatalf("embassyjobs: genkey: %v", err)
		}
		fmt.Printf("keyVersion=%d encPubKey=%s\n", *genKey, pub.Hex())
		return
	}

	switch {
	case !cfg.UseTemporal:
		log.Fatal("embassyjobs: USE_TEMPORAL=true is required (jobs are Temporal workflows; chain writes go through chain-tq)")
	case !common.IsHexAddress(cfg.EmbassyJobsAddress) || cfg.EmbassyRegistryAddress == "":
		log.Fatal("embassyjobs: EMBASSY_JOBS_ADDRESS and EMBASSY_REGISTRY_ADDRESS are required")
	case !common.IsHexAddress(cfg.EmbassyNodeAddress):
		log.Fatal("embassyjobs: EMBASSY_NODE_ADDRESS (this node's wallet address — public, the key stays in chainworker) is required")
	}
	if v, _, err := kr.Current(); err != nil {
		log.Print("[embassyjobs] WARNING: no X25519 key yet — inbound jobs will be rejected (6). Create one with -genkey and register it (#20).")
	} else {
		log.Printf("[embassyjobs] keyring loaded, current keyVersion=%d", v)
	}
	self := common.HexToAddress(cfg.EmbassyNodeAddress)

	var obj embassyblob.ObjectStore
	if cfg.MinioEndpoint != "" {
		s, err := objstore.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.EmbassyBlobBucket)
		if err != nil {
			log.Fatalf("embassyjobs: object store: %v", err)
		}
		obj = s
	} else {
		d, err := embassyblob.NewDirStore(cfg.EmbassyBlobDir)
		if err != nil {
			log.Fatalf("embassyjobs: blob dir: %v", err)
		}
		obj = d
		log.Printf("[embassyjobs] MINIO_ENDPOINT empty — blobs on disk at %s", cfg.EmbassyBlobDir)
	}
	blobs, err := embassyblob.New(obj, &embassyjobs.DBCatalog{DB: database.DB},
		embassyblob.Options{TTL: cfg.EmbassyBlobTTL, MaxBlobBytes: int64(cfg.EmbassyMaxBlobBytes)})
	if err != nil {
		log.Fatalf("embassyjobs: blob store: %v", err)
	}

	// Local tool execution for inbound jobs: embassy-service's own Executor.
	toolSvc := embassy.NewService(cache.NewStore(), cfg.ToolsetEncryptionKey, cfg.AllowedToolCIDRs)
	exec := embassy.NewExecutor(toolSvc, nil)
	exec.SetLoreBridge(embassy.NewHTTPLoreBridge(cfg.LoreServiceURL))

	chainID := big.NewInt(cfg.MonadChainID)
	jobsAddr := common.HexToAddress(cfg.EmbassyJobsAddress)
	acts := &embassyjobs.Activities{
		DB: database.DB, Blobs: blobs, Keyring: kr, KEK: cfg.EmbassyKeyEncryptionKey,
		Self: self, ChainID: chainID, JobsContract: jobsAddr,
		Guard:        netguard.New(cfg.AllowedToolCIDRs),
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
		MaxBlobBytes: int64(cfg.EmbassyMaxBlobBytes), InboundTTL: cfg.EmbassyInboundTTL,
		Scopes: &embassyjobs.DBScopeProvider{DB: database.DB},
		// E9 #18/#19: DB tool policy (default: operator approval) and the
		// per-link / per-node limits evaluated before any blob fetch.
		Policy: &embassyjobs.DBPolicy{DB: database.DB},
		Limiter: &embassyjobs.DBLimiter{DB: database.DB, RPM: cfg.EmbassyLinkRPM, MaxOpenPerPeer: cfg.EmbassyMaxOpenPerPeer,
			MaxOpenTotal: cfg.EmbassyMaxOpenInbound, BytesPerHour: cfg.EmbassyPeerBytesPerHour},
		Runner: &executorRunner{svc: toolSvc, exec: exec},
		Settings: embassyjobs.Settings{Self: self.Hex(), ChainQueue: cfg.TemporalChainQueue,
			OpenTimeout: cfg.EmbassyJobOpenTimeout, JobTimeout: cfg.EmbassyJobTimeout, ApprovalTimeout: cfg.EmbassyApprovalTimeout},
	}

	tc, err := temporalclient.Dial(cfg)
	if err != nil {
		log.Fatalf("embassyjobs: temporal: %v", err)
	}
	defer tc.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	relay := outbox.NewRelay(database.DB, map[string]outbox.Handler{
		embassyjobs.TopicJobSubmit: jobwf.SubmitHandler(tc, cfg.EmbassyJobsQueue),
	}, outbox.Options{})
	safego.Go("embassyjobs-outbox", func() { relay.Run(ctx) })

	sweeper := &embassyjobs.Sweeper{DB: database.DB, Blobs: blobs, Keyring: kr, KeyStore: keys}
	safego.Go("embassyjobs-sweeper", func() { sweeper.Run(ctx, 10*time.Minute) })

	// E9 #20: node registration / key rotation / gas UX + the key-mismatch alarm.
	node := newNodeService(cfg, keys, kr, self, tc)
	safego.Go("embassyjobs-keycheck", func() { node.RunKeyCheck(ctx, cfg.EmbassyKeyCheckInterval) })

	// One directory (and cache) for the jobs service, the links service and
	// the peer-lookup endpoint. A nil node.Reader (no MONAD_RPC_URL) leaves
	// names empty and the lookup endpoint answering 503.
	peers := &embassyjobs.PeerDirectory{Reader: node.Reader}

	svc := &embassyjobs.JobsService{DB: database.DB, KEK: cfg.EmbassyKeyEncryptionKey, Self: self, Temporal: tc, Notify: relay.Notify, Peers: peers}
	replay, limiter, err := embassyjobs.BlobGuards(cfg.EmbassyBlobGuard, database.DB, cfg.RedisURL, cfg.EmbassyBlobRPM)
	if err != nil {
		log.Fatalf("embassyjobs: blob guards: %v", err)
	}
	blobHandler, err := embassyblob.NewHandler(embassyblob.HandlerConfig{Store: blobs,
		Jobs:   &embassyjobs.DBJobLookup{DB: database.DB, Self: self},
		Domain: embassyblob.Domain{ChainID: chainID, Jobs: jobsAddr}, Self: self,
		Replay: replay, RateLimiter: limiter})
	if err != nil {
		log.Fatalf("embassyjobs: blob handler: %v", err)
	}
	// Two listeners on purpose: the jobs API trusts the gateway-injected
	// X-Wallet-Address header and must stay internal, while /v1/blobs is the
	// one cross-site route (APISIX publishes it, #20). Sharing a port would
	// turn a mis-scoped edge route into an auth bypass.
	links := &embassyjobs.LinksService{DB: database.DB, Self: self, Chain: chaintq.NewClient(tc, cfg.EmbassyJobsQueue, cfg.TemporalChainQueue), Peers: peers}
	// E9 #A1: mirror Active outbound links as callable "embassy_peer" toolsets.
	safego.Go("embassyjobs-peer-toolsets", func() { links.RunPeerToolSetSync(ctx, 30*time.Second) })
	// Link administration uses platform roles. Job decisions require the recipient Officer.
	roles := rbac.New(func() *gorm.DB { return database.DB }, cfg.AdminWallets)
	api := setupAPIRouter(&embassyjobs.Handler{Svc: svc, IsAdmin: roles.IsOperator,
		OfficerDecisions: officerDecisions(node, self, jobsAddr, chainID),
		Links:            links,
		Policies:         &embassyjobs.PolicyService{DB: database.DB},
		Peers:            peers})
	embassyjobs.RegisterNodeRoutes(api.Group("/api/v1"), &embassyjobs.NodeHandler{Svc: node, IsAdmin: roles.IsOperator}, middleware.InternalAuth())
	safego.Go("embassyjobs-api", func() {
		log.Printf("[embassyjobs] internal jobs API on :%s", cfg.EmbassyJobsPort)
		if err := httpserver.New(":"+cfg.EmbassyJobsPort, elog.Middleware(api)).ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("embassyjobs: api: %v", err)
		}
	})
	safego.Go("embassyjobs-blobs", func() {
		log.Printf("[embassyjobs] blob endpoint on :%s%s{id}", cfg.EmbassyBlobPort, embassyblob.PathPrefix)
		if err := httpserver.New(":"+cfg.EmbassyBlobPort, elog.Middleware(setupBlobRouter(blobHandler))).ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("embassyjobs: blobs: %v", err)
		}
	})

	w := worker.New(tc, cfg.EmbassyJobsQueue, jobwf.WorkerOptions(cfg.EmbassyJobsMaxActivities, cfg.EmbassyJobsMaxWorkflowTask))
	jobwf.Register(w, acts)
	jobwf.RegisterNodeWorkflows(w)
	log.Printf("embassyjobs polling queue=%s node=%s jobs=%s", cfg.EmbassyJobsQueue, self.Hex(), jobsAddr.Hex())
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalf("embassyjobs: worker stopped: %v", err)
	}
}

func migrate() {
	// The outbox table is the platform's (shared/pkg/outbox); it stays on AutoMigrate.
	if err := database.DB.AutoMigrate(&models.OutboxEvent{}); err != nil {
		log.Fatalf("embassyjobs: migrate: %v", err)
	}
	// Every Embassy table — plan §4 (0001), the chain read model (0002) and the
	// federation job/link tables adopted from AutoMigrate (0003) — is owned by
	// versioned SQL (F-STO-01, ADR-K13). A database newer than this binary
	// stops the start.
	applied, err := embassydb.Migrate(context.Background(), database.DB)
	if err != nil {
		log.Fatalf("embassyjobs: embassy schema: %v", err)
	}
	if len(applied) > 0 {
		log.Printf("embassyjobs: applied embassy schema migrations %v", applied)
	}
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "embassyjobs", "db_ready": database.IsReady()})
}

func setupAPIRouter(h *embassyjobs.Handler) *gin.Engine {
	r := gin.New()
	middleware.ApplyTrustedProxies(r)
	r.Use(middleware.SecureLogger(), gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Next()
	})
	embassyjobs.RegisterRoutes(r.Group("/api/v1"), h, middleware.InternalAuth())
	r.GET("/health", health)
	return r
}

// setupBlobRouter serves ONLY the signed blob route (ADR §6.2): read-only,
// the same 404 for every failure, no-store, no CORS. Nothing here reads
// identity headers.
func setupBlobRouter(blobs http.Handler) *gin.Engine {
	r := gin.New()
	middleware.ApplyTrustedProxies(r)
	r.Use(gin.Recovery())
	r.GET(embassyblob.PathPrefix+":id", gin.WrapH(blobs))
	r.GET("/health", health)
	return r
}
