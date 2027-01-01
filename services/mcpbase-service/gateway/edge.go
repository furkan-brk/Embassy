// The node's front door: routes by surface and applies origin, size and
// header rules.

package gateway

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/elog"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// Canonical node ports and body limit from Plan §3.5, §8 F-GW-01, §16.3.
const (
	DefaultListenAPI  = ":8443" // Dashboard / REST /api/v1 / SSE / /admin/mcp
	DefaultListenPeer = ":9443" // Peer REST API (/peer/v1/*)
	DefaultListenBlob = ":8098" // Blob store endpoint (/v1/blobs/*)
	DefaultListenMCP  = ":8090" // Internal MCP JSON-RPC endpoint (/mcp)

	DefaultMaxBodyBytes int64 = 2 << 20 // 2 MiB (2,097,152 bytes)
)

// Surface identifies which node port is serving a request so route separation
// can enforce strict port boundaries (F-GW-01 Step 3).
type Surface string

const (
	SurfaceDashboard Surface = "dashboard" // :8443
	SurfacePeer      Surface = "peer"      // :9443
	SurfaceBlob      Surface = "blob"      // :8098
)

// StrippedIdentityHeaders lists inbound identity/privilege headers that the
// edge unconditionally removes so external callers can never spoof a wallet or
// role (Plan §3.2, §8 F-GW-01, F-GW-03).
var StrippedIdentityHeaders = []string{
	"X-Wallet",
	"X-Wallet-Address",
	"X-Wallet-Role",
	"X-Embassy-Role",
	"X-Embassy-Actor",
	"X-Embassy-Verified-Wallet",
	"X-Admin-Token",
	"X-Internal-Token",
	"X-User-Id",
	"X-Forwarded-User",
}

// EdgeConfig configures the node's EdgeReverseProxy middleware and TLS server.
type EdgeConfig struct {
	// Surface selects the route isolation rules for this listener. Defaults to
	// SurfaceDashboard (:8443).
	Surface Surface

	// MaxBodyBytes caps request payloads (default: 2 MiB). Requests exceeding
	// this limit receive HTTP 413 PAYLOAD_TOO_LARGE.
	MaxBodyBytes int64

	// RateLimiter enforces per-IP token bucket limits. If nil, a default
	// limiter (DefaultRatePerSecond, DefaultBurst) is created.
	RateLimiter *IPRateLimiter

	// Audit receives security events (e.g., ACCESS_DENIED on forbidden routes,
	// rate-limit blocks, oversized payloads). Optional.
	Audit AuditSink

	// RouteBodyLimits raises the body cap for exact "METHOD /path" routes
	// (default: SpecUploadRoutes — an OpenAPI spec up to 10 MiB, sent as a
	// file upload, F-MCP-02). Every other route keeps MaxBodyBytes.
	RouteBodyLimits map[string]int64

	// AllowedOrigins lets a browser dashboard served from another origin call
	// this listener (F-UI-01): exact origins only ("https://host[:port]"),
	// never "*". Empty = no CORS headers, preflights fall through to RBAC
	// (403). Only the dashboard surface honours it; no credentials — the
	// dashboard sends a Bearer token, not cookies.
	AllowedOrigins []string
}

// corsAllowHeaders are the request headers a dashboard sends.
const corsAllowHeaders = "Authorization, Content-Type, Accept-Language, Last-Event-ID, X-Request-Id"

// NormalizeOrigins keeps the valid exact origins of a comma-separated list
// (EMBASSY_CORS_ORIGINS): scheme://host[:port], no path, no wildcard.
func NormalizeOrigins(raw string) []string {
	var out []string
	for _, o := range strings.Split(raw, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		u, err := url.Parse(o)
		if o == "" || strings.Contains(o, "*") || err != nil || u.Host == "" ||
			(u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" {
			continue
		}
		out = append(out, u.Scheme+"://"+u.Host)
	}
	return out
}

