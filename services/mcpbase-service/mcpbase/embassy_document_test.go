package mcpbase

// Covers the v3.87 DocumentSink hook on EmbassySubmitReport: the full report
// must land as a Lore document written with the agent's CREATOR wallet (not
// the base owner's), exactly once per report, and a failure anywhere in that
// path must never fail report delivery.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/shared/testutil"
)

type fakeDocSink struct {
	mu    sync.Mutex
	calls []struct {
		wallet  string
		agentID uint
		title   string
		text    string
	}
	err error
}

func (f *fakeDocSink) CaptureDocument(_ context.Context, wallet string, agentID uint, title, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, struct {
		wallet  string
		agentID uint
		title   string
		text    string
	}{wallet, agentID, title, text})
	return f.err
}

func (f *fakeDocSink) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

type fakeOwnerLookup struct {
	wallet string
	err    error
}

func (f fakeOwnerLookup) AgentOwner(context.Context, uint) (string, error) {
	return f.wallet, f.err
}

const creatorWallet = "0x2222222222222222222222222222222222222222"

func reportWithAgent(baseID uint, uid string, agentID uint) EmbassyReportRequest {
	r := newReport(baseID, uid)
	r.AgentID = agentID
	return r
}

func TestEmbassyReportCapturesDocumentWithCreatorWallet(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	sink := &fakeDocSink{}
	svc.SetDocumentSink(sink)
	svc.SetAgentOwnerLookup(fakeOwnerLookup{wallet: creatorWallet})
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	if _, deduped, err := svc.EmbassySubmitReport(
		ctx, testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-1", 7)); err != nil || deduped {
		t.Fatalf("submit = %v, %v", deduped, err)
	}

	if sink.count() != 1 {
		t.Fatalf("CaptureDocument calls = %d, want 1", sink.count())
	}
	got := sink.calls[0]
	if got.wallet != creatorWallet {
		t.Fatalf("document wallet = %q, want the agent creator %q (not the base owner %q)",
			got.wallet, creatorWallet, testWallet)
	}
	if got.agentID != 7 {
		t.Fatalf("agentID = %d, want 7", got.agentID)
	}
	if !strings.Contains(got.title, "ERP") {
		t.Fatalf("title %q should name the base", got.title)
	}
	// Full content, structured — not the truncated memory summary.
	for _, want := range []string{"## Summary", "checked 12 invoices", "## Output", `{"ok":true}`, "## Tool calls", "list_invoices"} {
		if !strings.Contains(got.text, want) {
			t.Fatalf("document text missing %q:\n%s", want, got.text)
		}
	}
}

func TestEmbassyReportDedupeSkipsDocumentCapture(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	sink := &fakeDocSink{}
	svc.SetDocumentSink(sink)
	svc.SetAgentOwnerLookup(fakeOwnerLookup{wallet: creatorWallet})
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	req := reportWithAgent(base.ID, "uid-1", 7)
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", req); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	_, deduped, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", req)
	if err != nil || !deduped {
		t.Fatalf("replay = %v, %v; want deduped", deduped, err)
	}
	if sink.count() != 1 {
		t.Fatalf("CaptureDocument calls = %d after replay, want 1", sink.count())
	}
}

func TestEmbassyReportDocumentSinkOptional(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key") // no document sink
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	id, deduped, err := svc.EmbassySubmitReport(
		ctx, testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-1", 7))
	if err != nil || deduped || id == 0 {
		t.Fatalf("submit with nil documentSink = %d, %v, %v", id, deduped, err)
	}
}

func TestEmbassyReportDocumentFailuresNeverFailDelivery(t *testing.T) {
	base0 := "http://erp.example.com/mcp"

	t.Run("owner lookup error", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
		sink := &fakeDocSink{}
		svc.SetDocumentSink(sink)
		svc.SetAgentOwnerLookup(fakeOwnerLookup{err: errors.New("agent-service down")})
		base := seedBase(t, svc, "ERP", base0)

		id, _, err := svc.EmbassySubmitReport(
			context.Background(), testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-1", 7))
		if err != nil || id == 0 {
			t.Fatalf("delivery must survive a lookup failure: id=%d err=%v", id, err)
		}
		if sink.count() != 0 {
			t.Fatalf("no document should be written with an unresolved wallet, got %d", sink.count())
		}
	})

	t.Run("no lookup wired falls back to caller wallet", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
		sink := &fakeDocSink{}
		svc.SetDocumentSink(sink) // no AgentOwnerLookup
		base := seedBase(t, svc, "ERP", base0)

		if _, _, err := svc.EmbassySubmitReport(
			context.Background(), testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-1", 7)); err != nil {
			t.Fatalf("submit: %v", err)
		}
		if sink.count() != 1 || sink.calls[0].wallet != testWallet {
			t.Fatalf("expected one best-effort capture with the caller wallet, got %#v", sink.calls)
		}
	})

	t.Run("sink error", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
		svc.SetDocumentSink(&fakeDocSink{err: errors.New("lore down")})
		svc.SetAgentOwnerLookup(fakeOwnerLookup{wallet: creatorWallet})
		base := seedBase(t, svc, "ERP", base0)

		id, _, err := svc.EmbassySubmitReport(
			context.Background(), testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-1", 7))
		if err != nil || id == 0 {
			t.Fatalf("delivery must survive a sink failure: id=%d err=%v", id, err)
		}
	})

	t.Run("no agent id", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
		sink := &fakeDocSink{}
		svc.SetDocumentSink(sink)
		svc.SetAgentOwnerLookup(fakeOwnerLookup{wallet: creatorWallet})
		base := seedBase(t, svc, "ERP", base0)

		if _, _, err := svc.EmbassySubmitReport(
			context.Background(), testWallet, "agst_aaaaaaaa", newReport(base.ID, "uid-1")); err != nil {
			t.Fatalf("submit: %v", err)
		}
		if sink.count() != 0 {
			t.Fatalf("agentID=0 must not capture a document, got %d", sink.count())
		}
	})
}

// 06-lore §6.6: a failed or unapproved run never becomes a Lore source.
func TestEmbassyReportCapturesOnlyApprovedSuccess(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: "{}"}, "test-key")
	sink := &fakeDocSink{}
	svc.SetDocumentSink(sink)
	svc.SetAgentOwnerLookup(fakeOwnerLookup{wallet: creatorWallet})
	ctx := context.Background()
	base := seedBase(t, svc, "ERP", "http://erp.example.com/mcp")

	unapproved := reportWithAgent(base.ID, "uid-unapproved", 7)
	unapproved.ApprovedAt, unapproved.ApprovedBy = nil, ""
	failed := reportWithAgent(base.ID, "uid-failed", 7)
	failed.Status = "failed"
	for _, r := range []EmbassyReportRequest{unapproved, failed} {
		if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", r); err != nil {
			t.Fatalf("submit %s: %v", r.ReportUID, err)
		}
	}
	if sink.count() != 0 {
		t.Fatalf("unapproved/failed reports captured %d times", sink.count())
	}
	if _, _, err := svc.EmbassySubmitReport(ctx, testWallet, "agst_aaaaaaaa", reportWithAgent(base.ID, "uid-ok", 7)); err != nil {
		t.Fatal(err)
	}
	if sink.count() != 1 {
		t.Fatalf("approved report captured %d times, want 1", sink.count())
	}
}
