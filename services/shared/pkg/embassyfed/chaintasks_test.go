package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

// queueAnchor is an IChainAnchorService that records each write as a task and
// sends it to the fake chain when run() is called — the single-signer
// dispatcher in miniature.
type queueAnchor struct {
	fc *fakeChain

	mu      sync.Mutex
	seq     int
	tasks   map[string]*embassyports.ChainTask
	byRef   map[string]string
	pending []func() (string, error)
	ids     []string
	kinds   []string
}

func newQueueAnchor(fc *fakeChain) *queueAnchor {
	return &queueAnchor{fc: fc, tasks: map[string]*embassyports.ChainTask{}, byRef: map[string]string{}}
}

func (q *queueAnchor) add(kind, ref string, send func() (string, error)) string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if id, ok := q.byRef[kind+"|"+ref]; ok && q.tasks[id].Status != "failed" {
		return id
	}
	q.seq++
	id := fmt.Sprintf("task-%d", q.seq)
	q.tasks[id] = &embassyports.ChainTask{TaskID: id, Kind: kind, RefID: ref, Status: "queued"}
	q.byRef[kind+"|"+ref] = id
	q.pending = append(q.pending, send)
	q.ids = append(q.ids, id)
	q.kinds = append(q.kinds, kind)
	return id
}

// run sends every queued task in order.
func (q *queueAnchor) run() {
	q.mu.Lock()
	pending, ids := q.pending, q.ids
	q.pending, q.ids = nil, nil
	q.mu.Unlock()
	for i, send := range pending {
		tx, err := send()
		q.mu.Lock()
		t := q.tasks[ids[i]]
		if err != nil {
			t.Status, t.Error = "failed", err.Error()
		} else {
			t.Status, t.TxHash = "sent", tx
		}
		q.mu.Unlock()
	}
}

func b32(s string) [32]byte { b, _ := h32(s); return b }

func (q *queueAnchor) SubmitAgreement(_ context.Context, tx embassyports.AgreementTx) (string, error) {
	var p embassyports.AgreementTxPayload
	_ = json.Unmarshal(tx.Payload, &p)
	aid := b32(tx.AgreementID)
	auth := chain.OfficerAuth{Deadline: big.NewInt(p.Deadline), Signature: tx.Signature}
	return q.add("agreement:"+p.Op, tx.AgreementID, func() (string, error) {
		switch p.Op {
		case "propose":
			return q.fc.Propose(context.Background(), proposalFrom(aid, p), auth)
		case "accept":
			return q.fc.Accept(context.Background(), aid, auth)
		case "reject":
			return q.fc.Reject(context.Background(), aid, b32(p.ReasonHash), auth)
		case "cancel":
			return q.fc.Cancel(context.Background(), aid, auth)
		case "requestCancellation":
			return q.fc.RequestCancellation(context.Background(), aid, auth)
		}
		return "", errors.New("unknown op " + p.Op)
	}), nil
}

func (q *queueAnchor) AnchorReport(_ context.Context, r embassyports.AnchorRequest) (string, error) {
	return q.add("anchor_report", r.AgreementID+":"+r.ReportID, func() (string, error) {
		return q.fc.AnchorReport(context.Background(), b32(r.AgreementID), b32(r.ReportID), b32(r.ContentHash),
			chain.OfficerAuth{Deadline: big.NewInt(r.Deadline), Signature: r.ApprovalSignature})
	}), nil
}

func (q *queueAnchor) ConfirmReceipt(_ context.Context, aid, rid string) (string, error) {
	return q.add("confirm_receipt", aid+":"+rid, func() (string, error) {
		return q.fc.ConfirmReceipt(context.Background(), b32(aid), b32(rid))
	}), nil
}

func (q *queueAnchor) DisputeReport(_ context.Context, aid, rid, computed string) (string, error) {
	return q.add("dispute_report", aid+":"+rid, func() (string, error) {
		return q.fc.DisputeReport(context.Background(), b32(aid), b32(rid), b32(computed))
	}), nil
}

func (q *queueAnchor) TaskStatus(_ context.Context, id string) (embassyports.ChainTask, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	t, ok := q.tasks[id]
	if !ok {
		return embassyports.ChainTask{}, embassyports.ErrNotFound
	}
	return *t, nil
}

