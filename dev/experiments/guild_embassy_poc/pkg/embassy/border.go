// The gateway every cross-company request passes.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// HITLPolicyFunc defines a dynamic policy evaluation function to decide if a request requires HITL approval.
type HITLPolicyFunc func(req *models.BorderRequest) bool

// Gateway acts as the secure Embassy border controller for an enterprise.
// It enforces data loss prevention (Sanitizer), access control (ACL), and human approval gates (HITLManager).
type Gateway struct {
	CompanyID  string
	Guild      *guild.Guild
	Sanitizer  *DataSanitizer
	ACL        *ACL
	HITL       *HITLManager
	hitlPolicy HITLPolicyFunc

	directTools  map[string]guild.AgentTool
	peerGateways map[string]*Gateway
	mu           sync.RWMutex
}

// NewGateway creates an initialized Embassy Gateway for a company and optional local guild.
func NewGateway(companyID string, localGuild *guild.Guild) *Gateway {
	return &Gateway{
		CompanyID:    companyID,
		Guild:        localGuild,
		Sanitizer:    NewDefaultDataSanitizer(),
		ACL:          NewACL(),
		HITL:         NewHITLManager(),
		directTools:  make(map[string]guild.AgentTool),
		peerGateways: make(map[string]*Gateway),
	}
}

// SetHITLPolicy assigns a dynamic policy function determining when requests must suspend for human approval.
func (g *Gateway) SetHITLPolicy(policy HITLPolicyFunc) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.hitlPolicy = policy
}

