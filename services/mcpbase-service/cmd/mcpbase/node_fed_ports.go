// Partner, template and agreement actions of the panel.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Dashboard ports for EPIC 5 (F-GW-04): the §6.1 routes for peers,
// templates and agreements answer from embassyfed. Links, jobs and the
// directory stay on the mocks (F-FED-11..16 are not in this wave).

// fedError maps federation errors to the catalogue (F-GW-07).
func fedError(err error) error {
	if err == nil {
		return nil
	}
	code := gateway.ErrCodeInternal
	switch {
	case errors.Is(err, embassyfed.ErrBadInput):
		code = gateway.ErrCodeBadRequest
	case errors.Is(err, embassyfed.ErrBadState):
		code = gateway.ErrCodeConflict
	case errors.Is(err, embassyfed.ErrTemplateInvalid):
		// The reason names a field of the operator's own schema or example.
		return gateway.NewPublicCatalogError(gateway.ErrCodeTemplateInvalid,
			strings.TrimPrefix(err.Error(), embassyfed.ErrTemplateInvalid.Error()+": "))
	case errors.Is(err, embassyfed.ErrPeerUntrusted), errors.Is(err, embassyfed.ErrNotRegistered):
		code = gateway.ErrCodePeerUntrusted
	case errors.Is(err, embassyfed.ErrPeerNotFound), errors.Is(err, embassyfed.ErrTemplateNotFound), errors.Is(err, embassyports.ErrNotFound):
		code = gateway.ErrCodeNotFound
	case errors.Is(err, embassyfed.ErrNoChain), errors.Is(err, embassyfed.ErrDirectoryStale):
		code = gateway.ErrCodeServiceUnavailable
	case errors.Is(err, embassyports.ErrRunLimitReached):
		code = gateway.ErrCodeRunLimitReached
	case errors.Is(err, embassyports.ErrAgreementNotActive):
		code = gateway.ErrCodeAgreementNotActive
	case errors.Is(err, chain.ErrInvalidSignature), errors.Is(err, chain.ErrSignatureExpired):
		code = gateway.ErrCodeSignatureInvalid
	default:
		if mapped, ok := gateway.CatalogCodeForChainError(err); ok {
			code = mapped
		}
	}
	return gateway.NewCatalogError(code, err.Error())
}

func str(req map[string]any, k string) string {
	switch v := req[k].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatInt(int64(v), 10)
	}
	return ""
}

// decode re-encodes a JSON body map into v.
func decode(req map[string]any, v any) error {
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return gateway.NewCatalogError(gateway.ErrCodeBadRequest, err.Error())
	}
	return nil
}

func toMap(v any) map[string]any {
	raw, _ := json.Marshal(v)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

// fedPorts adapts embassyfed.Service to the gateway ports.
type fedPorts struct {
	gateway.FederationPort // every method is replaced below; kept so new port methods default to the mock
	gateway.AgreementPort  // replaced method by method below
	svc                    *embassyfed.Service
	// jobs points at nodeAPI.jobs: links and jobs start after the router
	// is built, and stay nil (503) when not configured.
	jobs **nodeJobs
}

func newFedPorts(svc *embassyfed.Service, jobs **nodeJobs) *fedPorts {
	mock := gateway.NewMockPorts(nil)
	return &fedPorts{FederationPort: mock.Federation, AgreementPort: mock.Agreement, svc: svc, jobs: jobs}
}

// ── peers (F-FED-03)

// ListPeers lists the partner nodes.
func (p *fedPorts) ListPeers(ctx context.Context) (map[string]any, error) {
	peers, err := p.svc.Peers(ctx)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"peers": peers}, nil
}

// PairPeer asks another node to pair.
func (p *fedPorts) PairPeer(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	link, err := p.svc.Pair(ctx, actor, str(req, "wallet"), str(req, "endpoint"))
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"status": "pairing_requested", "peer": link}, nil
}

// ConfirmPeer accepts a pairing request.
func (p *fedPorts) ConfirmPeer(ctx context.Context, actor, wallet string, req map[string]any) (map[string]any, error) {
	accept := true
	if v, ok := req["accept"].(bool); ok {
		accept = v
	}
	link, err := p.svc.ConfirmPeer(ctx, actor, wallet, accept)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"peer": link, "status": link.TrustState}, nil
}

// RevokePeer ends a pairing; its agreements stop.
func (p *fedPorts) RevokePeer(ctx context.Context, actor, wallet string, _ map[string]any) (map[string]any, error) {
	if err := p.svc.RevokePeer(ctx, actor, wallet); err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"peer": strings.ToLower(wallet), "status": embassyfed.TrustRevoked}, nil
}

// ── templates (F-FED-04)

type templateReq struct {
	embassyfed.TemplateDef
	Example json.RawMessage `json:"example"`
}

func exampleBytes(raw json.RawMessage) []byte {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return []byte(s) // CSV examples come as a string
	}
	return raw
}

// ListTemplates lists the report templates.
func (p *fedPorts) ListTemplates(ctx context.Context) (map[string]any, error) {
	t, err := p.svc.Templates(ctx)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"templates": t}, nil
}

// CreateTemplate adds a report template.
func (p *fedPorts) CreateTemplate(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	var r templateReq
	if err := decode(req, &r); err != nil {
		return nil, err
	}
	t, err := p.svc.CreateTemplate(ctx, actor, r.TemplateDef, exampleBytes(r.Example))
	if err != nil {
		return nil, fedError(err)
	}
	return toMap(t), nil
}

