// Hash-chained audit log: append, verify, query and subscribe.

package embassydb

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// Hash-chained audit log (F-STO-06/07/09, plan §7, ADR-K07).
//
// Every entry links to the previous one:
//
//	entry_hash = SHA256(prev_hash ‖ SHA256(JCS(payload_refs)) ‖ SHA256(JCS(meta)))
//
// (canon.AuditEntryHash), genesis prev = 32 zero bytes. The table is
// append-only in the database (0001 triggers), so Append is the only writer.
// Appends are serialized: a process mutex plus, on Postgres, a transaction
// advisory lock, so two node processes on one database cannot fork the chain.

// AuditFormatVersion is hashed into every entry's meta.
const AuditFormatVersion = 1

// auditLockKey is the pg_advisory_xact_lock key for appends ("EMBAUDIT").
const auditLockKey int64 = 0x454d4241554449

// ErrAuditBadRecord: an entry without an event type or actor.
var ErrAuditBadRecord = errors.New("embassydb: audit record needs event_type and actor")

type auditEntryRow struct {
	Idx           int64  `gorm:"column:idx;primaryKey"`
	Ts            int64  `gorm:"column:ts"`
	EventType     string `gorm:"column:event_type"`
	Actor         string `gorm:"column:actor"`
	PayloadRefs   string `gorm:"column:payload_refs"`
	PayloadHash   string `gorm:"column:payload_hash"`
	PrevHash      string `gorm:"column:prev_hash"`
	EntryHash     string `gorm:"column:entry_hash"`
	FormatVersion int    `gorm:"column:format_version"`
}

func (auditEntryRow) TableName() string { return "embassy_audit_entries" }

type auditAnchorRow struct {
	Idx        int64  `gorm:"column:idx;primaryKey"`
	HeadHash   string `gorm:"column:head_hash"`
	TxHash     string `gorm:"column:tx_hash"`
	AnchoredAt int64  `gorm:"column:anchored_at"`
}

func (auditAnchorRow) TableName() string { return "embassy_audit_anchors" }

// AuditLog is the audit log over embassy_audit_entries; AuditPort exposes it
// as embassyports.IAuditLog.
type AuditLog struct {
	db  *gorm.DB
	now func() time.Time

	mu   sync.Mutex // serializes appends in this process (and notification order)
	subs map[chan embassyports.AuditEntry]struct{}
	smu  sync.Mutex
}

// NewAuditLog binds the log to a migrated database.
func NewAuditLog(db *gorm.DB) *AuditLog {
	return &AuditLog{db: db, now: time.Now, subs: map[chan embassyports.AuditEntry]struct{}{}}
}

// SetClock overrides the time source (tests).
func (l *AuditLog) SetClock(now func() time.Time) { l.now = now }

func hexHash(h [32]byte) string { return hex.EncodeToString(h[:]) }

