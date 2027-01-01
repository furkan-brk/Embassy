// Serves the web panel's files with their cache and security headers.

package gateway

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Cache-Control policies for the embedded Embassy Web UI (F-UI-19, NFR-K4).
const (
	CacheControlNoCache    = "no-cache, must-revalidate"
	CacheControlImmutable  = "public, max-age=31536000, immutable"
	CacheControlShortAsset = "public, max-age=300, must-revalidate"
)

// WebUIConfig configures the static/SPA handler that serves the Embassy
// Flutter web build under "/" on the dashboard listener (:8443) with hardened
// CSP and immutable cache headers (Plan §8 F-UI-19, NFR-K4).
type WebUIConfig struct {
	// Dir is the filesystem directory holding the built Flutter web bundle
	// (must contain index.html). Ignored when FS is non-nil.
	Dir string

	// FS overrides Dir (primarily for tests or embedded bundles). Must contain
	// index.html at its root.
	FS fs.FS

	// ConnectOrigins lists exact RPC / API origins (http, https, ws, wss)
	// allowed in the CSP connect-src directive alongside 'self'.
	ConnectOrigins []string

	// GoogleLogin allows Google's sign-in script and frame. Off by default:
	// a wallet-only panel never contacts Google.
	GoogleLogin bool
}

// WebUIHandler serves the Embassy Web UI at "/" while passing every node API
// route straight through to the underlying DashboardRouter / RBAC stack.
type WebUIHandler struct {
	api          http.Handler
	fsys         fs.FS
	csp          string
	googleLogin  bool
	indexBytes   []byte
	indexModTime time.Time
	indexETag    string
}

// contentHashedAssetRe matches fingerprinted filenames such as
// "main.a1b2c3d4e5f6.dart.js", "flutter_bootstrap.0123456789ab.js", or
// "wallet_bridge.deadbeef0123.js".
var contentHashedAssetRe = regexp.MustCompile(`\.[0-9a-fA-F]{8,}\.(dart\.js|js|mjs|css|wasm|png|jpg|jpeg|gif|svg|ico|webp|otf|ttf|woff|woff2|json)$`)

// NormalizeConnectOrigins parses one or more comma-separated URL/origin lists
// (such as MONAD_RPC_URL, EMBASSY_RPC_URLS, EMBASSY_CSP_CONNECT_SRC) into
// deduplicated, sorted exact origins ("scheme://host[:port]") safe to include
// in CSP connect-src.
//
// Paths, queries, and fragments are stripped so RPC URLs containing API key
// path segments are never leaked into the Content-Security-Policy header.
// Wildcards, userinfo, and unsupported schemes are rejected.
func NormalizeConnectOrigins(raw ...string) []string {
	seen := make(map[string]struct{})
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			part = strings.TrimSpace(part)
			if part == "" || strings.ContainsAny(part, "*; \t\r\n") {
				continue
			}
			u, err := url.Parse(part)
			if err != nil || u.Host == "" || u.User != nil {
				continue
			}
			scheme := strings.ToLower(u.Scheme)
			switch scheme {
			case "http", "https", "ws", "wss":
			default:
				continue
			}
			origin := scheme + "://" + strings.ToLower(u.Host)
			seen[origin] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for o := range seen {
		out = append(out, o)
	}
	sort.Strings(out)
	return out
}

// BuildWebCSP builds the strict Content-Security-Policy header for the
// Flutter CanvasKit Web UI (Plan §8 F-UI-19, NFR-K4):
//   - default-src 'self'
//   - script-src 'self' 'wasm-unsafe-eval' (no 'unsafe-inline', no 'unsafe-eval')
//   - connect-src 'self' <RPC origins...>
//   - frame-ancestors 'none'
//   - local CanvasKit + bundled fonts only (zero external CDN allowances)
//
// googleLogin adds only the four entries Google Identity Services documents.
func BuildWebCSP(connectOrigins []string, googleLogin bool) string {
	normalized := NormalizeConnectOrigins(connectOrigins...)
	connectSrc := "'self'"
	if len(normalized) > 0 {
		connectSrc += " " + strings.Join(normalized, " ")
	}
	scriptSrc, styleSrc, frameSrc := "'self' 'wasm-unsafe-eval'", "'self' 'unsafe-inline'", "'none'"
	if googleLogin {
		scriptSrc += " https://accounts.google.com/gsi/client"
		styleSrc += " https://accounts.google.com/gsi/style"
		frameSrc = "https://accounts.google.com/gsi/"
		connectSrc += " https://accounts.google.com/gsi/"
	}
	directives := []string{
		"default-src 'self'",
		"base-uri 'self'",
		"form-action 'self'",
		"object-src 'none'",
		"frame-ancestors 'none'",
		"script-src " + scriptSrc,
		"frame-src " + frameSrc,
		"style-src " + styleSrc,
		"img-src 'self' data: blob:",
		"font-src 'self' data:",
		"worker-src 'self' blob:",
		"connect-src " + connectSrc,
	}
	return strings.Join(directives, "; ")
}

