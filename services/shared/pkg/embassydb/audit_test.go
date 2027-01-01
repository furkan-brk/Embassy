package embassydb

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"gorm.io/gorm"
)

func rec(t string, i int) embassyports.AuditRecord {
	return embassyports.AuditRecord{EventType: t, Actor: "0xabc", PayloadRefs: map[string]string{"n": fmt.Sprint(i), "report": "r-" + fmt.Sprint(i%3)}}
}

// allowTamper lifts the append-only guard so a test can play the attacker.
func allowTamper(t *testing.T, db *gorm.DB) {
	t.Helper()
	var stmts []string
	if db.Dialector.Name() == "postgres" {
		stmts = []string{"ALTER TABLE embassy_audit_entries DISABLE TRIGGER embassy_audit_entries_append_only"}
	} else {
		stmts = []string{"DROP TRIGGER embassy_audit_entries_no_update", "DROP TRIGGER embassy_audit_entries_no_delete"}
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func TestAuditLog_ChainAppendQueryVerify(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		l := NewAuditLog(db)
		if _, err := l.Append(ctx, embassyports.AuditRecord{EventType: "X"}); !errors.Is(err, ErrAuditBadRecord) {
			t.Fatalf("missing actor accepted: %v", err)
		}
		var es []embassyports.AuditEntry
		for i := 0; i < 5; i++ {
			e, err := l.Append(ctx, rec([]string{"LOGIN", "REPORT_APPROVED"}[i%2], i))
			if err != nil {
				t.Fatal(err)
			}
			es = append(es, e)
		}
		if es[0].Idx != 1 || es[0].PrevHash != hexHash(canon.GenesisPrevHash) {
			t.Fatalf("genesis: %+v", es[0])
		}
		for i := 1; i < len(es); i++ {
			if es[i].Idx != es[i-1].Idx+1 || es[i].PrevHash != es[i-1].EntryHash {
				t.Fatalf("link %d: %+v", i, es[i])
			}
		}
		// The entry hash is the plan §7 formula over what was stored.
		_, eh, _ := computeEntry(canon.GenesisPrevHash, 1, es[0].Ts, es[0].EventType, es[0].Actor, es[0].PayloadRefs, 1)
		if hexHash(eh) != es[0].EntryHash {
			t.Fatal("entry hash is not canon.AuditEntryHash")
		}
		res, err := l.Verify(ctx, 0, 0)
		if err != nil || !res.Valid || res.CheckedCount != 5 {
			t.Fatalf("verify: %+v %v", res, err)
		}
		if res, _ := l.Verify(ctx, 3, 4); !res.Valid || res.CheckedCount != 2 {
			t.Fatalf("sub-range: %+v", res)
		}
		got, _ := l.Query(ctx, embassyports.AuditFilter{EventType: "LOGIN"})
		if len(got) != 3 || got[0].Idx != 1 || got[0].PayloadRefs["n"] != "0" {
			t.Fatalf("query: %+v", got)
		}
		if got, _ := l.Query(ctx, embassyports.AuditFilter{Actor: "0xABC", Limit: 2}); len(got) != 2 {
			t.Fatalf("actor/limit: %d", len(got))
		}
		if page, _ := l.Query(ctx, embassyports.AuditFilter{AfterIdx: 1, Limit: 2}); len(page) != 2 || page[0].Idx != 2 || page[1].Idx != 3 {
			t.Fatalf("page: %+v", page)
		}
		if after, _ := l.After(ctx, 3, 10); len(after) != 2 || after[0].Idx != 4 {
			t.Fatalf("after: %+v", after)
		}
		page, err := l.Query(ctx, embassyports.AuditFilter{Object: "R-1", Limit: 1, Descending: true})
		if err != nil || len(page) != 1 || page[0].Idx != 5 {
			t.Fatalf("object page: %+v %v", page, err)
		}
		page, err = l.Query(ctx, embassyports.AuditFilter{Object: "R-1", Limit: 1, Descending: true, AfterIdx: 5})
		if err != nil || len(page) != 1 || page[0].Idx != 2 {
			t.Fatalf("object cursor: %+v %v", page, err)
		}
		for _, want := range []struct {
			q   embassyports.AuditFilter
			idx []int64
		}{
			{embassyports.AuditFilter{Text: "r-1"}, []int64{2, 5}},
			{embassyports.AuditFilter{Text: "r-1", Descending: true, Limit: 1}, []int64{5}},
			{embassyports.AuditFilter{Text: "r-1", Descending: true, Limit: 1, AfterIdx: 5}, []int64{2}},
			{embassyports.AuditFilter{Text: "r-1", Object: "R-1"}, []int64{2, 5}},
			{embassyports.AuditFilter{Text: strings.ToUpper(got[0].EntryHash[2:20]), Limit: 1}, []int64{1}},
			{embassyports.AuditFilter{Text: "giriş", TextTypes: []string{"LOGIN"}, Limit: 1}, []int64{1}},
			{embassyports.AuditFilter{Text: "nowhere"}, nil},
		} {
			found, err := l.Query(ctx, want.q)
			if err != nil || len(found) != len(want.idx) {
				t.Fatalf("search %+v: %+v %v", want.q, found, err)
			}
			for i, e := range found {
				if e.Idx != want.idx[i] {
					t.Fatalf("search %+v: entry %d, want %d", want.q, e.Idx, want.idx[i])
				}
			}
		}
		if raw, err := l.Export(ctx, embassyports.AuditFilter{}); err != nil || !strings.Contains(string(raw), `"entry_hash"`) {
			t.Fatalf("export: %v", err)
		}
		// The database refuses edits outright (append-only triggers).
		if err := db.Exec("UPDATE embassy_audit_entries SET actor = 'x' WHERE idx = 1").Error; err == nil {
			t.Fatal("append-only trigger missing")
		}
	})
}

