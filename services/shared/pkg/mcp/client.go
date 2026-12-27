// MCP client: connects to a server, lists its tools and calls them.

package mcp

// client.go is the client-side counterpart of server.go: an MCP client that can
// reach real-world remote MCP servers, not just this repo's own mcpbase servers.
//
// It is a thin facade over the official github.com/modelcontextprotocol/go-sdk
// client (MIT/Apache-2.0; see docs/mimari/genel/SECURITY.md
// "Bağımlılık lisans politikası"). The SDK owns the wire protocol (streamable
// HTTP and legacy HTTP+SSE); this file owns everything callers actually
// depend on: a stable public API (NewClient / Introspect / CallTool and their
// *WithTransport variants — 18 call sites across the repo import these), the
// SSRF boundary every outbound request must pass, transport auto-detection
// with the legacy-SSE fallback, and a bounded one-shot reconnect when a
// session the server forgot about is used again.
//
// Session handling: the SDK's Client.Connect performs the initialize
// handshake and returns a live, stateful *mcp.ClientSession. This facade
// caches that session per (endpoint, transport, auth) for sessionTTL so
// repeated calls do not re-handshake, and drops + reconnects exactly once
// when a call fails with mcp.ErrSessionMissing (the SDK's own signal that the
// server no longer recognizes Mcp-Session-Id) — mirroring the one-shot
// re-initialize behaviour this client has always had.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/agenttale/shared/pkg/netguard"
)

// Transport identifiers accepted by IntrospectWithTransport / CallToolWithTransport.
const (
	// TransportAuto tries streamable HTTP first and falls back to legacy SSE.
	TransportAuto = "auto"
	// TransportHTTP is plain-JSON *and* streamable HTTP — one POST per call.
	TransportHTTP = "http"
	// TransportSSE is the legacy HTTP+SSE transport (GET stream + POST channel).
	TransportSSE = "sse"
)

// sessionTTL bounds how long a cached session is reused before this client
// closes it and reconnects. Servers may drop a session earlier; that case is
// handled by the one-shot reconnect path below, not by this timer.
const sessionTTL = 10 * time.Minute

// requestTimeout bounds a single streamable-HTTP request (init, tools/list,
// tools/call — each is one POST). The legacy SSE transport's long-lived GET
// stream is deliberately given no client-level timeout; it is bounded by the
// caller's context instead.
const requestTimeout = 15 * time.Second

// initProtocolVersion is sent in the initialize request. It is below the
// SDK's "server/discover" (SEP-2575) threshold (protocolVersion20260728), so
// Connect goes straight to a single initialize round trip instead of first
// probing an RPC method ("server/discover") that this repo's own MCP servers
// (server.go) and most third-party servers don't implement.
const initProtocolVersion = "2025-11-25"

// ServerProfile is what a client learns about a remote MCP server from the
// initialize + tools/list handshake.
type ServerProfile struct {
	Name  string
	Tools []Tool
	// Transport is the transport that actually worked ("http" or "sse").
	// Persist it (e.g. ToolSet.McpTransport) to skip auto-detection later.
	Transport string
}

// sessionKey identifies one cached session. Auth is part of the key because
// two toolsets can point at the same URL with different credentials.
type sessionKey struct {
	endpoint, transport, authHeader, authToken string
}

type cachedSession struct {
	session   *sdkmcp.ClientSession
	expiresAt time.Time
}

// Client speaks MCP to a remote HTTP endpoint via the official SDK, behind
// the shared SSRF guard.
type Client struct {
	guard *netguard.Guard

	mu       sync.Mutex
	sessions map[sessionKey]*cachedSession
}

// NewClient builds a Client behind the given SSRF guard.
func NewClient(guard *netguard.Guard) *Client {
	return &Client{guard: guard, sessions: map[sessionKey]*cachedSession{}}
}

// ---------------------------------------------------------------------------
// SSRF-guarded HTTP client
// ---------------------------------------------------------------------------

// guardedTransport routes every request the SDK issues through the shared
// SSRF guard (URL allow-list + pinned-IP redial, redirect re-validation) and
// attaches the toolset's auth header. base must NOT itself use a
// guardedTransport — guard.DoResponse calls base.Do internally, so reusing
// the same RoundTripper there would recurse.
type guardedTransport struct {
	guard                 *netguard.Guard
	base                  *http.Client
	authHeader, authToken string
}

func (t *guardedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.authHeader != "" && t.authToken != "" {
		req.Header.Set(t.authHeader, t.authToken)
	}
	return t.guard.DoResponse(t.base, req)
}

// guardedHTTPClient builds the *http.Client handed to an SDK transport.
// baseTimeout bounds each individual request the base client issues:
// requestTimeout for streamable HTTP (every request is a single POST), 0
// (unbounded, caller-context-bound only) for the legacy transport's
// long-lived GET stream.
func (c *Client) guardedHTTPClient(authHeader, authToken string, baseTimeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &guardedTransport{
			guard:      c.guard,
			base:       &http.Client{Timeout: baseTimeout},
			authHeader: authHeader,
			authToken:  authToken,
		},
	}
}

