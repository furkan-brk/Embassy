// Link writes: propose, accept, counter, grant and revoke.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/nodelicense"
	"log"
	"os"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// EmbassyJobs LINK writes on chain-tq (E9 #18, ADR §3.2) and the listener-side
// mirror of finalized link events. Same rules as the job writes: one attempt,
// no Temporal retry, typed outcomes. The scope lists themselves never go
// on-chain (ADR §4) — only their hashes travel through here.

// LinkWriter is the slice of *chain.EmbassyJobsClient the link activities need.
type LinkWriter interface {
	ProposeLink(ctx context.Context, to common.Address, scopeHash [32]byte) (string, error)
	AcceptLink(ctx context.Context, from common.Address, expected [32]byte) (string, error)
	CounterLink(ctx context.Context, from common.Address, scopeHash [32]byte) (string, error)
	AcceptCounter(ctx context.Context, to common.Address, expected [32]byte) (string, error)
	RejectLink(ctx context.Context, from, to common.Address) (string, error)
	RevokeLink(ctx context.Context, from, to common.Address) (string, error)
	SetGrant(ctx context.Context, from common.Address, grantScopeHash [32]byte) (string, error)
}

// Typed link outcomes (in addition to the job types: LinkNotActive,
// NodeInactive, Paused also come back from link writes).
const (
	ErrTypeEmbassyScopeMismatch = "EmbassyScopeMismatch" // accept*: the pending hash is not the one reviewed
	ErrTypeEmbassyLinkState     = "EmbassyLinkState"     // NotProposed / NotCountered / NoPendingProposal / NothingToRevoke
	ErrTypeEmbassyNotAuthorized = "EmbassyNotAuthorized" // caller is not a party of the link
	ErrTypeEmbassyBadScope      = "EmbassyBadScope"      // zero hash / self link / zero address
)

// LinkErrorType classifies a link write error ("" = not a link revert we name;
// EmbassyErrorType covers the shared ones).
func LinkErrorType(err error) string {
	var mismatch *chain.ErrScopeMismatch
	switch {
	case err == nil:
		return ""
	case errors.As(err, &mismatch):
		return ErrTypeEmbassyScopeMismatch
	case errors.Is(err, chain.ErrNotProposed), errors.Is(err, chain.ErrNotCountered),
		errors.Is(err, chain.ErrNoPendingProposal), errors.Is(err, chain.ErrNothingToRevoke):
		return ErrTypeEmbassyLinkState
	case errors.Is(err, chain.ErrNotAuthorized):
		return ErrTypeEmbassyNotAuthorized
	case errors.Is(err, chain.ErrZeroScopeHash), errors.Is(err, chain.ErrSelfLink), errors.Is(err, chain.ErrZeroAddress):
		return ErrTypeEmbassyBadScope
	}
	return ""
}

func mapLinkOutcome(hash string, err error) (TxResult, error) {
	if t := LinkErrorType(err); t != "" {
		return TxResult{}, temporal.NewNonRetryableApplicationError(err.Error(), t, nil, hash)
	}
	return mapEmbassyOutcome(hash, err)
}

// LinkWriteInput is one link write. Peer is the counterparty (propose /
// accept / counter / acceptCounter / setGrant); From/To name the link for
// rejectLink / revokeLink. ScopeHash is 32-byte hex; "" is the zero hash
// (only meaningful for setGrant = clear the grant).
type LinkWriteInput struct {
	Peer       string
	From, To   string
	ScopeHash  string
	ChainQueue string
}

func (a *Activities) linkWrite(in LinkWriteInput, needPeer, needHash bool, send func(peer common.Address, h [32]byte) (string, error)) (TxResult, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyAgreement, nodelicense.Change); err != nil {
		return TxResult{}, err
	}
	if a.EmbassyLinks == nil {
		return TxResult{}, notConfigured("embassy link writer")
	}
	var peer common.Address
	if needPeer {
		if !common.IsHexAddress(in.Peer) {
			return TxResult{}, badInput("embassy link: invalid peer address")
		}
		peer = common.HexToAddress(in.Peer)
	}
	var h [32]byte
	if in.ScopeHash != "" || needHash {
		var err error
		if h, err = hex32(in.ScopeHash); err != nil {
			return TxResult{}, badInput("embassy link: scope hash must be 32 bytes of hex")
		}
	}
	hash, err := send(peer, h)
	return mapLinkOutcome(hash, err)
}

