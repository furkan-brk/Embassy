package main

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
)

// Links and jobs on the dashboard API (F-FED-12..15). A link is named by
// the peer wallet ({id} in /api/v1/links/{id}/…) plus a direction when both
// directions qualify; a job by its local row id.

var errJobsOff = gateway.NewCatalogError(gateway.ErrCodeServiceUnavailable,
	"tool links and remote jobs are off on this node (EMBASSY_JOBS_ADDRESS, EMBASSY_KEY_ENCRYPTION_KEY)")

func jobsError(err error) error {
	var le *embassyjobs.LinkOpError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gateway.ErrInsufficientGas), errors.Is(err, gateway.ErrRPCUnreachable):
		return err
	case errors.Is(err, embassyjobs.ErrOfficerRequired):
		return gateway.NewCatalogError(gateway.ErrCodeNotOfficer, "recipient Officer signature required")
	case errors.As(err, &le):
		code := gateway.ErrCodeConflict
		switch le.Status {
		case 400:
			code = gateway.ErrCodeBadRequest
		case 403:
			code = gateway.ErrCodeForbidden
		case 404:
			code = gateway.ErrCodeNotFound
		case 502:
			code = gateway.ErrCodeUpstreamFailed
		case 503:
			code = gateway.ErrCodeServiceUnavailable
		}
		return gateway.NewCatalogError(code, le.Code+": "+le.Msg)
	case errors.Is(err, embassyjobs.ErrBadRequest):
		return gateway.NewCatalogError(gateway.ErrCodeBadRequest, err.Error())
	case errors.Is(err, embassyjobs.ErrConflict):
		return gateway.NewCatalogError(gateway.ErrCodeConflict, err.Error())
	case errors.Is(err, embassyjobs.ErrUnavailable):
		return gateway.NewCatalogError(gateway.ErrCodeServiceUnavailable, err.Error())
	case errors.Is(err, embassyjobs.ErrNotFound), errors.Is(err, embassydb.ErrNotFound):
		return gateway.NewCatalogError(gateway.ErrCodeNotFound, err.Error())
	}
	return fedError(err)
}

func strList(req map[string]any, k string) []string {
	raw, _ := req[k].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func (j *nodeJobs) checkGas(ctx context.Context, limit uint64) error {
	if j.preflight == nil {
		return nil
	}
	return j.preflight(ctx, limit)
}

func (p *fedPorts) jobsOn() (*nodeJobs, error) {
	if p.jobs == nil || *p.jobs == nil {
		return nil, errJobsOff
	}
	return *p.jobs, nil
}

func (p *fedPorts) ListLinks(ctx context.Context) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	views, err := j.links.List(ctx)
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"self": j.links.Self.Hex(), "links": views}, nil
}

// CreateLink proposes a link to {peer} with {tools} (this node calls the
// peer's tools). The peer must be paired.
func (p *fedPorts) CreateLink(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if err := j.checkGas(ctx, chain.EmbassyGasLimitProposeLink); err != nil {
		return nil, err
	}
	peer := str(req, "peer")
	if pl, err := p.svc.Peer(ctx, peer); err != nil || pl.TrustState != embassyfed.TrustTrusted {
		return nil, gateway.NewCatalogError(gateway.ErrCodePeerUntrusted, "pair with the node before proposing a link")
	}
	res, err := j.links.Do(ctx, actor, chaintq.LinkOpPropose, peer, embassyjobs.LinkRequest{Tools: strList(req, "tools")})
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"link": res}, nil
}

// DecideLink: {decision: accept | counter | accept_counter | reject,
// tools?, direction?}. An accept without tools fetches the offered list
// from the peer (UC-19) — LinksService then checks it hashes to the pending
// on-chain scope before anything is sent.
func (p *fedPorts) DecideLink(ctx context.Context, actor, peer string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	ops := map[string]string{"accept": chaintq.LinkOpAccept, "counter": chaintq.LinkOpCounter,
		"accept_counter": chaintq.LinkOpAcceptCounter, "reject": chaintq.LinkOpReject}
	op, ok := ops[str(req, "decision")]
	if !ok {
		return nil, gateway.NewCatalogError(gateway.ErrCodeBadRequest, "decision must be accept, counter, accept_counter or reject")
	}
	limits := map[string]uint64{chaintq.LinkOpAccept: chain.EmbassyGasLimitAcceptLink, chaintq.LinkOpCounter: chain.EmbassyGasLimitCounterLink,
		chaintq.LinkOpAcceptCounter: chain.EmbassyGasLimitAcceptCounter, chaintq.LinkOpReject: chain.EmbassyGasLimitRejectLink}
	if err := j.checkGas(ctx, limits[op]); err != nil {
		return nil, err
	}
	tools := strList(req, "tools")
	if len(tools) == 0 && (op == chaintq.LinkOpAccept || op == chaintq.LinkOpAcceptCounter) {
		if tools, err = p.offeredTools(ctx, j, peer, op); err != nil {
			return nil, err
		}
	}
	res, err := j.links.Do(ctx, actor, op, peer, embassyjobs.LinkRequest{Tools: tools, Direction: str(req, "direction")})
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"link": res}, nil
}

