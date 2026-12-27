// Builds the tool gate: address rules, credentials and the first catalogue.

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
)

// Node tool layer (EPIC 4, F-MCP-01..08).
//
//   - SSRF guard (F-MCP-01): ALLOWED_TOOL_CIDRS plus the addresses
//     UPSTREAM_BASE_URL resolves to at start (the operator configured that
//     target explicitly). The guard is STRICT: nothing outside that list is
//     dialled, public addresses included (SDD 3.2.2). Metadata / link-local
//     addresses are never allowed implicitly. Redirects are off on the node.
//   - Services (NFR-E5): the start service "upstream" plus services the
//     operator imports from the dashboard, each with its own base URL and
//     sealed credential (PUT /api/v1/mcp/services/{id}/auth).
//   - Spec (F-MCP-02): SPEC_FILE, SPEC_URL or the well-known paths, ≤ 10 MiB,
//     fetched through the guard.
//   - Catalogue (F-MCP-03): STATE_DIR/tool-catalog.json.
//   - Executor (F-MCP-04): EMBASSY_TOOL_TIMEOUT (default 10 s, max 30 s);
//     credential EMBASSY_UPSTREAM_AUTH_HEADER + EMBASSY_UPSTREAM_AUTH_VALUE
//     (or EMBASSY_UPSTREAM_BEARER) is sealed into the keyring store
//     (toolgate.CredentialStore) the first time the vault opens; the stored
//     value wins afterwards and a locked vault fails tool calls closed.

// toolGuard builds the node's SSRF guard for upstream calls and spec fetches.
func toolGuard(upstream string) *netguard.Guard {
	allow := splitList(os.Getenv("ALLOWED_TOOL_CIDRS"))
	for _, c := range upstreamCIDRs(upstream) {
		allow = append(allow, c)
	}
	return netguard.New(allow).WithoutRedirects().WithStrictAllowList()
}

// upstreamCIDRs resolves the configured upstream host to host-length CIDRs,
// skipping link-local (cloud metadata) and unspecified addresses.
func upstreamCIDRs(upstream string) []string {
	u, err := url.Parse(upstream)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	ips := []net.IP{net.ParseIP(u.Hostname())}
	if ips[0] == nil {
		resolved, err := net.LookupIP(u.Hostname())
		if err != nil {
			log.Printf("embassy: upstream %s does not resolve yet (%v) — add it to ALLOWED_TOOL_CIDRS if it is internal", u.Hostname(), err)
			return nil
		}
		ips = resolved
	}
	var out []string
	for _, ip := range ips {
		if ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsLinkLocalMulticast() {
			continue
		}
		out = append(out, asCIDR(ip.String()))
	}
	return out
}

// loadSpecRaw reads the spec bytes the node starts with (≤ 10 MiB).
func loadSpecRaw(ctx context.Context, upstream string, guard *netguard.Guard) ([]byte, error) {
	if f := os.Getenv("SPEC_FILE"); f != "" {
		return toolgate.ReadSpecFile(f)
	}
	if u := os.Getenv("SPEC_URL"); u != "" {
		return toolgate.Fetch(ctx, guard, u, 0)
	}
	var lastErr error
	for _, p := range discovery.WellKnownSpecPaths {
		raw, err := toolgate.Fetch(ctx, guard, upstream+p, 0)
		if err != nil {
			lastErr = err
			continue
		}
		if _, _, err := toolgate.Import(raw); err != nil {
			lastErr = err
			continue
		}
		return raw, nil
	}
	return nil, fmt.Errorf("no OpenAPI spec found under %s (last error: %v)", upstream, lastErr)
}

// upstreamCredential reads the static upstream credential from the environment.
func upstreamCredential() toolgate.Credential {
	if v := os.Getenv("EMBASSY_UPSTREAM_AUTH_VALUE"); v != "" {
		return toolgate.NewCredential(os.Getenv("EMBASSY_UPSTREAM_AUTH_HEADER"), v)
	}
	if v := os.Getenv("EMBASSY_UPSTREAM_BEARER"); v != "" {
		return toolgate.Bearer(v)
	}
	return toolgate.Credential{}
}

// upstreamServiceID keys the upstream credential in the sealed store.
const upstreamServiceID = "upstream"

// newToolGate builds the catalogue + executor for the configured upstream and
// bootstraps the catalogue from raw.
func newToolGate(ctx context.Context, upstream, stateDir string, raw []byte, guard *netguard.Guard,
	audit *gateway.MemoryAuditRecorder, creds *toolgate.CredentialStore) (*toolgate.Gate, error) {
	record := func(ctx context.Context, r embassyports.AuditRecord) {
		if audit != nil {
			audit.RecordAudit(ctx, gateway.AuditEvent{EventType: r.EventType, Actor: r.Actor, PayloadRefs: r.PayloadRefs})
		}
	}
	cat, err := toolgate.OpenCatalogWithDefault(stateDir, record, toolgate.DataClass(os.Getenv(toolClassEnv)))
	if err != nil {
		return nil, fmt.Errorf("tool catalogue: %w", err)
	}
	timeout, err := toolgate.ParseTimeout(os.Getenv("EMBASSY_TOOL_TIMEOUT"))
	if err != nil {
		return nil, err
	}
	g := &toolgate.Gate{
		ServiceID: upstreamServiceID,
		Catalog:   cat,
		Guard:     guard,
		Creds:     creds,
		Exec: &toolgate.Executor{BaseURL: upstream, Guard: guard, Timeout: timeout,
			Credential: upstreamCredential(), MaxBody: maxUpstreamBody},
		SpecSource: func(ctx context.Context) ([]byte, error) { return loadSpecRaw(ctx, upstream, guard) },
		// TOOL_TESTED / TOOL_CALLED / SERVICE_AUTH_SET: metadata and digests
		// only — never a preview, an argument or a secret.
		Audit: record,
	}
	if len(raw) > 0 {
		rep, pending, err := g.Bootstrap(ctx, raw, "node-start")
		if err != nil {
			return nil, err
		}
		log.Printf("embassy: tool catalogue — %d tools in spec, %d skipped, %d enabled for agents",
			len(rep.Tools), len(rep.Skipped), len(g.AgentTools()))
		if pending != nil {
			log.Printf("embassy: the upstream spec changed — resync %s (%d changes) waits for operator approval",
				pending.ID, len(pending.Changes))
		}
	}
	if creds != nil {
		g.Exec.Credentials = creds.Source(upstreamServiceID)
	}
	if !g.Exec.Credential.Empty() {
		log.Printf("embassy: upstream credential set via environment (%s)", g.Exec.Credential)
	}
	return g, nil
}