// RegisterDirectTool exposes a standalone or gateway-managed tool.
func (g *Gateway) RegisterDirectTool(tool guild.AgentTool) error {
	if tool == nil {
		return errors.New("cannot register nil tool")
	}
	name := strings.TrimSpace(tool.Name())
	if name == "" {
		return errors.New("tool name cannot be empty")
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if _, exists := g.directTools[name]; exists {
		return models.ErrToolAlreadyExists
	}
	g.directTools[name] = tool
	return nil
}

// RegisterPeerGateway connects this Embassy to a peer company's Embassy gateway for cross-border transit.
func (g *Gateway) RegisterPeerGateway(peerCompanyID string, peerGateway *Gateway) {
	norm := strings.TrimSpace(peerCompanyID)
	if norm == "" || peerGateway == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.peerGateways[norm] = peerGateway
}

// GetPeerGateway retrieves the registered Embassy gateway for a peer company.
func (g *Gateway) GetPeerGateway(peerCompanyID string) (*Gateway, error) {
	norm := strings.TrimSpace(peerCompanyID)
	g.mu.RLock()
	defer g.mu.RUnlock()

	gw, exists := g.peerGateways[norm]
	if !exists {
		return nil, fmt.Errorf("peer gateway for company %q not registered", peerCompanyID)
	}
	return gw, nil
}

// SendCrossBorder transmits an outbound border request to a destination company's Embassy.
// Execution steps:
// 1. Validates outbound ACL.
// 2. Runs DataSanitizer on request payload.
// 3. Checks HITL policy; if required, suspends in HITLManager until human approves.
// 4. Transmits sanitized request to peer Embassy's HandleInbound.
func (g *Gateway) SendCrossBorder(ctx context.Context, req *models.BorderRequest) (*models.BorderResponse, error) {
	if req == nil {
		return nil, errors.New("cannot send nil border request")
	}
	if req.TargetCompany == "" {
		return nil, errors.New("target company cannot be empty")
	}
	if req.TargetTool == "" {
		return nil, errors.New("target tool cannot be empty")
	}
	if req.RequestID == "" {
		req.RequestID = fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	if req.OriginCompany == "" {
		req.OriginCompany = g.CompanyID
	}

	// 1. Validate outbound ACL
	if err := g.ACL.ValidateOutbound(req.TargetCompany); err != nil {
		return &models.BorderResponse{
			RequestID: req.RequestID,
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	// 2. Sanitize request payload before crossing border
	sanitizedPayload := g.Sanitizer.SanitizeOutbound(req.Payload)

	// 3. Check HITL policy: flag on request or dynamic policy rule
	g.mu.RLock()
	policy := g.hitlPolicy
	g.mu.RUnlock()

	requiresHITL := req.RequiresHITL || (policy != nil && policy(req))
	if requiresHITL {
		ticket, err := g.HITL.CreateTicket(req, sanitizedPayload)
		if err != nil {
			return nil, fmt.Errorf("failed to create HITL approval ticket: %w", err)
		}

		// Suspend calling goroutine until explicit human approval / rejection / timeout
		if err := g.HITL.WaitForApproval(ctx, ticket); err != nil {
			return &models.BorderResponse{
				RequestID: req.RequestID,
				Success:   false,
				Error:     err.Error(),
			}, err
		}
	}

	// 4. Transmit sanitized request to peer Embassy's HandleInbound
	peerGW, err := g.GetPeerGateway(req.TargetCompany)
	if err != nil {
		return &models.BorderResponse{
			RequestID: req.RequestID,
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	outboundReq := &models.BorderRequest{
		RequestID:     req.RequestID,
		OriginCompany: req.OriginCompany,
		TargetCompany: req.TargetCompany,
		CallerAgentID: req.CallerAgentID,
		TargetTool:    req.TargetTool,
		Payload:       sanitizedPayload,
		RequiresHITL:  req.RequiresHITL,
		Timestamp:     req.Timestamp,
	}
	if outboundReq.Timestamp.IsZero() {
		outboundReq.Timestamp = time.Now()
	}

	return peerGW.HandleInbound(ctx, outboundReq)
}

// HandleInbound processes an incoming border request from an external partner Embassy.
// Execution steps:
// 1. Validates inbound ACL (verifies sender origin and allowed exported tool).
// 2. Dispatches to target tool/agent in local company Guild.
// 3. Sanitizes response data and returns BorderResponse.
func (g *Gateway) HandleInbound(ctx context.Context, req *models.BorderRequest) (*models.BorderResponse, error) {
	if req == nil {
		return nil, errors.New("cannot handle nil border request")
	}

	// 1. Validate inbound ACL (verifies sender origin and allowed tool)
	if err := g.ACL.ValidateInbound(req.OriginCompany, req.TargetTool); err != nil {
		return &models.BorderResponse{
			RequestID: req.RequestID,
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	// 2. Dispatches to target tool/agent in local company Guild
	targetTool, err := g.resolveTool(req.TargetTool)
	if err != nil {
		return &models.BorderResponse{
			RequestID: req.RequestID,
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	// Execute target tool with sanitized payload
	output, err := targetTool.Execute(ctx, req.CallerAgentID, req.Payload)
	if err != nil {
		return &models.BorderResponse{
			RequestID: req.RequestID,
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	// 3. Sanitize response data to protect local company secrets from leaking back
	sanitizedOutput := g.Sanitizer.SanitizeInbound(output)

	return &models.BorderResponse{
		RequestID: req.RequestID,
		Success:   true,
		Data:      sanitizedOutput,
	}, nil
}

// resolveTool finds a tool across direct gateway tools or member agents within the local Guild.
func (g *Gateway) resolveTool(toolName string) (guild.AgentTool, error) {
	g.mu.RLock()
	if tool, exists := g.directTools[toolName]; exists {
		g.mu.RUnlock()
		return tool, nil
	}
	g.mu.RUnlock()

	if g.Guild == nil {
		return nil, models.ErrToolNotFound
	}

	// If toolName is formatted as "agentID/toolName"
	if strings.Contains(toolName, "/") {
		parts := strings.SplitN(toolName, "/", 2)
		agentID, innerTool := parts[0], parts[1]
		if ag, err := g.Guild.GetAgent(agentID); err == nil {
			if t, err := ag.GetTool(innerTool); err == nil {
				return t, nil
			}
		}
	}

	// Search all agents in the guild
	agents := g.Guild.ListAgents()
	for _, ag := range agents {
		if t, err := ag.GetTool(toolName); err == nil {
			return t, nil
		}
	}

	return nil, models.ErrToolNotFound
}