// Two writers (two processes on one database) cannot fork the chain.
func TestAuditLog_ConcurrentWritersKeepOneChain(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		a, b := NewAuditLog(db), NewAuditLog(db) // separate in-process mutexes
		var wg sync.WaitGroup
		errs := make(chan error, 100)
		for _, l := range []*AuditLog{a, b} {
			wg.Add(1)
			go func(l *AuditLog) {
				defer wg.Done()
				for i := 0; i < 40; i++ {
					if _, err := l.Append(ctx, rec("RUN_TURN", i)); err != nil {
						errs <- err
					}
				}
			}(l)
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}
		res, err := a.Verify(ctx, 0, 0)
		if err != nil || !res.Valid || res.CheckedCount != 80 {
			t.Fatalf("verify after concurrent appends: %+v %v", res, err)
		}
	})
}

func TestAuditLog_DetectsTamperGapAndRewrite(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		l := NewAuditLog(db)
		for i := 0; i < 8; i++ {
			if _, err := l.Append(ctx, rec("REPORT_APPROVED", i)); err != nil {
				t.Fatal(err)
			}
		}
		// Anchor head 8 "on chain".
		_, head8, _ := l.Head(ctx)
		if err := l.RecordAnchor(ctx, AnchorRecord{Idx: 8, HeadHash: head8, TxHash: "0xtx", AnchoredAt: 1}); err != nil {
			t.Fatal(err)
		}
		chainHead, _ := parseHash(head8)
		chain := func(context.Context) ([32]byte, error) { return chainHead, nil }
		if c, err := l.VerifyAgainstChain(ctx, chain); err != nil || !c.Match {
			t.Fatalf("chain check before tamper: %+v %v", c, err)
		}

		allowTamper(t, db)
		// 1. A payload edit breaks entry 5.
		if err := db.Exec(`UPDATE embassy_audit_entries SET payload_refs = '{"n":"999"}' WHERE idx = 5`).Error; err != nil {
			t.Fatal(err)
		}
		res, _ := l.Verify(ctx, 0, 0)
		if res.Valid || res.FirstBrokenIdx == nil || *res.FirstBrokenIdx != 5 || res.CheckedCount != 4 {
			t.Fatalf("payload tamper: %+v", res)
		}

		// 2. A full, self-consistent rewrite from 5 on passes the local
		// check except at the anchor, and fails against the chain.
		var rows []auditEntryRow
		db.Order("idx").Find(&rows)
		prev, _ := parseHash(rows[3].EntryHash)
		for _, r := range rows[4:] {
			e, _ := r.entry()
			ph, eh, _ := computeEntry(prev, r.Idx, r.Ts, r.EventType, r.Actor, e.PayloadRefs, 1)
			db.Exec(`UPDATE embassy_audit_entries SET payload_hash = ?, prev_hash = ?, entry_hash = ? WHERE idx = ?`,
				hexHash(ph), hexHash(prev), hexHash(eh), r.Idx)
			prev = eh
		}
		res, _ = l.Verify(ctx, 0, 0)
		if res.Valid || *res.FirstBrokenIdx != 8 {
			t.Fatalf("rewrite must break at the anchor: %+v", res)
		}
		if c, _ := l.VerifyAgainstChain(ctx, chain); c.Match {
			t.Fatalf("rewritten log matched the chain head: %+v", c)
		}

		// 3. A deleted entry is a gap.
		db.Exec("DELETE FROM embassy_audit_anchors")
		db.Exec("DELETE FROM embassy_audit_entries WHERE idx = 3")
		res, _ = l.Verify(ctx, 0, 0)
		if res.Valid || *res.FirstBrokenIdx != 3 {
			t.Fatalf("gap: %+v", res)
		}
	})
}

