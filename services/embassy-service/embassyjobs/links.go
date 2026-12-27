// Tool links between two nodes: propose, accept, counter, grant and revoke.

package embassyjobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/embassydb"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Link management (E9 #18, ADR §3.2/§4). Writes go through chain-tq
// (chaintq.LinkWorkflow); state is READ from this node's mirror of finalized
// link events (embassy_links, written by the chain listener).
//
// Where the plain scope lists come from — the chain only holds hashes (§4):
//
//   - A list this node OFFERS (propose / counter / grant) is entered by its
//     operator; it is stored in embassy_scope_lists under its hash BEFORE the
//     write is sent.
//   - A list the counterparty offers reaches this operator out of band (the
//     two institutions agree on it); the operator types it into accept /
//     accept-counter. Its hash must equal the pending hash in the mirror
//     (else 409 scope_mismatch, nothing sent) and is sent as
//     expectedScopeHash, so the contract refuses it too if it changed.
//   - When the version activates, the listener copies the known lists into
//     embassy_link_scopes for that version. A hash without a known list (e.g.
//     a grant the counterparty set on our outbound link) can be attached later
//     with POST /links/:peer/scope; until then nothing is allowed under it.

// LinkChain sends one link write (satisfied by *chaintq.Client).
type LinkChain interface {
	LinkWrite(ctx context.Context, in chaintq.LinkOpInput) (chaintq.TxResult, error)
}

// LinksService is the link API's logic. Self is this node's wallet.
type LinksService struct {
	DB    *gorm.DB
	Self  common.Address
	Chain LinkChain
	// Peers names the peers in List (optional; nil = addresses only).
	Peers *PeerDirectory
}

// Link directions as seen from this node.
const (
	LinkOut = "out" // self → peer: we call the peer's tools (we are A)
	LinkIn  = "in"  // peer → self: the peer calls our tools (we are B)
)

// LinkView is one mirrored link plus the lists this node knows.
type LinkView struct {
	models.EmbassyLink
	Direction string `json:"direction"`
	Peer      string `json:"peer"`
	// PeerName is the peer's registry displayName ("" when unregistered or
	// the registry could not be read in time).
	PeerName string `json:"peer_name,omitempty"`
	// OfferedBy is the node whose offer is pending ("" when none).
	OfferedBy string `json:"offered_by,omitempty"`
	// *Tools are nil when the list behind the hash is unknown locally.
	PendingTerms   *LinkTerms `json:"pending_terms,omitempty"`
	AgreedTerms    *LinkTerms `json:"agreed_terms,omitempty"`
	Remaining      *int64     `json:"remaining,omitempty"`
	NextAt         *int64     `json:"next_at,omitempty"`
	PendingTools   []string   `json:"pending_tools"`
	AgreedTools    []string   `json:"agreed_tools"`
	GrantTools     []string   `json:"grant_tools"`
	EffectiveTools []string   `json:"effective_tools"` // embassy_link_scopes at Version (agreed ∪ grant)
}

// LinkOpResult is what a link write returns.
type LinkOpResult struct {
	Op        string `json:"op"`
	Peer      string `json:"peer"`
	ScopeHash string `json:"scope_hash,omitempty"`
	TxHash    string `json:"tx_hash,omitempty"`
	// Pending: the tx was sent but its outcome is not known yet — watch
	// GET /links for the mirror to change.
	Pending bool `json:"pending"`
}

// LinkOpError is a refused link operation (HTTP status + stable code).
type LinkOpError struct {
	Status int
	Code   string
	Msg    string
	TxHash string
}

func (e *LinkOpError) Error() string { return e.Code + ": " + e.Msg }

func linkErr(status int, code, msg string) error {
	return &LinkOpError{Status: status, Code: code, Msg: msg}
}

// NormalizeScope validates, dedupes and sorts a scope list.
func NormalizeScope(tools []string, allowEmpty bool) ([]string, [32]byte, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range tools {
		t = strings.TrimSpace(t)
		if _, _, ok := SplitTool(t); !ok {
			return nil, [32]byte{}, linkErr(400, "bad_scope", fmt.Sprintf("tool %q is not \"<toolset>/<tool>\"", t))
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		if allowEmpty {
			return out, [32]byte{}, nil
		}
		return nil, [32]byte{}, linkErr(400, "bad_scope", "at least one tool is required")
	}
	if len(out) > 500 {
		return nil, [32]byte{}, linkErr(400, "bad_scope", "too many tools (max 500)")
	}
	sort.Strings(out)
	h, err := chain.ScopeHashStrict(out)
	if err != nil {
		return nil, [32]byte{}, linkErr(400, "bad_scope", err.Error())
	}
	return out, h, nil
}

func (s *LinksService) peerAddr(peer string) (common.Address, error) {
	if !common.IsHexAddress(peer) {
		return common.Address{}, linkErr(400, "bad_request", "peer must be a node address")
	}
	p := common.HexToAddress(peer)
	if p == s.Self || p == (common.Address{}) {
		return common.Address{}, linkErr(400, "bad_request", "peer must be another node")
	}
	return p, nil
}

func (s *LinksService) mirror(ctx context.Context, from, to common.Address) (*models.EmbassyLink, error) {
	l, err := embassydb.NewLinks(s.DB).Get(ctx, from.Hex(), to.Hex())
	if errors.Is(err, embassydb.ErrNotFound) {
		return nil, nil
	}
	return l, err
}

func (s *LinksService) saveList(ctx context.Context, from, to common.Address, h [32]byte, tools []string) error {
	body, _ := json.Marshal(tools)
	return s.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&models.EmbassyScopeList{
		FromNode: from.Hex(), ToNode: to.Hex(), ScopeHash: chaintq.HashHex(h), ToolsJSON: string(body)}).Error
}

