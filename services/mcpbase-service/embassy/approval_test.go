package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
)

// fakeFed stands in for embassyfed.Service on the provider.
type fakeFed struct {
	mu        sync.Mutex
	officer   string
	anchorErr error
	anchors   map[string]string // uid → anchored hash (finalized)
	pending   map[string]string // uid → hash sent, not finalized
	digests   []string
	delivered []embassyfed.DeliverRequest
	ack       embassyports.PeerAck
	deliverOK error
	closed    bool
	// queued makes AnchorReport return a chain task id (F-CHN-02/05) instead
	// of a tx; tasks holds each task's state, released counts ReleaseRun.
	queued   bool
	tasks    map[string]embassyports.ChainTask
	released int
}

func newFakeFed() *fakeFed {
	return &fakeFed{officer: "0xoff1ce", anchors: map[string]string{}, pending: map[string]string{},
		ack: embassyports.PeerAck{Accepted: true}, tasks: map[string]embassyports.ChainTask{}}
}

func (f *fakeFed) ApprovalDigest(_ context.Context, agr, uid, ch string, dl int64) (string, int64, error) {
	d := "approve|" + agr + "|" + uid + "|" + ch
	return d, 99, nil
}
func (f *fakeFed) RejectDigest(_ context.Context, agr, uid, ch string, rerun bool, reason string, dl int64) (string, int64, error) {
	return fmt.Sprintf("reject|%v|%s|%s|%s", rerun, uid, ch, reason), 99, nil
}
func (f *fakeFed) VerifyOfficer(_ context.Context, digest, sig string, _ int64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.digests = append(f.digests, digest)
	if sig != "sig:"+digest {
		return "", embassyfed.ErrNotOfficer
	}
	return f.officer, nil
}
func (f *fakeFed) AnchorReport(_ context.Context, _, _, uid, ch string, _ int64, _ string) (embassyports.TxTicket, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.anchorErr != nil {
		return embassyports.TxTicket{}, f.anchorErr
	}
	f.pending[uid] = ch
	if f.queued {
		id := "ct-" + uid
		f.tasks[id] = embassyports.ChainTask{TaskID: id, Kind: "anchor_report", Status: "queued"}
		return embassyports.TxTicket{TaskID: id, Status: "queued"}, nil
	}
	return embassyports.TxTicket{TxHash: "0xanchor", Status: "sent"}, nil
}
func (f *fakeFed) AnchorTaskStatus(_ context.Context, id string) (embassyports.ChainTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return t, embassyports.ErrNotFound
	}
	return t, nil
}
func (f *fakeFed) ReleaseRun(context.Context, string) {
	f.mu.Lock()
	f.released++
	f.mu.Unlock()
}
func (f *fakeFed) setTask(id, status, tx, errText string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[id]
	t.Status, t.TxHash, t.Error = status, tx, errText
	f.tasks[id] = t
}
func (f *fakeFed) finalize(uid string) {
	f.mu.Lock()
	f.anchors[uid] = f.pending[uid]
	f.mu.Unlock()
}
func (f *fakeFed) AnchorState(_ context.Context, _, uid string) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h, ok := f.anchors[uid]; ok {
		return "anchored", h, nil
	}
	return "", "", nil
}
func (f *fakeFed) CheckDeliveryAllowed(context.Context, string, time.Time) error {
	if f.closed {
		return fmt.Errorf("%w: agreement expired", embassyports.ErrAgreementNotActive)
	}
	return nil
}
func (f *fakeFed) DeliverReport(_ context.Context, req embassyfed.DeliverRequest) (embassyports.PeerAck, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delivered = append(f.delivered, req)
	return f.ack, f.deliverOK
}

func signed(f *fakeFed, uid, decision, reason string, rep Report) Decision {
	var d string
	if decision == DecisionApprove {
		d, _, _ = f.ApprovalDigest(context.Background(), rep.AgreementID, uid, rep.ContentHash, 0)
	} else {
		d, _, _ = f.RejectDigest(context.Background(), rep.AgreementID, uid, rep.ContentHash, decision == DecisionRejectRerun, reason, 0)
	}
	return Decision{Decision: decision, Reason: reason, Deadline: 99, Signature: "sig:" + d}
}

