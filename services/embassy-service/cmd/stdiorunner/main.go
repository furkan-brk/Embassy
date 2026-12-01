// Command stdiorunner is the ONLY component in the platform that executes a
// user-supplied MCP server process. It exists because embassy-service is a
// shared, multi-tenant, internet-facing service: an os/exec there would let
// any authenticated wallet run code next to that service's decrypted
// credentials, DB connection and internal network. So process execution is
// pushed out into this binary, which:
//
//   - owns the Docker socket (nothing else in the repo links
//     embassy/stdiorunner);
//   - exposes ZERO public routes — only /internal/stdio/*, gated by the shared
//     INTERNAL_SERVICE_TOKEN, and is expected to be published on no host port
//     (reachable only over the compose network from embassysvc);
//   - runs every server in a locked-down container: gVisor (runsc), non-root,
//     no host mounts, read-only rootfs, all capabilities dropped, memory/PID/
//     CPU caps, digest-pinned images, and a PER-SANDBOX internal network whose
//     only exit is the egress proxy (cmd/stdioegress), which refuses private,
//     link-local and metadata addresses. The Docker API is reached through a
//     docker-socket-proxy, not the raw socket.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/agenttale/embassy-service/embassy/stdiorunner"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	elog.Setup("stdiorunner") // JSON logs with redaction (F-FND-04)
	_ = godotenv.Load()
	// Deliberately NOT config.Load(): the runner has no DB and no JWT, and Load
	// refuses to start in production without their settings. It takes only the
	// two values it actually uses, so its environment can stay tiny.
	isProd := config.IsProductionEnvironment()
	token := os.Getenv("INTERNAL_SERVICE_TOKEN")
	switch {
	case token == "" && isProd, token == "dev_internal_token_change_me" && isProd:
		log.Fatal("FATAL: INTERNAL_SERVICE_TOKEN must be set in production; refusing to start with the default value")
	case token == "":
		token = "dev_internal_token_change_me"
	}

	// Hardened by default: gVisor runtime, one internal network per sandbox,
	// egress only through the proxy. STDIO_ALLOW_INSECURE_DEV=1 drops all three
	// for a laptop without gVisor — and is a fatal error in production, so a
	// forgotten dev flag can never ship.
	opts := stdiorunner.Options{
		Runtime:         getenvOr("STDIO_SANDBOX_RUNTIME", "runsc"),
		EgressContainer: getenvOr("STDIO_EGRESS_CONTAINER", "stdioegress"),
		EgressProxy:     getenvOr("STDIO_EGRESS_PROXY", "http://stdioegress:3128"),
	}
	if os.Getenv("STDIO_ALLOW_INSECURE_DEV") == "1" {
		if isProd {
			log.Fatal("FATAL: STDIO_ALLOW_INSECURE_DEV=1 is not allowed in production")
		}
		log.Println("WARNING: stdiorunner running WITHOUT gVisor / egress isolation (STDIO_ALLOW_INSECURE_DEV=1) — development only")
		opts = stdiorunner.Options{}
	}

	// DOCKER_HOST follows the platform convention ("" → unix socket on Linux,
	// named pipe on Windows dev). In deployments it points at the docker-socket-
	// proxy, never the raw socket.
	mgr, err := stdiorunner.NewManagerWithOptions(context.Background(), os.Getenv("DOCKER_HOST"), opts)
	if err != nil {
		log.Fatalf("stdiorunner: container runtime unavailable: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	// Liveness only — no session data, no auth needed, no toolset ids leaked.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "sessions": mgr.Count()})
	})
	stdiorunner.RegisterRoutes(r, stdiorunner.NewAPI(mgr), token)

	addr := os.Getenv("STDIO_RUNNER_BIND")
	if addr == "" {
		addr = ":" + getenvOr("PORT", "8090")
	}
	srv := httpserver.New(addr, elog.Middleware(r))

	// Force-remove every sandbox before exiting, so a restart never leaks
	// containers. NewManager's startup sweep is the backstop for a crash that
	// skips this path entirely.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		s := <-sig
		log.Printf("stdiorunner: %s received, tearing down %d sandbox(es)", s, mgr.Count())
		mgr.Shutdown()
		_ = srv.Close()
	}()

	log.Printf("stdiorunner listening on %s (internal routes only, %d allowed commands)",
		addr, len(stdiorunner.AllowedCommands()))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("stdiorunner: %v", err)
	}
	mgr.Shutdown()
}

func getenvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
