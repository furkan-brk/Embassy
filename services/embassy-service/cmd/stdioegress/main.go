// Command stdioegress is the egress proxy for stdio sandboxes (see
// embassy/egressproxy). It is the only container the stdiorunner attaches to
// each sandbox's otherwise-internal network, so it is the sandboxes' sole path
// to the internet — and it refuses every private, loopback, link-local and
// metadata destination. It exposes no host port.
package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agenttale/embassy-service/embassy/egressproxy"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/netguard"
)

func main() {
	elog.Setup("stdioegress") // JSON logs with redaction (F-FND-04)
	// Deliberately NO allow-listed CIDRs (config.AllowedToolCIDRs is for the
	// bridge's own, operator-trusted toolsets): everything private stays blocked
	// for sandboxed, user-chosen code.
	proxy := egressproxy.New(netguard.New(nil))

	addr := os.Getenv("STDIO_EGRESS_BIND")
	if addr == "" {
		addr = ":3128"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           proxy,
		ReadHeaderTimeout: 15 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
		<-sig
		_ = srv.Close()
	}()
	log.Printf("stdioegress listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("stdioegress: %v", err)
	}
}