func (s *LinksService) list(ctx context.Context, from, to, hash string) []string {
	if hash == "" {
		return nil
	}
	var row models.EmbassyScopeList
	if s.DB.WithContext(ctx).Where("from_node = ? AND to_node = ? AND scope_hash = ?", from, to, hash).Take(&row).Error != nil {
		return nil
	}
	var tools []string
	_ = json.Unmarshal([]byte(row.ToolsJSON), &tools)
	return tools
}

// List returns every mirrored link involving this node.
func (s *LinksService) List(ctx context.Context) ([]LinkView, error) {
	self := s.Self.Hex()
	rows, err := embassydb.NewLinks(s.DB).Involving(ctx, self)
	if err != nil {
		return nil, err
	}
	out := make([]LinkView, 0, len(rows))
	scopes := &DBScopeProvider{DB: s.DB}
	for _, r := range rows {
		v := LinkView{EmbassyLink: r, Direction: LinkIn, Peer: r.FromNode}
		if r.FromNode == self {
			v.Direction, v.Peer = LinkOut, r.ToNode
		}
		switch r.Pending {
		case chain.PendingProposed.String():
			v.OfferedBy = r.FromNode
		case chain.PendingCountered.String():
			v.OfferedBy = r.ToNode
		}
		v.PendingTools, v.PendingTerms = s.document(ctx, r.FromNode, r.ToNode, r.PendingScopeHash)
		v.AgreedTools, v.AgreedTerms = s.document(ctx, r.FromNode, r.ToNode, r.AgreedScopeHash)
		if t := v.AgreedTerms; t != nil && v.Direction == LinkIn {
			var stamps []time.Time
			if err := usage(s.DB.WithContext(ctx), r.FromNode, time.Now().UTC()).Order("quota_at").Pluck("quota_at", &stamps).Error; err != nil {
				return nil, err
			}
			left := max(int64(0), t.CallsPerHour-int64(len(stamps)))
			v.Remaining = &left
			if left == 0 {
				next := stamps[int64(len(stamps))-t.CallsPerHour].Add(time.Hour).Unix()
				v.NextAt = &next
			}
		}
		v.GrantTools = s.list(ctx, r.FromNode, r.ToNode, r.GrantScopeHash)
		eff, err := scopes.EffectiveScope(ctx, common.HexToAddress(r.FromNode), common.HexToAddress(r.ToNode), r.Version)
		if err != nil {
			return nil, err
		}
		sort.Strings(eff)
		v.EffectiveTools = eff
		out = append(out, v)
	}
	peers := make([]string, len(out))
	for i := range out {
		peers[i] = out[i].Peer
	}
	names := s.Peers.Names(ctx, peers)
	for i := range out {
		out[i].PeerName = names[strings.ToLower(out[i].Peer)]
	}
	return out, nil
}

// LinkRequest is the body of every link write.
type LinkRequest struct {
	Terms     *LinkTerms `json:"-"`
	Tools     []string   `json:"tools"`
	Direction string     `json:"direction"` // reject / revoke / scope: "in" | "out" (inferred when unambiguous)
	Kind      string     `json:"kind"`      // scope attach: agreed | grant | pending
}

// Do runs one link operation for operator. op is a chaintq.LinkOp*.
func (s *LinksService) Do(ctx context.Context, operator, op, peer string, req LinkRequest) (*LinkOpResult, error) {
	p, err := s.peerAddr(peer)
	if err != nil {
		return nil, err
	}
	res, err := s.do(ctx, op, p, req)
	result := "sent"
	switch {
	case err != nil:
		var le *LinkOpError
		if errors.As(err, &le) {
			result = "refused:" + le.Code
		} else {
			result = "error"
		}
	case res.Pending:
		result = "pending"
	}
	detail := ""
	if res != nil && res.ScopeHash != "" {
		detail = "scope=" + res.ScopeHash
	}
	if res != nil && res.TxHash != "" {
		detail = strings.TrimSpace(detail + " tx=" + res.TxHash)
	}
	writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: strings.ToLower(operator), Action: AuditLinkPrefix + op, Peer: p.Hex(),
		Result: result, Detail: detail})
	return res, err
}

