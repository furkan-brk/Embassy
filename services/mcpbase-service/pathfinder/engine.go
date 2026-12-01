// Package pathfinder is the on-prem "elçilik" discovery engine (formerly
// package discover). It scans up to three opt-in sources — Docker containers,
// a project directory, and a list of network CIDRs — and turns each reachable
// service into a discovery.Candidate. The binary (cmd/mcpbase) exposes the
// result as the `pathfinder_discover` MCP tool (legacy alias
// `discover_services`); the platform reads it back with the existing
// mcp.Client.CallTool, so no new transport, auth, or protocol is introduced.
//
// Every source is off by default. The engine talks HTTP only — it never
// mutates a container or writes to a spec file — and every outbound request
// goes through the shared SSRF guard (netguard.Do / DoResponse / DialContext:
// URL checked, redirects re-checked, dial pinned to the re-validated IP),
// whose allow-list the caller widens to the ranges the customer explicitly
// opted in to scan.
package pathfinder

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/safego"
)

const (
	// specFetchLimit caps a single spec download (mirrors embassy's limit).
	specFetchLimit = 2 << 20 // 2 MiB
	// livenessReadLimit caps the body read of the bare liveness GET — only the
	// status matters there.
	livenessReadLimit = 4 << 10 // 4 KiB
	// defaultConcurrency bounds the network sweep's parallel dials.
	defaultConcurrency = 32
	// defaultTimeout is the per-probe HTTP timeout.
	defaultTimeout = 8 * time.Second
)

// defaultScanPorts are swept when the network source is enabled but no explicit
// port list is given — the ports the platform's own services and common dev
// servers listen on.
var defaultScanPorts = []int{80, 3000, 8000, 8080, 8081, 8082, 8083, 8084, 8085, 8090, 9000}

// Config is the engine's opt-in surface. A zero Config discovers nothing.
type Config struct {
	// Docker enables the Docker container scanner.
	Docker bool
	// DockerHost overrides the socket/endpoint (unix://, npipe://, tcp://).
	DockerHost string
	// DockerHostGateway is the host used for a container's published port
	// (default "localhost"). Set to "host.docker.internal" when the engine runs
	// inside a container reaching the host.
	DockerHostGateway string
	// CIDRs enables the network scanner over these ranges (empty = disabled).
	CIDRs []string
	// Ports overrides the swept port list for the network scanner.
	Ports []int
	// ProjectDir enables the project-directory spec scanner ("" = disabled).
	ProjectDir string
	// Concurrency bounds the network sweep (default 32).
	Concurrency int
	// Timeout is the per-probe HTTP timeout (default 8s).
	Timeout time.Duration
}

// Engine runs the configured sources and merges their candidates.
type Engine struct {
	cfg   Config
	guard *netguard.Guard
	mcp   *mcp.Client
	http  *http.Client
}

// New builds an Engine behind the given SSRF guard. The guard's allow-list is
// how the operator re-permits the private/loopback ranges discovery needs
// (containers and LAN services resolve to blocked-by-default addresses).
func New(cfg Config, guard *netguard.Guard) *Engine {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = defaultConcurrency
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.DockerHostGateway == "" {
		cfg.DockerHostGateway = "localhost"
	}
	if len(cfg.Ports) == 0 {
		cfg.Ports = defaultScanPorts
	}
	return &Engine{
		cfg:   cfg,
		guard: guard,
		mcp:   mcp.NewClient(guard),
		http:  &http.Client{Timeout: cfg.Timeout},
	}
}

// Enabled reports whether any source is switched on. When false the binary
// omits the pathfinder_discover tool entirely.
func (e *Engine) Enabled() bool {
	return e.cfg.Docker || len(e.cfg.CIDRs) > 0 || strings.TrimSpace(e.cfg.ProjectDir) != ""
}

// Request is an operator's scan request (IMCPAdminService.DiscoverServices):
// ranges to sweep (empty = the configured ones) and whether to ask the
// container runtime.
type Request struct {
	CIDRs  []string
	Docker bool
}

