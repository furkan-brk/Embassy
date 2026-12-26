// Package httpserver centralizes the defaults for public Gin HTTP servers.
package httpserver

import (
	"net/http"
	"time"
)

const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 2 * time.Minute
	writeTimeout      = 10 * time.Minute
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 1 << 20 // 1 MiB
)

// New returns an HTTP server with bounded connection and header lifetimes.
// WriteTimeout is deliberately generous because some AI/workflow endpoints
// can legitimately remain active for several minutes; ReadHeaderTimeout and
// IdleTimeout still close slow or abandoned clients promptly.
func New(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}