func TestAuditLog_Subscribe(t *testing.T) {
	db := testDBs(t)["sqlite"]
	if _, err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	l := NewAuditLog(db)
	ctx, cancel := context.WithCancel(context.Background())
	ch, stop := l.Subscribe(ctx)
	e, _ := l.Append(ctx, rec("LOGIN", 1))
	select {
	case got := <-ch:
		if got.EntryHash != e.EntryHash {
			t.Fatalf("got %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no entry delivered")
	}
	stop()
	stop() // idempotent
	cancel()
	if _, ok := <-ch; ok {
		t.Fatal("channel not closed")
	}
}

func newVault(t *testing.T) *keyring.Vault {
	t.Helper()
	v := keyring.Open(filepath.Join(t.TempDir(), "keyring.vault"))
	if err := v.Create(context.Background(), []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestAuditLog_SignedExportJSONAndCSV(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		l := NewAuditLog(db)
		for i := 0; i < 6; i++ {
			_, _ = l.Append(ctx, embassyports.AuditRecord{EventType: "EXPORT", Actor: "0xabc",
				PayloadRefs: map[string]string{"note": `comma, "quote"` + fmt.Sprint(i), "ş": "ü"}})
		}
		v := newVault(t)
		pub, _ := v.PublicKey(embassyports.PurposePeerSigning)
		for _, f := range []string{"json", "jsonl", "csv"} {
			filtered, err := l.ExportSigned(ctx, embassyports.AuditFilter{Object: `comma, "quote"4`}, f, v)
			if err != nil || filtered.Manifest.Count != 1 || filtered.Manifest.FirstIdx != 5 || VerifySignedExport(filtered, pub) != nil {
				t.Fatalf("filtered %s: %+v %v", f, filtered.Manifest, err)
			}
			b, err := l.ExportSigned(ctx, embassyports.AuditFilter{}, f, v)
			if err != nil {
				t.Fatal(err)
			}
			if b.Manifest.Count != 6 || b.Manifest.FirstIdx != 1 || b.Manifest.LastIdx != 6 {
				t.Fatalf("%s manifest: %+v", f, b.Manifest)
			}
			if err := VerifySignedExport(b, pub); err != nil {
				t.Fatalf("%s verify: %v", f, err)
			}
			bad := b
			bad.Content = strings.Replace(b.Content, "0xabc", "0xevil", 1)
			if VerifySignedExport(bad, pub) == nil {
				t.Fatalf("%s: edited content verified", f)
			}
			forged := b
			forged.Manifest.Count = 5
			if VerifySignedExport(forged, pub) == nil {
				t.Fatalf("%s: edited manifest verified", f)
			}
			other := newVault(t)
			op, _ := other.PublicKey(embassyports.PurposePeerSigning)
			if VerifySignedExport(b, op) == nil {
				t.Fatalf("%s: pinned other key verified", f)
			}
			// Resigning edited content with another key still fails the pin.
			sneaky := bad
			sneaky.PublicKey = base64.StdEncoding.EncodeToString(op)
			if VerifySignedExport(sneaky, pub) == nil {
				t.Fatalf("%s: swapped key verified", f)
			}
		}
		if _, err := l.ExportSigned(ctx, embassyports.AuditFilter{}, "xml", v); !errors.Is(err, ErrExportFormat) {
			t.Fatalf("format: %v", err)
		}
		v.Lock()
		if _, err := l.ExportSigned(ctx, embassyports.AuditFilter{}, "json", v); err == nil {
			t.Fatal("locked vault signed an export")
		}
	})
}

func TestAuditAnchorer_EveryAndMaxAge(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		l := NewAuditLog(db)
		now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
		l.SetClock(func() time.Time { return now })
		var calls []uint64
		an := &AuditAnchorer{Log: l, Every: 3, MaxAge: time.Hour, Now: func() time.Time { return now },
			Anchor: func(_ context.Context, idx uint64, head [32]byte) (string, error) {
				calls = append(calls, idx)
				return fmt.Sprintf("0xtx%d", idx), nil
			}}
		if r, _ := an.Tick(ctx); r != nil {
			t.Fatal("anchored an empty log")
		}
		_, _ = l.Append(ctx, rec("A", 1))
		_, _ = l.Append(ctx, rec("A", 2))
		if r, _ := an.Tick(ctx); r != nil {
			t.Fatal("anchored before Every and MaxAge")
		}
		_, _ = l.Append(ctx, rec("A", 3))
		r, err := an.Tick(ctx)
		if err != nil || r == nil || r.Idx != 3 {
			t.Fatalf("every: %+v %v", r, err)
		}
		if r, _ := an.Tick(ctx); r != nil {
			t.Fatal("re-anchored an unchanged head")
		}
		_, _ = l.Append(ctx, rec("A", 4))
		now = now.Add(61 * time.Minute)
		r, _ = an.Tick(ctx)
		if r == nil || r.Idx != 4 {
			t.Fatalf("max age: %+v", r)
		}
		if len(calls) != 2 {
			t.Fatalf("calls %v", calls)
		}
		if res, _ := l.Verify(ctx, 0, 0); !res.Valid {
			t.Fatalf("verify with anchors: %+v", res)
		}
		// A broken chain is not anchored.
		_, _ = l.Append(ctx, rec("A", 41))
		_, _ = l.Append(ctx, rec("A", 42))
		_, _ = l.Append(ctx, rec("A", 43))
		allowTamper(t, db)
		db.Exec(`UPDATE embassy_audit_entries SET actor = '0xevil' WHERE idx = 6`)
		before := len(calls)
		if _, err := an.Tick(ctx); !errors.Is(err, ErrAuditChainBroken) || len(calls) != before {
			t.Fatalf("broken chain anchored: %v (calls %d)", err, len(calls))
		}
		db.Exec(`UPDATE embassy_audit_entries SET actor = '0xabc' WHERE idx = 6`)
		if r, err := an.Tick(ctx); err != nil || r == nil || r.Idx != 7 {
			t.Fatalf("anchor after repair: %+v %v", r, err)
		}
		// A failed chain write records nothing.
		_, _ = l.Append(ctx, rec("A", 5))
		now = now.Add(2 * time.Hour)
		an.Anchor = func(context.Context, uint64, [32]byte) (string, error) { return "", errors.New("rpc down") }
		if _, err := an.Tick(ctx); err == nil {
			t.Fatal("anchor error swallowed")
		}
		if a, _, _ := l.LastAnchor(ctx); a.Idx != 7 {
			t.Fatalf("anchor recorded after a failed write: %+v", a)
		}
	})
}

