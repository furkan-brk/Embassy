// mcpbase is the on-prem "elçilik" (embassy) binary: a single static server a
// customer runs next to one project. It parses the project's OpenAPI spec (from
// SPEC_FILE / SPEC_URL, or by probing UPSTREAM_BASE_URL's well-known paths) and
// exposes the API as an MCP server at POST /mcp — tools/list from the spec,
// tools/call forwarded to the upstream, plus a built-in `describe_project`
// tool. No database, no registration handshake, no heartbeat: the platform's
// /check endpoint probes liveness from the other side.
//
// Env:
//
//	PROJECT_NAME       display name reported via describe_project (default: spec title)
//	UPSTREAM_BASE_URL  the local API to expose (required unless a DISCOVER_* source is on)
//	SPEC_FILE          path to an OpenAPI JSON/YAML file (optional)
//	SPEC_URL           URL of the spec (optional; wins over probing)
//	MCP_TOKEN          bearer token the platform must present (optional)
//	PORT               listen port (default 8090)
//
// Discovery (all opt-in; any one enables the discover_services MCP tool):
//
//	DISCOVER_DOCKER               "true" scans the Docker Engine API for containers
//	DISCOVER_DOCKER_HOST          docker endpoint (unix://, npipe://, tcp://; default per-OS)
//	DISCOVER_DOCKER_HOST_GATEWAY  host for a container's published port (default localhost)
//	DISCOVER_SCAN_CIDRS           comma-separated CIDRs to network-scan (own network only)
//	DISCOVER_SCAN_PORTS           comma-separated ports to sweep (default common web ports)
//	DISCOVER_PROJECT_DIR          directory to walk for OpenAPI/Swagger spec files
//	DISCOVER_ALLOW_CIDRS          extra CIDRs to add to the SSRF allow-list
//	DISCOVER_CONCURRENCY          parallel probe/dial cap (default 32)
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/discover"
	"github.com/agenttale/mcpbridge-service/mcpbridge/openapi"
	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/httpserver"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
)

const (
	maxRequestBody  = 2 << 20   // 2 MiB inbound JSON-RPC body
	maxUpstreamBody = 256 << 10 // 256 KiB of upstream response text
	specFetchLimit  = 2 << 20
)

func main() {
	upstream := strings.TrimRight(strings.TrimSpace(os.Getenv("UPSTREAM_BASE_URL")), "/")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	disc := buildDiscoverEngine()

	// UPSTREAM_BASE_URL is required only when this embassy proxies a project.
	// A discovery-only embassy (no upstream) is valid: it serves just
	// discover_services + /health.
	if upstream == "" && !disc.Enabled() {
		log.Fatal("UPSTREAM_BASE_URL is required (or enable a DISCOVER_* source)")
	}

	doc := &openapi.Doc{}
	if upstream != "" {
		loaded, err := loadSpec(upstream)
		if err != nil {
			log.Fatalf("spec load failed: %v", err)
		}
		doc = loaded
	}

	name := strings.TrimSpace(os.Getenv("PROJECT_NAME"))
	if name == "" {
		name = doc.Title
	}
	if name == "" {
		if upstream != "" {
			name = upstream
		} else {
			name = "discovery-embassy"
		}
	}

	h := &baseHandler{
		name:     name,
		upstream: upstream,
		doc:      doc,
		disc:     disc,
		http:     &http.Client{Timeout: 30 * time.Second},
	}
	token := os.Getenv("MCP_TOKEN")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","project":%q,"tools":%d}`, h.name, len(h.doc.Tools))
	})
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if token != "" && r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		resp := mcp.HandleRaw(r.Context(), body, h)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted) // notification
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	log.Printf("mcpbase %q serving %d tools for %s on :%s", name, len(doc.Tools), upstream, port)
	if err := httpserver.New(":"+port, mux).ListenAndServe(); err != nil {
		log.Fatalf("mcpbase error: %v", err)
	}
}