// MaxSpecUploadBytes is the body cap of the spec import route: a 10 MiB spec
// as multipart or base64 JSON, plus envelope.
const MaxSpecUploadBytes int64 = 15 << 20

// SpecUploadRoutes are the routes that carry a whole OpenAPI spec or an
// example spreadsheet.
var SpecUploadRoutes = map[string]int64{
	"POST /api/v1/mcp/services/import": MaxSpecUploadBytes,
	"POST " + templateFileRoute:        MaxTemplateFileBody,
}

// EdgeReverseProxy wraps an http.Handler with the F-GW-01 outer defense layer:
//  1. Request ID assignment/propagation (X-Request-Id)
//  2. Inbound identity header stripping (X-Wallet*, X-Admin-Token, etc.)
//  3. Per-IP token bucket rate limiting (429 RATE_LIMITED)
//  4. Port/surface route isolation (/internal/* blocked; peer/blob routes
//     isolated to their dedicated ports)
//  5. Strict 2 MiB request body limit (413 PAYLOAD_TOO_LARGE)
type EdgeReverseProxy struct {
	surface      Surface
	maxBodyBytes int64
	routeLimits  map[string]int64
	origins      map[string]bool
	limiter      *IPRateLimiter
	audit        AuditSink
	next         http.Handler
}

// NewEdgeReverseProxy constructs an EdgeReverseProxy around next.
func NewEdgeReverseProxy(next http.Handler, cfg EdgeConfig) *EdgeReverseProxy {
	surface := cfg.Surface
	if surface == "" {
		surface = SurfaceDashboard
	}
	maxBytes := cfg.MaxBodyBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodyBytes
	}
	limiter := cfg.RateLimiter
	if limiter == nil {
		limiter = NewIPRateLimiter(DefaultRatePerSecond, DefaultBurst)
	}
	if next == nil {
		next = http.NotFoundHandler()
	}
	routeLimits := cfg.RouteBodyLimits
	if routeLimits == nil {
		routeLimits = SpecUploadRoutes
	}
	origins := map[string]bool{}
	if surface == SurfaceDashboard {
		for _, o := range cfg.AllowedOrigins {
			origins[o] = true
		}
	}
	return &EdgeReverseProxy{
		surface:      surface,
		maxBodyBytes: maxBytes,
		routeLimits:  routeLimits,
		origins:      origins,
		limiter:      limiter,
		audit:        cfg.Audit,
		next:         next,
	}
}