// agreementDraft runs one agreement assignment to pending_approval.
func agreementDraft(t *testing.T, r *Runner, store Store, out string) Report {
	t.Helper()
	a := Assignment{ID: localIDBase, AgreementID: "0xagr", Local: true, DryRunUID: "d", Prompt: "p", PromptVersion: 1,
		Format: "json", TemplateHash: "tpl1", OutputSchema: json.RawMessage(`{"type":"object"}`)}
	_ = store.SaveAssignments([]Assignment{a})
	p := r.provider.(*fakeProvider)
	p.script = []*llm.Response{endTurn(out)}
	rep, err := r.RunAssignment(context.Background(), a)
	if err != nil || rep.State != StateReportPendingApproval {
		t.Fatalf("draft: %+v %v", rep, err)
	}
	return rep
}

// F-DLV-02/03: approve → anchoring → finalized → approved; anchor failure
// puts it back; reject needs a reason; reject_rerun runs again; a
// non-officer is refused; one decision wins.
func TestDecide_ApproveRejectRerun(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	al := &auditLog{}
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, true) // auto-approve must not touch agreement reports
	r.Audit = al.rec
	fed := newFakeFed()

	rep := agreementDraft(t, r, store, `{"sku":"SKU-1","qty":3}`)
	if rep.ContentHash == "" || rep.Format != "json" || rep.TemplateHash != "tpl1" {
		t.Fatalf("draft fields: %+v", rep)
	}
	req, err := r.DecisionRequest(ctx, fed, rep.UID, DecisionApprove, "")
	if err != nil || !strings.HasPrefix(req.Digest, "approve|0xagr|"+rep.UID) {
		t.Fatalf("signing request: %+v %v", req, err)
	}
	// Non-officer signature.
	if _, err := r.Decide(ctx, fed, rep.UID, Decision{Decision: DecisionApprove, Signature: "sig:other"}); !errors.Is(err, embassyfed.ErrNotOfficer) {
		t.Fatalf("non-officer: %v", err)
	}
	// Anchor failure: back to the queue.
	fed.anchorErr = errors.New("rpc down")
	if _, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionApprove, "", rep)); err == nil {
		t.Fatal("anchor failure not reported")
	}
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportPendingApproval || got.ApprovedHash != "" {
		t.Fatalf("after anchor failure: %+v", got)
	}
	fed.anchorErr = nil
	got, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionApprove, "", rep))
	if err != nil || got.State != StateReportAnchoring || got.ApprovedHash != rep.ContentHash || got.DecisionBy != "0xoff1ce" || got.AnchorTx != "0xanchor" {
		t.Fatalf("approve: %+v %v", got, err)
	}
	// A second decision loses.
	if _, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionReject, "late", rep)); !errors.Is(err, ErrDecisionState) {
		t.Fatalf("second decision: %v", err)
	}
	// Not deliverable until the anchor is finalized.
	_ = r.ReconcileAnchors(ctx, fed)
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportAnchoring {
		t.Fatalf("delivered before finality: %s", got.State)
	}
	fed.finalize(rep.UID)
	_ = r.ReconcileAnchors(ctx, fed)
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportApproved || got.AnchoredAt == nil {
		t.Fatalf("after finality: %+v", got)
	}

	// Reject: reason required, then closed.
	rep2 := agreementDraft(t, r, store, `{"sku":"SKU-2","qty":1}`)
	if _, err := r.Decide(ctx, fed, rep2.UID, Decision{Decision: DecisionReject}); !errors.Is(err, ErrReasonRequired) {
		t.Fatalf("reject without reason: %v", err)
	}
	if got, err := r.Decide(ctx, fed, rep2.UID, signed(fed, rep2.UID, DecisionReject, "wrong week", rep2)); err != nil || got.State != StateReportRejected {
		t.Fatalf("reject: %+v %v", got, err)
	}
	// reject_rerun: closed and a new run starts with the note.
	rep3 := agreementDraft(t, r, store, `{"sku":"SKU-3","qty":1}`)
	r.provider.(*fakeProvider).script = []*llm.Response{endTurn(`{"sku":"SKU-3","qty":2}`)}
	next, err := r.Decide(ctx, fed, rep3.UID, signed(fed, rep3.UID, DecisionRejectRerun, "count again", rep3))
	if err != nil || next.RerunOf != rep3.UID || next.State != StateReportPendingApproval {
		t.Fatalf("reject_rerun: %+v %v", next, err)
	}
	if old, _, _ := store.LoadReport(rep3.UID); old.State != StateReportRejected || old.DecisionBy != "0xoff1ce" {
		t.Fatalf("rerun source: %+v", old)
	}
	if !al.has("REPORT_APPROVED", "officer", "0xoff1ce") || !al.has("REPORT_ANCHORED", "", "") || !al.has("REPORT_REJECTED", "", "") {
		t.Fatalf("audit: %v", al.events)
	}
	// The admin token cannot approve an agreement report.
	rep4 := agreementDraft(t, r, store, `{"sku":"SKU-4","qty":1}`)
	res, _ := NewAdminHandler(store, nil, "", "").CallTool(ctx, ToolApproveReport, map[string]any{"report_id": rep4.UID, "approved_by": "admin"})
	if !res.IsError {
		t.Fatal("admin approved an agreement report")
	}
}