// ErrDockerOff: the request asks for the container runtime but the node was
// not configured with PATHFINDER_DOCKER.
var ErrDockerOff = errors.New("pathfinder: container discovery is not enabled on this node (PATHFINDER_DOCKER)")

// CheckRanges refuses any range that does not lie entirely inside the
// guard's allow-list (ALLOWED_TOOL_CIDRS, NFR-X7) with
// embassyports.ErrRangeNotAllowed — before a single packet is sent.
func (e *Engine) CheckRanges(cidrs []string) error {
	for _, c := range cidrs {
		ok, err := e.guard.CoversCIDR(AsCIDR(c))
		if err != nil {
			return fmt.Errorf("%w: %v", embassyports.ErrRangeNotAllowed, err)
		}
		if !ok {
			return fmt.Errorf("%w: %s", embassyports.ErrRangeNotAllowed, c)
		}
	}
	return nil
}

// AsCIDR turns a bare IP into a host-length CIDR; anything else is returned
// unchanged.
func AsCIDR(c string) string {
	c = strings.TrimSpace(c)
	if strings.Contains(c, "/") {
		return c
	}
	if ip := net.ParseIP(c); ip != nil {
		if ip.To4() != nil {
			return ip.String() + "/32"
		}
		return ip.String() + "/128"
	}
	return c
}

// RunRequest scans what req asks for: the given ranges (each must lie
// inside the allow-list) and/or the container runtime. It only proposes
// candidates; nothing is imported (FR-M2).
func (e *Engine) RunRequest(ctx context.Context, req Request) ([]discovery.Candidate, error) {
	cidrs := req.CIDRs
	if len(cidrs) == 0 {
		cidrs = e.cfg.CIDRs
	}
	if err := e.CheckRanges(cidrs); err != nil {
		return nil, err
	}
	if req.Docker && !e.cfg.Docker {
		return nil, ErrDockerOff
	}
	if len(cidrs) == 0 && !req.Docker {
		return nil, errors.New("pathfinder: nothing to scan (give cidrs or use_docker)")
	}
	sub := *e
	sub.cfg.CIDRs = cidrs
	sub.cfg.Docker = req.Docker
	sub.cfg.ProjectDir = ""
	return sub.Run(ctx), nil
}

// Run executes every enabled source concurrently and returns the merged,
// de-duplicated candidate list (stable-sorted by source then name).
func (e *Engine) Run(ctx context.Context) []discovery.Candidate {
	var (
		mu  sync.Mutex
		out []discovery.Candidate
		wg  sync.WaitGroup
	)
	collect := func(cs []discovery.Candidate) {
		mu.Lock()
		out = append(out, cs...)
		mu.Unlock()
	}

	if e.cfg.Docker {
		wg.Add(1)
		safego.Go("pathfinder-scan-docker", func() { defer wg.Done(); collect(e.scanDocker(ctx)) })
	}
	if len(e.cfg.CIDRs) > 0 {
		wg.Add(1)
		safego.Go("pathfinder-scan-network", func() { defer wg.Done(); collect(e.scanNetwork(ctx)) })
	}
	if strings.TrimSpace(e.cfg.ProjectDir) != "" {
		wg.Add(1)
		safego.Go("pathfinder-scan-project", func() { defer wg.Done(); collect(e.scanProject()) })
	}
	wg.Wait()

	return dedup(out)
}