// loadSpec resolves the OpenAPI document: SPEC_FILE > SPEC_URL > probe.
func loadSpec(upstream string) (*openapi.Doc, error) {
	if f := os.Getenv("SPEC_FILE"); f != "" {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		return openapi.Parse(raw)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	if u := os.Getenv("SPEC_URL"); u != "" {
		raw, err := fetch(client, u)
		if err != nil {
			return nil, err
		}
		return openapi.Parse(raw)
	}
	var lastErr error
	for _, p := range discovery.WellKnownSpecPaths {
		raw, err := fetch(client, upstream+p)
		if err != nil {
			lastErr = err
			continue
		}
		doc, err := openapi.Parse(raw)
		if err != nil {
			lastErr = err
			continue
		}
		return doc, nil
	}
	return nil, fmt.Errorf("no OpenAPI spec found under %s (last error: %v)", upstream, lastErr)
}

func fetch(client *http.Client, rawURL string) ([]byte, error) {
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", rawURL, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, specFetchLimit))
}

// baseHandler implements mcp.Handler over the parsed spec + upstream API.
type baseHandler struct {
	name     string
	upstream string
	doc      *openapi.Doc
	disc     *discover.Engine
	http     *http.Client
}

func (h *baseHandler) ServerName() string { return h.name }

// ListTools exposes every parsed operation plus the well-known
// describe_project self-description tool, and — when any discovery source is
// enabled — the discover_services tool.
func (h *baseHandler) ListTools(_ context.Context) ([]mcp.Tool, error) {
	tools := make([]mcp.Tool, 0, len(h.doc.Tools)+2)
	emptySchema := json.RawMessage(`{"type":"object","properties":{}}`)
	tools = append(tools, mcp.Tool{
		Name:        "describe_project",
		Description: "Returns this project's name and feature list",
		InputSchema: emptySchema,
	})
	if h.disc != nil && h.disc.Enabled() {
		tools = append(tools, mcp.Tool{
			Name:        "discover_services",
			Description: "Scans the configured sources (Docker/network/project) and returns candidate services to register",
			InputSchema: emptySchema,
		})
	}
	for _, t := range h.doc.Tools {
		schema, err := json.Marshal(t.InputSchema)
		if err != nil {
			schema = emptySchema
		}
		desc := t.Description
		if desc == "" {
			desc = t.HTTPMethod + " " + t.PathTemplate
		}
		tools = append(tools, mcp.Tool{Name: t.Name, Description: desc, InputSchema: schema})
	}
	return tools, nil
}

// CallTool serves describe_project locally and forwards every other tool to
// the upstream API using the same x-location convention as the platform
// executor: path-template tokens from same-named args, "body" as JSON body,
// the rest as query parameters.
func (h *baseHandler) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	if name == "describe_project" {
		return h.describeProject()
	}
	if name == "discover_services" {
		if h.disc == nil || !h.disc.Enabled() {
			return mcp.TextResult("discovery is not enabled on this embassy", true), nil
		}
		out, err := json.Marshal(h.disc.Run(ctx))
		if err != nil {
			return mcp.TextResult("discovery encode failed: "+err.Error(), true), nil
		}
		return mcp.TextResult(string(out), false), nil
	}

	var def *openapi.Tool
	for i := range h.doc.Tools {
		if h.doc.Tools[i].Name == name {
			def = &h.doc.Tools[i]
			break
		}
	}
	if def == nil {
		return mcp.TextResult("unknown tool: "+name, true), nil
	}

	req, err := h.buildRequest(ctx, def, args)
	if err != nil {
		return mcp.TextResult("request build failed: "+err.Error(), true), nil
	}
	resp, err := h.http.Do(req)
	if err != nil {
		return mcp.TextResult("upstream call failed: "+err.Error(), true), nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBody))

	text := string(body)
	isErr := resp.StatusCode >= 400
	if isErr {
		text = fmt.Sprintf("HTTP %d\n%s", resp.StatusCode, text)
	}
	return mcp.TextResult(text, isErr), nil
}

