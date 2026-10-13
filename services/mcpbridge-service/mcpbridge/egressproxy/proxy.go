// Package egressproxy is the only way out of a stdio sandbox.
//
// Sandboxes live on per-session Docker networks marked Internal, so they have
// no route anywhere except to containers attached to the same network — and the
// runner attaches exactly one: this proxy. It forwards plain HTTP and CONNECT
// tunnels, and refuses any destination that resolves to a private, loopback,
// link-local, metadata or otherwise reserved address (shared/pkg/netguard),
// checked at connect time against the exact IP dialled so DNS rebinding cannot
// slip a blocked address past it. A sandboxed MCP server can therefore reach
// the public internet (its package registry, the SaaS API it wraps) and nothing
// of ours.
//
// The proxy is deliberately small and dumb: no auth (it is reachable only from
// sandbox networks), no caching, no MITM. Logs carry host:port and outcome only
// — never paths, queries, headers or bodies, which can hold API keys.
package egressproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/agenttale/shared/pkg/netguard"
)

// allowedPorts limits what a sandbox can talk to. Registries and SaaS APIs
// live on 80/443 (and the usual alternates); SMTP, SSH, databases and the rest
// have no business leaving a sandbox.
var allowedPorts = map[int]bool{80: true, 443: true, 8080: true, 8443: true}

const (
	maxConns       = 256
	connectTimeout = 30 * time.Second
	idleTimeout    = 5 * time.Minute
)

// Proxy is an http.Handler implementing a forward + CONNECT proxy.
type Proxy struct {
	guard     *netguard.Guard
	transport *http.Transport
	active    atomic.Int64
	// Logf receives one line per refused or failed request. nil → log.Printf.
	Logf func(format string, args ...any)
}

// New builds a Proxy that dials only through g.
func New(g *netguard.Guard) *Proxy {
	return &Proxy{
		guard: g,
		transport: &http.Transport{
			Proxy:                 nil, // never chain to another proxy
			DialContext:           g.DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: 2 * time.Minute,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConns:          64,
			DisableCompression:    true, // pass bodies through untouched
		},
	}
}

func (p *Proxy) logf(format string, args ...any) {
	if p.Logf != nil {
		p.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodConnect && !r.URL.IsAbs() {
		// A request addressed to the proxy itself, not a proxied one.
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "ok")
			return
		}
		http.Error(w, "this is a forward proxy", http.StatusBadRequest)
		return
	}
	if p.active.Add(1) > maxConns {
		p.active.Add(-1)
		http.Error(w, "proxy busy", http.StatusServiceUnavailable)
		return
	}
	defer p.active.Add(-1)

	if r.Method == http.MethodConnect {
		p.connect(w, r)
		return
	}
	p.forward(w, r)
}

// checkTarget validates host:port for the port policy. The address policy is
// enforced again, at dial time, by the guard.
func checkTarget(hostport string, defaultPort string) (string, error) {
	host, port, err := net.SplitHostPort(hostport)
	if err != nil {
		host, port = hostport, defaultPort
	}
	if host == "" {
		return "", errors.New("empty host")
	}
	n, err := strconv.Atoi(port)
	if err != nil || !allowedPorts[n] {
		return "", fmt.Errorf("port %q is not allowed", port)
	}
	return net.JoinHostPort(host, port), nil
}

func (p *Proxy) connect(w http.ResponseWriter, r *http.Request) {
	target, err := checkTarget(r.Host, "443")
	if err != nil {
		p.logf("[egress] CONNECT %s refused: %v", r.Host, err)
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), connectTimeout)
	defer cancel()
	upstream, err := p.guard.DialContext(ctx, "tcp", target)
	if err != nil {
		p.logf("[egress] CONNECT %s refused: %v", target, err)
		http.Error(w, "destination not allowed or unreachable", http.StatusForbidden)
		return
	}
	defer upstream.Close()

	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking unsupported", http.StatusInternalServerError)
		return
	}
	client, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	_, _ = client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	done := make(chan struct{}, 2)
	pipe := func(dst, src net.Conn, pre io.Reader) {
		src2 := io.Reader(src)
		if pre != nil {
			src2 = io.MultiReader(pre, src)
		}
		_, _ = io.Copy(dst, &idleReader{c: src, r: src2})
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		done <- struct{}{}
	}
	go pipe(upstream, client, buf.Reader)
	go pipe(client, upstream, nil)
	<-done
	<-done
}

// idleReader refreshes a read deadline on every read so a silent tunnel is
// closed, while an active long-lived one (SSE, streaming) is not.
type idleReader struct {
	c net.Conn
	r io.Reader
}

func (i *idleReader) Read(b []byte) (int, error) {
	_ = i.c.SetReadDeadline(time.Now().Add(idleTimeout))
	return i.r.Read(b)
}

var hopHeaders = []string{
	"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate",
	"Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade",
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request) {
	if r.URL.Scheme != "http" && r.URL.Scheme != "https" {
		http.Error(w, "unsupported scheme", http.StatusBadRequest)
		return
	}
	if _, err := checkTarget(r.URL.Host, map[string]string{"http": "80", "https": "443"}[r.URL.Scheme]); err != nil {
		p.logf("[egress] %s %s refused: %v", r.Method, r.URL.Host, err)
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	out := r.Clone(r.Context())
	out.RequestURI = ""
	out.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	for _, h := range hopHeaders {
		out.Header.Del(h)
	}
	resp, err := p.transport.RoundTrip(out)
	if err != nil {
		p.logf("[egress] %s %s failed: %v", r.Method, r.URL.Host, err)
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "ssrf:") {
			status = http.StatusForbidden
		}
		http.Error(w, "destination not allowed or unreachable", status)
		return
	}
	defer resp.Body.Close()
	for _, h := range hopHeaders {
		resp.Header.Del(h)
	}
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