// ---------------------------------------------------------------------------
// session cache + connect
// ---------------------------------------------------------------------------

func newSDKClient() *sdkmcp.Client {
	return sdkmcp.NewClient(&sdkmcp.Implementation{Name: "agent-tale", Version: "1.0.0"}, nil)
}

func (c *Client) connect(ctx context.Context, kind, endpoint, authHeader, authToken string) (*sdkmcp.ClientSession, error) {
	var transport sdkmcp.Transport
	switch kind {
	case TransportHTTP:
		transport = &sdkmcp.StreamableClientTransport{
			Endpoint:             endpoint,
			HTTPClient:           c.guardedHTTPClient(authHeader, authToken, requestTimeout),
			DisableStandaloneSSE: true, // request/response only — this facade owns reconnects, not a background push channel
			MaxRetries:           -1,   // this facade owns the one-shot reconnect-on-session-loss, not the SDK's own retry loop
		}
	case TransportSSE:
		transport = &sdkmcp.SSEClientTransport{
			Endpoint:   endpoint,
			HTTPClient: c.guardedHTTPClient(authHeader, authToken, 0),
		}
	default:
		return nil, fmt.Errorf("mcp: unknown transport %q", kind)
	}
	return newSDKClient().Connect(ctx, transport, &sdkmcp.ClientSessionOptions{ProtocolVersion: initProtocolVersion})
}

// session returns a live session for key, reusing a cached one when it has
// not expired.
func (c *Client) session(ctx context.Context, kind, endpoint, authHeader, authToken string) (*sdkmcp.ClientSession, error) {
	key := sessionKey{endpoint, kind, authHeader, authToken}

	c.mu.Lock()
	if e, ok := c.sessions[key]; ok {
		if time.Now().Before(e.expiresAt) {
			s := e.session
			c.mu.Unlock()
			return s, nil
		}
		delete(c.sessions, key)
		c.mu.Unlock()
		_ = e.session.Close()
	} else {
		c.mu.Unlock()
	}

	sess, err := c.connect(ctx, kind, endpoint, authHeader, authToken)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.sessions[key] = &cachedSession{session: sess, expiresAt: time.Now().Add(sessionTTL)}
	c.mu.Unlock()
	return sess, nil
}

// dropSession discards a cached session (e.g. after ErrSessionMissing) and
// closes it. A concurrent caller may already have replaced it; that is fine,
// this only removes the entry it saw.
func (c *Client) dropSession(kind, endpoint, authHeader, authToken string) {
	key := sessionKey{endpoint, kind, authHeader, authToken}
	c.mu.Lock()
	e, ok := c.sessions[key]
	if ok {
		delete(c.sessions, key)
	}
	c.mu.Unlock()
	if ok {
		_ = e.session.Close()
	}
}

// withSession runs fn against a live session, and — only when fn fails with
// mcp.ErrSessionMissing — drops the cached session and retries exactly once
// against a fresh one. Any other error, or a second failure, is returned as-is.
func withSession[T any](ctx context.Context, c *Client, kind, endpoint, authHeader, authToken string, fn func(*sdkmcp.ClientSession) (T, error)) (T, error) {
	var zero T
	sess, err := c.session(ctx, kind, endpoint, authHeader, authToken)
	if err != nil {
		return zero, err
	}
	res, err := fn(sess)
	if err == nil {
		return res, nil
	}
	if !errors.Is(err, sdkmcp.ErrSessionMissing) {
		return zero, err
	}
	c.dropSession(kind, endpoint, authHeader, authToken)
	sess, err = c.session(ctx, kind, endpoint, authHeader, authToken)
	if err != nil {
		return zero, err
	}
	return fn(sess)
}

// ---------------------------------------------------------------------------
// wire <-> local type conversion
// ---------------------------------------------------------------------------

func convertTools(in []*sdkmcp.Tool) []Tool {
	out := make([]Tool, 0, len(in))
	for _, t := range in {
		if t == nil {
			continue
		}
		schema, err := json.Marshal(t.InputSchema)
		if err != nil {
			schema = json.RawMessage(`{}`)
		}
		out = append(out, Tool{Name: t.Name, Description: t.Description, InputSchema: schema})
	}
	return out
}

// convertResult re-encodes the SDK's CallToolResult (Content is a []Content
// interface, e.g. *TextContent) into this package's CallResult, whose
// ContentBlock{Type, Text} tags match the same wire shape.
func convertResult(res *sdkmcp.CallToolResult) (*CallResult, error) {
	raw, err := json.Marshal(res)
	if err != nil {
		return nil, fmt.Errorf("mcp tools/call: invalid result: %w", err)
	}
	var out CallResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("mcp tools/call: invalid result: %w", err)
	}
	return &out, nil
}

