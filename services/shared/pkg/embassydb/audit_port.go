// Audit log behind the embassyports interface.

package embassydb

import (
	"context"
	"strconv"

	"github.com/agenttale/shared/pkg/embassyports"
)

// AuditPort exposes AuditLog as embassyports.IAuditLog (SDD Table 33).
// Signer signs ExportSigned (the keyring vault); Format is the export format
// ("json" when empty).
type AuditPort struct {
	Log    *AuditLog
	Signer ExportSigner
	Format string
}

var _ embassyports.IAuditLog = AuditPort{}

// AppendAuditEntry implements IAuditLog.
func (p AuditPort) AppendAuditEntry(ctx context.Context, eventType, actor string, payloadRefs map[string]string) (embassyports.AuditEntry, error) {
	return p.Log.Append(ctx, embassyports.AuditRecord{EventType: eventType, Actor: actor, PayloadRefs: payloadRefs})
}

// VerifyAuditIntegrity implements IAuditLog. A broken chain is a valid
// answer (Valid=false, FirstBrokenIdx set) and also wraps
// ErrIntegrityBroken so callers that only check the error fail closed.
func (p AuditPort) VerifyAuditIntegrity(ctx context.Context, r embassyports.AuditRange) (embassyports.IntegrityReport, error) {
	rep, err := p.Log.Verify(ctx, r.FromIdx, r.ToIdx)
	if err != nil {
		return rep, err
	}
	if !rep.Valid {
		return rep, embassyports.ErrIntegrityBroken
	}
	return rep, nil
}

// QueryEntries implements IAuditLog; Next is the last idx of a full page.
func (p AuditPort) QueryEntries(ctx context.Context, f embassyports.AuditFilter) (embassyports.Page[embassyports.AuditEntry], error) {
	items, err := p.Log.Query(ctx, f)
	if err != nil {
		return embassyports.Page[embassyports.AuditEntry]{}, err
	}
	page := embassyports.Page[embassyports.AuditEntry]{Items: items}
	if n := len(items); n > 0 && f.Limit > 0 && n == f.Limit {
		page.Next = strconv.FormatInt(items[n-1].Idx, 10)
	}
	return page, nil
}

// ExportSigned implements IAuditLog over [FromIdx, ToIdx] (0 = open).
func (p AuditPort) ExportSigned(ctx context.Context, r embassyports.AuditRange) (embassyports.SignedExport, error) {
	f := embassyports.AuditFilter{}
	if r.FromIdx > 1 {
		f.AfterIdx = r.FromIdx - 1
	}
	if r.ToIdx > 0 {
		from := r.FromIdx
		if from < 1 {
			from = 1
		}
		if r.ToIdx < from {
			return embassyports.SignedExport{}, embassyports.ErrInvalidState
		}
		f.Limit = int(r.ToIdx - from + 1)
	}
	ex, err := p.Log.ExportSigned(ctx, f, p.Format, p.Signer)
	if err != nil {
		return embassyports.SignedExport{}, err
	}
	m := ex.Manifest
	return embassyports.SignedExport{Format: m.Format, Count: m.Count, FirstIdx: m.FirstIdx, LastIdx: m.LastIdx,
		HeadHash: m.HeadHash, ContentSHA256: m.ContentSHA256, ExportedAt: m.ExportedAt, FormatVersion: m.FormatVersion, Content: ex.Content,
		PublicKey: ex.PublicKey, Signature: ex.Signature}, nil
}

// Subscribe implements IAuditLog; empty eventTypes means all.
func (p AuditPort) Subscribe(ctx context.Context, eventTypes []string) (<-chan embassyports.AuditEntry, func()) {
	src, cancel := p.Log.Subscribe(ctx)
	if len(eventTypes) == 0 {
		return src, cancel
	}
	want := make(map[string]bool, len(eventTypes))
	for _, t := range eventTypes {
		want[t] = true
	}
	out := make(chan embassyports.AuditEntry, cap(src))
	go func() {
		defer close(out)
		for e := range src {
			if want[e.EventType] {
				select {
				case out <- e:
				default: // slow subscriber: drop, like AuditLog.notify
				}
			}
		}
	}()
	return out, cancel
}