// NewWebUIHandler validates the web bundle root (index.html must exist) and
// wraps api so UI GET/HEAD traffic is served with CSP + cache headers while
// API traffic routes untouched to api.
func NewWebUIHandler(api http.Handler, cfg WebUIConfig) (*WebUIHandler, error) {
	if api == nil {
		api = http.NotFoundHandler()
	}
	fsys := cfg.FS
	if fsys == nil {
		dir := strings.TrimSpace(cfg.Dir)
		if dir == "" {
			return nil, errors.New("gateway: web UI directory is empty")
		}
		info, err := os.Stat(dir)
		if err != nil {
			return nil, fmt.Errorf("gateway: web UI dir %q: %w", dir, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("gateway: web UI path %q is not a directory", dir)
		}
		fsys = os.DirFS(filepath.Clean(dir))
	}

	idxFile, err := fsys.Open("index.html")
	if err != nil {
		return nil, fmt.Errorf("gateway: web UI bundle missing index.html: %w", err)
	}
	defer idxFile.Close()
	idxInfo, err := idxFile.Stat()
	if err != nil || idxInfo.IsDir() {
		return nil, errors.New("gateway: web UI index.html is not a regular file")
	}
	idxBytes, err := io.ReadAll(idxFile)
	if err != nil {
		return nil, fmt.Errorf("gateway: read web UI index.html: %w", err)
	}
	sum := sha256.Sum256(idxBytes)

	return &WebUIHandler{
		api:          api,
		fsys:         fsys,
		googleLogin:  cfg.GoogleLogin,
		csp:          BuildWebCSP(cfg.ConnectOrigins, cfg.GoogleLogin),
		indexBytes:   idxBytes,
		indexModTime: idxInfo.ModTime(),
		indexETag:    `"` + hex.EncodeToString(sum[:16]) + `"`,
	}, nil
}

// CSP returns the exact Content-Security-Policy header emitted by this handler.
func (h *WebUIHandler) CSP() string {
	return h.csp
}

// ServeHTTP dispatches API routes to the underlying DashboardRouter and serves
// static bundle assets + SPA fallback routes with strict CSP and cache headers.
func (h *WebUIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rawPath := r.URL.Path
	cleanPath := normalizeRoutePath(rawPath)

	if isNodeAPIRoute(r.Method, cleanPath) {
		h.api.ServeHTTP(w, r)
		return
	}

	// Reject raw traversal attempts, backslashes, null bytes, and dotfiles
	// (such as /.env, /.git, /.last_build_id) with 404.
	if hasUnsafePathSegment(rawPath, cleanPath) {
		h.writeSecurityHeaders(w, r)
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}

	relPath := strings.TrimPrefix(cleanPath, "/")
	if relPath == "" || relPath == "index.html" {
		h.serveIndex(w, r)
		return
	}

	if f, info, ok := h.openRegularFile(relPath); ok {
		defer f.Close()
		h.serveAsset(w, r, relPath, f, info)
		return
	}

	// Missing explicit static asset (e.g., stale JS chunk or missing .wasm):
	// return 404 rather than SPA HTML so browsers never parse HTML as JS/WASM.
	if hasStaticAssetExtension(relPath) {
		h.writeSecurityHeaders(w, r)
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}

	// Clean client-side SPA route (/login, /setup, /dashboard, /agreements/..., etc.).
	h.serveIndex(w, r)
}

func (h *WebUIHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	h.writeSecurityHeaders(w, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", CacheControlNoCache)
	w.Header().Set("ETag", h.indexETag)
	http.ServeContent(w, r, "index.html", h.indexModTime, bytes.NewReader(h.indexBytes))
}

func (h *WebUIHandler) serveAsset(w http.ResponseWriter, r *http.Request, relPath string, f fs.File, info fs.FileInfo) {
	h.writeSecurityHeaders(w, r)
	if ct := webMIMEType(relPath); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", webCacheControl(relPath))

	if rs, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, info.Name(), info.ModTime(), rs)
		return
	}
	data, err := io.ReadAll(f)
	if err != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "read asset failed", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(data))
}

