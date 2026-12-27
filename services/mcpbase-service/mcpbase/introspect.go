// Reads what a server offers, from its OpenAPI document or its MCP tool
// list.

package mcpbase

// introspect.go builds a ProjectProfile for one registered MCP base ("elçilik").
// Primary path: the MCP handshake (initialize + tools/list) against McpURL —
// each tool becomes an endpoint, tool descriptions become features, and a
// well-known `describe_project` tool (served by cmd/mcpbase) can enrich the
// name/feature list. Fallback path: when the MCP endpoint fails and the base
// has a plain BaseURL, the well-known OpenAPI locations are probed (moved from
// the retired casebridge package).
//
// This file imports only leaf utilities (pkg/mcp, pkg/netguard,
// embassy-service/embassy/openapi) — never the bridge itself.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
)

// specFetchLimit caps a single spec download (mirrors embassy's limit).
const specFetchLimit = 2 << 20 // 2 MiB

// describeToolName is the well-known self-description tool cmd/mcpbase serves.
const describeToolName = "describe_project"

// pathfinderToolName is the well-known discovery tool cmd/mcpbase serves when a
// PATHFINDER_* (legacy DISCOVER_*) source is enabled. legacyDiscoverToolName is
// its pre-rename name: embassies built before the rename only answer to it, so
// DiscoverServices falls back to it when the new name is unknown.
const (
	pathfinderToolName     = "pathfinder_discover"
	legacyDiscoverToolName = "discover_services"
)

// wellKnownSpecPaths are probed in order; the first parseable document wins.
// Canonical list lives in shared/pkg/discovery so the platform, the discovery
// engine, and the on-prem binary can't drift.
var wellKnownSpecPaths = discovery.WellKnownSpecPaths

// ProfileEndpoint is one operation discovered on a project's surface. For an
// MCP base the Method is "MCP" and Path is the tool name; for an OpenAPI
// fallback it is the HTTP method + path template.
type ProfileEndpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Auth   string `json:"auth"`
}

// ProjectProfile is the introspected shape of one project, used to build a
// Case input.
type ProjectProfile struct {
	Name      string            `json:"name"`
	BaseURL   string            `json:"base_url"`
	SpecURL   string            `json:"spec_url"`
	Features  []string          `json:"features"`
	Endpoints []ProfileEndpoint `json:"endpoints"`
}

// Introspector resolves a McpBase into a ProjectProfile. Constructed once and
// shared (both clients are concurrency-safe).
type Introspector struct {
	guard *netguard.Guard
	mcp   *mcp.Client
	http  *http.Client
}

// NewIntrospector builds an Introspector behind the shared SSRF guard. The
// guard's allow-list (config.AllowedToolCIDRs) is how operators re-permit
// their on-prem ranges.
func NewIntrospector(guard *netguard.Guard) *Introspector {
	return &Introspector{
		guard: guard,
		mcp:   mcp.NewClient(guard),
		http:  &http.Client{Timeout: 15 * time.Second},
	}
}

// Introspect profiles one base: MCP first, OpenAPI fallback second. The
// decrypted auth token (may be "") is passed by the caller — the introspector
// never touches the DB or the encryption key.
func (in *Introspector) Introspect(ctx context.Context, base *models.McpBase, authToken string) (*ProjectProfile, error) {
	mcpErr := fmt.Errorf("no mcp_url configured")
	if strings.TrimSpace(base.McpURL) != "" {
		profile, err := in.fetchMCPProfile(ctx, base, authToken)
		if err == nil {
			return profile, nil
		}
		mcpErr = err
	}
	if strings.TrimSpace(base.BaseURL) != "" {
		profile, err := in.FetchOpenAPIProfile(base.BaseURL)
		if err == nil {
			return profile, nil
		}
		return nil, fmt.Errorf("mcp: %v; openapi fallback: %v", mcpErr, err)
	}
	return nil, mcpErr
}

