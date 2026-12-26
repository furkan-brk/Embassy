package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/netguard"
)

// testGuard permits loopback so httptest servers are reachable through the
// SSRF boundary the client always goes through.
func testGuard() *netguard.Guard {
	return netguard.New([]string{"127.0.0.0/8", "::1/128"})
}

func decodeReq(t *testing.T, r *http.Request) Request {
	t.Helper()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode request %q: %v", body, err)
	}
	return req
}

func writeJSON(w http.ResponseWriter, id json.RawMessage, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Response{JSONRPC: "2.0", ID: id, Result: result})
}

func writeSSE(w http.ResponseWriter, id json.RawMessage, result any) {
	payload, _ := json.Marshal(Response{JSONRPC: "2.0", ID: id, Result: result})
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	// A keep-alive comment and an unrelated notification first: both must be
	// skipped rather than mistaken for the answer.
	fmt.Fprint(w, ": keep-alive\n\n")
	fmt.Fprint(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\n")
	fmt.Fprintf(w, "event: message\ndata: %s\n\n", payload)
}

var toolsListResult = map[string]any{
	"tools": []map[string]any{
		{"name": "ping", "description": "pings", "inputSchema": map[string]any{"type": "object"}},
	},
}

// --- plain JSON (regression: the path mcpbase-service uses today) ----------

func TestIntrospect_PlainJSON(t *testing.T) {
	var accepts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accepts = append(accepts, r.Header.Get("Accept"))
		req := decodeReq(t, r)
		switch req.Method {
		case "initialize":
			writeJSON(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "plain"}})
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			writeJSON(w, req.ID, toolsListResult)
		default:
			t.Errorf("unexpected method %q", req.Method)
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	profile, err := c.Introspect(context.Background(), srv.URL, "", "")
	if err != nil {
		t.Fatalf("Introspect: %v", err)
	}
	if profile.Name != "plain" || len(profile.Tools) != 1 || profile.Tools[0].Name != "ping" {
		t.Fatalf("unexpected profile %+v", profile)
	}
	if profile.Transport != TransportHTTP {
		t.Fatalf("transport = %q, want %q", profile.Transport, TransportHTTP)
	}
	for _, a := range accepts {
		if !strings.Contains(a, "text/event-stream") || !strings.Contains(a, "application/json") {
			t.Fatalf("Accept header %q must offer both json and event-stream", a)
		}
	}
}

func TestCallTool_PlainJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		switch req.Method {
		case "initialize":
			writeJSON(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "plain"}})
		case "tools/call":
			writeJSON(w, req.ID, TextResult("pong", false))
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	res, err := c.CallTool(context.Background(), srv.URL, "", "", "ping", nil)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if len(res.Content) != 1 || res.Content[0].Text != "pong" {
		t.Fatalf("unexpected result %+v", res)
	}
}

// --- streamable HTTP -------------------------------------------------------

func TestIntrospect_SSEFramedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		switch req.Method {
		case "initialize":
			writeSSE(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "streamable"}})
		case "tools/list":
			writeSSE(w, req.ID, toolsListResult)
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	profile, err := c.Introspect(context.Background(), srv.URL, "", "")
	if err != nil {
		t.Fatalf("Introspect: %v", err)
	}
	if profile.Name != "streamable" || len(profile.Tools) != 1 {
		t.Fatalf("unexpected profile %+v", profile)
	}
}