// F-DLV-01: paging (≤ 50), 1000 drafts in < 2 s, reminders at 24 h / 72 h,
// void after the window or when the agreement closes.
func TestApprovalQueue_PagingRemindersVoid(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, false)
	r.Now = func() time.Time { return now }
	reminders := map[string]int{}
	r.Audit = func(_ context.Context, event string, refs map[string]string) {
		if event == "APPROVAL_REMINDER" && refs["report_uid"] != "" {
			reminders[refs["waiting_hours"]]++
		}
	}
	for i := 0; i < 1000; i++ {
		_ = store.SaveReport(Report{UID: fmt.Sprintf("d%04d", i), State: StateReportPendingApproval, Status: StatusSuccess,
			AgreementID: "0xagr", StartedAt: now.Add(time.Duration(i) * time.Second), FinishedAt: now})
	}
	start := time.Now()
	page, total, err := r.PendingDrafts(3, 500)
	took := time.Since(start)
	if err != nil || total != 1000 || len(page) != MaxPageSize || page[0].UID != "d0100" {
		t.Fatalf("page: %d/%d %v first=%v", len(page), total, err, page)
	}
	if took > 2*time.Second {
		t.Fatalf("1000-draft queue took %s", took)
	}
	t.Logf("queue page over 1000 drafts: %s", took)

	if n, _ := r.RemindPending(ctx); n != 0 {
		t.Fatalf("reminder before 24h: %d", n)
	}
	now = now.Add(25 * time.Hour)
	if n, _ := r.RemindPending(ctx); n != 1000 {
		t.Fatalf("24h reminder: %d", n)
	}
	if n, _ := r.RemindPending(ctx); n != 0 {
		t.Fatalf("24h reminder repeated: %d", n)
	}
	now = now.Add(48 * time.Hour)
	if n, _ := r.RemindPending(ctx); n != 1000 {
		t.Fatalf("72h reminder: %d", n)
	}
	now = now.Add(48 * time.Hour)
	if n, _ := r.RemindPending(ctx); n != 0 {
		t.Fatalf("a third reminder: %d", n)
	}
	if reminders["24"] != 1000 || reminders["72"] != 1000 {
		t.Fatalf("reminder events: %v", reminders)
	}

	// Void: one closed agreement, then the 7-day window.
	_ = store.SaveReport(Report{UID: "other", State: StateReportPendingApproval, AgreementID: "0xclosed", FinishedAt: now})
	open := func(_ context.Context, id string, _ time.Time) bool { return id != "0xclosed" }
	if n, _ := r.VoidExpired(ctx, DefaultApprovalWindow, open); n != 1 {
		t.Fatalf("closed agreement void: %d", n)
	}
	if got, _, _ := store.LoadReport("other"); got.State != StateReportVoid || got.VoidReason == "" {
		t.Fatalf("void: %+v", got)
	}
	now = now.Add(4 * 24 * time.Hour) // > 7 days after FinishedAt
	if n, _ := r.VoidExpired(ctx, DefaultApprovalWindow, open); n != 1000 {
		t.Fatalf("window void: %d", n)
	}
	if _, total, _ := r.PendingDrafts(1, 10); total != 0 {
		t.Fatalf("queue after void: %d", total)
	}
}

