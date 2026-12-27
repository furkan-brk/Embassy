// OAuth clients, requests and refresh tokens.

package models

import "time"

// OAuth 2.1 authorization server state for the /mcp/agenttale resource — the
// "Authenticate" flow MCP clients (Claude Code, Claude Desktop) run against
// auth-service. See docs/mimari/rfc/claude-mcp-oauth.md.
//
// Every secret here (authorization code, refresh token) is a 256-bit random
// value stored only as its SHA-256 hex digest: high-entropy tokens don't need
// bcrypt's work factor, and a fixed digest is what lets the token endpoint
// look a presented value up by index.

// OAuthClient is a dynamically registered public client (RFC 7591). There is
// no client secret — clients prove possession with PKCE instead.
type OAuthClient struct {
	ID           string    `gorm:"primaryKey;size:64" json:"client_id"`
	Name         string    `gorm:"column:name;size:200" json:"client_name"`
	RedirectURIs string    `gorm:"column:redirect_uris;type:text;not null" json:"-"` // JSON array
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// OAuth authorization request states.
const (
	OAuthRequestPending  = "pending"  // waiting for the user on /oauth/consent
	OAuthRequestApproved = "approved" // code issued, not yet exchanged
	OAuthRequestDenied   = "denied"
	OAuthRequestUsed     = "used" // code exchanged; a second exchange is replay
)

// OAuthAuthRequest is one /oauth/authorize round trip. It is created pending,
// carries the client's PKCE challenge while the user signs in and consents in
// the SPA, then holds the single-use authorization code. Its ID doubles as the
// refresh-token family of every token the code is exchanged for, so a replayed
// code can revoke them all.
type OAuthAuthRequest struct {
	ID            string    `gorm:"primaryKey;size:64" json:"id"`
	ClientID      string    `gorm:"column:client_id;size:64;not null;index" json:"client_id"`
	RedirectURI   string    `gorm:"column:redirect_uri;size:2000;not null" json:"-"`
	State         string    `gorm:"column:state;size:1000" json:"-"`
	Scope         string    `gorm:"column:scope;size:500" json:"scope"`
	Resource      string    `gorm:"column:resource;size:500" json:"-"`
	CodeChallenge string    `gorm:"column:code_challenge;size:200;not null" json:"-"`
	Status        string    `gorm:"column:status;size:16;not null;index" json:"status"`
	Wallet        string    `gorm:"column:wallet;size:128" json:"-"`
	CodeHash      string    `gorm:"column:code_hash;size:64;index" json:"-"`
	ExpiresAt     time.Time `gorm:"column:expires_at;not null" json:"expires_at"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// OAuthRefreshToken is one link in a rotating refresh-token chain. A token is
// good for exactly one refresh; presenting it again (UsedAt set) is treated as
// theft and revokes the whole FamilyID.
type OAuthRefreshToken struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	TokenHash string     `gorm:"column:token_hash;size:64;not null;uniqueIndex" json:"-"`
	FamilyID  string     `gorm:"column:family_id;size:64;not null;index" json:"family_id"`
	ClientID  string     `gorm:"column:client_id;size:64;not null" json:"client_id"`
	Wallet    string     `gorm:"column:wallet;size:128;not null;index" json:"wallet"`
	Scope     string     `gorm:"column:scope;size:500" json:"scope"`
	Resource  string     `gorm:"column:resource;size:500" json:"resource"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null" json:"expires_at"`
	UsedAt    *time.Time `gorm:"column:used_at" json:"used_at,omitempty"`
	RevokedAt *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