func (h *WebUIHandler) writeSecurityHeaders(w http.ResponseWriter, r *http.Request) {
	hdr := w.Header()
	hdr.Set("Content-Security-Policy", h.csp)
	hdr.Set("X-Frame-Options", "DENY")
	hdr.Set("X-Content-Type-Options", "nosniff")
	// Google's button identifies the page by its origin.
	if h.googleLogin {
		hdr.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	} else {
		hdr.Set("Referrer-Policy", "no-referrer")
	}
	hdr.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if r.TLS != nil {
		hdr.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
}

func (h *WebUIHandler) openRegularFile(relPath string) (fs.File, fs.FileInfo, bool) {
	f, err := h.fsys.Open(relPath)
	if err != nil {
		return nil, nil, false
	}
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		f.Close()
		return nil, nil, false
	}
	return f, info, true
}

// isNodeAPIRoute decides whether a request belongs to the node REST / SSE /
// MCP / Setup API surface instead of the static Web UI.
//
// Note: exact GET /setup is the Flutter Setup Wizard route and stays on the UI
// surface, whereas /setup/* (/setup/status, /setup/owner-typed-data,
// /setup/init, /setup/keys, /setup/register, /setup/unlock) always routes to
// the backend API.
func isNodeAPIRoute(method, cleanPath string) bool {
	if method != http.MethodGet && method != http.MethodHead {
		return true
	}
	if hasPathPrefix(cleanPath, "/api") ||
		hasPathPrefix(cleanPath, "/admin") ||
		hasPathPrefix(cleanPath, "/ai") ||
		hasPathPrefix(cleanPath, "/internal") ||
		hasPathPrefix(cleanPath, "/peer") ||
		hasPathPrefix(cleanPath, "/office") ||
		hasPathPrefix(cleanPath, "/v1/blobs") {
		return true
	}
	if strings.HasPrefix(cleanPath, "/setup/") {
		return true
	}
	if cleanPath == "/health" || cleanPath == "/mcp" {
		return true
	}
	return false
}

func hasUnsafePathSegment(rawPath, cleanPath string) bool {
	if strings.ContainsRune(rawPath, 0) || strings.Contains(rawPath, `\`) {
		return true
	}
	for _, seg := range strings.Split(rawPath, "/") {
		if seg == ".." {
			return true
		}
	}
	for _, seg := range strings.Split(strings.TrimPrefix(cleanPath, "/"), "/") {
		if strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

func webCacheControl(relPath string) string {
	base := path.Base(relPath)
	switch base {
	case "index.html",
		"flutter_bootstrap.js",
		"flutter.js",
		"flutter_service_worker.js",
		"push_sw.js",
		"manifest.json",
		"version.json",
		"AssetManifest.json",
		"AssetManifest.bin",
		"AssetManifest.bin.json",
		"FontManifest.json":
		return CacheControlNoCache
	}
	if contentHashedAssetRe.MatchString(relPath) ||
		strings.HasPrefix(relPath, "canvaskit/") ||
		strings.HasPrefix(relPath, "assets/fonts/") ||
		strings.HasPrefix(relPath, "assets/packages/") {
		return CacheControlImmutable
	}
	return CacheControlShortAsset
}

func hasStaticAssetExtension(relPath string) bool {
	switch strings.ToLower(path.Ext(relPath)) {
	case ".js", ".mjs", ".wasm", ".css", ".map",
		".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".webp",
		".otf", ".ttf", ".woff", ".woff2",
		".json", ".frag", ".bin", ".symbols", ".txt", ".xml":
		return true
	default:
		return false
	}
}

// webMIMEType provides explicit MIME types so minimal Alpine containers
// (without /etc/mime.types) still serve WASM, JS, and fonts accurately.
func webMIMEType(relPath string) string {
	switch strings.ToLower(path.Ext(relPath)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".wasm":
		return "application/wasm"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".ico":
		return "image/x-icon"
	case ".webp":
		return "image/webp"
	case ".otf":
		return "font/otf"
	case ".ttf":
		return "font/ttf"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	default:
		return ""
	}
}
