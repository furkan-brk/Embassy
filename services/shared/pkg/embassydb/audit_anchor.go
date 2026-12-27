// Writes the head of the audit log on-chain at intervals.

package embassydb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

// Audit head anchoring (F-STO-08, plan §7): the head of the local chain is
// written to EmbassyAgreements.anchorAuditHead every AnchorEvery new
// entries or, when anything was appended, at least every AnchorMaxAge. A
// rewritten log then disagrees with the chain (VerifyAgainstChain).

// AnchorFunc writes (index, head) on chain and returns the tx hash.
type AnchorFunc func(ctx context.Context, index uint64, head [32]byte) (string, error)

// Defaults from the plan.
const (
	DefaultAnchorEvery  = 100
	DefaultAnchorMaxAge = 24 * time.Hour
)

// AuditAnchorer decides when to anchor and records the result.
type AuditAnchorer struct {
	Log    *AuditLog
	Anchor AnchorFunc
	Every  int64         // entries between anchors (default 100)
	MaxAge time.Duration // max time an unanchored entry waits (default 24h)
	Now    func() time.Time
}

func (a *AuditAnchorer) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// Due reports whether the head should be anchored now, and the head.
func (a *AuditAnchorer) Due(ctx context.Context) (bool, int64, string, error) {
	every, maxAge := a.Every, a.MaxAge
	if every <= 0 {
		every = DefaultAnchorEvery
	}
	if maxAge <= 0 {
		maxAge = DefaultAnchorMaxAge
	}
	headIdx, headHash, err := a.Log.Head(ctx)
	if err != nil || headIdx == 0 {
		return false, headIdx, headHash, err
	}
	last, ok, err := a.Log.LastAnchor(ctx)
	if err != nil {
		return false, headIdx, headHash, err
	}
	if ok && last.Idx >= headIdx {
		return false, headIdx, headHash, nil // nothing new
	}
	lastIdx := int64(0)
	if ok {
		lastIdx = last.Idx
	}
	if headIdx-lastIdx >= every {
		return true, headIdx, headHash, nil
	}
	// Age of the oldest unanchored entry.
	first, err := a.Log.After(ctx, lastIdx, 1)
	if err != nil || len(first) == 0 {
		return false, headIdx, headHash, err
	}
	return a.now().UTC().UnixMilli()-first[0].Ts >= maxAge.Milliseconds(), headIdx, headHash, nil
}

// ErrAuditChainBroken: the local chain failed verification; nothing is
// anchored (a broken log must not get an on-chain seal).
var ErrAuditChainBroken = errors.New("embassydb: audit chain is broken; not anchoring")

// Tick anchors the head when due; it returns the anchor written (nil when
// nothing was due). The entries since the last anchor are verified first
// (the anchored prefix is sealed on chain): a broken chain is not anchored.
func (a *AuditAnchorer) Tick(ctx context.Context) (*AnchorRecord, error) {
	due, idx, head, err := a.Due(ctx)
	if err != nil || !due {
		return nil, err
	}
	from := int64(1)
	if last, ok, err := a.Log.LastAnchor(ctx); err != nil {
		return nil, err
	} else if ok {
		from = last.Idx // re-check the anchored entry too: it links the new range
	}
	res, err := a.Log.Verify(ctx, from, idx)
	if err != nil {
		return nil, err
	}
	if !res.Valid {
		return nil, fmt.Errorf("%w (first broken entry %d)", ErrAuditChainBroken, *res.FirstBrokenIdx)
	}
	h, err := parseHash(head)
	if err != nil {
		return nil, err
	}
	tx, err := a.Anchor(ctx, uint64(idx), h)
	if err != nil {
		return nil, err
	}
	rec := AnchorRecord{Idx: idx, HeadHash: head, TxHash: tx, AnchoredAt: a.now().UTC().UnixMilli()}
	if err := a.Log.RecordAnchor(ctx, rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// Run ticks every interval until ctx ends; errors are logged, not fatal.
func (a *AuditAnchorer) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if rec, err := a.Tick(ctx); err != nil {
			log.Printf("embassy: audit anchor failed: %v", err)
		} else if rec != nil {
			log.Printf("embassy: audit head %d anchored (tx %s)", rec.Idx, rec.TxHash)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