func (q *queueAnchor) GetAnchoredHash(context.Context, string, string) (embassyports.AnchorRecord, error) {
	return embassyports.AnchorRecord{}, embassyports.ErrNotImplemented
}

func proposalFrom(aid [32]byte, p embassyports.AgreementTxPayload) eip712.Proposal {
	return eip712.Proposal{AgreementID: aid, Provider: common.HexToAddress(p.Provider), TemplateHash: b32(p.TemplateHash),
		TermsHash: b32(p.TermsHash), ValidUntil: p.ValidUntil, MaxRuns: p.MaxRuns, Deadline: big.NewInt(p.Deadline)}
}

// F-CHN-05: with Config.Anchor every report write is a queued task — the
// anchor returns a task id and counts the run, nothing reaches the chain
// until the queue runs, a failed anchor's run is given back, and receipts are
// recorded by SettlePending. A decision waits for its task.
func TestChainTasks_ReportWritesGoThroughTheQueue(t *testing.T) {
	ctx := context.Background()
	a, b, fc, _, agr, off := activeAgreement(t, 3)
	qa, qb := newQueueAnchor(fc), newQueueAnchor(fc)
	a.svc.SetAnchor(qa)
	b.svc.SetAnchor(qb)
	body := []byte(`{"sku":"SKU-1001","qty":42}`)
	ch, _ := canon.ReportContentHash("json", body)

	dg, dl, _ := b.svc.ApprovalDigest(ctx, agr, "rep-1", ch, 0)
	calls := len(fc.calls)
	ticket, err := b.svc.AnchorReport(ctx, "off", agr, "rep-1", ch, dl, off.signHex(t, dg))
	if err != nil || ticket.TaskID == "" || ticket.TxHash != "" {
		t.Fatalf("ticket %+v err=%v", ticket, err)
	}
	if v, _ := b.svc.Agreement(ctx, agr); v.RunsApproved != 1 {
		t.Fatalf("run not counted: %d", v.RunsApproved)
	}
	if len(fc.calls) != calls {
		t.Fatalf("anchor reached the chain before the queue ran: %v", fc.calls[calls:])
	}
	qb.run()
	if st, _ := b.svc.AnchorTaskStatus(ctx, ticket.TaskID); st.Status != "sent" || st.TxHash != "0xan" {
		t.Fatalf("anchor task %+v", st)
	}

	// A failed send: the approval side gives the run back.
	fc.mu.Lock()
	fc.fail = errors.New("rpc down")
	fc.mu.Unlock()
	dg2, dl2, _ := b.svc.ApprovalDigest(ctx, agr, "rep-2", ch, 0)
	t2, err := b.svc.AnchorReport(ctx, "off", agr, "rep-2", ch, dl2, off.signHex(t, dg2))
	if err != nil {
		t.Fatal(err)
	}
	qb.run()
	if st, _ := b.svc.AnchorTaskStatus(ctx, t2.TaskID); st.Status != "failed" {
		t.Fatalf("failed anchor %+v", st)
	}
	b.svc.ReleaseRun(ctx, agr)
	if v, _ := b.svc.Agreement(ctx, agr); v.RunsApproved != 1 {
		t.Fatalf("run not released: %d", v.RunsApproved)
	}
	fc.mu.Lock()
	fc.fail = nil
	fc.mu.Unlock()

	// Receipt: queued on delivery, recorded by SettlePending once sent.
	ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-1", ContentHash: ch, Format: "json", Body: body})
	if err != nil || !ack.Accepted {
		t.Fatalf("deliver %+v %v", ack, err)
	}
	if in, _ := a.svc.Inbound(ctx, "rep-1"); in.Status != InboundVerified || in.ReceiptTx != "" {
		t.Fatalf("receipt before the queue ran: %+v", in)
	}
	qa.run()
	if err := a.svc.SettlePending(ctx); err != nil {
		t.Fatal(err)
	}
	if in, _ := a.svc.Inbound(ctx, "rep-1"); in.ReceiptTx != "0xcr" || !strings.Contains(a.events(), EvReceiptConfirmed) {
		t.Fatalf("receipt: %+v events=%s", in, a.events())
	}

	// A decision waits for its task (the queue runs in the background).
	old := taskPoll
	taskPoll = 5 * time.Millisecond
	defer func() { taskPoll = old }()
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
				qb.run()
			}
		}
	}()
	defer close(done)
	dg3, dl3, err := b.svc.DecisionDigest(ctx, agr, "request_cancellation", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.Decide(ctx, "off-b", agr, DecisionRequest{Decision: "request_cancellation",
		Deadline: dl3, OfficerSig: b.signDigestHex(t, dg3)}); err != nil {
		t.Fatalf("decide through the queue: %v", err)
	}
	if got := strings.Join(qb.kinds, ","); !strings.Contains(got, "agreement:requestCancellation") {
		t.Fatalf("decision not queued: %s", got)
	}
}

