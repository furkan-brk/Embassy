// Roles and the permission matrix: which role may call which panel
// endpoint.

package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/agenttale/shared/pkg/walletauth"
)

// Role represents a canonical node authorization role (ADR-K01, ADR-K02,
// Plan §3.2, §6.1, §8 F-GW-03).
type Role string

const (
	RoleOwner    Role = "owner"    // On-chain ownerOf(node)
	RoleOperator Role = "operator" // Local node administrator (Admin/Operator)
	RoleOfficer  Role = "officer"  // On-chain isOfficer(node, wallet) via OfficerSet
	RoleAuditor  Role = "auditor"  // Local read-only auditor
)

// NormalizeRole maps role aliases (such as "admin" -> RoleOperator) to their
// canonical Role constant.
func NormalizeRole(raw string) Role {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "owner":
		return RoleOwner
	case "operator", "admin":
		return RoleOperator
	case "officer":
		return RoleOfficer
	case "auditor":
		return RoleAuditor
	default:
		return ""
	}
}

// ParseRoleList splits a comma-separated role string (as stored in AuthClaims.Role)
// into deduplicated canonical roles.
func ParseRoleList(raw string) []Role {
	parts := strings.Split(raw, ",")
	seen := make(map[Role]bool, len(parts))
	var out []Role
	for _, p := range parts {
		r := NormalizeRole(p)
		if r != "" && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

// FormatRoleList serializes a slice of roles into a comma-separated claim string.
func FormatRoleList(roles []Role) string {
	if len(roles) == 0 {
		return ""
	}
	strs := make([]string, 0, len(roles))
	seen := make(map[Role]bool, len(roles))
	for _, r := range roles {
		if r != "" && !seen[r] {
			seen[r] = true
			strs = append(strs, string(r))
		}
	}
	return strings.Join(strs, ",")
}

// ChainRoleReader reads finalized on-chain role state projected from
// EmbassyRegistry v2 events (NodeOwnerBound, OfficerSet, NodeFrozen; ADR-K01/K02).
type ChainRoleReader interface {
	// OwnerOf returns the finalized on-chain ownerOf(nodeAddr) wallet address.
	OwnerOf(ctx context.Context, nodeAddr string) (string, error)

	// IsOfficer reports whether wallet is an active officer on nodeAddr in the
	// finalized OfficerSet projection.
	IsOfficer(ctx context.Context, nodeAddr, wallet string) (bool, error)

	// IsPendingOfficer reports whether an officer addition has been proposed/signed
	// locally and is waiting for finalized on-chain OfficerSet confirmation
	// (F-GW-03 §6: UI shows "zincirde bekliyor").
	IsPendingOfficer(ctx context.Context, nodeAddr, wallet string) (bool, error)
}

// InMemoryChainProjection is a thread-safe ChainRoleReader backed by finalized
// event projections in memory. It enforces ADR-K01/K02 contract invariants:
// neither owner nor officer may equal the node's own operator wallet address.
type InMemoryChainProjection struct {
	mu              sync.RWMutex
	ownersByNode    map[string]string
	officersByNode  map[string]map[string]bool
	pendingOfficers map[string]map[string]bool
}

// NewInMemoryChainProjection creates an empty on-chain role projection store.
func NewInMemoryChainProjection() *InMemoryChainProjection {
	return &InMemoryChainProjection{
		ownersByNode:    make(map[string]string),
		officersByNode:  make(map[string]map[string]bool),
		pendingOfficers: make(map[string]map[string]bool),
	}
}

// SetFinalizedOwner records a finalized NodeOwnerBound(node, owner) event.
// Per ADR-K01 Rule 1, owner != node and owner != 0x0.
func (p *InMemoryChainProjection) SetFinalizedOwner(nodeAddr, ownerWallet string) error {
	node := walletauth.NormalizeWallet(nodeAddr)
	owner := walletauth.NormalizeWallet(ownerWallet)
	if !walletauth.IsValidWalletAddress(node) || !walletauth.IsValidWalletAddress(owner) {
		return errors.New("rbac: invalid node or owner wallet address")
	}
	if node == owner {
		return errors.New("rbac: owner cannot be the node operator wallet (ADR-K01)")
	}
	p.mu.Lock()
	p.ownersByNode[node] = owner
	p.mu.Unlock()
	return nil
}

// SetPendingOfficer marks wallet as awaiting finalized OfficerSet on-chain
// confirmation (cleared automatically when SetFinalizedOfficer is called).
func (p *InMemoryChainProjection) SetPendingOfficer(nodeAddr, officerWallet string, pending bool) error {
	node := walletauth.NormalizeWallet(nodeAddr)
	officer := walletauth.NormalizeWallet(officerWallet)
	if !walletauth.IsValidWalletAddress(node) || !walletauth.IsValidWalletAddress(officer) {
		return errors.New("rbac: invalid node or officer wallet address")
	}
	if node == officer {
		return errors.New("rbac: node operator wallet cannot be an officer (ADR-K02)")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pendingOfficers[node] == nil {
		p.pendingOfficers[node] = make(map[string]bool)
	}
	if pending {
		p.pendingOfficers[node][officer] = true
	} else {
		delete(p.pendingOfficers[node], officer)
	}
	return nil
}

// SetFinalizedOfficer applies a finalized OfficerSet(node, officer, active)
// event from EmbassyRegistry v2 (ADR-K02 §2.1).
func (p *InMemoryChainProjection) SetFinalizedOfficer(nodeAddr, officerWallet string, active bool) error {
	node := walletauth.NormalizeWallet(nodeAddr)
	officer := walletauth.NormalizeWallet(officerWallet)
	if !walletauth.IsValidWalletAddress(node) || !walletauth.IsValidWalletAddress(officer) {
		return errors.New("rbac: invalid node or officer wallet address")
	}
	if node == officer {
		return errors.New("rbac: node operator wallet cannot be an officer (ADR-K02)")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.officersByNode[node] == nil {
		p.officersByNode[node] = make(map[string]bool)
	}
	if active {
		p.officersByNode[node][officer] = true
	} else {
		delete(p.officersByNode[node], officer)
	}
	if p.pendingOfficers[node] != nil {
		delete(p.pendingOfficers[node], officer)
	}
	return nil
}

// OwnerOf implements ChainRoleReader.
func (p *InMemoryChainProjection) OwnerOf(_ context.Context, nodeAddr string) (string, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.ownersByNode[walletauth.NormalizeWallet(nodeAddr)], nil
}

// IsOfficer implements ChainRoleReader.
func (p *InMemoryChainProjection) IsOfficer(_ context.Context, nodeAddr, wallet string) (bool, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	node := walletauth.NormalizeWallet(nodeAddr)
	w := walletauth.NormalizeWallet(wallet)
	return p.officersByNode[node][w], nil
}

// IsPendingOfficer implements ChainRoleReader.
func (p *InMemoryChainProjection) IsPendingOfficer(_ context.Context, nodeAddr, wallet string) (bool, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	node := walletauth.NormalizeWallet(nodeAddr)
	w := walletauth.NormalizeWallet(wallet)
	return p.pendingOfficers[node][w], nil
}

// RoleResolution describes all roles resolved for a wallet on this node.
type RoleResolution struct {
	Wallet         string `json:"wallet"`
	PrimaryRole    Role   `json:"primary_role"`
	Roles          []Role `json:"roles"`
	PendingOfficer bool   `json:"pending_officer,omitempty"`
}

// HasRole reports whether r appeared in the resolved role set.
func (res RoleResolution) HasRole(target Role) bool {
	for _, r := range res.Roles {
		if r == target {
			return true
		}
	}
	return false
}

// RoleResolverConfig configures NodeRoleResolver (F-GW-03 Step 1).
type RoleResolverConfig struct {
	// NodeAddr is this node's operator address on EmbassyRegistry.
	NodeAddr string

	// Chain reads finalized OwnerOf and IsOfficer projections from the chain.
	Chain ChainRoleReader

	// OperatorWallets is the local node administrator (Operator/Admin) list from
	// officers_and_roles.
	OperatorWallets []string

	// AuditorWallets is the local read-only auditor list from officers_and_roles.
	AuditorWallets []string

	// DevMode enables legacy ADMIN_WALLETS fallback only when true
	// (EMBASSY_DEV_KEYS=true, Plan ADR-K01 & Decision K-14). When false,
	// DevAdminWallets are ignored.
	DevMode         bool
	DevAdminWallets []string
}

// NodeRoleResolver resolves Owner and Officer from finalized chain projections
// and Operator (Admin) / Auditor from the local node configuration.
type NodeRoleResolver struct {
	mu        sync.RWMutex
	nodeAddr  string
	chain     ChainRoleReader
	operators map[string]bool
	auditors  map[string]bool
	devMode   bool
	devAdmins map[string]bool
}

// NewNodeRoleResolver builds a NodeRoleResolver from cfg.
func NewNodeRoleResolver(cfg RoleResolverConfig) *NodeRoleResolver {
	r := &NodeRoleResolver{
		nodeAddr:  walletauth.NormalizeWallet(cfg.NodeAddr),
		chain:     cfg.Chain,
		operators: make(map[string]bool, len(cfg.OperatorWallets)),
		auditors:  make(map[string]bool, len(cfg.AuditorWallets)),
		devMode:   cfg.DevMode,
		devAdmins: make(map[string]bool, len(cfg.DevAdminWallets)),
	}
	for _, w := range cfg.OperatorWallets {
		if nw := walletauth.NormalizeWallet(w); walletauth.IsValidWalletAddress(nw) {
			r.operators[nw] = true
		}
	}
	for _, w := range cfg.AuditorWallets {
		if nw := walletauth.NormalizeWallet(w); walletauth.IsValidWalletAddress(nw) {
			r.auditors[nw] = true
		}
	}
	for _, w := range cfg.DevAdminWallets {
		if nw := walletauth.NormalizeWallet(w); walletauth.IsValidWalletAddress(nw) {
			r.devAdmins[nw] = true
		}
	}
	return r
}

// SetNodeAddr updates the node operator wallet address queried against Chain
// (used when SetupWizard creates the node key after startup).
func (r *NodeRoleResolver) SetNodeAddr(addr string) {
	norm := walletauth.NormalizeWallet(addr)
	if !walletauth.IsValidWalletAddress(norm) {
		return
	}
	r.mu.Lock()
	r.nodeAddr = norm
	r.mu.Unlock()
}

// Resolve inspects finalized chain state (OwnerOf, IsOfficer, IsPendingOfficer)
// and local operator/auditor lists for wallet.
func (r *NodeRoleResolver) Resolve(ctx context.Context, wallet string) (RoleResolution, error) {
	w := walletauth.NormalizeWallet(wallet)
	res := RoleResolution{Wallet: w}
	if !walletauth.IsValidWalletAddress(w) {
		return res, nil
	}

	r.mu.RLock()
	nodeAddr := r.nodeAddr
	isOp := r.operators[w] || (r.devMode && r.devAdmins[w])
	isAud := r.auditors[w]
	r.mu.RUnlock()

	var roles []Role
	if r.chain != nil {
		owner, err := r.chain.OwnerOf(ctx, nodeAddr)
		if err != nil {
			return res, err
		}
		if walletauth.NormalizeWallet(owner) == w && w != nodeAddr {
			roles = append(roles, RoleOwner)
		}

		isOff, err := r.chain.IsOfficer(ctx, nodeAddr, w)
		if err != nil {
			return res, err
		}
		if isOff && w != nodeAddr {
			roles = append(roles, RoleOfficer)
		} else {
			pending, err := r.chain.IsPendingOfficer(ctx, nodeAddr, w)
			if err != nil {
				return res, err
			}
			res.PendingOfficer = pending
		}
	}

	if isOp {
		roles = append(roles, RoleOperator)
	}
	if isAud {
		roles = append(roles, RoleAuditor)
	}

	res.Roles = roles
	if len(roles) > 0 {
		res.PrimaryRole = roles[0]
	}
	return res, nil
}

// AuthRoleResolver adapts NodeRoleResolver to WalletAuthConfig.RoleResolver so
// JWTs carry the wallet's resolved roles.
func (r *NodeRoleResolver) AuthRoleResolver() RoleResolver {
	return func(ctx context.Context, wallet string) (string, error) {
		res, err := r.Resolve(ctx, wallet)
		if err != nil {
			return "", err
		}
		return FormatRoleList(res.Roles), nil
	}
}

// RoutePermission defines one row of the SDD Section 9 Table 11 / Plan §6.1
// route × role authorization matrix.
type RoutePermission struct {
	Method       string
	Pattern      string // Path pattern under /api/v1 (or full path like /admin/mcp)
	Public       bool   // True for unauthenticated routes (/auth/nonce, /auth/verify, /health)
	AllowedRoles []Role
	// ApprovalDecision marks routes that approve/decide on reports (NFR-X9,
	// ADR-K01/K02: Admin/Operator can NEVER approve reports).
	ApprovalDecision bool
}

// DefaultRouteMatrix is the single authoritative SDD Section 9 Table 11 &
// Plan §6.1 Dashboard REST route × role matrix. Automated matrix tests iterate
// directly over this table for every role.
var DefaultRouteMatrix = []RoutePermission{
	{Method: http.MethodPost, Pattern: externalPanel, AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/assistant/chat", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	// Dungeon Master: each wallet only reaches its own conversations.
	{Method: http.MethodGet, Pattern: "/api/v1/dungeon-master/sessions", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/dungeon-master/sessions/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPatch, Pattern: "/api/v1/dungeon-master/sessions/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodDelete, Pattern: "/api/v1/dungeon-master/sessions/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/dungeon-master/turns", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/dungeon-master/projects", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/dungeon-master/projects", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPatch, Pattern: "/api/v1/dungeon-master/projects/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodDelete, Pattern: "/api/v1/dungeon-master/projects/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	// AUTH (§6.1)
	{Method: http.MethodPost, Pattern: "/api/v1/auth/nonce", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/auth/verify", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/auth/refresh", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},

	// SETUP / COLD-START ONBOARDING (UC-01 / UC-B1 / F-GW-08; gated by SetupWizard state machine)
	{Method: http.MethodPost, Pattern: "/setup/init", Public: true},
	{Method: http.MethodPost, Pattern: "/setup/keys", Public: true},
	{Method: http.MethodGet, Pattern: "/setup/owner-typed-data", Public: true},
	{Method: http.MethodPost, Pattern: "/setup/register", Public: true},
	{Method: http.MethodPost, Pattern: "/setup/unlock", Public: true},
	{Method: http.MethodGet, Pattern: "/setup/status", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/setup/init", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/setup/keys", Public: true},
	{Method: http.MethodGet, Pattern: "/api/v1/setup/owner-typed-data", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/setup/register", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/setup/unlock", Public: true},
	{Method: http.MethodGet, Pattern: "/api/v1/setup/status", Public: true},

	// NODE (§6.1, ADR-K01)
	{Method: http.MethodGet, Pattern: "/health", Public: true},
	{Method: http.MethodGet, Pattern: "/api/v1/health", Public: true},
	{Method: http.MethodGet, Pattern: "/api/v1/node", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/node/register", AllowedRoles: []Role{RoleOwner, RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/node/rotate-key", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/node/deregister", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/jobs/{id}", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/jobs/{id}/cancel", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links/{id}/scope", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/policies", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPut, Pattern: "/api/v1/policies", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodDelete, Pattern: "/api/v1/policies/{id}", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/node/update", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/node/freeze", AllowedRoles: []Role{RoleOwner}},

	// SETTINGS & OFFICERS (§6.1, ADR-K01/K02)
	{Method: http.MethodGet, Pattern: "/api/v1/settings", AllowedRoles: []Role{RoleOwner, RoleOperator}},
	{Method: http.MethodPut, Pattern: "/api/v1/settings", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/settings/llm/test", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/officers", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPut, Pattern: "/api/v1/officers", AllowedRoles: []Role{RoleOwner, RoleOperator}},

	// MCP TOOLS (§6.1: Admin/Operator; Auditor GET)
	{Method: http.MethodPost, Pattern: "/api/v1/mcp/services/import", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/mcp/services/import/confirm", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/mcp/services/discover", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/mcp/services/{id}/resync", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPut, Pattern: "/api/v1/mcp/services/{id}/auth", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/mcp/tools", AllowedRoles: []Role{RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPatch, Pattern: "/api/v1/mcp/tools/{id}", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/mcp/tools/{id}/test", AllowedRoles: []Role{RoleOperator}},

	// PEERS & DIRECTORY (§6.1)
	{Method: http.MethodGet, Pattern: "/api/v1/peers", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/peers/pair", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/peers/{wallet}/confirm", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/peers/{wallet}/revoke", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/directory", AllowedRoles: []Role{RoleOperator, RoleOfficer}},

	{Method: http.MethodGet, Pattern: "/api/v1/node/overview", AllowedRoles: []Role{RoleOwner, RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/assignments", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/templates/workspace", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/templates/workspace", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: templateFileRoute, AllowedRoles: []Role{RoleOfficer}},
	// TEMPLATES (§6.1: Officer writes; Operator/Officer/Auditor reads)
	{Method: http.MethodGet, Pattern: "/api/v1/templates", AllowedRoles: []Role{RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/templates", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/templates/{id}/versions", AllowedRoles: []Role{RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/templates/{id}/versions", AllowedRoles: []Role{RoleOfficer}},

	// AGREEMENTS (§6.1, ADR-K02: Officer signs decisions; all roles can read)
	{Method: http.MethodGet, Pattern: "/api/v1/agreements", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/agreements/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/drafts", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/{id}/decision", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/{id}/withdraw", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/{id}/cancel-request", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/{id}/change-request", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPatch, Pattern: "/api/v1/agreements/{id}/lore", AllowedRoles: []Role{RoleOfficer}},

	// ASSIGNMENTS & RUNS (§6.1: Admin/Operator binds & triggers)
	{Method: http.MethodPost, Pattern: "/api/v1/agreements/{id}/assignments", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/assignments/{id}/trigger", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodDelete, Pattern: "/api/v1/assignments/{id}", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/runs", AllowedRoles: []Role{RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/runs/{id}", AllowedRoles: []Role{RoleOperator, RoleOfficer, RoleAuditor}},

	// APPROVALS (§6.1, §3.11 L5, NFR-X9: Officer ONLY — Admin/Operator CANNOT approve!)
	{Method: http.MethodGet, Pattern: "/api/v1/approvals", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/approvals/{reportId}", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/approvals/{reportId}/xlsx", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/approvals/{reportId}/xlsx/view", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/approvals/{reportId}/decision", AllowedRoles: []Role{RoleOfficer}, ApprovalDecision: true},

	// OUTBOX (§6.1: Admin/Operator retry; Admin + Officer GET)
	{Method: http.MethodGet, Pattern: "/api/v1/outbox", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/outbox/{id}/retry", AllowedRoles: []Role{RoleOperator}},

	// INBOUND (§6.1: Requester Officer)
	{Method: http.MethodGet, Pattern: "/api/v1/inbound", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/inbound/{id}", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/inbound/{id}/preview", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/inbound/{id}/download", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/inbound/{id}/xlsx", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/inbound/{id}/xlsx/view", AllowedRoles: []Role{RoleOfficer}},
	// The unguessable, short-lived ticket in the path is the credential.
	{Method: http.MethodGet, Pattern: "/office/{ticket}", Public: true},
	{Method: http.MethodGet, Pattern: "/office/{ticket}/file", Public: true},
	{Method: http.MethodPost, Pattern: "/api/v1/inbound/{id}/dispute", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/inbound/{id}/lore", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodDelete, Pattern: "/api/v1/inbound/{id}/lore", AllowedRoles: []Role{RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/inbound/lore/search", AllowedRoles: []Role{RoleOfficer}},

	// FEDERATION LINKS & JOBS (§6.1)
	{Method: http.MethodGet, Pattern: "/api/v1/links", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/links-v2/{id}/capabilities", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links-v2", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links-v2/{id}/decision", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links/{id}/decision", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links/{id}/grant", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodPost, Pattern: "/api/v1/links/{id}/revoke", AllowedRoles: []Role{RoleOperator}},
	{Method: http.MethodGet, Pattern: "/api/v1/jobs/approvals/pending", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodGet, Pattern: "/api/v1/jobs", AllowedRoles: []Role{RoleOperator, RoleOfficer}},
	{Method: http.MethodPost, Pattern: "/api/v1/jobs", AllowedRoles: []Role{RoleOperator}},
	// Inbound job approval (F-FED-15 optional officer step): an Officer decides, like a report.
	{Method: http.MethodPost, Pattern: "/api/v1/jobs/{id}/decision", AllowedRoles: []Role{RoleOfficer}, ApprovalDecision: true},

	// AUDIT & EVENTS (§6.1)
	{Method: http.MethodGet, Pattern: "/api/v1/audit", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/audit/view", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/audit/verify", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/audit/export", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/events", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/notifications", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/notifications/unread-count", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/notifications/{id}/read", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/notifications/read-all", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodDelete, Pattern: "/api/v1/notifications", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodDelete, Pattern: "/api/v1/notifications/{id}", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodGet, Pattern: "/api/v1/notifications/push", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/notifications/push/subscriptions", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodDelete, Pattern: "/api/v1/notifications/push/subscriptions", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},
	{Method: http.MethodPost, Pattern: "/api/v1/notifications/push/subscriptions/status", AllowedRoles: []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor}},

	// ADMIN JSON-RPC (§6.1, §8 F-GW-09: Operator surface, but approve_report is blocked!)
	{Method: http.MethodPost, Pattern: "/admin/mcp", AllowedRoles: []Role{RoleOperator}},
}

// RBACConfig configures RBACAuthorizer (F-GW-03).
type RBACConfig struct {
	Auth     *WalletAuthGuard
	Resolver *NodeRoleResolver
	Matrix   []RoutePermission
	Audit    AuditSink
}

// RBACAuthorizer enforces the SDD Section 9 Table 11 route × role matrix,
// strips any inbound wallet/role headers, verifies live on-chain role state
// when a NodeRoleResolver is wired, and enforces Layer 1 of the "Admin cannot
// approve" invariant (F-GW-03).
type RBACAuthorizer struct {
	auth     *WalletAuthGuard
	resolver *NodeRoleResolver
	matrix   []RoutePermission
	audit    AuditSink
}

// NewRBACAuthorizer constructs an RBACAuthorizer from cfg.
func NewRBACAuthorizer(cfg RBACConfig) *RBACAuthorizer {
	matrix := cfg.Matrix
	if len(matrix) == 0 {
		matrix = DefaultRouteMatrix
	}
	return &RBACAuthorizer{
		auth:     cfg.Auth,
		resolver: cfg.Resolver,
		matrix:   matrix,
		audit:    cfg.Audit,
	}
}

// Wrap wraps next with RBAC authorization enforcement.
func (a *RBACAuthorizer) Wrap(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Defense-in-depth: strip any inbound wallet/role headers even if
		// EdgeReverseProxy was not placed in front of this handler in a test.
		stripIdentityHeaders(r.Header)

		cleanPath := normalizeRoutePath(r.URL.Path)
		perm, matched := a.matchPermission(r.Method, cleanPath)
		if !matched {
			a.recordDenied(r, ClientIPFromRequest(r), ErrCodeForbiddenRoute, cleanPath)
			WriteCatalogError(w, r, ErrCodeForbiddenRoute)
			return
		}
		if perm.Public {
			next.ServeHTTP(w, r)
			return
		}

		// Authenticate via JWT (or pre-populated context claims in unit tests).
		claims := AuthClaimsFromContext(r.Context())
		if claims == nil && a.auth != nil {
			var err error
			claims, err = a.auth.AuthenticateRequest(r)
			if err != nil {
				code := ErrCodeAuthFailed
				a.recordDenied(r, ClientIPFromRequest(r), code, cleanPath)
				WriteCatalogError(w, r, code)
				return
			}
			r = r.WithContext(WithAuthClaims(r.Context(), claims))
		}
		if claims == nil {
			a.recordDenied(r, ClientIPFromRequest(r), ErrCodeAuthFailed, cleanPath)
			WriteCatalogError(w, r, ErrCodeAuthFailed)
			return
		}

		// Resolve live roles from finalized chain state when Resolver is wired;
		// otherwise fall back to the roles encoded in the verified JWT.
		activeRoles := ParseRoleList(claims.Role)
		var pendingOfficer bool
		if a.resolver != nil {
			res, err := a.resolver.Resolve(r.Context(), claims.Wallet)
			if err != nil {
				WriteCatalogError(w, r, ErrCodeRPCUnreachable)
				return
			}
			activeRoles = res.Roles
			pendingOfficer = res.PendingOfficer
		}

		// Block approval tool calls on /admin/mcp (Admin/Operator cannot approve reports!).
		if cleanPath == "/admin/mcp" && isAdminMCPApproveCall(r) {
			a.recordDenied(r, claims.Wallet, ErrCodeAdminCannotApprove, cleanPath)
			WriteCatalogError(w, r, ErrCodeAdminCannotApprove)
			return
		}

		// Explicit check for approval decision routes: if the caller is an
		// Operator/Admin (or Owner) and NOT a finalized Officer, reject with
		// ADMIN_CANNOT_APPROVE (403).
		if perm.ApprovalDecision && !hasAnyRole(activeRoles, []Role{RoleOfficer}) {
			errCode := ErrCodeAdminCannotApprove
			if pendingOfficer && !hasAnyRole(activeRoles, []Role{RoleOperator}) {
				errCode = ErrCodeOfficerPendingChain
			}
			a.recordDenied(r, claims.Wallet, errCode, cleanPath)
			WriteCatalogError(w, r, errCode)
			return
		}

		if !hasAnyRole(activeRoles, perm.AllowedRoles) {
			errCode := ErrCodeRoleMissing
			if pendingOfficer && roleSliceContains(perm.AllowedRoles, RoleOfficer) {
				errCode = ErrCodeOfficerPendingChain
			}
			a.recordDenied(r, claims.Wallet, errCode, cleanPath)
			WriteCatalogError(w, r, errCode)
			return
		}

		if cleanPath == chatPath || cleanPath == externalPanel || strings.HasPrefix(cleanPath, "/api/v1/notifications") || strings.HasPrefix(cleanPath, dungeonMasterPrefix) {
			r = r.WithContext(context.WithValue(r.Context(), chatRolesKey{}, activeRoles))
		}
		next.ServeHTTP(w, r)
	})
}

func (a *RBACAuthorizer) matchPermission(method, cleanPath string) (RoutePermission, bool) {
	method = strings.ToUpper(strings.TrimSpace(method))
	for _, perm := range a.matrix {
		if perm.Method == method && matchPathPattern(perm.Pattern, cleanPath) {
			return perm, true
		}
	}
	return RoutePermission{}, false
}

func matchPathPattern(pattern, cleanPath string) bool {
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	cSegs := strings.Split(strings.Trim(cleanPath, "/"), "/")
	if len(pSegs) != len(cSegs) {
		return false
	}
	for i := range pSegs {
		ps := pSegs[i]
		if strings.HasPrefix(ps, "{") && strings.HasSuffix(ps, "}") {
			if cSegs[i] == "" {
				return false
			}
			continue
		}
		if ps != cSegs[i] {
			return false
		}
	}
	return true
}

func hasAnyRole(have, allowed []Role) bool {
	for _, h := range have {
		for _, a := range allowed {
			if h == a {
				return true
			}
		}
	}
	return false
}

func roleSliceContains(list []Role, target Role) bool {
	for _, r := range list {
		if r == target {
			return true
		}
	}
	return false
}

// isAdminMCPApproveCall inspects a JSON-RPC request to /admin/mcp and returns
// true if it attempts to invoke approve_report or approvals.decide, preserving
// r.Body for downstream consumption.
func isAdminMCPApproveCall(r *http.Request) bool {
	if r == nil || r.Body == nil || r.Body == http.NoBody {
		return false
	}
	raw, err := io.ReadAll(r.Body)
	r.Body = &bytesReadCloser{Reader: bytes.NewReader(raw)}
	if err != nil || len(raw) == 0 {
		return false
	}
	var rpc struct {
		Method string `json:"method"`
		Params struct {
			Name string `json:"name"`
		} `json:"params"`
	}
	if err := json.Unmarshal(raw, &rpc); err != nil {
		return false
	}
	m := strings.ToLower(strings.TrimSpace(rpc.Method))
	tool := strings.ToLower(strings.TrimSpace(rpc.Params.Name))
	if m == "approvals.decide" || m == "approvals.approve" || m == "approve_report" {
		return true
	}
	if m == "tools/call" && (tool == "approve_report" || tool == "reject_report") {
		return true
	}
	return false
}

func (a *RBACAuthorizer) recordDenied(r *http.Request, actor, reason, path string) {
	if a.audit == nil {
		return
	}
	ctx := context.Background()
	reqID := ""
	method := ""
	if r != nil {
		ctx = r.Context()
		reqID = RequestIDFromRequest(r)
		method = r.Method
	}
	a.audit.RecordAudit(ctx, AuditEvent{
		EventType: AuditEventAccessDenied,
		Actor:     actor,
		PayloadRefs: map[string]string{
			"reason":     reason,
			"method":     method,
			"path":       path,
			"request_id": reqID,
		},
	})
}

// ---------------------------------------------------------------------------
// LAYER 2 (Service-Level) Approval Authorizer (Plan §4, §8 F-GW-03 Step 3)
// "Admin approve edemez" kuralı yalnız middleware'de değil, onay servisinde de
// kontrol edilir (iki katman).
// ---------------------------------------------------------------------------

// ApprovalServiceGuard enforces at the service layer that only an on-chain
// finalized Officer wallet (and never the node Operator/Admin wallet) may
// submit a report approval decision.
type ApprovalServiceGuard struct {
	Resolver *NodeRoleResolver
	Audit    AuditSink
}

// NewApprovalServiceGuard creates the service-layer approval guard.
func NewApprovalServiceGuard(resolver *NodeRoleResolver, audit AuditSink) *ApprovalServiceGuard {
	return &ApprovalServiceGuard{
		Resolver: resolver,
		Audit:    audit,
	}
}

// AuthorizeApprovalDecision verifies that actorWallet holds a finalized
// on-chain Officer role on this node. If actorWallet is only an Operator/Admin
// or Owner (or pending on-chain), it records an ACCESS_DENIED audit event and
// returns a *CatalogError (ErrCodeAdminCannotApprove or ErrCodeOfficerPendingChain).
func (g *ApprovalServiceGuard) AuthorizeApprovalDecision(ctx context.Context, actorWallet, reportID string) error {
	wallet := walletauth.NormalizeWallet(actorWallet)
	if g == nil || g.Resolver == nil {
		return NewCatalogError(ErrCodeAdminCannotApprove, "approval role resolver not configured")
	}
	res, err := g.Resolver.Resolve(ctx, wallet)
	if err != nil {
		return NewCatalogError(ErrCodeRPCUnreachable, err.Error())
	}
	if !res.HasRole(RoleOfficer) {
		code := ErrCodeAdminCannotApprove
		if res.PendingOfficer && !res.HasRole(RoleOperator) {
			code = ErrCodeOfficerPendingChain
		}
		if g.Audit != nil {
			g.Audit.RecordAudit(ctx, AuditEvent{
				EventType: AuditEventAccessDenied,
				Actor:     wallet,
				PayloadRefs: map[string]string{
					"layer":     "approval_service",
					"reason":    code,
					"report_id": reportID,
				},
			})
		}
		return NewCatalogError(code, "wallet is not a finalized on-chain officer")
	}
	return nil
}