// TestSessionHeader_CarriedAndInitializedNotification: the server-issued
// Mcp-Session-Id is carried on every later request, notifications/initialized
// is sent once the handshake completes, and a second Introspect against the
// same client reuses the cached session instead of re-handshaking.
//
// The exact Mcp-Protocol-Version value is not asserted byte-for-byte (that is
// the SDK's business, not this facade's public contract) — only that it is
// always present and one of the two values this exchange can produce: the
// version this client sends on initialize, or the version our own server.go
// echoes back in the initialize result.
func TestSessionHeader_CarriedAndInitializedNotification(t *testing.T) {
	var (
		mu       sync.Mutex
		seen     []string // "method:session"
		notified bool
		inits    int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		mu.Lock()
		seen = append(seen, req.Method+":"+r.Header.Get("Mcp-Session-Id"))
		if req.Method == "initialize" {
			inits++
		}
		if req.Method == "notifications/initialized" {
			notified = true
		}
		mu.Unlock()
		// The SDK does not send this header on the very first "initialize"
		// request (no version is negotiated yet); every later request on the
		// session must carry one of the two versions this exchange can produce.
		if pv := r.Header.Get("Mcp-Protocol-Version"); req.Method != "initialize" && pv != initProtocolVersion && pv != ProtocolVersion {
			t.Errorf("unexpected Mcp-Protocol-Version %q on %s", pv, req.Method)
		}
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "sess-1")
			writeSSE(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "sessioned"}})
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			if r.Header.Get("Mcp-Session-Id") != "sess-1" {
				t.Errorf("tools/list without session header")
			}
			writeSSE(w, req.ID, toolsListResult)
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	if _, err := c.Introspect(context.Background(), srv.URL, "", ""); err != nil {
		t.Fatalf("Introspect: %v", err)
	}
	if _, err := c.Introspect(context.Background(), srv.URL, "", ""); err != nil {
		t.Fatalf("second Introspect: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !notified {
		t.Fatalf("notifications/initialized was never sent; saw %v", seen)
	}
	if inits != 1 {
		t.Fatalf("initialize called %d times, want 1 (session should be cached and reused); saw %v", inits, seen)
	}
}

func TestCallTool_ReinitializesOnceWhenSessionDropped(t *testing.T) {
	var (
		mu      sync.Mutex
		inits   int
		calls   int
		session = "sess-A"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		mu.Lock()
		defer mu.Unlock()
		switch req.Method {
		case "initialize":
			inits++
			session = fmt.Sprintf("sess-%d", inits)
			w.Header().Set("Mcp-Session-Id", session)
			writeSSE(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "flaky"}})
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/call":
			calls++
			if calls == 1 { // pretend the session evaporated
				// A bare 404 (no JSON-RPC body) is what the SDK's transport
				// recognizes as ErrSessionMissing; a 404 that also decodes as a
				// JSON-RPC error response is treated as an ordinary rejected
				// call instead (see streamable.go's checkResponse — the
				// JSON-RPC-error branch is checked first).
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if r.Header.Get("Mcp-Session-Id") != session {
				t.Errorf("retry used stale session %q", r.Header.Get("Mcp-Session-Id"))
			}
			writeSSE(w, req.ID, TextResult("pong", false))
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	res, err := c.CallTool(context.Background(), srv.URL, "", "", "ping", nil)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.Content[0].Text != "pong" {
		t.Fatalf("unexpected result %+v", res)
	}
	mu.Lock()
	defer mu.Unlock()
	if inits != 2 || calls != 2 {
		t.Fatalf("want exactly one re-initialize (inits=2 calls=2), got inits=%d calls=%d", inits, calls)
	}
}

func TestCallTool_SessionFailureRetriesOnlyOnce(t *testing.T) {
	var mu sync.Mutex
	var inits, calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		mu.Lock()
		defer mu.Unlock()
		switch req.Method {
		case "initialize":
			inits++
			w.Header().Set("Mcp-Session-Id", fmt.Sprintf("s%d", inits))
			writeSSE(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "always-broken"}})
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/call":
			calls++
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	if _, err := c.CallToolWithTransport(context.Background(), srv.URL, "", "", "ping", nil, TransportHTTP); err == nil {
		t.Fatal("expected an error after the second failure")
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 2 {
		t.Fatalf("tools/call attempts = %d, want 2 (no infinite retry)", calls)
	}
}

// --- legacy HTTP+SSE -------------------------------------------------------

// legacyServer implements the old transport: GET /sse announces a POST
// endpoint, POSTs are answered on the open stream.
type legacyServer struct {
	mu      sync.Mutex
	outbox  chan string
	postHit int
}

func newLegacyServer(t *testing.T) (*httptest.Server, *legacyServer) {
	t.Helper()
	ls := &legacyServer{outbox: make(chan string, 8)}
	mux := http.NewServeMux()
	mux.HandleFunc("/sse", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("test server cannot flush")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "event: endpoint\ndata: /messages/?session_id=abc\n\n")
		flusher.Flush()
		for {
			select {
			case msg := <-ls.outbox:
				fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/messages/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("session_id") != "abc" {
			t.Errorf("POST without the announced session_id: %s", r.URL)
		}
		req := decodeReq(t, r)
		ls.mu.Lock()
		ls.postHit++
		ls.mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
		if len(req.ID) == 0 { // notification
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "legacy"}}
		case "tools/list":
			result = toolsListResult
		case "tools/call":
			result = TextResult("legacy-pong", false)
		}
		payload, _ := json.Marshal(Response{JSONRPC: "2.0", ID: req.ID, Result: result})
		ls.outbox <- string(payload)
	})
	return httptest.NewServer(mux), ls
}