func (s *LinksService) do(ctx context.Context, op string, p common.Address, req LinkRequest) (*LinkOpResult, error) {
	self := s.Self
	res := &LinkOpResult{Op: op, Peer: p.Hex()}
	in := chaintq.LinkWriteInput{Peer: p.Hex()}
	switch op {
	case chaintq.LinkOpPropose, chaintq.LinkOpCounter, chaintq.LinkOpGrant, chaintq.LinkOpAccept, chaintq.LinkOpAcceptCounter:
		tools, h, err := NormalizeScope(req.Tools, op == chaintq.LinkOpGrant)
		if err != nil {
			return nil, err
		}
		from, to := p, self // B-side ops act on peer → self
		if op == chaintq.LinkOpPropose || op == chaintq.LinkOpAcceptCounter {
			from, to = self, p
		}
		var raw string
		if req.Terms != nil {
			if op == chaintq.LinkOpGrant || req.Terms.ValidUntil <= time.Now().Unix() {
				return nil, linkErr(400, "invalid_terms", "expired or invalid terms")
			}
			terms := *req.Terms
			terms.Tools = tools
			raw, h, err = terms.Canonical()
			if err != nil {
				return nil, err
			}
		}
		if err := s.precheck(ctx, op, from, to, h); err != nil {
			return nil, err
		}
		if len(tools) > 0 {
			if raw != "" {
				err = s.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&models.EmbassyScopeList{FromNode: from.Hex(), ToNode: to.Hex(), ScopeHash: chaintq.HashHex(h), ToolsJSON: raw}).Error
			} else {
				err = s.saveList(ctx, from, to, h, tools)
			}
			if err != nil {
				return nil, err
			}
			in.ScopeHash = chaintq.HashHex(h)
			res.ScopeHash = in.ScopeHash
		}
	case chaintq.LinkOpReject, chaintq.LinkOpRevoke:
		from, to, err := s.pickLink(ctx, op, p, req.Direction)
		if err != nil {
			return nil, err
		}
		in.From, in.To = from.Hex(), to.Hex()
	default:
		return nil, linkErr(400, "bad_request", "unknown link operation")
	}
	if s.Chain == nil {
		return nil, linkErr(503, "unavailable", "chain writes are not configured (USE_TEMPORAL / chain-tq)")
	}
	tx, err := s.Chain.LinkWrite(ctx, chaintq.LinkOpInput{Op: op, LinkWriteInput: in})
	if err != nil {
		return res, mapChainLinkErr(err, res)
	}
	res.TxHash, res.Pending = tx.TxHash, tx.Pending
	return res, nil
}

// precheck verifies the operator's list against the mirror before anything is sent.
func (s *LinksService) precheck(ctx context.Context, op string, from, to common.Address, h [32]byte) error {
	l, err := s.mirror(ctx, from, to)
	if err != nil {
		return err
	}
	want := ""
	switch op {
	case chaintq.LinkOpPropose:
		return nil
	case chaintq.LinkOpAccept, chaintq.LinkOpCounter:
		want = chain.PendingProposed.String()
	case chaintq.LinkOpAcceptCounter:
		want = chain.PendingCountered.String()
	case chaintq.LinkOpGrant:
		if l == nil || l.State != chain.LinkStateActive.String() {
			return linkErr(409, "link_not_active", "a grant needs an Active link from the peer")
		}
		return nil
	}
	if l == nil || l.Pending != want {
		return linkErr(409, "link_state", "no "+want+" offer on this link in the finalized mirror")
	}
	if op != chaintq.LinkOpCounter && l.PendingScopeHash != chaintq.HashHex(h) {
		return linkErr(409, "scope_mismatch", "the entered tool list does not hash to the pending on-chain scope "+l.PendingScopeHash)
	}
	return nil
}

func (s *LinksService) pickLink(ctx context.Context, op string, p common.Address, dir string) (common.Address, common.Address, error) {
	usable := func(l *models.EmbassyLink) bool {
		if l == nil {
			return false
		}
		if op == chaintq.LinkOpReject {
			return l.Pending != chain.PendingNone.String()
		}
		return l.Pending != chain.PendingNone.String() || l.State == chain.LinkStateActive.String()
	}
	out, err := s.mirror(ctx, s.Self, p)
	if err != nil {
		return common.Address{}, common.Address{}, err
	}
	in, err := s.mirror(ctx, p, s.Self)
	if err != nil {
		return common.Address{}, common.Address{}, err
	}
	switch {
	case dir == LinkOut:
		return s.Self, p, nil
	case dir == LinkIn:
		return p, s.Self, nil
	case dir != "":
		return common.Address{}, common.Address{}, linkErr(400, "bad_request", "direction must be \"in\" or \"out\"")
	case usable(out) && usable(in):
		return common.Address{}, common.Address{}, linkErr(400, "direction_required", "both directions qualify; pass direction")
	case usable(out):
		return s.Self, p, nil
	case usable(in):
		return p, s.Self, nil
	}
	return common.Address{}, common.Address{}, linkErr(409, "link_state", "nothing to "+op+" with this peer in the finalized mirror")
}