// ---------------------------------------------------------------------------
// public API
// ---------------------------------------------------------------------------

// Introspect performs the initialize + tools/list handshake and returns the
// server's self-reported name and tool list, auto-detecting the transport.
func (c *Client) Introspect(ctx context.Context, url, authHeader, authToken string) (*ServerProfile, error) {
	return c.IntrospectWithTransport(ctx, url, authHeader, authToken, TransportAuto)
}

// IntrospectWithTransport is Introspect with an explicit transport:
// "auto" (default), "http" (plain JSON / streamable HTTP) or "sse" (legacy).
// The returned ServerProfile.Transport reports which transport succeeded, so
// the caller can persist it and skip detection next time.
func (c *Client) IntrospectWithTransport(ctx context.Context, url, authHeader, authToken, transport string) (*ServerProfile, error) {
	switch normalizeTransport(transport) {
	case TransportHTTP:
		return c.introspect(ctx, TransportHTTP, url, authHeader, authToken)
	case TransportSSE:
		return c.introspect(ctx, TransportSSE, url, authHeader, authToken)
	default:
		profile, httpErr := c.introspect(ctx, TransportHTTP, url, authHeader, authToken)
		if httpErr == nil {
			return profile, nil
		}
		profile, sseErr := c.introspect(ctx, TransportSSE, url, authHeader, authToken)
		if sseErr == nil {
			return profile, nil
		}
		return nil, fmt.Errorf("%w (legacy SSE fallback: %v)", httpErr, sseErr)
	}
}

func (c *Client) introspect(ctx context.Context, kind, endpoint, authHeader, authToken string) (*ServerProfile, error) {
	sess, err := c.session(ctx, kind, endpoint, authHeader, authToken)
	if err != nil {
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}

	tools, err := withSession(ctx, c, kind, endpoint, authHeader, authToken, func(s *sdkmcp.ClientSession) ([]*sdkmcp.Tool, error) {
		var all []*sdkmcp.Tool
		cursor := ""
		for {
			res, err := s.ListTools(ctx, &sdkmcp.ListToolsParams{Cursor: cursor})
			if err != nil {
				return nil, err
			}
			all = append(all, res.Tools...)
			if res.NextCursor == "" {
				break
			}
			cursor = res.NextCursor
		}
		return all, nil
	})
	if err != nil {
		return nil, fmt.Errorf("mcp tools/list: %w", err)
	}

	name := ""
	if ir := sess.InitializeResult(); ir != nil && ir.ServerInfo != nil {
		name = ir.ServerInfo.Name
	}
	return &ServerProfile{Name: name, Tools: convertTools(tools), Transport: kind}, nil
}

// CallTool invokes one tool on the remote server, auto-detecting the transport.
func (c *Client) CallTool(ctx context.Context, url, authHeader, authToken, name string, args map[string]any) (*CallResult, error) {
	return c.CallToolWithTransport(ctx, url, authHeader, authToken, name, args, TransportAuto)
}

// CallToolWithTransport is CallTool with an explicit transport
// ("auto" | "http" | "sse").
func (c *Client) CallToolWithTransport(ctx context.Context, url, authHeader, authToken, name string, args map[string]any, transport string) (*CallResult, error) {
	if args == nil {
		args = map[string]any{}
	}
	switch normalizeTransport(transport) {
	case TransportHTTP:
		return c.callTool(ctx, TransportHTTP, url, authHeader, authToken, name, args)
	case TransportSSE:
		return c.callTool(ctx, TransportSSE, url, authHeader, authToken, name, args)
	default:
		res, httpErr := c.callTool(ctx, TransportHTTP, url, authHeader, authToken, name, args)
		if httpErr == nil {
			return res, nil
		}
		res, sseErr := c.callTool(ctx, TransportSSE, url, authHeader, authToken, name, args)
		if sseErr == nil {
			return res, nil
		}
		return nil, fmt.Errorf("%w (legacy SSE fallback: %v)", httpErr, sseErr)
	}
}

func (c *Client) callTool(ctx context.Context, kind, endpoint, authHeader, authToken, name string, args map[string]any) (*CallResult, error) {
	res, err := withSession(ctx, c, kind, endpoint, authHeader, authToken, func(s *sdkmcp.ClientSession) (*sdkmcp.CallToolResult, error) {
		return s.CallTool(ctx, &sdkmcp.CallToolParams{Name: name, Arguments: args})
	})
	if err != nil {
		return nil, err
	}
	return convertResult(res)
}

func normalizeTransport(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case TransportHTTP, "streamable", "streamable_http", "json":
		return TransportHTTP
	case TransportSSE, "legacy", "http_sse":
		return TransportSSE
	default:
		return TransportAuto
	}
}