// ProposeLink (A) proposes the scope hash for link self → Peer.
func (a *Activities) ProposeLink(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	return a.linkWrite(in, true, true, func(p common.Address, h [32]byte) (string, error) {
		return a.EmbassyLinks.ProposeLink(ctx, p, h)
	})
}

// AcceptLink (B) accepts Peer's proposal; ScopeHash is the one reviewed.
func (a *Activities) AcceptLink(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	return a.linkWrite(in, true, true, func(p common.Address, h [32]byte) (string, error) {
		return a.EmbassyLinks.AcceptLink(ctx, p, h)
	})
}

// CounterLink (B) counters Peer's proposal with ScopeHash.
func (a *Activities) CounterLink(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	return a.linkWrite(in, true, true, func(p common.Address, h [32]byte) (string, error) {
		return a.EmbassyLinks.CounterLink(ctx, p, h)
	})
}

// AcceptCounter (A) accepts Peer's counter; ScopeHash is the one reviewed.
func (a *Activities) AcceptCounter(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	return a.linkWrite(in, true, true, func(p common.Address, h [32]byte) (string, error) {
		return a.EmbassyLinks.AcceptCounter(ctx, p, h)
	})
}

// SetGrant (B) sets — or clears with ScopeHash "" — the grant on Peer → self.
func (a *Activities) SetGrant(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	return a.linkWrite(in, true, false, func(p common.Address, h [32]byte) (string, error) {
		return a.EmbassyLinks.SetGrant(ctx, p, h)
	})
}

// RejectLink clears the pending offer on From → To (either party).
func (a *Activities) RejectLink(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	from, to, err := linkPair(in)
	if err != nil {
		return TxResult{}, err
	}
	return a.linkWrite(LinkWriteInput{}, false, false, func(common.Address, [32]byte) (string, error) {
		return a.EmbassyLinks.RejectLink(ctx, from, to)
	})
}

// RevokeLink closes From → To (either party).
func (a *Activities) RevokeLink(ctx context.Context, in LinkWriteInput) (TxResult, error) {
	from, to, err := linkPair(in)
	if err != nil {
		return TxResult{}, err
	}
	return a.linkWrite(LinkWriteInput{}, false, false, func(common.Address, [32]byte) (string, error) {
		return a.EmbassyLinks.RevokeLink(ctx, from, to)
	})
}

func linkPair(in LinkWriteInput) (common.Address, common.Address, error) {
	if !common.IsHexAddress(in.From) || !common.IsHexAddress(in.To) {
		return common.Address{}, common.Address{}, badInput("embassy link: invalid from/to address")
	}
	return common.HexToAddress(in.From), common.HexToAddress(in.To), nil
}

// Link operations (LinkOpInput.Op).
const (
	LinkOpPropose       = "propose"
	LinkOpAccept        = "accept"
	LinkOpCounter       = "counter"
	LinkOpAcceptCounter = "accept-counter"
	LinkOpReject        = "reject"
	LinkOpRevoke        = "revoke"
	LinkOpGrant         = "grant"
)

// LinkOpInput starts LinkWorkflow.
type LinkOpInput struct {
	Op string
	LinkWriteInput
}

// LinkWorkflow runs on the CALLER's queue (no key; the jobs worker registers
// it on embassy-jobs-tq) and sends exactly one link write on chain-tq.
func LinkWorkflow(ctx workflow.Context, in LinkOpInput) (TxResult, error) {
	var a *Activities
	var act interface{}
	switch in.Op {
	case LinkOpPropose:
		act = a.ProposeLink
	case LinkOpAccept:
		act = a.AcceptLink
	case LinkOpCounter:
		act = a.CounterLink
	case LinkOpAcceptCounter:
		act = a.AcceptCounter
	case LinkOpReject:
		act = a.RejectLink
	case LinkOpRevoke:
		act = a.RevokeLink
	case LinkOpGrant:
		act = a.SetGrant
	default:
		return TxResult{}, temporal.NewNonRetryableApplicationError("unknown link op "+in.Op, ErrTypeEmbassyBadScope, nil)
	}
	var res TxResult
	err := workflow.ExecuteActivity(writeCtx(ctx, in.ChainQueue), act, in.LinkWriteInput).Get(ctx, &res)
	return res, err
}

// LinkError is a failed link write as seen by the caller: Type is one of the
// ErrType* constants ("" for a wait timeout or an untyped failure), TxHash is
// set when a tx may have been sent.
type LinkError struct {
	Type   string
	Msg    string
	TxHash string
}