func parseHash(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		return out, fmt.Errorf("embassydb: bad audit hash %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func refsOf(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// computeEntry derives payload and entry hashes for one row.
func computeEntry(prev [32]byte, idx, ts int64, eventType, actor string, refs map[string]string, fv int) (payloadHash, entryHash [32]byte, err error) {
	refs = refsOf(refs)
	if payloadHash, err = canon.Hash(refs); err != nil {
		return
	}
	entryHash, err = canon.AuditEntryHash(prev, canon.AuditMeta{Idx: idx, Ts: ts, Type: eventType, Actor: actor, FormatVersion: fv}, refs)
	return
}

func (r auditEntryRow) entry() (embassyports.AuditEntry, error) {
	refs := map[string]string{}
	if r.PayloadRefs != "" && r.PayloadRefs != "null" {
		if err := json.Unmarshal([]byte(r.PayloadRefs), &refs); err != nil {
			return embassyports.AuditEntry{}, fmt.Errorf("embassydb: audit %d payload_refs: %w", r.Idx, err)
		}
	}
	return embassyports.AuditEntry{Idx: r.Idx, Ts: r.Ts, EventType: r.EventType, Actor: r.Actor,
		PayloadRefs: refs, PrevHash: r.PrevHash, EntryHash: r.EntryHash}, nil
}

// Append adds rec at the end of the chain and notifies subscribers.
func (l *AuditLog) Append(ctx context.Context, rec embassyports.AuditRecord) (embassyports.AuditEntry, error) {
	if strings.TrimSpace(rec.EventType) == "" || strings.TrimSpace(rec.Actor) == "" {
		return embassyports.AuditEntry{}, ErrAuditBadRecord
	}
	refs := refsOf(rec.PayloadRefs)
	refsJSON, err := json.Marshal(refs)
	if err != nil {
		return embassyports.AuditEntry{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var row auditEntryRow
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", auditLockKey).Error; err != nil {
				return err
			}
		}
		var last auditEntryRow
		prev := canon.GenesisPrevHash
		idx := int64(1)
		err := tx.Order("idx DESC").Limit(1).Take(&last).Error
		switch {
		case err == nil:
			if prev, err = parseHash(last.EntryHash); err != nil {
				return err
			}
			idx = last.Idx + 1
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		ts := l.now().UTC().UnixMilli()
		ph, eh, err := computeEntry(prev, idx, ts, rec.EventType, rec.Actor, refs, AuditFormatVersion)
		if err != nil {
			return err
		}
		row = auditEntryRow{Idx: idx, Ts: ts, EventType: rec.EventType, Actor: rec.Actor, PayloadRefs: string(refsJSON),
			PayloadHash: hexHash(ph), PrevHash: hexHash(prev), EntryHash: hexHash(eh), FormatVersion: AuditFormatVersion}
		return tx.Create(&row).Error
	})
	if err != nil {
		return embassyports.AuditEntry{}, err
	}
	e := embassyports.AuditEntry{Idx: row.Idx, Ts: row.Ts, EventType: row.EventType, Actor: row.Actor,
		PayloadRefs: refs, PrevHash: row.PrevHash, EntryHash: row.EntryHash}
	l.notify(e)
	return e, nil
}

func (l *AuditLog) notify(e embassyports.AuditEntry) {
	l.smu.Lock()
	defer l.smu.Unlock()
	for ch := range l.subs {
		select {
		case ch <- e:
		default: // a slow subscriber misses live entries; it can replay with After
		}
	}
}

// Subscribe streams entries appended after the call until cancel.
func (l *AuditLog) Subscribe(ctx context.Context) (<-chan embassyports.AuditEntry, func()) {
	ch := make(chan embassyports.AuditEntry, 64)
	l.smu.Lock()
	l.subs[ch] = struct{}{}
	l.smu.Unlock()
	var once sync.Once
	cancel := func() {
		once.Do(func() {
			l.smu.Lock()
			delete(l.subs, ch)
			l.smu.Unlock()
			close(ch)
		})
	}
	go func() {
		<-ctx.Done()
		cancel()
	}()
	return ch, cancel
}

// Head returns the last entry's index and hash (0 and genesis when empty).
func (l *AuditLog) Head(ctx context.Context) (int64, string, error) {
	var last auditEntryRow
	err := l.db.WithContext(ctx).Order("idx DESC").Limit(1).Take(&last).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, hexHash(canon.GenesisPrevHash), nil
	}
	return last.Idx, last.EntryHash, err
}

const auditMaxQuery = 10_000

func (l *AuditLog) filtered(ctx context.Context, q embassyports.AuditFilter) *gorm.DB {
	db := l.db.WithContext(ctx).Model(&auditEntryRow{})
	if q.EventType != "" {
		db = db.Where("event_type = ?", q.EventType)
	}
	if len(q.EventTypes) > 0 {
		db = db.Where("event_type IN ?", q.EventTypes)
	}
	if q.Actor != "" {
		db = db.Where("LOWER(actor) = ?", strings.ToLower(q.Actor))
	}
	if !q.From.IsZero() {
		db = db.Where("ts >= ?", q.From.UTC().UnixMilli())
	}
	if !q.To.IsZero() {
		db = db.Where("ts <= ?", q.To.UTC().UnixMilli())
	}
	if q.AfterIdx > 0 && q.Descending {
		db = db.Where("idx < ?", q.AfterIdx)
	} else if q.AfterIdx > 0 {
		db = db.Where("idx > ?", q.AfterIdx)
	}
	return db
}

