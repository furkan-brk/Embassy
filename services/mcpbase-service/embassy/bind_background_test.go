package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

func bindFixture(t *testing.T, block chan struct{}) (*Runner, Store, bindSrc, *auditLog) {
	t.Helper()
	store := newTestStore(t)
	p := &msgProvider{block: block, fakeProvider: fakeProvider{script: []*llm.Response{
		toolUse("1", "lookup", `{}`), endTurn(`{"qty":3}`), toolUse("2", "lookup", `{}`), endTurn(`{"qty":4}`),
	}}}
	r := NewRunner(p, &multiHandler{}, store, 5, false)
	al := &auditLog{}
	r.Audit = al.rec
	return r, store, bindSrc{
		bc: BindContext{AgreementID: "0xagr", Provider: true, Format: "json",
			Schema: json.RawMessage(`{"type":"object","required":["qty"],"properties":{"qty":{"type":"integer"}}}`)},
		classes: map[string]string{"lookup": "internal"},
	}, al
}

func waitEnabled(t *testing.T, r *Runner, id uint) {
	t.Helper()
	for i := 0; i < 400; i++ {
		if a, err := r.assignment(id); err == nil && a.Enabled && !r.busy(id) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the dry run never enabled the assignment")
}

// A closed page or a client timeout ends the request, not the dry run.
func TestDryRunOutlivesItsRequest(t *testing.T) {
	for _, background := range []bool{true, false} {
		block := make(chan struct{})
		r, store, src, _ := bindFixture(t, block)
		ctx, cancel := context.WithCancel(context.Background())
		req := BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}, Background: background}
		if background {
			res, err := r.BindAgent(ctx, src, req)
			if err != nil || res.Enabled || res.DryRun.State != StateReportRunning || res.DryRun.UID == "" {
				t.Fatalf("background bind: %+v %v", res, err)
			}
			if _, err := r.StartDryRun(ctx, res.Assignment.ID); !errors.Is(err, ErrAssignmentBusy) {
				t.Fatalf("second dry run: %v", err)
			}
			if _, err := r.BindAgent(ctx, src, req); !errors.Is(err, ErrAssignmentBusy) {
				t.Fatalf("binding again during the dry run: %v", err)
			}
		} else {
			go func() { _, _ = r.BindAgent(ctx, src, req) }()
			for i := 0; i < 400 && !r.busy(localIDBase); i++ {
				time.Sleep(5 * time.Millisecond)
			}
		}
		cancel()
		close(block)
		waitEnabled(t, r, localIDBase)
		reps, _ := store.ListReports(nil)
		if len(reps) != 1 || reps[0].State != StateReportDryRun {
			t.Fatalf("background=%v reports: %+v", background, reps)
		}
	}
}

// A dry run that cannot start says why instead of answering "running".
func TestStartDryRunReportsRefusal(t *testing.T) {
	r, store, _, _ := bindFixture(t, nil)
	_ = store.SaveAssignments([]Assignment{{ID: localIDBase, Local: true}, {ID: 3}})
	r.Preflight = func(context.Context) error { return errors.New("vault locked") }
	if _, err := r.StartDryRun(context.Background(), localIDBase); !errors.Is(err, ErrRunSkipped) {
		t.Fatalf("refusal: %v", err)
	}
	if _, err := r.StartDryRun(context.Background(), 3); !errors.Is(err, ErrInvalidBinding) {
		t.Fatalf("platform assignment: %v", err)
	}
}

func TestRemoveAssignment(t *testing.T) {
	ctx := context.Background()
	block := make(chan struct{})
	r, store, src, al := bindFixture(t, block)
	res, err := r.BindAgent(ctx, src, BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}, Background: true})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Assignment.ID
	if err := r.RemoveAssignment(ctx, id, "0xop"); !errors.Is(err, ErrAssignmentBusy) {
		t.Fatalf("running: %v", err)
	}
	close(block)
	waitEnabled(t, r, id)

	pending := Report{UID: NewUID(), AssignmentID: id, State: StateReportPendingApproval, StartedAt: time.Now()}
	_ = store.SaveReport(pending)
	if err := r.RemoveAssignment(ctx, id, "0xop"); !errors.Is(err, ErrAssignmentBusy) {
		t.Fatalf("pending approval: %v", err)
	}
	pending.State = StateReportRejected
	_ = store.SaveReport(pending)
	if err := r.RemoveAssignment(ctx, id, "0xop"); err != nil {
		t.Fatal(err)
	}
	if !al.has("AGENT_UNBOUND", "actor", "0xop") {
		t.Fatal("removal not audited")
	}
	if err := r.RemoveAssignment(ctx, id, "0xop"); !errors.Is(err, ErrAssignmentNotFound) {
		t.Fatalf("second removal: %v", err)
	}
	if reps, _ := store.ListReports(nil); len(reps) != 2 {
		t.Fatalf("history lost: %d reports", len(reps))
	}
	// The next assignment must not inherit the removed one's history.
	next, err := r.BindAgent(ctx, src, BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}})
	if err != nil || next.Assignment.ID != id+1 {
		t.Fatalf("id reused: %d %v", next.Assignment.ID, err)
	}

	_ = store.SaveAssignments([]Assignment{{ID: 3}})
	if err := r.RemoveAssignment(ctx, 3, "0xop"); !errors.Is(err, ErrInvalidBinding) {
		t.Fatalf("platform assignment: %v", err)
	}
}

// A schedule pass must not write its own old snapshot over a change made
// while one of its runs was going.
func TestScheduleKeepsConcurrentChanges(t *testing.T) {
	block := make(chan struct{})
	r, store, _, _ := bindFixture(t, block)
	due := time.Now().Add(-time.Minute)
	_ = store.SaveAssignments([]Assignment{
		{ID: 1, Schedule: "0 9 * * *", Enabled: true, NextRunAt: &due},
		{ID: localIDBase, Local: true},
	})
	done := make(chan struct{})
	go func() { r.tickSchedule(context.Background()); close(done) }()
	for i := 0; i < 400 && !r.busy(1); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if err := r.RemoveAssignment(context.Background(), localIDBase, ""); err != nil {
		t.Fatal(err)
	}
	close(block)
	<-done
	got, _ := store.LoadAssignments()
	if len(got) != 1 || got[0].LastRunAt == nil || !got[0].NextRunAt.After(due) {
		t.Fatalf("assignments: %+v", got)
	}
}
