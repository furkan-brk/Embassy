// Which partner may call which exported tool.

package embassy

import (
	"strings"
	"sync"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// ACL manages bilateral access control lists for cross-border Embassy communications.
// It validates partner authorization and public tool export catalogs.
type ACL struct {
	allowedPeers   map[string]bool
	exportedTools  map[string]bool
	peerToolGrants map[string]map[string]bool // peerCompanyID -> toolName -> bool
	mu             sync.RWMutex
}

// NewACL initializes an empty ACL engine.
func NewACL() *ACL {
	return &ACL{
		allowedPeers:   make(map[string]bool),
		exportedTools:  make(map[string]bool),
		peerToolGrants: make(map[string]map[string]bool),
	}
}

// RegisterPeer authorizes a partner company for bilateral border communications.
func (a *ACL) RegisterPeer(companyID string) {
	norm := strings.TrimSpace(companyID)
	if norm == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.allowedPeers[norm] = true
}

// RevokePeer removes authorization for a previously approved partner company.
func (a *ACL) RevokePeer(companyID string) {
	norm := strings.TrimSpace(companyID)
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.allowedPeers, norm)
	delete(a.peerToolGrants, norm)
}

// IsPeerAllowed checks if a company is an authorized peer.
func (a *ACL) IsPeerAllowed(companyID string) bool {
	norm := strings.TrimSpace(companyID)
	if norm == "" {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.allowedPeers[norm]
}

// ExportTool publishes a tool into the company's public export catalog, allowing authorized peers to invoke it.
func (a *ACL) ExportTool(toolName string) {
	norm := strings.TrimSpace(toolName)
	if norm == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.exportedTools[norm] = true
}

// UnexportTool removes a tool from the public export catalog.
func (a *ACL) UnexportTool(toolName string) {
	norm := strings.TrimSpace(toolName)
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.exportedTools, norm)
}

// IsToolExported checks whether a tool is listed in the company's public export catalog.
func (a *ACL) IsToolExported(toolName string) bool {
	norm := strings.TrimSpace(toolName)
	if norm == "" {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.exportedTools[norm]
}

// GrantToolToPeer explicitly grants access to a specific tool for a specific peer.
func (a *ACL) GrantToolToPeer(peerCompanyID, toolName string) {
	peer := strings.TrimSpace(peerCompanyID)
	tool := strings.TrimSpace(toolName)
	if peer == "" || tool == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.peerToolGrants[peer] == nil {
		a.peerToolGrants[peer] = make(map[string]bool)
	}
	a.peerToolGrants[peer][tool] = true
}

// RevokeToolFromPeer removes a peer-specific tool grant.
func (a *ACL) RevokeToolFromPeer(peerCompanyID, toolName string) {
	peer := strings.TrimSpace(peerCompanyID)
	tool := strings.TrimSpace(toolName)
	a.mu.Lock()
	defer a.mu.Unlock()
	if grants, exists := a.peerToolGrants[peer]; exists {
		delete(grants, tool)
	}
}

// IsToolAllowedForPeer checks if a tool is accessible by a given peer:
// it must be either globally exported OR explicitly granted to the peer.
func (a *ACL) IsToolAllowedForPeer(peerCompanyID, toolName string) bool {
	peer := strings.TrimSpace(peerCompanyID)
	tool := strings.TrimSpace(toolName)
	if tool == "" {
		return false
	}

	a.mu.RLock()
	defer a.mu.RUnlock()

	// 1. Check globally exported catalog
	if a.exportedTools[tool] {
		return true
	}

	// 2. Check peer-specific grants
	if grants, exists := a.peerToolGrants[peer]; exists && grants[tool] {
		return true
	}

	return false
}

// ValidateInbound validates that the sender origin is an authorized peer and target tool is exported.
func (a *ACL) ValidateInbound(originCompanyID, toolName string) error {
	if !a.IsPeerAllowed(originCompanyID) {
		return models.ErrACLForbidden
	}
	if !a.IsToolAllowedForPeer(originCompanyID, toolName) {
		return models.ErrACLForbidden
	}
	return nil
}

// ValidateOutbound validates that the target destination company is an authorized peer.
func (a *ACL) ValidateOutbound(targetCompanyID string) error {
	if !a.IsPeerAllowed(targetCompanyID) {
		return models.ErrACLForbidden
	}
	return nil
}

// ListAllowedPeers returns a slice of all currently authorized peer company IDs.
func (a *ACL) ListAllowedPeers() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	peers := make([]string, 0, len(a.allowedPeers))
	for p := range a.allowedPeers {
		peers = append(peers, p)
	}
	return peers
}

// ListExportedTools returns a slice of all globally exported tools.
func (a *ACL) ListExportedTools() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	tools := make([]string, 0, len(a.exportedTools))
	for t := range a.exportedTools {
		tools = append(tools, t)
	}
	return tools
}