// offeredTools fetches the pending scope list of the link the decision is
// about from the peer that offered it.
func (p *fedPorts) offeredTools(ctx context.Context, j *nodeJobs, peer, op string) ([]string, error) {
	if !common.IsHexAddress(peer) {
		return nil, gateway.NewCatalogError(gateway.ErrCodeBadRequest, "link id must be the peer wallet")
	}
	self := j.links.Self
	from, to := common.HexToAddress(peer), self // accept: the peer's proposal on peer → self
	if op == chaintq.LinkOpAcceptCounter {
		from, to = self, common.HexToAddress(peer) // the peer's counter on self → peer
	}
	views, err := j.links.List(ctx)
	if err != nil {
		return nil, jobsError(err)
	}
	hash := ""
	for _, v := range views {
		if strings.EqualFold(v.FromNode, from.Hex()) && strings.EqualFold(v.ToNode, to.Hex()) {
			hash = v.PendingScopeHash
		}
	}
	if hash == "" {
		return nil, gateway.NewCatalogError(gateway.ErrCodeConflict, "no pending offer on this link in the finalized mirror")
	}
	endpoint, err := j.peer(ctx, peer)
	if err != nil {
		return nil, fedError(err)
	}
	tools, err := j.fetch(ctx, endpoint, from, to, hash)
	if err != nil {
		return nil, gateway.NewCatalogError(gateway.ErrCodeUpstreamFailed, "the peer did not serve the offered tool list: "+err.Error())
	}
	return tools, nil
}

func (p *fedPorts) GrantLink(ctx context.Context, actor, peer string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if err := j.checkGas(ctx, chain.EmbassyGasLimitSetGrant); err != nil {
		return nil, err
	}
	res, err := j.links.Do(ctx, actor, chaintq.LinkOpGrant, peer, embassyjobs.LinkRequest{Tools: strList(req, "tools")})
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"link": res}, nil
}

func (p *fedPorts) RevokeLink(ctx context.Context, actor, peer string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if err := j.checkGas(ctx, chain.EmbassyGasLimitRevokeLink); err != nil {
		return nil, err
	}
	res, err := j.links.Do(ctx, actor, chaintq.LinkOpRevoke, peer, embassyjobs.LinkRequest{Direction: str(req, "direction")})
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"link": res}, nil
}

func (p *fedPorts) PendingJobs(ctx context.Context, actor string, before uint, limit int, summary bool) (map[string]any, error) {
	if actor == "" {
		return nil, gateway.ErrBadRequest
	}
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	page, total, err := j.jobs.PendingNodeApprovals(ctx, before, limit, summary)
	if err != nil {
		return nil, jobsError(err)
	}
	out := map[string]any{"pending_count": total}
	if !summary {
		out["jobs"] = page.Jobs
		out["next_before"] = page.NextBefore
	}
	return out, nil
}

func (p *fedPorts) ListJobs(ctx context.Context, actor, direction string, before uint, limit int) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if actor == "" || (direction != "" && direction != "in" && direction != "out") {
		return nil, gateway.ErrBadRequest
	}
	page, err := j.jobs.ListViewsPage(ctx, actor, direction, "", true, before, limit)
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"jobs": page.Jobs, "next_before": page.NextBefore}, nil
}

