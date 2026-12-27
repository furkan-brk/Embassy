// Starts an HTTP server and lets open requests finish on shutdown.

package httpserver

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ShutdownTimeout is how long in-flight requests get to finish after
// SIGINT/SIGTERM before the server closes them.
const ShutdownTimeout = 15 * time.Second

// Run serves srv until SIGINT or SIGTERM, then shuts it down gracefully:
// it stops accepting connections, runs onShutdown hooks (close SSE brokers,
// workers …) and waits up to ShutdownTimeout for in-flight requests.
// It returns nil after a clean shutdown and the listen error otherwise.
func Run(srv *http.Server, onShutdown ...func()) error {
	return RunWith(srv, srv.ListenAndServe, onShutdown...)
}

// RunWith is Run with a custom serve call, e.g.
// func() error { return srv.ListenAndServeTLS("", "") }.
func RunWith(srv *http.Server, serve func() error, onShutdown ...func()) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return RunContext(ctx, srv, serve, onShutdown...)
}

// RunContext is Run with the stop signal and the serve call supplied by the
// caller: serve is srv.ListenAndServe, srv.ListenAndServeTLS(cert, key) or
// srv.Serve(listener). The server shuts down when ctx is done.
func RunContext(ctx context.Context, srv *http.Server, serve func() error, onShutdown ...func()) error {
	errCh := make(chan error, 1)
	go func() { errCh <- serve() }()

	select {
	case err := <-errCh:
		// Listen failed (port in use, bad TLS config …) before any signal.
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	log.Printf("httpserver: shutting down %s", srv.Addr)
	for _, hook := range onShutdown {
		hook()
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