func rowsToEntries(rows []auditEntryRow) ([]embassyports.AuditEntry, error) {
	out := make([]embassyports.AuditEntry, 0, len(rows))
	for _, r := range rows {
		e, err := r.entry()
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// Query defaults to oldest first (limit default and max 10 000).
func (l *AuditLog) Query(ctx context.Context, q embassyports.AuditFilter) ([]embassyports.AuditEntry, error) {
	limit := q.Limit
	if limit <= 0 || limit > auditMaxQuery {
		limit = auditMaxQuery
	}
	order := "idx"
	if q.Descending {
		order = "idx DESC"
	}
	db := l.filtered(ctx, q).Order(order)
	if q.Object != "" || q.Text != "" {
		// Stream candidates so sparse object matches are counted before the
		// result limit, without database-specific JSON operators.
		cursor, err := db.Rows()
		if err != nil {
			return nil, err
		}
		defer cursor.Close()
		out := make([]embassyports.AuditEntry, 0)
		for cursor.Next() {
			var row auditEntryRow
			if err := db.ScanRows(cursor, &row); err != nil {
				return nil, err
			}
			entry, err := row.entry()
			if err != nil {
				return nil, err
			}
			object := q.MatchesObject(entry.PayloadRefs) || strings.EqualFold(q.Object, entry.EntryHash) || strings.EqualFold(q.Object, entry.PrevHash)
			if object && q.MatchesText(entry) {
				out = append(out, entry)
				if len(out) == limit {
					break
				}
			}
		}
		return out, cursor.Err()
	}
	var rows []auditEntryRow
	if err := db.Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rowsToEntries(rows)
}

// After returns up to limit entries with idx > after (SSE replay, F-GW-05).
func (l *AuditLog) After(ctx context.Context, after int64, limit int) ([]embassyports.AuditEntry, error) {
	if limit <= 0 || limit > auditMaxQuery {
		limit = auditMaxQuery
	}
	var rows []auditEntryRow
	if err := l.db.WithContext(ctx).Where("idx > ?", after).Order("idx").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rowsToEntries(rows)
}

// Export returns the matching entries as a JSON array (unsigned; see
// ExportSigned for the evidence bundle).
func (l *AuditLog) Export(ctx context.Context, q embassyports.AuditFilter) ([]byte, error) {
	entries, err := l.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	return json.Marshal(entries)
}

// verifyBatch is how many rows Verify reads per query (streaming, NFR-P4).
const verifyBatch = 1000

// Verify recomputes the chain over [fromIdx, toIdx] (0 = start / end) and
// checks every stored anchor in that range against its entry. A sub-range
// starts from the stored hash of entry fromIdx-1 (that prefix is trusted;
// verify from 1 for the full proof). FirstBrokenIdx is the first entry whose
// link, payload hash, entry hash or anchor does not match — or the first
// missing index.
func (l *AuditLog) Verify(ctx context.Context, fromIdx, toIdx int64) (embassyports.IntegrityReport, error) {
	if fromIdx < 1 {
		fromIdx = 1
	}
	headIdx, _, err := l.Head(ctx)
	if err != nil {
		return embassyports.IntegrityReport{}, err
	}
	if toIdx <= 0 || toIdx > headIdx {
		toIdx = headIdx
	}
	res := embassyports.IntegrityReport{Valid: true}
	broken := func(i int64) (embassyports.IntegrityReport, error) {
		res.Valid = false
		res.FirstBrokenIdx = &i
		return res, nil
	}
	prev := canon.GenesisPrevHash
	if fromIdx > 1 {
		var before auditEntryRow
		if err := l.db.WithContext(ctx).Where("idx = ?", fromIdx-1).Take(&before).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return broken(fromIdx - 1)
			}
			return res, err
		}
		if prev, err = parseHash(before.EntryHash); err != nil {
			return broken(fromIdx - 1)
		}
	}
	anchors := map[int64]string{}
	var ars []auditAnchorRow
	if err := l.db.WithContext(ctx).Where("idx BETWEEN ? AND ?", fromIdx, toIdx).Find(&ars).Error; err != nil {
		return res, err
	}
	for _, a := range ars {
		anchors[a.Idx] = a.HeadHash
	}
	want := fromIdx
	for want <= toIdx {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		var rows []auditEntryRow
		if err := l.db.WithContext(ctx).Where("idx >= ? AND idx <= ?", want, toIdx).Order("idx").
			Limit(verifyBatch).Find(&rows).Error; err != nil {
			return res, err
		}
		if len(rows) == 0 {
			return broken(want)
		}
		for _, r := range rows {
			if r.Idx != want {
				return broken(want)
			}
			e, err := r.entry()
			if err != nil || r.PrevHash != hexHash(prev) {
				return broken(r.Idx)
			}
			ph, eh, err := computeEntry(prev, r.Idx, r.Ts, r.EventType, r.Actor, e.PayloadRefs, r.FormatVersion)
			if err != nil || r.PayloadHash != hexHash(ph) || r.EntryHash != hexHash(eh) {
				return broken(r.Idx)
			}
			if a, ok := anchors[r.Idx]; ok && a != r.EntryHash {
				return broken(r.Idx)
			}
			prev = eh
			res.CheckedCount++
			want++
		}
	}
	return res, nil
}