// F-DLV-07: a receipt or dispute whose first send fails is queued again by the
// next SettlePending and recorded once sent; a report the projection already
// shows settled is recorded from it and never queued again.
func TestChainTasks_SettleRetriesFailedWritesAndSkipsSettled(t *testing.T) {
	ctx := context.Background()
	a, b, fc, _, agr, off := activeAgreement(t, 5)
	qa, qb := newQueueAnchor(fc), newQueueAnchor(fc)
	a.svc.SetAnchor(qa)
	b.svc.SetAnchor(qb)
	body := []byte(`{"sku":"SKU-1001","qty":42}`)
	other := []byte(`{"sku":"SKU-1001","qty":7}`)
	ch, _ := canon.ReportContentHash("json", body)
	anchor := func(uid string) {
		t.Helper()
		dg, dl, _ := b.svc.ApprovalDigest(ctx, agr, uid, ch, 0)
		if _, err := b.svc.AnchorReport(ctx, "off", agr, uid, ch, dl, off.signHex(t, dg)); err != nil {
			t.Fatal(err)
		}
		qb.run()
	}
	setFail := func(err error) {
		fc.mu.Lock()
		fc.fail = err
		fc.mu.Unlock()
	}
	count := func(kind string) int {
		n := 0
		for _, k := range qa.kinds {
			if k == kind {
				n++
			}
		}
		return n
	}

	anchor("rep-ok")
	anchor("rep-bad")
	setFail(errors.New("rpc down"))
	for uid, content := range map[string][]byte{"rep-ok": body, "rep-bad": other} {
		if _, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: uid, ContentHash: ch, Format: "json", Body: content}); err != nil {
			t.Fatal(err)
		}
	}
	qa.run() // both writes fail
	if err := a.svc.SettlePending(ctx); err != nil {
		t.Fatal(err)
	}
	ok, _ := a.svc.Inbound(ctx, "rep-ok")
	bad, _ := a.svc.Inbound(ctx, "rep-bad")
	if ok.ReceiptTx != "" || bad.Status != InboundDisputed || bad.DisputeTx != "" {
		t.Fatalf("recorded a failed write: ok=%+v bad=%+v", ok, bad)
	}
	if count("confirm_receipt") != 2 || count("dispute_report") != 2 {
		t.Fatalf("failed writes not queued again: %v", qa.kinds)
	}

	setFail(nil)
	qa.run()
	if err := a.svc.SettlePending(ctx); err != nil {
		t.Fatal(err)
	}
	ok, _ = a.svc.Inbound(ctx, "rep-ok")
	bad, _ = a.svc.Inbound(ctx, "rep-bad")
	if ok.ReceiptTx != "0xcr" || bad.DisputeTx != "0xdp" {
		t.Fatalf("second try not recorded: ok=%+v bad=%+v", ok, bad)
	}

	// Settled on chain while this node lost the tx: recorded from the
	// projection, no new task.
	anchor("rep-lost")
	if _, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-lost", ContentHash: ch, Format: "json", Body: body}); err != nil {
		t.Fatal(err)
	}
	lost, _ := a.svc.Inbound(ctx, "rep-lost")
	if err := a.db.Exec(`UPDATE embassy_chain_anchors SET state = 'confirmed', receipt_tx = '0xfromchain' WHERE report_id = ?`,
		strings.TrimPrefix(strings.ToLower(lost.ReportID), "0x")).Error; err != nil {
		t.Fatal(err)
	}
	before := len(qa.kinds)
	if err := a.svc.SettlePending(ctx); err != nil {
		t.Fatal(err)
	}
	lost, _ = a.svc.Inbound(ctx, "rep-lost")
	if lost.ReceiptTx != "0xfromchain" || len(qa.kinds) != before {
		t.Fatalf("projection not used: %+v kinds=%v", lost, qa.kinds[before:])
	}
}