func (e *LinkError) Error() string {
	if e.Type == "" {
		return e.Msg
	}
	return e.Type + ": " + e.Msg
}

// ErrLinkWaitTimeout marks a LinkError whose verdict did not arrive in time
// (the write may still land; the mirror will show it once finalized).
const ErrLinkWaitTimeout = "EmbassyLinkWaitTimeout"

// LinkWrite starts LinkWorkflow on c.PlatformQueue and waits for the verdict.
// Failures come back as *LinkError. IDs are random: the chain state machine
// is the idempotency (a duplicated accept reverts NotProposed).
func (c *Client) LinkWrite(ctx context.Context, in LinkOpInput) (TxResult, error) {
	if c == nil || c.Temporal == nil {
		return TxResult{}, errNotConfigured
	}
	if in.ChainQueue == "" {
		in.ChainQueue = c.ChainQueue
	}
	wait := c.Wait
	if wait <= 0 {
		wait = DefaultWait
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	run, err := c.Temporal.ExecuteWorkflow(waitCtx, client.StartWorkflowOptions{
		ID:        "embassy-link-" + in.Op + "-" + uuid.NewString(),
		TaskQueue: c.PlatformQueue,
	}, LinkWorkflow, in)
	if err != nil {
		return TxResult{}, fmt.Errorf("chain: start link %s: %w", in.Op, err)
	}
	var res TxResult
	if err := run.Get(waitCtx, &res); err != nil {
		if waitCtx.Err() != nil {
			return TxResult{}, &LinkError{Type: ErrLinkWaitTimeout, Msg: "no answer from chain-tq in time; the write may still land"}
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) {
			le := &LinkError{Type: app.Type(), Msg: app.Message()}
			var hash string
			if app.HasDetails() && app.Details(&hash) == nil {
				le.TxHash = hash
			}
			return TxResult{}, le
		}
		return TxResult{}, &LinkError{Msg: err.Error()}
	}
	return res, nil
}

// ── Listener-side mirror ───────────────────────────────────────────────────

// LinkTopics are the EmbassyJobs link events RecordLinkEvents understands
// (add them to the listener's topic filter).
func LinkTopics() []common.Hash {
	return []common.Hash{chain.TopicLinkProposed, chain.TopicLinkCountered, chain.TopicLinkActivated,
		chain.TopicLinkRejected, chain.TopicLinkGrantSet, chain.TopicLinkRevoked}
}

// RecordLinkEvents returns a Dispatcher.OnLink that mirrors every finalized
// link event involving self into embassy_links, and — when a version
// activates or the grant changes — copies the plain lists this node knows for
// the agreed and grant hashes (embassy_scope_lists) into embassy_link_scopes
// for that version (the table the inbound scope check reads). A hash whose
// list the node does not know gets no scope row: nothing under it is allowed
// until the operator attaches a matching list.
//
// Non-link topics return nil (so it can sit in front of other handlers).
// Idempotent: an event at or before the row's last applied (block, log) is a
// no-op, and scope rows are insert-if-absent.
func RecordLinkEvents(db *gorm.DB, self common.Address) func(ctx context.Context, l types.Log) error {
	return RecordLinkEventsWithNotify(db, self, nil)
}

// RecordLinkEventsWithNotify notifies the node only for newly committed link changes.
func RecordLinkEventsWithNotify(db *gorm.DB, self common.Address, notify func(context.Context, string, string)) func(ctx context.Context, l types.Log) error {
	return func(ctx context.Context, l types.Log) error {
		ev, ok, err := parseLinkEvent(l)
		if err != nil {
			return dropMalformed(err)
		}
		if !ok || (ev.from != self && ev.to != self) {
			return nil
		}
		var changed bool
		err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return applyLinkEvent(tx, ev, l, &changed)
		})
		if err == nil && changed && notify != nil {
			notify(ctx, ev.kind, l.TxHash.Hex())
		}
		return err
	}
}

type linkEvent struct {
	kind     string
	from, to common.Address
	hash     [32]byte
	version  uint32
}