func TestIntrospect_LegacySSE(t *testing.T) {
	srv, _ := newLegacyServer(t)
	defer srv.Close()

	c := NewClient(testGuard())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	profile, err := c.IntrospectWithTransport(ctx, srv.URL+"/sse", "", "", TransportSSE)
	if err != nil {
		t.Fatalf("IntrospectWithTransport(sse): %v", err)
	}
	if profile.Name != "legacy" || len(profile.Tools) != 1 || profile.Tools[0].Name != "ping" {
		t.Fatalf("unexpected profile %+v", profile)
	}
	if profile.Transport != TransportSSE {
		t.Fatalf("transport = %q, want %q", profile.Transport, TransportSSE)
	}
}

func TestCallTool_LegacySSE(t *testing.T) {
	srv, _ := newLegacyServer(t)
	defer srv.Close()

	c := NewClient(testGuard())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := c.CallToolWithTransport(ctx, srv.URL+"/sse", "", "", "ping", nil, TransportSSE)
	if err != nil {
		t.Fatalf("CallToolWithTransport(sse): %v", err)
	}
	if res.Content[0].Text != "legacy-pong" {
		t.Fatalf("unexpected result %+v", res)
	}
}

// TestIntrospect_AutoFallsBackToSSE points "auto" at a server whose root only
// speaks the legacy transport: the streamable-HTTP POST fails, and the client
// must recover by dialing the SSE stream.
func TestIntrospect_AutoFallsBackToSSE(t *testing.T) {
	ls := &legacyServer{outbox: make(chan string, 8)}
	var httpPosts int
	var mu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost { // streamable HTTP attempt
			mu.Lock()
			httpPosts++
			mu.Unlock()
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("test server cannot flush")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "event: endpoint\ndata: /messages/?session_id=abc\n\n")
		flusher.Flush()
		for {
			select {
			case msg := <-ls.outbox:
				fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/messages/", func(w http.ResponseWriter, r *http.Request) {
		req := decodeReq(t, r)
		w.WriteHeader(http.StatusAccepted)
		if len(req.ID) == 0 {
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "legacy-auto"}}
		case "tools/list":
			result = toolsListResult
		}
		payload, _ := json.Marshal(Response{JSONRPC: "2.0", ID: req.ID, Result: result})
		ls.outbox <- string(payload)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := NewClient(testGuard())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	profile, err := c.Introspect(ctx, srv.URL+"/", "", "")
	if err != nil {
		t.Fatalf("auto Introspect: %v", err)
	}
	if profile.Name != "legacy-auto" || profile.Transport != TransportSSE {
		t.Fatalf("auto did not resolve to legacy SSE: %+v", profile)
	}
	mu.Lock()
	defer mu.Unlock()
	if httpPosts == 0 {
		t.Fatal("auto never tried streamable HTTP first")
	}
}

func TestAuthHeaderIsSentOnEveryTransport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "secret" {
			t.Errorf("missing auth header on %s", r.URL.Path)
		}
		req := decodeReq(t, r)
		switch req.Method {
		case "initialize":
			writeJSON(w, req.ID, map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "auth"}})
		case "tools/list":
			writeJSON(w, req.ID, toolsListResult)
		}
	}))
	defer srv.Close()

	c := NewClient(testGuard())
	if _, err := c.IntrospectWithTransport(context.Background(), srv.URL, "X-Api-Key", "secret", TransportHTTP); err != nil {
		t.Fatalf("Introspect: %v", err)
	}
}

func TestGuardBlocksNonAllowlistedHost(t *testing.T) {
	// A guard with no allow-list must refuse loopback: the SSRF boundary still
	// applies on the new transports, not just the old plain-JSON path.
	c := NewClient(netguard.New(nil))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	if _, err := c.IntrospectWithTransport(context.Background(), srv.URL, "", "", TransportHTTP); err == nil {
		t.Fatal("streamable HTTP bypassed the SSRF guard")
	}
	if _, err := c.IntrospectWithTransport(context.Background(), srv.URL, "", "", TransportSSE); err == nil {
		t.Fatal("legacy SSE bypassed the SSRF guard")
	}
}
