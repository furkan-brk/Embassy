package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The node end to end (EPIC 4): spec from the upstream's well-known path →
// catalogue (consignee tools Confidential) → /mcp on the SDK with a bearer.
func TestNodeTools_EndToEnd(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "dev", "embassy", "wms-sim", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/openapi.json" {
			_, _ = w.Write(spec)
			return
		}
		if r.Header.Get("X-Api-Key") != "k-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"sku":"` + r.URL.Query().Get("sku") + `","qty":7}`))
	}))
	defer upstream.Close()
	t.Setenv("EMBASSY_UPSTREAM_AUTH_HEADER", "X-Api-Key")
	t.Setenv("EMBASSY_UPSTREAM_AUTH_VALUE", "k-123")
	t.Setenv("ALLOWED_TOOL_CIDRS", "")

	guard := toolGuard(upstream.URL) // 127.0.0.1 allowed implicitly as the configured upstream
	raw, err := loadSpecRaw(context.Background(), upstream.URL, guard)
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := toolgate.Import(raw)
	if err != nil {
		t.Fatal(err)
	}
	audit := gateway.NewMemoryAuditRecorder()
	gate, err := newToolGate(context.Background(), upstream.URL, t.TempDir(), raw, guard, audit, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := &baseHandler{name: "wms", upstream: upstream.URL, doc: doc, gate: gate}

	srv := httptest.NewServer(serveSDKMCP(h, "node-token"))
	defer srv.Close()

	// No bearer → 401 with a challenge.
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(resp.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Fatalf("unauthenticated: %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "e2e", Version: "1"}, nil)
	sess, err := client.Connect(context.Background(), &sdkmcp.StreamableClientTransport{Endpoint: srv.URL,
		HTTPClient: &http.Client{Transport: bearerRT{"node-token"}}}, &sdkmcp.ClientSessionOptions{ProtocolVersion: "2025-06-18"})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	list, err := sess.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range list.Tools {
		names = append(names, tl.Name)
	}
	if strings.Join(names, ",") != "describe_project,get_low_stock,get_stock" {
		t.Fatalf("tools = %v (consignee tools must be hidden)", names)
	}
	res, err := sess.CallTool(context.Background(), &sdkmcp.CallToolParams{Name: "get_stock", Arguments: map[string]any{"sku": "S1"}})
	if err != nil || res.IsError {
		t.Fatalf("call: %+v %v", res, err)
	}
	if txt := res.Content[0].(*sdkmcp.TextContent).Text; !strings.Contains(txt, `"qty":7`) {
		t.Fatalf("credential not applied or wrong body: %s", txt)
	}
	// The catalogue decision is audited.
	found := false
	for _, ev := range audit.Events() {
		if ev.EventType == toolgate.EventToolsImported {
			found = true
		}
	}
	if !found {
		t.Fatal("bootstrap not audited")
	}
	var _ = openapi.Tool{}
}

type bearerRT struct{ token string }

func (b bearerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func TestUpstreamCIDRs_NeverMetadata(t *testing.T) {
	if got := upstreamCIDRs("http://169.254.169.254/"); len(got) != 0 {
		t.Fatalf("metadata allowed implicitly: %v", got)
	}
	if got := upstreamCIDRs("http://10.0.0.7:8080"); len(got) != 1 || got[0] != "10.0.0.7/32" {
		t.Fatalf("upstream cidr: %v", got)
	}
	if got := upstreamCIDRs("::not a url"); len(got) != 0 {
		t.Fatalf("garbage: %v", got)
	}
}