// describeProject reports the project name and a feature list derived from
// tool descriptions.
func (h *baseHandler) describeProject() (*mcp.CallResult, error) {
	seen := map[string]bool{}
	features := make([]string, 0, len(h.doc.Tools))
	for _, t := range h.doc.Tools {
		f := strings.TrimSpace(t.Description)
		if f == "" {
			f = t.Name
		}
		if f != "" && !seen[f] {
			seen[f] = true
			features = append(features, f)
		}
	}
	out, err := json.Marshal(map[string]any{"name": h.name, "features": features})
	if err != nil {
		return nil, err
	}
	return mcp.TextResult(string(out), false), nil
}

// buildRequest assembles the upstream HTTP request from a tool definition.
func (h *baseHandler) buildRequest(ctx context.Context, def *openapi.Tool, args map[string]any) (*http.Request, error) {
	path := def.PathTemplate
	query := url.Values{}
	var body []byte

	props, _ := def.InputSchema["properties"].(map[string]any)
	for key, val := range args {
		token := "{" + key + "}"
		switch {
		case strings.Contains(path, token):
			path = strings.ReplaceAll(path, token, url.PathEscape(fmt.Sprintf("%v", val)))
		case key == "body":
			raw, err := json.Marshal(val)
			if err != nil {
				return nil, fmt.Errorf("invalid body: %w", err)
			}
			body = raw
		default:
			if _, declared := props[key]; declared {
				query.Set(key, fmt.Sprintf("%v", val))
			}
		}
	}
	if strings.Contains(path, "{") {
		return nil, fmt.Errorf("missing path parameter(s) in %s", path)
	}

	fullURL := h.upstream + path
	if enc := query.Encode(); enc != "" {
		fullURL += "?" + enc
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, def.HTTPMethod, fullURL, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// buildDiscoverEngine reads the opt-in DISCOVER_* env and constructs the
// discovery engine behind an SSRF guard whose allow-list is widened to the
// ranges the operator opted in to scan. Every source is off unless its env is
// set, so an unconfigured embassy hides the discover_services tool entirely.
func buildDiscoverEngine() *discover.Engine {
	cfg := discover.Config{
		Docker:            strings.EqualFold(strings.TrimSpace(os.Getenv("DISCOVER_DOCKER")), "true"),
		DockerHost:        strings.TrimSpace(os.Getenv("DISCOVER_DOCKER_HOST")),
		DockerHostGateway: strings.TrimSpace(os.Getenv("DISCOVER_DOCKER_HOST_GATEWAY")),
		CIDRs:             splitList(os.Getenv("DISCOVER_SCAN_CIDRS")),
		Ports:             parsePorts(os.Getenv("DISCOVER_SCAN_PORTS")),
		ProjectDir:        strings.TrimSpace(os.Getenv("DISCOVER_PROJECT_DIR")),
		Concurrency:       parseInt(os.Getenv("DISCOVER_CONCURRENCY")),
	}

	// Allow-list: the scan CIDRs plus, when Docker is on, the private/loopback
	// ranges containers and their published ports live on. DISCOVER_ALLOW_CIDRS
	// adds any extra ranges the operator needs.
	allow := append([]string{}, cfg.CIDRs...)
	allow = append(allow, splitList(os.Getenv("DISCOVER_ALLOW_CIDRS"))...)
	if cfg.Docker {
		allow = append(allow, "127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16")
	}
	guard := netguard.New(allow)

	return discover.New(cfg, guard)
}

// splitList parses a comma-separated env value into trimmed, non-empty items.
func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parsePorts parses a comma-separated port list; invalid entries are skipped.
func parsePorts(v string) []int {
	var out []int
	for _, part := range splitList(v) {
		if n, err := strconv.Atoi(part); err == nil && n > 0 && n < 65536 {
			out = append(out, n)
		}
	}
	return out
}

func parseInt(v string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(v))
	return n
}