// F-DLV-05/06: the pre-delivery check stops a changed report (SCN-08) and
// raises the alarm; the routing submitter sends agreement reports to the
// peer and maps its answers onto the pump's retry/dead rules.
func TestDelivery_GuardTamperAndPeerRouting(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, _ := NewFileStore(dir)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, false)
	fed := newFakeFed()
	rep := agreementDraft(t, r, store, `{"sku":"SKU-1","qty":3}`)
	if _, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionApprove, "", rep)); err != nil {
		t.Fatal(err)
	}
	fed.finalize(rep.UID)
	_ = r.ReconcileAnchors(ctx, fed)

	tampered := []string{}
	d := NewDeliverer(store, RoutingSubmitter{Peer: func() ReportDeliverer { return fed }}, time.Second)
	d.Guard = DeliveryGuard(fed, func(context.Context, string) (AgreementFacts, error) {
		return AgreementFacts{TemplateHash: "tpl1", MaxBytes: 4096}, nil
	})
	d.OnTamper = func(_ context.Context, uid string, _ error) { tampered = append(tampered, uid) }

	// SCN-08: someone edits the stored report body.
	path := filepath.Join(dir, "reports", rep.UID+".json")
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), `\"qty\":3`, `\"qty\":30`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := d.pumpOnce(ctx); err != nil {
		t.Fatal(err)
	}
	got, _, _ := store.LoadReport(rep.UID)
	if got.State != StateReportTampered || len(tampered) != 1 || len(fed.delivered) != 0 {
		t.Fatalf("tamper not stopped: state=%s alarms=%v sent=%d", got.State, tampered, len(fed.delivered))
	}

	// A clean report goes to the peer.
	rep2 := agreementDraft(t, r, store, `{"sku":"SKU-2","qty":5}`)
	_, _ = r.Decide(ctx, fed, rep2.UID, signed(fed, rep2.UID, DecisionApprove, "", rep2))
	// Not finalized yet: the guard holds it back (retry, not tamper).
	_ = store.UpdateReport(rep2.UID, func(x *Report) error { x.State = StateReportApproved; return nil })
	_ = d.pumpOnce(ctx)
	if g, _, _ := store.LoadReport(rep2.UID); g.State != StateReportApproved || g.Attempts != 1 || len(fed.delivered) != 0 {
		t.Fatalf("unfinalized anchor: %+v", g)
	}
	fed.finalize(rep2.UID)
	_ = store.UpdateReport(rep2.UID, func(x *Report) error { x.NextAttemptAt = time.Time{}; return nil })
	_ = d.pumpOnce(ctx)
	g, _, _ := store.LoadReport(rep2.UID)
	if g.State != StateReportDelivered || len(fed.delivered) != 1 || fed.delivered[0].Body == nil {
		t.Fatalf("delivery: %+v %d", g, len(fed.delivered))
	}
	want, _ := canon.ReportContentHash("json", fed.delivered[0].Body)
	if want != rep2.ContentHash || fed.delivered[0].Format != "json" {
		t.Fatalf("sent body does not hash to the approved hash: %s vs %s", want, rep2.ContentHash)
	}

	// The peer's answers: retry: → retried; other refusal → dead.
	sub := RoutingSubmitter{Peer: func() ReportDeliverer { return fed }}
	fed.ack = embassyports.PeerAck{Accepted: false, Reason: embassyfed.RetryPrefix + "anchor not finalized"}
	if _, err := sub.SubmitReport(ctx, Report{AgreementID: "0xagr", UID: "x"}); err == nil {
		t.Fatal("retry refusal swallowed")
	} else if st, ok := statusOf(err); ok {
		t.Fatalf("retry refusal must not carry a status (%d)", st)
	}
	fed.ack = embassyports.PeerAck{Accepted: false, Reason: "not the provider"}
	if _, err := sub.SubmitReport(ctx, Report{AgreementID: "0xagr", UID: "x"}); err == nil {
		t.Fatal("refusal swallowed")
	} else if st, ok := statusOf(err); !ok || st != 422 {
		t.Fatalf("refusal status: %v", err)
	}
	if _, err := (RoutingSubmitter{}).SubmitReport(ctx, Report{AgreementID: "0xagr"}); err == nil {
		t.Fatal("no federation: must wait, not deliver")
	}
	// Agreement closed: guard refuses (retry with backoff, then dead).
	fed.closed = true
	if err := d.Guard(ctx, g); err == nil || errors.Is(err, ErrTamper) {
		t.Fatalf("closed agreement: %v", err)
	}
}

