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
//	UPSTREAM_BASE_URL  the local API to expose (required)
//	SPEC_FILE          path to an OpenAPI JSON/YAML file (optional)
//	SPEC_URL           URL of the spec (optional; wins over probing)
//	MCP_TOKEN          bearer token the platform must present (optional)
//	PORT               listen port (default 8090)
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
	"strings"
	"time"

	"github.com/agenttale/backend/pkg/mcp"
	"github.com/agenttale/backend/services/mcpbridge/openapi"
)

const (
	maxRequestBody  = 2 << 20   // 2 MiB inbound JSON-RPC body
	maxUpstreamBody = 256 << 10 // 256 KiB of upstream response text
	specFetchLimit  = 2 << 20
)

// wellKnownSpecPaths mirrors the platform-side probe list.
var wellKnownSpecPaths = []string{
	"/openapi.json",
	"/swagger.json",
	"/v3/api-docs",
	"/openapi.yaml",
	"/openapi.yml",
	"/swagger.yaml",
	"/api-docs",
	"/api/openapi.json",
	"/.well-known/openapi.json",
}

func main() {
	upstream := strings.TrimRight(strings.TrimSpace(os.Getenv("UPSTREAM_BASE_URL")), "/")
	if upstream == "" {
		log.Fatal("UPSTREAM_BASE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	doc, err := loadSpec(upstream)
	if err != nil {
		log.Fatalf("spec load failed: %v", err)
	}

	name := strings.TrimSpace(os.Getenv("PROJECT_NAME"))
	if name == "" {
		name = doc.Title
	}
	if name == "" {
		name = upstream
	}

	h := &baseHandler{
		name:     name,
		upstream: upstream,
		doc:      doc,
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
	if err := http.ListenAndServe(":"+port, mux); err != nil {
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
	for _, p := range wellKnownSpecPaths {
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
	http     *http.Client
}

func (h *baseHandler) ServerName() string { return h.name }

// ListTools exposes every parsed operation plus the well-known
// describe_project self-description tool.
func (h *baseHandler) ListTools(_ context.Context) ([]mcp.Tool, error) {
	tools := make([]mcp.Tool, 0, len(h.doc.Tools)+1)
	emptySchema := json.RawMessage(`{"type":"object","properties":{}}`)
	tools = append(tools, mcp.Tool{
		Name:        "describe_project",
		Description: "Returns this project's name and feature list",
		InputSchema: emptySchema,
	})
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
