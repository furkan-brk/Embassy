// Toolsets.

package models

import (
	"time"

	"gorm.io/gorm"
)

// EnabledToolsJSON stores a tool-name allow-list as a JSON array on the wire
// while persisting as a plain `text` column in the DB. json.RawMessage looked
// like the natural type for this ("embed whatever JSON came in"), but its
// underlying []byte only round-trips through database/sql when the driver
// happens to return []byte for a text column (sqlite does) — Postgres/lib-pq
// returns a Go string instead, which fails with:
//
//	sql: Scan error on column ... unsupported Scan, storing driver.Value
//	type string into type *json.RawMessage
//
// (the same class of bug already documented on Lore.SourceChunkIDs — sqlite-
// backed tests passed while real Postgres never worked). A named string type
// sidesteps it: database/sql's generic reflect fallback handles both string
// and []byte sources into any string-kind destination, so Scan works against
// both drivers. MarshalJSON/UnmarshalJSON restore the "embed as a real JSON
// array on the wire" behaviour json.RawMessage gave for free, so the HTTP
// contract (apps/web, apps/tui) is unchanged.
type EnabledToolsJSON string

func (e EnabledToolsJSON) MarshalJSON() ([]byte, error) {
	if e == "" {
		return []byte("null"), nil
	}
	return []byte(e), nil
}

func (e *EnabledToolsJSON) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*e = ""
		return nil
	}
	*e = EnabledToolsJSON(b)
	return nil
}

// ToolSetKindEmbassyPeer marks a toolset the embassyjobs worker keeps in sync
// with one Active outbound federation link: it fronts the remote node's tools
// behind a generic call_remote_tool / get_remote_job pair. embassyjobs writes
// the rows (it owns the links); embassy-service executes them.
const ToolSetKindEmbassyPeer = "embassy_peer"

