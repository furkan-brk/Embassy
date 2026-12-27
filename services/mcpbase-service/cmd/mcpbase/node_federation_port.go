// Pairing and tool links behind the embassyports.IFederation interface.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

// federationPort is embassyports.IFederation (SDD Table 19) on the node:
// pairing and the directory from embassyfed, links and jobs from the
// embassyjobs services the node runs without Temporal. A link id is
// "<direction>:<peer wallet>" with direction out (we call the peer's tools)
// or in (the peer calls ours). The audit actor is "admin": the SDD calls
// carry no caller, the dashboard routes (which do) are the normal path.
type federationPort struct{ n *nodeAPI }

var _ embassyports.IFederation = federationPort{}

const fedPortActor = "admin"

func peerLink(p *embassyfed.PeerLink) embassyports.PeerLink {
	return embassyports.PeerLink{Wallet: p.PeerWallet, NodeID: p.PeerNodeID, Endpoint: p.Endpoint, TrustState: p.TrustState}
}

// PairPeer asks the node at endpoint to pair; its wallet comes from the
// unsigned /peer/v1/health and must be an active registry node.
func (f federationPort) PairPeer(ctx context.Context, endpoint string) (embassyports.PeerLink, error) {
	if f.n.fed == nil || f.n.peerClient == nil {
		return embassyports.PeerLink{}, embassyfed.ErrNoChain
	}
	id, _, err := f.n.peerClient.Health(ctx, endpoint)
	if err != nil {
		return embassyports.PeerLink{}, fmt.Errorf("%w: %v", embassyports.ErrPeerUnreachable, err)
	}
	if !common.IsHexAddress(id) {
		return embassyports.PeerLink{}, fmt.Errorf("%w: peer health has no node id", embassyports.ErrSignatureInvalid)
	}
	p, err := f.n.fed.Pair(ctx, fedPortActor, id, endpoint)
	if err != nil {
		return embassyports.PeerLink{}, err
	}
	return peerLink(p), nil
}

func (f federationPort) ConfirmPairing(ctx context.Context, wallet string) (embassyports.PeerLink, error) {
	if f.n.fed == nil {
		return embassyports.PeerLink{}, embassyfed.ErrNoChain
	}
	p, err := f.n.fed.ConfirmPeer(ctx, fedPortActor, wallet, true)
	if err != nil {
		return embassyports.PeerLink{}, err
	}
	return peerLink(p), nil
}

func (f federationPort) RevokePeer(ctx context.Context, wallet string) error {
	if f.n.fed == nil {
		return embassyfed.ErrNoChain
	}
	return f.n.fed.RevokePeer(ctx, fedPortActor, wallet)
}

// ListDirectory returns the directory; a stale one is still returned, with
// ErrRPCUnavailable (UC-18 E1: show the cache, refuse new jobs).
func (f federationPort) ListDirectory(ctx context.Context) ([]embassyports.NodeDirectoryEntry, error) {
	if f.n.fed == nil {
		return nil, embassyfed.ErrNoChain
	}
	d, err := f.n.fed.ListDirectory(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]embassyports.NodeDirectoryEntry, 0, len(d.Nodes))
	for _, e := range d.Nodes {
		out = append(out, e.NodeDirectoryEntry)
	}
	if d.Stale {
		return out, embassyfed.ErrDirectoryStale
	}
	return out, nil
}

func (f federationPort) jobsOn() (*nodeJobs, error) {
	if f.n.jobs == nil {
		return nil, fmt.Errorf("%w: tool links and remote jobs are off on this node", embassyports.ErrInvalidState)
	}
	return f.n.jobs, nil
}

func splitLinkID(id string) (dir, peer string, err error) {
	dir, peer, ok := strings.Cut(id, ":")
	if !ok || (dir != embassyjobs.LinkOut && dir != embassyjobs.LinkIn) || !common.IsHexAddress(peer) {
		return "", "", fmt.Errorf("%w: link id is \"out:<wallet>\" or \"in:<wallet>\"", embassyports.ErrInvalidState)
	}
	return dir, peer, nil
}

func (f federationPort) record(ctx context.Context, j *nodeJobs, dir, peer string) (embassyports.LinkRecord, error) {
	views, err := j.links.List(ctx)
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	for _, v := range views {
		if v.Direction == dir && strings.EqualFold(v.Peer, peer) {
			status := v.State
			if v.Pending != "" && v.Pending != "none" {
				status = v.Pending
			}
			return embassyports.LinkRecord{LinkID: dir + ":" + common.HexToAddress(peer).Hex(), PeerWallet: v.Peer, Direction: dir,
				ScopeHash: v.AgreedScopeHash, Agreed: v.AgreedTools, Granted: v.GrantTools, Version: int(v.Version), Status: status}, nil
		}
	}
	// Sent but not finalized yet: the mirror has nothing to show.
	return embassyports.LinkRecord{LinkID: dir + ":" + common.HexToAddress(peer).Hex(), PeerWallet: peer, Direction: dir, Status: "pending"}, nil
}

func linkFailure(err error) error {
	if le, ok := err.(*embassyjobs.LinkOpError); ok && le.Code == "scope_mismatch" {
		return fmt.Errorf("%w: %s", embassyports.ErrScopeMismatch, le.Msg)
	}
	return err
}