// ServeHTTP executes the edge pipeline in strict security order.
func (e *EdgeReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Assign or sanitize X-Request-Id.
	reqID := sanitizeRequestID(r.Header.Get(HeaderRequestID))
	if reqID == "" {
		reqID = newRequestID()
	}
	r.Header.Set(HeaderRequestID, reqID)
	w.Header().Set(HeaderRequestID, reqID)
	r = r.WithContext(WithRequestID(r.Context(), reqID))
	// trace_id for structured logs (F-FND-04): the W3C traceparent trace-id,
	// or a fresh one.
	r = r.WithContext(elog.WithTraceID(r.Context(), elog.TraceIDFromHeader(r.Header)))

	// 2. Strip any spoofed identity headers before anything else can read them.
	stripIdentityHeaders(r.Header)

	// 2b. CORS for an allow-listed dashboard origin; its preflight ends here.
	if origin := r.Header.Get("Origin"); origin != "" && e.origins[origin] {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Add("Vary", "Origin")
		h.Set("Access-Control-Expose-Headers", HeaderRequestID+", Retry-After")
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			h.Set("Access-Control-Allow-Headers", corsAllowHeaders)
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	clientIP := ClientIPFromRequest(r)

	// 3. Per-IP token bucket rate limit.
	if allowed, retryAfter := e.limiter.Allow(clientIP); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		e.recordAudit(r, clientIP, AuditEventAccessDenied, map[string]string{
			"reason":     ErrCodeRateLimited,
			"surface":    string(e.surface),
			"method":     r.Method,
			"path":       r.URL.Path,
			"request_id": reqID,
		})
		WriteCatalogError(w, r, ErrCodeRateLimited)
		return
	}

	// 4. Route & surface separation.
	cleanPath := normalizeRoutePath(r.URL.Path)
	if allowed, errCode, uniform404 := e.checkRouteAllowed(cleanPath); !allowed {
		e.recordAudit(r, clientIP, AuditEventAccessDenied, map[string]string{
			"reason":     errCode,
			"surface":    string(e.surface),
			"method":     r.Method,
			"path":       cleanPath,
			"request_id": reqID,
		})
		if uniform404 {
			// Plan §3.2 & §6.5: Blob surface returns uniform 404 on every failure.
			w.WriteHeader(http.StatusNotFound)
			return
		}
		WriteCatalogError(w, r, errCode)
		return
	}

	// 5. Enforce the body size limit (both Content-Length and streaming body):
	// 2 MiB, or the route's own cap (spec upload).
	maxBody := e.maxBodyBytes
	if lim, ok := e.routeLimits[r.Method+" "+cleanPath]; ok && lim > maxBody {
		maxBody = lim
	}
	if r.ContentLength > maxBody {
		e.recordAudit(r, clientIP, AuditEventAccessDenied, map[string]string{
			"reason":     ErrCodePayloadTooLarge,
			"surface":    string(e.surface),
			"method":     r.Method,
			"path":       cleanPath,
			"request_id": reqID,
		})
		WriteCatalogError(w, r, ErrCodePayloadTooLarge)
		return
	}

	if r.Body != nil && r.Body != http.NoBody {
		// Pre-read up to maxBodyBytes+1 so chunked requests without Content-Length
		// that exceed 2 MiB are rejected deterministically at the edge with 413
		// before a downstream handler can ignore or misclassify the error.
		limited, exceeded, err := readBoundedBody(w, r.Body, maxBody)
		if exceeded {
			e.recordAudit(r, clientIP, AuditEventAccessDenied, map[string]string{
				"reason":     ErrCodePayloadTooLarge,
				"surface":    string(e.surface),
				"method":     r.Method,
				"path":       cleanPath,
				"request_id": reqID,
			})
			WriteCatalogError(w, r, ErrCodePayloadTooLarge)
			return
		}
		if err != nil {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		r.Body = limited
		r.ContentLength = int64(limited.Len())
	}

	e.next.ServeHTTP(w, r)
}

func (e *EdgeReverseProxy) recordAudit(r *http.Request, actor, eventType string, refs map[string]string) {
	if e.audit == nil {
		return
	}
	e.audit.RecordAudit(r.Context(), AuditEvent{
		Timestamp:   time.Now().UTC().UnixMilli(),
		EventType:   eventType,
		Actor:       actor,
		PayloadRefs: refs,
	})
}

// checkRouteAllowed enforces port/surface isolation (F-GW-01 Step 3):
//   - /internal and /internal/* are ALWAYS forbidden on every external surface.
//   - SurfaceDashboard (:8443) forbids /peer/* and /v1/blobs/*.
//   - SurfacePeer (:9443) allows ONLY /peer/v1/* (and /peer/* returns
//     UNSUPPORTED_VERSION 400 per §6.4).
//   - SurfaceBlob (:8098) allows ONLY /v1/blobs/* and /health; any other route
//     returns a uniform 404 (Plan §6.5).
func (e *EdgeReverseProxy) checkRouteAllowed(cleanPath string) (allowed bool, errCode string, uniform404 bool) {
	if hasPathPrefix(cleanPath, "/internal") {
		if e.surface == SurfaceBlob {
			return false, ErrCodeForbiddenRoute, true
		}
		return false, ErrCodeForbiddenRoute, false
	}

	switch e.surface {
	case SurfaceDashboard:
		if hasPathPrefix(cleanPath, "/peer") || hasPathPrefix(cleanPath, "/v1/blobs") {
			return false, ErrCodeForbiddenRoute, false
		}
		return true, "", false

	case SurfacePeer:
		if hasPathPrefix(cleanPath, "/peer/v1") {
			return true, "", false
		}
		if hasPathPrefix(cleanPath, "/peer") {
			return false, ErrCodeUnsupportedVersion, false
		}
		return false, ErrCodeForbiddenRoute, false

	case SurfaceBlob:
		if hasPathPrefix(cleanPath, "/v1/blobs") || cleanPath == "/health" {
			return true, "", false
		}
		return false, ErrCodeForbiddenRoute, true

	default:
		return true, "", false
	}
}

func normalizeRoutePath(rawPath string) string {
	if rawPath == "" {
		return "/"
	}
	cleaned := path.Clean("/" + rawPath)
	// Panels from before the rename call /guild-master. Rewriting here keeps
	// the role matrix, license check and router on one address.
	if rest, ok := strings.CutPrefix(cleaned, legacyDungeonMasterPrefix); ok {
		return dungeonMasterPrefix + rest
	}
	return cleaned
}

func hasPathPrefix(cleanPath, prefix string) bool {
	return cleanPath == prefix || strings.HasPrefix(cleanPath, prefix+"/")
}

func stripIdentityHeaders(h http.Header) {
	for _, name := range StrippedIdentityHeaders {
		h.Del(name)
	}
	for k := range h {
		lower := strings.ToLower(k)
		if strings.HasPrefix(lower, "x-wallet-") || strings.HasPrefix(lower, "x-internal-") {
			h.Del(k)
		}
	}
}

type bytesReadCloser struct {
	*bytes.Reader
}

func (b bytesReadCloser) Close() error { return nil }

func readBoundedBody(w http.ResponseWriter, body io.ReadCloser, maxBytes int64) (*bytesReadCloser, bool, error) {
	defer body.Close()
	mbr := http.MaxBytesReader(w, body, maxBytes)
	data, err := io.ReadAll(mbr)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, true, nil
		}
		return nil, false, err
	}
	return &bytesReadCloser{Reader: bytes.NewReader(data)}, false, nil
}