// AnchorRecord is one anchored audit head.
type AnchorRecord struct {
	Idx        int64  `json:"idx"`
	HeadHash   string `json:"head_hash"`
	TxHash     string `json:"tx_hash"`
	AnchoredAt int64  `json:"anchored_at"`
}

// LastAnchor returns the newest anchor (ok=false when none).
func (l *AuditLog) LastAnchor(ctx context.Context) (AnchorRecord, bool, error) {
	var a auditAnchorRow
	err := l.db.WithContext(ctx).Order("idx DESC").Limit(1).Take(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return AnchorRecord{}, false, nil
	}
	if err != nil {
		return AnchorRecord{}, false, err
	}
	return AnchorRecord(a), true, nil
}

// RecordAnchor stores an anchored head (idempotent; the projector writes the
// same row from the finalized AuditHeadAnchored event).
func (l *AuditLog) RecordAnchor(ctx context.Context, a AnchorRecord) error {
	return l.db.WithContext(ctx).Exec(`INSERT INTO embassy_audit_anchors (idx, head_hash, tx_hash, anchored_at)
		VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING`, a.Idx, a.HeadHash, a.TxHash, a.AnchoredAt).Error
}

// ChainCheck is the on-chain cross-check of the newest anchor (F-STO-07).
type ChainCheck struct {
	ChainHead   string `json:"chain_head"`             // EmbassyAgreements.lastAuditHead(node), finalized
	AnchorIdx   int64  `json:"anchor_idx,omitempty"`   // newest local anchor
	AnchorHead  string `json:"anchor_head,omitempty"`  // its head hash
	EntryHash   string `json:"entry_hash,omitempty"`   // the entry at AnchorIdx
	Match       bool   `json:"match"`                  // chain = anchor = entry
	NotAnchored bool   `json:"not_anchored,omitempty"` // nothing anchored yet (chain head is zero)
}

// VerifyAgainstChain compares the chain's last audit head with the newest
// local anchor and the entry it points at. A rewritten log whose recomputed
// chain is self-consistent still fails here: the chain keeps the old head.
func (l *AuditLog) VerifyAgainstChain(ctx context.Context, chainHead func(context.Context) ([32]byte, error)) (ChainCheck, error) {
	head, err := chainHead(ctx)
	if err != nil {
		return ChainCheck{}, err
	}
	out := ChainCheck{ChainHead: hexHash(head)}
	a, ok, err := l.LastAnchor(ctx)
	if err != nil {
		return out, err
	}
	if !ok {
		out.NotAnchored = head == ([32]byte{})
		out.Match = out.NotAnchored
		return out, nil
	}
	out.AnchorIdx, out.AnchorHead = a.Idx, a.HeadHash
	var e auditEntryRow
	if err := l.db.WithContext(ctx).Where("idx = ?", a.Idx).Take(&e).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return out, err
	}
	out.EntryHash = e.EntryHash
	out.Match = out.ChainHead == a.HeadHash && a.HeadHash == e.EntryHash
	return out, nil
}