func parseLinkEvent(l types.Log) (linkEvent, bool, error) {
	if len(l.Topics) == 0 {
		return linkEvent{}, false, nil
	}
	switch l.Topics[0] {
	case chain.TopicLinkProposed:
		e, err := chain.ParseLinkProposed(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "proposed", from: e.From, to: e.To, hash: e.ScopeHash}, true, nil
	case chain.TopicLinkCountered:
		e, err := chain.ParseLinkCountered(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "countered", from: e.From, to: e.To, hash: e.ScopeHash}, true, nil
	case chain.TopicLinkActivated:
		e, err := chain.ParseLinkActivated(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "activated", from: e.From, to: e.To, hash: e.AgreedScopeHash, version: e.Version}, true, nil
	case chain.TopicLinkRejected:
		e, err := chain.ParseLinkRejected(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "rejected", from: e.From, to: e.To}, true, nil
	case chain.TopicLinkGrantSet:
		e, err := chain.ParseLinkGrantSet(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "grant", from: e.From, to: e.To, hash: e.GrantScopeHash, version: e.Version}, true, nil
	case chain.TopicLinkRevoked:
		e, err := chain.ParseLinkRevoked(l)
		if err != nil {
			return linkEvent{}, false, err
		}
		return linkEvent{kind: "revoked", from: e.From, to: e.To, version: e.Version}, true, nil
	}
	return linkEvent{}, false, nil
}

// HashHex is the mirror's hash encoding: 64 hex chars, "" for the zero hash.
func HashHex(h [32]byte) string {
	if h == ([32]byte{}) {
		return ""
	}
	return hex.EncodeToString(h[:])
}

func applyLinkEvent(tx *gorm.DB, ev linkEvent, l types.Log, changed *bool) error {
	links := embassydb.NewLinks(tx)
	var row models.EmbassyLink
	found, err := links.GetForUpdate(context.Background(), ev.from.Hex(), ev.to.Hex())
	if err == nil {
		row = *found
	}
	switch {
	case errors.Is(err, embassydb.ErrNotFound):
		row = models.EmbassyLink{FromNode: ev.from.Hex(), ToNode: ev.to.Hex(),
			State: chain.LinkStateNone.String(), Pending: chain.PendingNone.String()}
	case err != nil:
		return err
	case row.LastBlock > l.BlockNumber || (row.LastBlock == l.BlockNumber && row.LastLog >= l.Index && row.LastTx != ""):
		return nil // already applied (listener replay)
	}
	writeScopes := false
	switch ev.kind {
	case "proposed":
		row.Pending, row.PendingScopeHash = chain.PendingProposed.String(), HashHex(ev.hash)
	case "countered":
		row.Pending, row.PendingScopeHash = chain.PendingCountered.String(), HashHex(ev.hash)
	case "activated":
		row.State, row.Pending, row.PendingScopeHash = chain.LinkStateActive.String(), chain.PendingNone.String(), ""
		row.AgreedScopeHash, row.Version, writeScopes = HashHex(ev.hash), ev.version, true
	case "rejected":
		row.Pending, row.PendingScopeHash = chain.PendingNone.String(), ""
	case "grant":
		row.GrantScopeHash, row.Version, writeScopes = HashHex(ev.hash), ev.version, true
	case "revoked":
		if row.State == chain.LinkStateActive.String() {
			row.RevokedAtVersion = ev.version
		}
		row.State, row.Pending, row.PendingScopeHash, row.GrantScopeHash = chain.LinkStateRevoked.String(), chain.PendingNone.String(), "", ""
		row.Version = ev.version
	}
	row.LastBlock, row.LastTx, row.LastLog = l.BlockNumber, l.TxHash.Hex(), l.Index
	if err := links.Save(context.Background(), &row); err != nil {
		return fmt.Errorf("embassy link mirror: %w", err)
	}
	*changed = true
	if !writeScopes {
		return nil
	}
	for kind, h := range map[string]string{models.EmbassyScopeAgreed: row.AgreedScopeHash, models.EmbassyScopeGrant: row.GrantScopeHash} {
		if h == "" {
			continue
		}
		if err := CopyScopeList(tx, row.FromNode, row.ToNode, row.Version, kind, h); err != nil {
			return err
		}
	}
	return nil
}

// CopyScopeList writes the known plain list for hash as the kind scope of
// (from, to, version). Missing list = no row (logged, not an error).
func CopyScopeList(tx *gorm.DB, from, to string, version uint32, kind, hash string) error {
	var list models.EmbassyScopeList
	err := tx.Where("from_node = ? AND to_node = ? AND scope_hash = ?", from, to, hash).Take(&list).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[embassy-links] %s→%s v%d: no local list for %s hash %s — nothing allowed under it until attached", from, to, version, kind, hash)
		return nil
	}
	if err != nil {
		return err
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.EmbassyLinkScope{FromNode: from, ToNode: to,
		LinkVersion: version, Kind: kind, ToolsJSON: list.ToolsJSON, ScopeHash: hash}).Error
}
