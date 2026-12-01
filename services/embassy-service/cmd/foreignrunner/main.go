// Command foreignrunner is the component that runs code from somewhere else
// (today: user Python) for Legend. Like stdiorunner it exists because the
// services that need it are shared, multi-tenant and internet-facing: an
// os/exec there would put a wallet's code next to decrypted credentials, a DB
// connection and the internal network. So execution is pushed out into this
// binary, which:
//
//   - is the only process (besides stdiorunner) that reaches a Docker API;
//   - exposes ZERO public routes — only /internal/foreign/*, gated by the shared
//     INTERNAL_SERVICE_TOKEN, and is expected to be published on no host port;
//   - runs every call in a fresh, locked-down container: gVisor (runsc), non-root,
//     NO network at all, no host mounts, read-only rootfs, all capabilities
//     dropped, memory/PID/CPU caps and a digest-pinned image. The Docker API is
//     reached through a docker-socket-proxy, not the raw socket.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/agenttale/embassy-service/embassy/foreignrunner"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	elog.Setup("foreignrunner") // JSON logs with redaction (F-FND-04)
	_ = godotenv.Load()
	// Deliberately NOT config.Load(): the runner has no DB and no JWT, and Load
	// refuses to start in production without their settings.
	isProd := config.IsProductionEnvironment()
	token := os.Getenv("INTERNAL_SERVICE_TOKEN")
	switch {
	case token == "" && isProd, token == "dev_internal_token_change_me" && isProd:
		log.Fatal("FATAL: INTERNAL_SERVICE_TOKEN must be set in production; refusing to start with the default value")
	case token == "":
		token = "dev_internal_token_change_me"
	}

	// Hardened by default: gVisor. FOREIGN_ALLOW_INSECURE_DEV=1 drops it for a
	// laptop without gVisor (the sandbox still has no network) — and is a fatal
	// error in production, so a forgotten dev flag can never ship.
	opts := foreignrunner.Options{
		Runtime:       getenvOr("FOREIGN_SANDBOX_RUNTIME", "runsc"),
		MaxConcurrent: getenvInt("FOREIGN_MAX_CONCURRENT", 8),
		PerWallet:     getenvInt("FOREIGN_PER_WALLET", 2),
		// The Langflow runtime exists only when an image is named. Empty = off.
		LangflowImage: os.Getenv("FOREIGN_LANGFLOW_IMAGE"),
	}
	// In production that image must be pinned by digest (a moved tag could swap
	// the runtime under us); a locally built tag is fine on a laptop.
	if err := foreignrunner.ValidateLangflowImage(opts.LangflowImage, isProd); err != nil {
		log.Fatalf("FATAL: %v", err)
	}
	if os.Getenv("FOREIGN_ALLOW_INSECURE_DEV") == "1" {
		if isProd {
			log.Fatal("FATAL: FOREIGN_ALLOW_INSECURE_DEV=1 is not allowed in production")
		}
		log.Println("WARNING: foreignrunner running WITHOUT gVisor (FOREIGN_ALLOW_INSECURE_DEV=1) — development only")
		opts.Runtime = ""
	}

	// DOCKER_HOST follows the platform convention. In deployments it points at
	// the docker-socket-proxy, never the raw socket.
	runner, err := foreignrunner.New(context.Background(), os.Getenv("DOCKER_HOST"), opts)
	if err != nil {
		log.Fatalf("foreignrunner: container runtime unavailable: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	// Liveness only — no code, no wallet data, no auth needed.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "in_flight": runner.InFlight()})
	})
	foreignrunner.RegisterRoutes(r, foreignrunner.NewAPI(runner), token)

	addr := os.Getenv("FOREIGN_RUNNER_BIND")
	if addr == "" {
		addr = ":" + getenvOr("PORT", "8091")
	}
	srv := httpserver.New(addr, elog.Middleware(r))

	// Remove every sandbox before exiting, so a restart never leaks containers.
	// New's startup sweep is the backstop for a crash that skips this path.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		s := <-sig
		log.Printf("foreignrunner: %s received, removing %d running sandbox(es)", s, runner.InFlight())
		_ = srv.Close()
		runner.Shutdown()
	}()

	log.Printf("foreignrunner listening on %s (internal routes only, sandbox=%q, runtimes=%v, max %d concurrent, %d per wallet)",
		addr, opts.Runtime, runner.Runtimes(), opts.MaxConcurrent, opts.PerWallet)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("foreignrunner: %v", err)
	}
	runner.Shutdown()
}

func getenvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}