// ToolSet is an external HTTP API "learned" by the MCP bridge and surfaced as a
// Model Context Protocol toolset. One ToolSet maps to one upstream API (a base
// URL + auth) and owns N ToolDef rows (one per operation).
//
// Ownership mirrors the Agent model: a ToolSet belongs to OwnerWallet,
// starts private, and can be published to the store so other users add it to
// their library. When a non-owner invokes a tool, the call goes out with the
// owner's (encrypted) credential but the *spend* is charged to the caller
// on-chain (see embassy-service/embassy/executor.go).
type ToolSet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Slug        string `gorm:"column:slug;uniqueIndex;size:80;not null" json:"slug"` // lower-kebab, /mcp/:slug
	Name        string `gorm:"column:name;not null" json:"name"`
	Description string `gorm:"column:description;type:text" json:"description"`
	OwnerWallet string `gorm:"column:owner_wallet;index;size:64;not null" json:"owner_wallet"`

	BaseURL string `gorm:"column:base_url;not null" json:"base_url"` // upstream API root
	SpecURL string `gorm:"column:spec_url" json:"spec_url"`          // OpenAPI source, if any
	// SpecJSON caches the normalised spec so re-imports/diffs don't re-fetch.
	SpecJSON string `gorm:"column:spec_json;type:text" json:"-"`

	// Kind selects how ToolDefs are sourced and how Executor.Call reaches the
	// upstream: "openapi" (default) derives tools from an OpenAPI/Swagger spec
	// and calls them as REST requests (PathTemplate/HTTPMethod); "native_mcp"
	// takes tools verbatim from the upstream's own tools/list response and
	// forwards calls as MCP JSON-RPC (see embassy-service's executor.go);
	// "stdio_mcp" runs the server as a sandboxed container process and speaks
	// MCP over its stdin/stdout (Command + StdioPayloadEnc below); "embassy"
	// is a registered on-prem embassy node (McpBase) — executed exactly like
	// native_mcp, but created/updated/deleted by the McpBase registration.
	Kind string `gorm:"column:kind;default:'openapi'" json:"kind"`
	// McpBaseID links a Kind=="embassy" toolset back to its McpBase (one
	// toolset per base; NULL for every other kind). The toolset's
	// CredentialEnc is the single source of truth for the node token.
	McpBaseID *uint `gorm:"column:mcp_base_id;uniqueIndex" json:"mcp_base_id,omitempty"`
	// Command is the executable name for Kind=="stdio_mcp" toolsets — an MCP
	// server the platform RUNS itself rather than calls over HTTP. Restricted
	// to a bare allowlisted name ("npx", "uvx", "node", "python3", "python",
	// "deno"): no path separators, no shell metacharacters. The authoritative
	// check lives in embassy/stdiorunner, which is the only component that
	// may touch a container runtime.
	Command string `gorm:"column:command;size:64" json:"command,omitempty"`
	// StdioPayloadEnc is the AES-GCM ciphertext (pkg/crypto, same envelope as
	// CredentialEnc) of one JSON blob {"args":[...],"env":{...}} for a
	// stdio_mcp toolset. env routinely carries API keys, so args and env are
	// encrypted together and never serialised to JSON.
	StdioPayloadEnc string `gorm:"column:stdio_payload_enc;type:text" json:"-"`

	// McpURL is the upstream's MCP JSON-RPC endpoint when Kind=="native_mcp".
	// Empty for "openapi" toolsets (BaseURL/SpecURL are used instead).
	McpURL string `gorm:"column:mcp_url" json:"mcp_url,omitempty"`
	// McpTransport pins how McpURL is spoken: "" / "auto" auto-detects,
	// "http" is plain-JSON / streamable HTTP, "sse" is the legacy HTTP+SSE
	// transport (GET stream + POST channel). Persisting what auto-detection
	// resolved (mcp.ServerProfile.Transport) saves the trial-and-error on
	// every later call. See shared/pkg/mcp/client.go.
	McpTransport string `gorm:"column:mcp_transport;size:16" json:"mcp_transport,omitempty"`
	// EnabledTools is an optional JSON array of tool names this toolset exposes
	// — a subset allow-list. Empty/nil means all tools from the upstream (the
	// pre-existing behaviour for "openapi" toolsets, kept as the default here
	// too). Meant for upstreams with a large tool surface (e.g. Miro's native
	// MCP server exposes dozens of tools) where exposing everything would bloat
	// every chat turn's / Legend node's tool list.
	EnabledTools EnabledToolsJSON `gorm:"column:enabled_tools;type:text" json:"enabled_tools,omitempty"`

	// Auth applied to every upstream call. CredentialEnc is AES-GCM ciphertext
	// (pkg/crypto) — never serialised to JSON.
	AuthType      string `gorm:"column:auth_type;default:'none'" json:"auth_type"`           // none|bearer|api_key|basic|oauth2_refresh
	AuthLocation  string `gorm:"column:auth_location;default:'header'" json:"auth_location"` // header|query
	AuthParamName string `gorm:"column:auth_param_name" json:"auth_param_name"`              // e.g. Authorization, x-api-key
	CredentialEnc string `gorm:"column:credential_enc;type:text" json:"-"`

	// OAuth refresh-token support (v3.68) — NON-INTERACTIVE flow only: an admin
	// types client_id/client_secret/refresh_token/token_endpoint by hand. There
	// is deliberately NO interactive authorization-code/redirect/consent flow.
	// Used when AuthType == "oauth2_refresh"; the access token is refreshed on
	// demand (embassy/oauth.go) and applied as "Authorization: Bearer <tok>".
	// Every *Enc column is AES-GCM ciphertext (pkg/crypto) and never serialised.
	TokenEndpoint        string     `gorm:"column:token_endpoint" json:"token_endpoint,omitempty"`
	ClientIDEnc          string     `gorm:"column:client_id_enc;type:text" json:"-"`
	ClientSecretEnc      string     `gorm:"column:client_secret_enc;type:text" json:"-"`
	RefreshTokenEnc      string     `gorm:"column:refresh_token_enc;type:text" json:"-"`
	AccessTokenEnc       string     `gorm:"column:access_token_enc;type:text" json:"-"`
	AccessTokenExpiresAt *time.Time `gorm:"column:access_token_expires_at" json:"-"`

	Visibility string `gorm:"column:visibility;default:'private'" json:"visibility"` // private|published
	// IsDefault marks a platform-curated toolset (admin-only, v3.85) that every
	// agent may use without an explicit AgentToolSetGrant — see
	// embassy/authority.go's resolver. Implies Visibility=="published" (a
	// default that's invisible to everyone else would be meaningless);
	// enforced in Service.SetDefault, not at the DB layer.
	IsDefault bool `gorm:"column:is_default;default:false" json:"is_default"`
	// SpendCost is the on-chain credit cost charged per tool call to non-owners.
	SpendCost int64 `gorm:"column:spend_cost;default:1" json:"spend_cost"`

	// DailyCreditQuota / MonthlyCreditQuota cap how many credits may be charged
	// through this toolset within the current UTC day / month (0 = unlimited).
	// This is a per-toolset budget ceiling, distinct from the spend gate (which
	// checks the *caller's* wallet balance): the quota is enforced BEFORE any
	// spend so a saturated toolset is rejected without charging. Owner calls
	// are free and never consume the budget. See
	// embassy-service/embassy/quota.go.
	DailyCreditQuota   int64 `gorm:"column:daily_credit_quota;default:0" json:"daily_credit_quota"`
	MonthlyCreditQuota int64 `gorm:"column:monthly_credit_quota;default:0" json:"monthly_credit_quota"`

	Status string `gorm:"column:status;default:'active'" json:"status"` // active|degraded|broken

	// RevisionID supports optimistic concurrency control via If-Match header.
	RevisionID uint64    `gorm:"column:revision_id;not null;default:1" json:"revision_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// BeforeUpdate increments the revision id on every update so optimistic-locking
// callers can detect concurrent writes. Uses Statement.SetColumn so the bump
// applies to both struct-based and map-based GORM updates.
func (ts *ToolSet) BeforeUpdate(tx *gorm.DB) error {
	ts.RevisionID++
	tx.Statement.SetColumn("revision_id", ts.RevisionID)
	return nil
}