// DiscoverServices calls the base's Pathfinder MCP tool (pathfinder_discover,
// falling back to the legacy discover_services on a pre-rename embassy) and
// decodes the candidate list. The tool exists only on an embassy with a
// discovery source enabled; a base without it returns an error the handler
// surfaces as an empty result ("discovery not enabled on this embassy"). The
// introspector never touches the DB or the encryption key — the caller passes
// the decrypted token. The candidates are untrusted embassy output: they are
// returned for display only and never registered here.
func (in *Introspector) DiscoverServices(ctx context.Context, base *models.McpBase, authToken string) ([]discovery.Candidate, error) {
	if strings.TrimSpace(base.McpURL) == "" {
		return nil, fmt.Errorf("discovery requires an mcp_url")
	}
	tool := pathfinderToolName
	res, err := in.mcp.CallTool(ctx, base.McpURL, base.AuthHeader, authToken, tool, nil)
	if err == nil && isUnknownTool(res) {
		tool = legacyDiscoverToolName
		res, err = in.mcp.CallTool(ctx, base.McpURL, base.AuthHeader, authToken, tool, nil)
	}
	if err != nil {
		return nil, err
	}
	if res == nil || len(res.Content) == 0 {
		return nil, nil
	}
	if res.IsError {
		return nil, fmt.Errorf("%s: %s", tool, res.Content[0].Text)
	}
	var candidates []discovery.Candidate
	if err := json.Unmarshal([]byte(res.Content[0].Text), &candidates); err != nil {
		return nil, fmt.Errorf("%s: invalid result: %w", tool, err)
	}
	return candidates, nil
}

// isUnknownTool reports whether an embassy answered "unknown tool: <name>" —
// what cmd/mcpbase returns for a tool it does not serve, i.e. a pre-rename
// embassy asked for pathfinder_discover. Any other error (including
// "discovery is not enabled") is final and must not trigger the fallback.
func isUnknownTool(res *mcp.CallResult) bool {
	return res != nil && res.IsError && len(res.Content) > 0 &&
		strings.HasPrefix(res.Content[0].Text, "unknown tool")
}

// ListMCPTools runs the MCP handshake and returns the raw tool list — the
// server-side proxy's read half. Unlike fetchMCPProfile it does not flatten
// into a ProjectProfile; the caller wants the tools themselves.
func (in *Introspector) ListMCPTools(ctx context.Context, base *models.McpBase, authToken string) ([]mcp.Tool, error) {
	if strings.TrimSpace(base.McpURL) == "" {
		return nil, fmt.Errorf("this base has no mcp_url on record")
	}
	server, err := in.mcp.Introspect(ctx, base.McpURL, base.AuthHeader, authToken)
	if err != nil {
		return nil, err
	}
	return server.Tools, nil
}

// CallMCPTool invokes one tool on the base — the server-side proxy's write
// half. authToken is used for this one call and never returned to the caller.
func (in *Introspector) CallMCPTool(ctx context.Context, base *models.McpBase, authToken, name string, args map[string]any) (*mcp.CallResult, error) {
	if strings.TrimSpace(base.McpURL) == "" {
		return nil, fmt.Errorf("this base has no mcp_url on record")
	}
	return in.mcp.CallTool(ctx, base.McpURL, base.AuthHeader, authToken, name, args)
}

// fetchMCPProfile runs the MCP handshake and flattens the tool list.
func (in *Introspector) fetchMCPProfile(ctx context.Context, base *models.McpBase, authToken string) (*ProjectProfile, error) {
	server, err := in.mcp.Introspect(ctx, base.McpURL, base.AuthHeader, authToken)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(server.Name)
	if name == "" {
		name = base.Name
	}
	p := &ProjectProfile{Name: name, BaseURL: base.McpURL}
	featSeen := map[string]bool{}
	hasDescribe := false
	for _, t := range server.Tools {
		if t.Name == describeToolName {
			hasDescribe = true
			continue
		}
		p.Endpoints = append(p.Endpoints, ProfileEndpoint{Method: "MCP", Path: t.Name})
		feat := strings.TrimSpace(t.Description)
		if feat == "" {
			feat = strings.TrimSpace(t.Name)
		}
		if feat != "" && !featSeen[feat] {
			featSeen[feat] = true
			p.Features = append(p.Features, feat)
		}
	}

	// Optional enrichment: cmd/mcpbase serves describe_project returning
	// {"name":"...","features":[...]}. Best-effort — a failure keeps the
	// tools/list-derived profile.
	if hasDescribe {
		if res, err := in.mcp.CallTool(ctx, base.McpURL, base.AuthHeader, authToken, describeToolName, nil); err == nil {
			mergeDescription(p, res, featSeen)
		}
	}
	return p, nil
}

