// Asks agent-service which wallet owns an agent.

package mcpbase

// agent_owner_lookup.go mirrors embassy's HTTPAgentOwnerLookup: a per-consumer
// bridge adapter that answers "who created agent N" over agent-service's
// GET /internal/agents/:id/owner route, without importing agent-service.
//
// The embassy needs it because a BaseReport's OwnerWallet is the *base owner's*
// wallet, while BaseAssignment.AgentID may point at a purchased/library agent
// (see assignment.go's ownedOrPurchasedAgent). lore-service enforces exact
// creator-wallet ownership on its document routes, so writing a report document
// with the caller wallet would be rejected for exactly those agents.

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/httputil"
)

// AgentOwnerLookup resolves an agent's creator wallet.
type AgentOwnerLookup interface {
	AgentOwner(ctx context.Context, agentID uint) (wallet string, err error)
}

// HTTPAgentOwnerLookup talks to agent-service's internal owner route,
// authenticated by the shared internal service token (httputil.InternalToken).
type HTTPAgentOwnerLookup struct {
	client *httputil.ServiceClient
}

// NewHTTPAgentOwnerLookup builds the lookup against agent-service's base URL.
func NewHTTPAgentOwnerLookup(agentServiceURL string) *HTTPAgentOwnerLookup {
	return &HTTPAgentOwnerLookup{
		client: httputil.NewServiceClientWithTimeout(agentServiceURL, 10*time.Second),
	}
}

// AgentOwner returns the agent's creator wallet.
func (l *HTTPAgentOwnerLookup) AgentOwner(ctx context.Context, agentID uint) (string, error) {
	var resp struct {
		OwnerWallet string `json:"owner_wallet"`
	}
	if err := l.client.Get(ctx, fmt.Sprintf("/internal/agents/%d/owner", agentID), &resp); err != nil {
		return "", err
	}
	return resp.OwnerWallet, nil
}

// SetAgentOwnerLookup wires creator-wallet resolution post-construction, so
// NewService's signature stays stable and leaving it nil keeps the old
// behaviour (best-effort: fall back to the caller wallet).
func (s *Service) SetAgentOwnerLookup(l AgentOwnerLookup) { s.agentOwner = l }

// resolveAgentCreatorWallet returns the wallet that owns agentID, falling back
// to fallbackWallet when no lookup is wired. The fallback is logged because it
// is the one case where a Lore write can be rejected for a wallet mismatch.
func (s *Service) resolveAgentCreatorWallet(ctx context.Context, agentID uint, fallbackWallet string) (string, error) {
	if s.agentOwner == nil {
		log.Printf("[mcpbase] no AgentOwnerLookup wired; using caller wallet %q for agent=%d "+
			"(may be the base owner rather than the agent creator)", fallbackWallet, agentID)
		return fallbackWallet, nil
	}
	wallet, err := s.agentOwner.AgentOwner(ctx, agentID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(wallet) == "" {
		return "", fmt.Errorf("agent %d has no owner wallet", agentID)
	}
	return wallet, nil
}