func TestConfigValidate_AutoApproveProduction(t *testing.T) {
	if err := (Config{RunnerAutoApprove: true}).Validate(true); !errors.Is(err, ErrAutoApproveInProduction) {
		t.Fatalf("prod: %v", err)
	}
	if err := (Config{RunnerAutoApprove: true}).Validate(false); err != nil {
		t.Fatalf("dev: %v", err)
	}
}

// F-CHN-02/05: a queued anchor carries its task id; a failed send puts the
// report back in the approval queue and gives the run back, a sent one
// records the tx, and only the finalized anchor makes it deliverable.
func TestQueuedAnchorFollowsChainTask(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, true)
	r.Audit = (&auditLog{}).rec
	fed := newFakeFed()
	fed.queued = true

	rep := agreementDraft(t, r, store, `{"sku":"SKU-9","qty":2}`)
	got, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionApprove, "", rep))
	if err != nil || got.State != StateReportAnchoring || got.AnchorTask != "ct-"+rep.UID || got.AnchorTx != "" {
		t.Fatalf("queued approve: %+v %v", got, err)
	}
	fed.setTask("ct-"+rep.UID, "reverted", "", "AgreementNotActive")
	_ = r.ReconcileAnchors(ctx, fed)
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportPendingApproval || got.AnchorTask != "" ||
		!strings.Contains(got.LastError, "AgreementNotActive") || fed.released != 1 {
		t.Fatalf("after failed task: %+v released=%d", got, fed.released)
	}
	if _, err := r.Decide(ctx, fed, rep.UID, signed(fed, rep.UID, DecisionApprove, "", rep)); err != nil {
		t.Fatal(err)
	}
	fed.setTask("ct-"+rep.UID, "sent", "0xsent", "")
	_ = r.ReconcileAnchors(ctx, fed)
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportAnchoring || got.AnchorTx != "0xsent" {
		t.Fatalf("after sent task: %+v", got)
	}
	fed.finalize(rep.UID)
	_ = r.ReconcileAnchors(ctx, fed)
	if got, _, _ := store.LoadReport(rep.UID); got.State != StateReportApproved {
		t.Fatalf("after finality: %+v", got)
	}
}

type fakeTypedFed struct{ *fakeFed }

func (f fakeTypedFed) ApprovalTypedData(_ context.Context, agr, uid, ch string, dl int64) (map[string]any, error) {
	return map[string]any{
		"primaryType": "ReportApproval",
		"message":     map[string]any{"agreementId": agr, "reportId": "0x" + strings.Repeat("aa", 32), "contentHash": ch, "deadline": fmt.Sprint(dl)},
		"digest":      "approve|" + agr + "|" + uid + "|" + ch,
	}, nil
}

func (f fakeTypedFed) RejectTypedData(_ context.Context, agr, uid, ch string, rerun bool, reason string, dl int64) (map[string]any, error) {
	return map[string]any{
		"primaryType": "ReportDecision",
		"message":     map[string]any{"agreementId": agr, "reportId": "0x" + strings.Repeat("aa", 32), "contentHash": ch, "decision": "3", "deadline": fmt.Sprint(dl)},
		"digest":      fmt.Sprintf("reject|%v|%s|%s|%s", rerun, uid, ch, reason),
	}, nil
}

func TestDecisionRequestPopulatesTypedData(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, false)
	fed := fakeTypedFed{newFakeFed()}
	rep := agreementDraft(t, r, store, `{"sku":"SKU-7","qty":1}`)

	sr, err := r.DecisionRequest(ctx, fed, rep.UID, DecisionApprove, "")
	if err != nil {
		t.Fatal(err)
	}
	if sr.TypedData == nil || sr.TypedData["primaryType"] != "ReportApproval" || sr.ReportID32 != "0x"+strings.Repeat("aa", 32) {
		t.Fatalf("approve SigningRequest = %+v", sr)
	}
	sr2, err := r.DecisionRequest(ctx, fed, rep.UID, DecisionRejectRerun, "re-check")
	if err != nil {
		t.Fatal(err)
	}
	if sr2.TypedData == nil || sr2.TypedData["primaryType"] != "ReportDecision" {
		t.Fatalf("reject_rerun SigningRequest = %+v", sr2)
	}
}