// mergeDescription folds a describe_project result into the profile.
func mergeDescription(p *ProjectProfile, res *mcp.CallResult, featSeen map[string]bool) {
	if res == nil || res.IsError || len(res.Content) == 0 {
		return
	}
	var desc struct {
		Name     string   `json:"name"`
		Features []string `json:"features"`
	}
	if err := json.Unmarshal([]byte(res.Content[0].Text), &desc); err != nil {
		return
	}
	if n := strings.TrimSpace(desc.Name); n != "" {
		p.Name = n
	}
	for _, f := range desc.Features {
		f = strings.TrimSpace(f)
		if f != "" && !featSeen[f] {
			featSeen[f] = true
			p.Features = append(p.Features, f)
		}
	}
}

// FetchOpenAPIProfile probes baseURL's well-known spec paths, parses the first
// valid OpenAPI/Swagger document, and derives a feature + endpoint list. The
// fetch is SSRF-guarded; a private/loopback host is rejected before any
// request is made (unless allow-listed).
func (in *Introspector) FetchOpenAPIProfile(baseURL string) (*ProjectProfile, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("empty base url")
	}
	var lastErr error
	for _, p := range wellKnownSpecPaths {
		specURL := base + p
		body, err := in.guard.Fetch(in.http, specURL, specFetchLimit)
		if err != nil {
			lastErr = err
			continue
		}
		doc, err := openapi.Parse(body)
		if err != nil {
			lastErr = err
			continue
		}
		return profileFromDoc(base, specURL, doc), nil
	}
	if lastErr != nil {
		return nil, fmt.Errorf("no OpenAPI spec found under %s (last error: %v)", base, lastErr)
	}
	return nil, fmt.Errorf("no OpenAPI spec found under %s", base)
}

// profileFromDoc flattens a parsed OpenAPI doc into a ProjectProfile.
// Feature labels prefer the operation description, falling back to its name.
func profileFromDoc(base, specURL string, doc *openapi.Doc) *ProjectProfile {
	name := strings.TrimSpace(doc.Title)
	if name == "" {
		name = base
	}
	p := &ProjectProfile{Name: name, BaseURL: base, SpecURL: specURL}
	featSeen := map[string]bool{}
	for _, t := range doc.Tools {
		p.Endpoints = append(p.Endpoints, ProfileEndpoint{
			Method: t.HTTPMethod,
			Path:   t.PathTemplate,
			// The leaf parser drops security schemes (auth headers are owned by
			// the toolset credential), so auth is left blank for the LLM to note.
			Auth: "",
		})
		feat := strings.TrimSpace(t.Description)
		if feat == "" {
			feat = strings.TrimSpace(t.Name)
		}
		if feat != "" && !featSeen[feat] {
			featSeen[feat] = true
			p.Features = append(p.Features, feat)
		}
	}
	return p
}

// buildCase1Input renders N profiles into the Case 1 (feature compare) input.
func buildCase1Input(profiles []*ProjectProfile) (string, error) {
	projects := make([]map[string]any, 0, len(profiles))
	for _, p := range profiles {
		projects = append(projects, map[string]any{"name": p.Name, "features": p.Features})
	}
	out, err := json.Marshal(map[string]any{"projects": projects})
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// buildCase2Input renders N profiles into the Case 2 (endpoint merge) input,
// reusing the executor's own case2Input shape so the formats can't drift.
func buildCase2Input(profiles []*ProjectProfile) (string, error) {
	inp := case2Input{Projects: make([]projectInput, 0, len(profiles))}
	for _, p := range profiles {
		eps := make([]endpointInput, 0, len(p.Endpoints))
		for _, e := range p.Endpoints {
			eps = append(eps, endpointInput{Method: e.Method, Path: e.Path, Auth: e.Auth})
		}
		inp.Projects = append(inp.Projects, projectInput{Name: p.Name, BaseURL: p.BaseURL, Endpoints: eps})
	}
	out, err := json.Marshal(inp)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
