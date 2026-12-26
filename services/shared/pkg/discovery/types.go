// Package discovery holds the wire types shared by the on-prem "elçilik"
// Pathfinder engine (services/mcpbase-service/pathfinder, which scans Docker /
// project dirs / the local network) and the platform side that reads its
// results back over the `pathfinder_discover` MCP tool (legacy alias
// `discover_services`; services/mcpbase-service/mcpbase).
//
// It is a dependency-free leaf: a plain DTO plus the canonical well-known
// OpenAPI spec paths, so the DB-less binary and the GORM-backed service can
// both import it without pulling in each other's dependency trees.
package discovery

// Candidate is one service found by the discovery engine. It carries just
// enough for the UI to offer a one-click "register as McpBase" or "create
// ToolSet" — the platform re-introspects on registration, so this is a hint,
// not a source of truth.
type Candidate struct {
	// Source is which scanner produced this: "docker" | "network" | "project".
	Source string `json:"source"`
	// Name is a human label: container name, spec title, or host:port.
	Name string `json:"name"`
	// BaseURL is a probeable HTTP root ("" for a project-only spec-file find).
	BaseURL string `json:"base_url"`
	// McpURL is set when an MCP handshake succeeded (suggests an McpBase).
	McpURL string `json:"mcp_url"`
	// SpecURL is the well-known OpenAPI location that parsed (suggests a ToolSet).
	SpecURL string `json:"spec_url"`
	// Kind is the strongest signal found: "mcp" | "openapi" | "http" | "spec_file".
	Kind string `json:"kind"`
	// Features is a short capability summary from introspection.
	Features []string `json:"features,omitempty"`
	// ToolCount is the number of tools/operations discovered.
	ToolCount int `json:"tool_count"`
	// Labels carries Docker labels for the container source (nil otherwise).
	Labels map[string]string `json:"labels,omitempty"`
	// Suggested is the recommended registration path: "mcp_base" | "toolset".
	Suggested string `json:"suggested"`
	// Error, when set, explains why an otherwise-reachable candidate could not
	// be fully profiled (kept so the UI can still show a partial find).
	Error string `json:"error,omitempty"`
}

// WellKnownSpecPaths are the OpenAPI/Swagger locations probed in order; the
// first parseable document wins. This is the single canonical list — the
// platform introspector (mcpbase/introspect.go), the discovery engine, and the
// on-prem binary's spec loader all reference it so the probe surface can't
// drift between them.
var WellKnownSpecPaths = []string{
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

// SuggestKind maps a discovered Kind to a registration suggestion.
func SuggestKind(kind string) string {
	if kind == "mcp" {
		return "mcp_base"
	}
	return "toolset"
}
