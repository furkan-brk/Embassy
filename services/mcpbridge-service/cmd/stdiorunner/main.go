// Command stdiorunner is the ONLY component in the platform that executes a
// user-supplied MCP server process. It exists because mcpbridge-service is a
// shared, multi-tenant, internet-facing service: an os/exec there would let
// any authenticated wallet run code next to that service's decrypted
// credentials, DB connection and internal network. So process execution is
// pushed out into this binary, which:
//
//   - owns the Docker socket (nothing else in the repo links
//     mcpbridge/stdiorunner);
//   - exposes ZERO public routes — only /internal/stdio/*, gated by the shared
//     INTERNAL_SERVICE_TOKEN, and is expected to be published on no host port
//     (reachable only over the compose network from mcpbridgesvc);
//   - runs every server in a locked-down container: no host mounts, read-only
//     rootfs, all capabilities dropped, memory/PID/CPU caps, and a dedicated
//     bridge network with no route to the platform's other containers.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/agenttale/mcpbridge-service/mcpbridge/stdiorunner"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	// DOCKER_HOST follows the platform convention ("" → unix socket on Linux,
	// named pipe on Windows dev). Same env var mcpbase's discovery reads.
	mgr, err := stdiorunner.NewManager(context.Background(), os.Getenv("DOCKER_HOST"))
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
	stdiorunner.RegisterRoutes(r, stdiorunner.NewAPI(mgr), cfg.InternalServiceToken)

	addr := os.Getenv("STDIO_RUNNER_BIND")
	if addr == "" {
		addr = ":" + getenvOr("PORT", "8090")
	}
	srv := httpserver.New(addr, r)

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