// probe classifies one HTTP root: MCP handshake first (strongest signal), then
// a well-known OpenAPI probe, then a bare liveness GET. Returns ok=false when
// nothing at all answers.
func (e *Engine) probe(ctx context.Context, source, name, baseURL string) (discovery.Candidate, bool) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return discovery.Candidate{}, false
	}

	// 1. MCP handshake at <base>/mcp.
	mcpURL := baseURL + "/mcp"
	if server, err := e.mcp.Introspect(ctx, mcpURL, "", ""); err == nil {
		c := discovery.Candidate{
			Source: source, Name: firstNonEmpty(server.Name, name, baseURL),
			BaseURL: baseURL, McpURL: mcpURL, Kind: "mcp",
			ToolCount: len(server.Tools), Suggested: discovery.SuggestKind("mcp"),
		}
		for _, t := range server.Tools {
			if t.Name == "describe_project" {
				continue
			}
			addFeature(&c, firstNonEmpty(t.Description, t.Name))
		}
		return c, true
	}

	// 2. Well-known OpenAPI probe.
	if c, ok := e.probeOpenAPI(ctx, source, name, baseURL); ok {
		return c, true
	}

	// 3. Bare liveness — something HTTP is here, but we can't enumerate tools.
	if e.alive(ctx, baseURL) {
		return discovery.Candidate{
			Source: source, Name: firstNonEmpty(name, baseURL), BaseURL: baseURL,
			Kind: "http", Suggested: discovery.SuggestKind("http"),
			Error: "no MCP or OpenAPI surface found; LLM inference needed",
		}, true
	}
	return discovery.Candidate{}, false
}

// alive reports whether baseURL answers a plain GET with a non-5xx status.
// It goes through guard.Do rather than a bare client GET: a Check followed by
// http.Get re-resolved DNS on dial and followed redirects unchecked, so a
// probed host could rebind or 302 the engine onto loopback / metadata /
// private addresses outside the operator's allow-list.
func (e *Engine) alive(ctx context.Context, baseURL string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL, nil)
	if err != nil {
		return false
	}
	_, status, err := e.guard.Do(e.http, req, livenessReadLimit)
	return err == nil && status < 500
}

// probeOpenAPI walks WellKnownSpecPaths and parses the first valid document.
func (e *Engine) probeOpenAPI(ctx context.Context, source, name, baseURL string) (discovery.Candidate, bool) {
	for _, p := range discovery.WellKnownSpecPaths {
		specURL := baseURL + p
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, specURL, nil)
		if err != nil {
			continue
		}
		body, status, err := e.guard.Do(e.http, req, specFetchLimit)
		if err != nil || status != http.StatusOK {
			continue
		}
		doc, err := openapi.Parse(body)
		if err != nil {
			continue
		}
		c := discovery.Candidate{
			Source: source, Name: firstNonEmpty(doc.Title, name, baseURL),
			BaseURL: baseURL, SpecURL: specURL, Kind: "openapi",
			ToolCount: len(doc.Tools), Suggested: discovery.SuggestKind("openapi"),
		}
		for _, t := range doc.Tools {
			addFeature(&c, firstNonEmpty(t.Description, t.Name))
		}
		return c, true
	}
	return discovery.Candidate{}, false
}

// dedup collapses candidates that point at the same service, keeping the
// richest (MCP > OpenAPI > http) find per key.
func dedup(in []discovery.Candidate) []discovery.Candidate {
	rank := map[string]int{"mcp": 3, "openapi": 2, "spec_file": 2, "http": 1}
	best := map[string]discovery.Candidate{}
	for _, c := range in {
		key := dedupKey(c)
		if prev, ok := best[key]; !ok || rank[c.Kind] > rank[prev.Kind] {
			best[key] = c
		}
	}
	out := make([]discovery.Candidate, 0, len(best))
	for _, c := range best {
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func dedupKey(c discovery.Candidate) string {
	switch {
	case c.McpURL != "":
		return c.McpURL
	case c.BaseURL != "":
		return c.BaseURL
	case c.SpecURL != "":
		return c.SpecURL
	default:
		return c.Source + "|" + c.Name
	}
}

// addFeature appends a de-duplicated feature label, capped to keep payloads small.
func addFeature(c *discovery.Candidate, feat string) {
	feat = strings.TrimSpace(feat)
	if feat == "" || len(c.Features) >= 24 {
		return
	}
	for _, f := range c.Features {
		if f == feat {
			return
		}
	}
	c.Features = append(c.Features, feat)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