// NewTLSConfig builds a hardened tls.Config matching Plan §3.2 & §8 F-GW-01:
// TLS 1.3 preferred, TLS 1.2 minimum (TLS 1.0 and 1.1 are rejected), and only
// modern ECDHE+AEAD cipher suites enabled for TLS 1.2.
func NewTLSConfig(cert tls.Certificate) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		MaxVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
		},
	}
}

// LoadTLSConfig loads an X.509 keypair from certFile and keyFile and returns a
// hardened TLS 1.3 (min 1.2) configuration.
func LoadTLSConfig(certFile, keyFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("gateway: load TLS keypair: %w", err)
	}
	return NewTLSConfig(cert), nil
}

// GenerateSelfSignedCert creates an ephemeral ECDSA P-256 self-signed
// certificate for localhost / dev / test usage (F-FND-08 fallback).
func GenerateSelfSignedCert(hosts ...string) (tls.Certificate, []byte, []byte, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, nil, err
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return tls.Certificate{}, nil, nil, err
	}
	now := time.Now().UTC()
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization: []string{"Agent Tale Embassy"},
			CommonName:   "Agent Tale Embassy Node",
		},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		DNSNames:              []string{"localhost"},
	}
	for _, h := range hosts {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		if ip := net.ParseIP(h); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, h)
		}
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, nil, nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return tls.Certificate{}, nil, nil, err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, nil, nil, err
	}
	return tlsCert, certPEM, keyPEM, nil
}

func sanitizeRequestID(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 64 {
		return ""
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return ""
		}
	}
	return raw
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UTC().UnixNano())
	}
	return "req-" + hex.EncodeToString(b[:])
}