// ListTemplateVersions lists the versions of a template.
func (p *fedPorts) ListTemplateVersions(ctx context.Context, id string) (map[string]any, error) {
	t, err := p.svc.TemplateVersions(ctx, id)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"templateId": id, "versions": t}, nil
}

// CreateTemplateVersion adds a version; older ones never change.
func (p *fedPorts) CreateTemplateVersion(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	req["templateId"] = id
	return p.CreateTemplate(ctx, actor, req)
}

// ── agreements (F-FED-05..08)

// ListAgreements lists agreements by status and partner.
func (p *fedPorts) ListAgreements(ctx context.Context, status, counterparty, _ string) (map[string]any, error) {
	list, err := p.svc.AgreementList(ctx, status, counterparty, 0)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"agreements": list}, nil
}

// GetAgreement returns one agreement with its terms.
func (p *fedPorts) GetAgreement(ctx context.Context, id string) (map[string]any, error) {
	a, err := p.svc.Agreement(ctx, id)
	if err != nil {
		return nil, fedError(err)
	}
	return toMap(a), nil
}

// CreateAgreementDraft returns the terms and the EIP-712 digest the Officer
// signs (eth_signTypedData_v4 / personal digest in the UI).
func (p *fedPorts) CreateAgreementDraft(ctx context.Context, _ string, req map[string]any) (map[string]any, error) {
	var r embassyfed.DraftRequest
	if err := decode(req, &r); err != nil {
		return nil, err
	}
	d, err := p.svc.DraftAgreement(ctx, r)
	if err != nil {
		return nil, fedError(err)
	}
	return toMap(d), nil
}

// ProposeAgreement takes the signed draft: the draft fields plus
// agreement_id, deadline and officer_sig.
func (p *fedPorts) ProposeAgreement(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	var r embassyfed.DraftRequest
	if err := decode(req, &r); err != nil {
		return nil, err
	}
	a, err := p.svc.Propose(ctx, actor, r, str(req, "officer_sig"))
	if err != nil {
		return nil, fedError(err)
	}
	return toMap(a), nil
}

func (p *fedPorts) decide(ctx context.Context, actor, id, decision string, req map[string]any) (map[string]any, error) {
	var r embassyfed.DecisionRequest
	if err := decode(req, &r); err != nil {
		return nil, err
	}
	if decision != "" {
		r.Decision = decision
	}
	// Without a signature: return the digest to sign (two-step UI flow).
	if strings.TrimSpace(r.OfficerSig) == "" {
		td, deadline, err := p.svc.DecisionTypedData(ctx, id, r.Decision, r.Deadline)
		if err != nil {
			return nil, fedError(err)
		}
		return map[string]any{"agreementId": id, "decision": r.Decision, "digest": td["digest"], "deadline": deadline,
			"typed_data": td, "status": "signature_required"}, nil
	}
	a, err := p.svc.Decide(ctx, actor, id, r)
	if err != nil {
		return nil, fedError(err)
	}
	return toMap(a), nil
}

// DecideAgreement accepts or rejects a proposal with the Officer's
// signature.
func (p *fedPorts) DecideAgreement(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	return p.decide(ctx, actor, id, "", req)
}

// WithdrawAgreement takes back a proposal that was not answered.
func (p *fedPorts) WithdrawAgreement(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	return p.decide(ctx, actor, id, "withdraw", req)
}

// RequestCancelAgreement asks to end an active agreement.
func (p *fedPorts) RequestCancelAgreement(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	return p.decide(ctx, actor, id, "request_cancellation", req)
}

// RequestChangeAgreement asks the proposer for other terms.
func (p *fedPorts) RequestChangeAgreement(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	if c := str(req, "comment"); c != "" && str(req, "reason") == "" {
		req["reason"] = c
	}
	return p.decide(ctx, actor, id, "change_request", req)
}

// SetAgreementLore turns Lore indexing of an agreement's verified reports on
// or off (requester side).
func (p *fedPorts) SetAgreementLore(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error) {
	enabled, ok := req["enabled"].(bool)
	if !ok {
		return nil, gateway.NewCatalogError(gateway.ErrCodeBadRequest, "enabled (bool) is required")
	}
	v, err := p.svc.SetLore(ctx, actor, agreementID, enabled)
	if err != nil {
		return nil, fedError(err)
	}
	return map[string]any{"agreementId": v.AgreementID, "loreEnabled": v.LoreEnabled}, nil
}

// ListDirectory is the node directory from the finalized registry
// projection (F-FED-11): active, unfrozen nodes with link and pairing marks,
// plus whether the list is stale.
func (p *fedPorts) ListDirectory(ctx context.Context) (map[string]any, error) {
	d, err := p.svc.ListDirectory(ctx)
	if err != nil {
		return nil, fedError(err)
	}
	out := map[string]any{"nodes": d.Nodes, "stale": d.Stale, "age_seconds": d.AgeSeconds}
	if d.Marketplace != nil {
		out["marketplace"] = d.Marketplace
	}
	return out, nil
}

// TemplateWorkspace returns the template page's data, or runs one operation
// on it.
func (p *fedPorts) TemplateWorkspace(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	var r templateReq
	op := ""
	if req != nil {
		if err := decode(req, &r); err != nil {
			return nil, err
		}
		op = str(req, "operation")
		if op == "" {
			return nil, gateway.ErrBadRequest
		}
	}
	result, err := p.svc.TemplateWorkspace(ctx, actor, op, r.TemplateDef, exampleBytes(r.Example))
	if err != nil {
		return nil, fedError(err)
	}
	return result, nil
}