func mapChainLinkErr(err error, res *LinkOpResult) error {
	var le *chaintq.LinkError
	if !errors.As(err, &le) {
		log.Printf("[embassyjobs] link write: %v", err)
		return linkErr(503, "unavailable", "chain-tq unavailable")
	}
	e := &LinkOpError{Msg: le.Msg, TxHash: le.TxHash}
	switch le.Type {
	case chaintq.ErrLinkWaitTimeout, chaintq.ErrTypeSendAmbiguous:
		res.Pending, res.TxHash = true, le.TxHash
		return nil
	case chaintq.ErrTypeEmbassyScopeMismatch:
		e.Status, e.Code = 409, "scope_mismatch"
	case chaintq.ErrTypeEmbassyLinkState:
		e.Status, e.Code = 409, "link_state"
	case chaintq.ErrTypeEmbassyLinkNotActive:
		e.Status, e.Code = 409, "link_not_active"
	case chaintq.ErrTypeEmbassyNodeInactive:
		e.Status, e.Code = 409, "node_inactive"
	case chaintq.ErrTypeEmbassyNotAuthorized:
		e.Status, e.Code = 403, "not_authorized"
	case chaintq.ErrTypeEmbassyBadScope:
		e.Status, e.Code = 400, "bad_scope"
	case chaintq.ErrTypeEmbassyPaused:
		e.Status, e.Code = 503, "paused"
	case chaintq.ErrTypeNotConfigured:
		e.Status, e.Code = 503, "unavailable"
	default:
		e.Status, e.Code = 502, "chain_failed"
	}
	return e
}

// AttachScope records the plain list behind a hash the mirror already shows
// (kind pending / agreed / grant on the chosen direction). The list must hash
// to it; for agreed/grant it is also written as the scope of the link's
// CURRENT version (earlier versions keep whatever they had).
func (s *LinksService) AttachScope(ctx context.Context, operator, peer string, req LinkRequest) (*LinkView, error) {
	p, err := s.peerAddr(peer)
	if err != nil {
		return nil, err
	}
	from, to := p, s.Self
	switch req.Direction {
	case LinkOut:
		from, to = s.Self, p
	case LinkIn, "":
	default:
		return nil, linkErr(400, "bad_request", "direction must be \"in\" or \"out\"")
	}
	tools, h, err := NormalizeScope(req.Tools, false)
	if err != nil {
		return nil, err
	}
	l, err := s.mirror(ctx, from, to)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, linkErr(404, "not_found", "no such link in the mirror")
	}
	var target, kind string
	switch req.Kind {
	case "pending":
		target = l.PendingScopeHash
	case models.EmbassyScopeAgreed:
		target, kind = l.AgreedScopeHash, models.EmbassyScopeAgreed
	case models.EmbassyScopeGrant:
		target, kind = l.GrantScopeHash, models.EmbassyScopeGrant
	default:
		return nil, linkErr(400, "bad_request", "kind must be pending, agreed or grant")
	}
	hh := chaintq.HashHex(h)
	if target == "" || target != hh {
		writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: strings.ToLower(operator), Action: AuditScopeAttach, Peer: p.Hex(),
			Result: "refused:scope_mismatch", Detail: "kind=" + req.Kind + " scope=" + hh})
		return nil, linkErr(409, "scope_mismatch", "the list does not hash to the link's "+req.Kind+" scope")
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		body, _ := json.Marshal(tools)
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.EmbassyScopeList{
			FromNode: from.Hex(), ToNode: to.Hex(), ScopeHash: hh, ToolsJSON: string(body)}).Error; err != nil {
			return err
		}
		if kind == "" || l.State != chain.LinkStateActive.String() {
			return nil
		}
		return chaintq.CopyScopeList(tx, l.FromNode, l.ToNode, l.Version, kind, hh)
	})
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: strings.ToLower(operator), Action: AuditScopeAttach, Peer: p.Hex(),
		Result: "attached", Detail: "kind=" + req.Kind + " scope=" + hh})
	views, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range views {
		if views[i].FromNode == from.Hex() && views[i].ToNode == to.Hex() {
			return &views[i], nil
		}
	}
	return nil, ErrNotFound
}