func (f federationPort) ProposeToolLink(ctx context.Context, peer string, tools []string) (embassyports.LinkRecord, error) {
	j, err := f.jobsOn()
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	if _, err := j.links.Do(ctx, fedPortActor, chaintq.LinkOpPropose, peer, embassyjobs.LinkRequest{Tools: tools}); err != nil {
		return embassyports.LinkRecord{}, linkFailure(err)
	}
	return f.record(ctx, j, embassyjobs.LinkOut, peer)
}

// DecideToolLink accepts (naming expectedScopeHash; the list is fetched from
// the peer and must hash to it) or rejects the pending offer on linkID.
// Errors: ErrScopeMismatch.
func (f federationPort) DecideToolLink(ctx context.Context, linkID string, decision embassyports.DecisionKind, expected string) (embassyports.LinkRecord, error) {
	j, err := f.jobsOn()
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	dir, peer, err := splitLinkID(linkID)
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	if decision == embassyports.DecisionReject {
		if _, err := j.links.Do(ctx, fedPortActor, chaintq.LinkOpReject, peer, embassyjobs.LinkRequest{Direction: dir}); err != nil {
			return embassyports.LinkRecord{}, linkFailure(err)
		}
		return f.record(ctx, j, dir, peer)
	}
	op := chaintq.LinkOpAccept // the peer's proposal on peer → us
	from, to := common.HexToAddress(peer), j.links.Self
	if dir == embassyjobs.LinkOut {
		op, from, to = chaintq.LinkOpAcceptCounter, j.links.Self, common.HexToAddress(peer) // the peer's counter on us → peer
	}
	endpoint, err := j.peer(ctx, peer)
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	tools, err := j.fetch(ctx, endpoint, from, to, expected)
	if err != nil {
		return embassyports.LinkRecord{}, fmt.Errorf("%w: %v", embassyports.ErrPeerUnreachable, err)
	}
	if _, h, err := embassyjobs.NormalizeScope(tools, false); err != nil || !strings.EqualFold(chaintq.HashHex(h), "0x"+strings.TrimPrefix(strings.ToLower(expected), "0x")) {
		return embassyports.LinkRecord{}, fmt.Errorf("%w: the peer's list does not hash to %s", embassyports.ErrScopeMismatch, expected)
	}
	if _, err := j.links.Do(ctx, fedPortActor, op, peer, embassyjobs.LinkRequest{Tools: tools}); err != nil {
		return embassyports.LinkRecord{}, linkFailure(err)
	}
	return f.record(ctx, j, dir, peer)
}

// GrantTools sets (or, empty, clears) the grant on the peer's link to us.
func (f federationPort) GrantTools(ctx context.Context, linkID string, tools []string) (embassyports.LinkRecord, error) {
	j, err := f.jobsOn()
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	dir, peer, err := splitLinkID(linkID)
	if err != nil || dir != embassyjobs.LinkIn {
		return embassyports.LinkRecord{}, fmt.Errorf("%w: only the provider (link in:<peer>) grants", embassyports.ErrInvalidState)
	}
	if _, err := j.links.Do(ctx, fedPortActor, chaintq.LinkOpGrant, peer, embassyjobs.LinkRequest{Tools: tools}); err != nil {
		return embassyports.LinkRecord{}, linkFailure(err)
	}
	return f.record(ctx, j, dir, peer)
}

func (f federationPort) RevokeLink(ctx context.Context, linkID string) (embassyports.LinkRecord, error) {
	j, err := f.jobsOn()
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	dir, peer, err := splitLinkID(linkID)
	if err != nil {
		return embassyports.LinkRecord{}, err
	}
	if _, err := j.links.Do(ctx, fedPortActor, chaintq.LinkOpRevoke, peer, embassyjobs.LinkRequest{Direction: dir}); err != nil {
		return embassyports.LinkRecord{}, linkFailure(err)
	}
	return f.record(ctx, j, dir, peer)
}

// DispatchJob sends toolID ("<service>/<tool>") with args over the out link.
// Errors: ErrLinkInactive, ErrToolOutOfScope (the receiver decides scope;
// here only a link that is not active is refused up front).
func (f federationPort) DispatchJob(ctx context.Context, linkID, toolID string, args json.RawMessage) (embassyports.JobRecord, error) {
	j, err := f.jobsOn()
	if err != nil {
		return embassyports.JobRecord{}, err
	}
	dir, peer, err := splitLinkID(linkID)
	if err != nil || dir != embassyjobs.LinkOut {
		return embassyports.JobRecord{}, fmt.Errorf("%w: jobs go over an out:<peer> link", embassyports.ErrLinkInactive)
	}
	if err := f.n.fed.DirectoryFresh(ctx); err != nil {
		return embassyports.JobRecord{}, err
	}
	rec, err := f.record(ctx, j, dir, peer)
	if err != nil {
		return embassyports.JobRecord{}, err
	}
	if rec.Status != "active" {
		return embassyports.JobRecord{}, embassyports.ErrLinkInactive
	}
	if len(rec.Agreed)+len(rec.Granted) > 0 && !contains(append(rec.Agreed, rec.Granted...), toolID) {
		return embassyports.JobRecord{}, embassyports.ErrToolOutOfScope
	}
	var a map[string]any
	if len(args) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return embassyports.JobRecord{}, fmt.Errorf("%w: args must be a JSON object", embassyports.ErrInvalidState)
		}
	}
	row, err := j.jobs.Submit(ctx, fedPortActor, peer, toolID, a)
	if err != nil {
		return embassyports.JobRecord{}, err
	}
	return embassyports.JobRecord{JobID: strconv.FormatUint(uint64(row.ID), 10), LinkID: rec.LinkID, ToolID: toolID, Status: row.State}, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