// NFR-P4: 10 000 entries verify in under 10 s.
func TestAuditLog_Verify10kUnder10s(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		const n = 10_000
		rows := make([]auditEntryRow, 0, n)
		prev := canon.GenesisPrevHash
		for i := int64(1); i <= n; i++ {
			refs := map[string]string{"run": fmt.Sprint(i)}
			ph, eh, err := computeEntry(prev, i, 1_700_000_000_000+i, "RUN_TURN", "0xabc", refs, 1)
			if err != nil {
				t.Fatal(err)
			}
			rows = append(rows, auditEntryRow{Idx: i, Ts: 1_700_000_000_000 + i, EventType: "RUN_TURN", Actor: "0xabc",
				PayloadRefs: fmt.Sprintf(`{"run":"%d"}`, i), PayloadHash: hexHash(ph), PrevHash: hexHash(prev), EntryHash: hexHash(eh), FormatVersion: 1})
			prev = eh
		}
		if err := db.CreateInBatches(rows, 500).Error; err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		res, err := NewAuditLog(db).Verify(ctx, 0, 0)
		took := time.Since(start)
		if err != nil || !res.Valid || res.CheckedCount != n {
			t.Fatalf("verify: %+v %v", res, err)
		}
		t.Logf("verified %d entries in %s", n, took)
		if took > 10*time.Second {
			t.Fatalf("verify took %s (NFR-P4: < 10 s)", took)
		}
	})
}