// CreateJob dispatches {tool} with {args} to {peer} (UC-21). Refused while
// the node directory is stale (UC-18 E1).
func (p *fedPorts) CreateJob(ctx context.Context, actor string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if err := j.checkGas(ctx, chain.EmbassyGasLimitCreateJob); err != nil {
		return nil, err
	}
	if err := p.svc.DirectoryFresh(ctx); err != nil {
		return nil, gateway.NewCatalogError(gateway.ErrCodeRPCUnreachable, err.Error())
	}
	args, _ := req["args"].(map[string]any)
	row, err := j.jobs.Submit(ctx, actor, str(req, "peer"), str(req, "tool"), args)
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"jobId": strconv.FormatUint(uint64(row.ID), 10), "status": row.State}, nil
}

// DecideJob is the Officer's approve / reject of an inbound job waiting
// for approval: {approve: bool, reason?: 1..8}.
func (p *fedPorts) DecideJob(ctx context.Context, actor, id string, req map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	rowID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, gateway.NewCatalogError(gateway.ErrCodeBadRequest, "job id must be the local row id")
	}
	approve, ok := req["approve"].(bool)
	if !ok {
		return nil, gateway.NewCatalogError(gateway.ErrCodeBadRequest, "approve (bool) is required")
	}
	details, err := embassydb.NewJobs(j.jobs.DB).Get(ctx, uint(rowID), models.EmbassyJobIn)
	if err != nil {
		return nil, jobsError(err)
	}
	var decision embassyjobs.OfficerDecisionRequest
	if err := decode(req, &decision); err != nil {
		return nil, err
	}
	if decision.Signature == "" {
		decision.Signature = str(req, "officer_sig")
	}
	if _, exists := req["reason"]; exists {
		var legacy struct {
			Reason uint8 `json:"reason"`
		}
		if err := decode(req, &legacy); err != nil {
			return nil, err
		}
		decision.ReasonCode = legacy.Reason
	}
	challenge, err := j.decisions.Verify(ctx, actor, details, approve, decision)
	if err != nil {
		return nil, jobsError(err)
	}
	if challenge != nil {
		return toMap(challenge), nil
	}
	limit := uint64(chain.EmbassyGasLimitRejectJob)
	if approve {
		limit = chain.EmbassyGasLimitAcceptJob + chain.EmbassyGasLimitCompleteJob
	}
	if err := j.checkGas(ctx, limit); err != nil {
		return nil, err
	}
	row, err := j.engine.DecideNote(ctx, actor, uint(rowID), approve, decision.ReasonCode, decision.Note)
	if err != nil {
		return nil, jobsError(err)
	}
	j.kick()
	return map[string]any{"jobId": id, "status": row.State}, nil
}

func (p *fedPorts) Job(ctx context.Context, actor string, id uint) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	if actor == "" {
		return nil, gateway.ErrBadRequest
	}
	view, err := j.jobs.Get(ctx, actor, id, true)
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"job": view}, nil
}

func (p *fedPorts) CancelJob(ctx context.Context, actor string, id uint) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	row, err := j.engine.Cancel(ctx, actor, id)
	if err != nil {
		return nil, jobsError(err)
	}
	j.kick()
	return map[string]any{"status": row.State}, nil
}

func (p *fedPorts) AttachScope(ctx context.Context, actor, peer string, body map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	var req embassyjobs.LinkRequest
	if err := decode(body, &req); err != nil {
		return nil, err
	}
	view, err := j.links.AttachScope(ctx, actor, peer, req)
	if err != nil {
		return nil, jobsError(err)
	}
	return map[string]any{"link": view}, nil
}

func (p *fedPorts) ListPolicies(ctx context.Context) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	rows, err := (&embassyjobs.PolicyService{DB: j.jobs.DB}).List(ctx)
	return map[string]any{"policies": rows}, jobsError(err)
}

func (p *fedPorts) PutPolicy(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	var req embassyjobs.PolicyInputRule
	if err := decode(body, &req); err != nil {
		return nil, err
	}
	if req.Mode != "approve" && req.Mode != "deny" {
		return nil, gateway.ErrBadRequest
	}
	rule, err := (&embassyjobs.PolicyService{DB: j.jobs.DB}).Put(ctx, actor, req)
	return map[string]any{"policy": rule}, jobsError(err)
}

func (p *fedPorts) DeletePolicy(ctx context.Context, actor string, id uint) (map[string]any, error) {
	j, err := p.jobsOn()
	if err != nil {
		return nil, err
	}
	err = (&embassyjobs.PolicyService{DB: j.jobs.DB}).Delete(ctx, actor, id)
	return map[string]any{"deleted": err == nil}, jobsError(err)
}
