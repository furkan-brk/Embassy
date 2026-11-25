package gateway

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

type fakeBackend struct {
	mu      sync.Mutex
	entries []embassyports.AuditEntry
	fail    bool
}

func (f *fakeBackend) Append(_ context.Context, r embassyports.AuditRecord) (embassyports.AuditEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return embassyports.AuditEntry{}, errors.New("db down")
	}
	e := embassyports.AuditEntry{Idx: int64(len(f.entries) + 1), Ts: 1, EventType: r.EventType, Actor: r.Actor, PayloadRefs: r.PayloadRefs}
	f.entries = append(f.entries, e)
	return e, nil
}

func (f *fakeBackend) After(_ context.Context, after int64, _ int) ([]embassyports.AuditEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []embassyports.AuditEntry
	for _, e := range f.entries {
		if e.Idx > after {
			out = append(out, e)
		}
	}
	return out, nil
}

func (f *fakeBackend) Query(_ context.Context, q embassyports.AuditQuery) ([]embassyports.AuditEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []embassyports.AuditEntry
	for _, e := range f.entries {
		if q.EventType == "" || e.EventType == q.EventType {
			out = append(out, e)
		}
	}
	return out, nil
}

type fakeIntegrity struct {
	valid, chainOK, chainMatch bool
	broken                     int64
}

func (f fakeIntegrity) Verify(context.Context, int64, int64) (embassyports.AuditVerifyResult, error) {
	r := embassyports.AuditVerifyResult{Valid: f.valid, CheckedCount: 3}
	if !f.valid {
		r.FirstBrokenIdx = &f.broken
	}
	return r, nil
}

func (f fakeIntegrity) ChainCheck(context.Context) (any, bool, bool, error) {
	return map[string]any{"match": f.chainMatch}, f.chainMatch, f.chainOK, nil
}

func (f fakeIntegrity) ExportSigned(_ context.Context, _ embassyports.AuditQuery, format string) (any, error) {
	return map[string]any{"signature": "s", "format": format}, nil
}

func TestPersistentRecorderAndAuditPort(t *testing.T) {
	ctx := context.Background()
	b := &fakeBackend{}
	rec := NewMemoryAuditRecorder()
	rec.UseBackend(b)
	ch, stop := rec.Subscribe(ctx)
	defer stop()
	rec.RecordAudit(ctx, AuditEvent{EventType: AuditEventLogin, Actor: "0xa", PayloadRefs: map[string]string{"agreement": "ag1"}})
	rec.RecordAudit(ctx, AuditEvent{EventType: AuditEventHealthAlert})
	if got := <-ch; got.Idx != 1 || got.EventType != AuditEventLogin {
		t.Fatalf("live event: %+v", got)
	}
	if b.entries[1].Actor != "system" {
		t.Fatalf("empty actor stored as %q", b.entries[1].Actor)
	}
	if ev := rec.Events(); len(ev) != 2 || rec.EntriesAfter(1)[0].Idx != 2 {
		t.Fatalf("reads: %+v", ev)
	}
	b.fail = true
	rec.RecordAudit(ctx, AuditEvent{EventType: AuditEventLogin, Actor: "0xa"})
	if len(rec.Events()) != 2 {
		t.Fatal("a failed append was kept in memory")
	}
	b.fail = false

	port := NewEmbassyPorts(EmbassyPortsConfig{Audit: rec, Integrity: fakeIntegrity{valid: true, chainOK: true, chainMatch: true}}).Audit
	res, err := port.QueryEntries(ctx, "", "", "ag1", "", "")
	if err != nil || res["total"] != 1 || res["integrity"] != "hash_chained" {
		t.Fatalf("query: %+v %v", res, err)
	}
	if _, err := port.QueryEntries(ctx, "", "", "", "yesterday", ""); err == nil {
		t.Fatal("bad time accepted")
	}
	out, err := port.VerifyIntegrity(ctx, "op", map[string]any{"from": 1.0, "to": "3"})
	if err != nil || out["valid"] != true {
		t.Fatalf("verify ok: %+v %v", out, err)
	}
	if _, err := port.VerifyIntegrity(ctx, "op", map[string]any{"from": "abc"}); err == nil {
		t.Fatal("bad index accepted")
	}

	// Locally valid but the chain head disagrees -> invalid + INTEGRITY_FAILURE.
	port = NewEmbassyPorts(EmbassyPortsConfig{Audit: rec, Integrity: fakeIntegrity{valid: true, chainOK: true, chainMatch: false}}).Audit
	out, _ = port.VerifyIntegrity(ctx, "op", nil)
	if out["valid"] != false {
		t.Fatalf("chain mismatch reported valid: %+v", out)
	}
	if got, _ := b.Query(ctx, embassyports.AuditQuery{EventType: AuditEventIntegrityFailure}); len(got) != 1 {
		t.Fatalf("INTEGRITY_FAILURE not recorded: %d", len(got))
	}

	exp, err := port.ExportSigned(ctx, "op", map[string]any{"format": "csv"})
	if err != nil || exp["format"] != "csv" {
		t.Fatalf("export: %+v %v", exp, err)
	}
	if _, err := port.ExportSigned(ctx, "op", map[string]any{"format": "xml"}); err == nil {
		t.Fatal("xml accepted")
	}
	none := NewEmbassyPorts(EmbassyPortsConfig{Audit: rec}).Audit
	if _, err := none.ExportSigned(ctx, "op", nil); err == nil {
		t.Fatal("export without a log succeeded")
	}
}
