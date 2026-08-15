package embassy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

func ptrTime(t time.Time) *time.Time { return &t }

func TestMergeAssignmentsPreservesLocalRunState(t *testing.T) {
	next := time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC)
	last := time.Date(2026, 8, 14, 9, 0, 0, 0, time.UTC)
	existing := []Assignment{{
		ID:        1,
		Prompt:    "old prompt",
		Schedule:  "0 9 * * *",
		Enabled:   false,
		NextRunAt: ptrTime(next),
		LastRunAt: ptrTime(last),
	}}
	incoming := []Assignment{{
		ID:            1,
		Prompt:        "new prompt",
		PromptVersion: 4,
		Schedule:      "0 9 * * *",
		Enabled:       true,
	}}

	merged := mergeAssignments(incoming, existing)
	if len(merged) != 1 {
		t.Fatalf("merged = %d assignments, want 1", len(merged))
	}
	got := merged[0]
	if got.Prompt != "new prompt" || got.PromptVersion != 4 || !got.Enabled {
		t.Fatalf("platform-owned fields not taken from incoming: %+v", got)
	}
	if got.NextRunAt == nil || !got.NextRunAt.Equal(next) {
		t.Fatalf("next run at = %v, want %v", got.NextRunAt, next)
	}
	if got.LastRunAt == nil || !got.LastRunAt.Equal(last) {
		t.Fatalf("last run at = %v, want %v", got.LastRunAt, last)
	}
}

func TestMergeAssignmentsResetsNextRunAtWhenScheduleChanges(t *testing.T) {
	last := time.Date(2026, 8, 14, 9, 0, 0, 0, time.UTC)
	existing := []Assignment{{
		ID:        1,
		Schedule:  "0 9 * * *",
		NextRunAt: ptrTime(time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC)),
		LastRunAt: ptrTime(last),
	}}
	incoming := []Assignment{{ID: 1, Schedule: "0 18 * * *"}}

	got := mergeAssignments(incoming, existing)[0]
	if got.NextRunAt != nil {
		t.Fatalf("next run at = %v, want nil so the new expression is recomputed", got.NextRunAt)
	}
	// Run history is not schedule-dependent and survives the change.
	if got.LastRunAt == nil || !got.LastRunAt.Equal(last) {
		t.Fatalf("last run at = %v, want %v", got.LastRunAt, last)
	}
}

func TestMergeAssignmentsDropsDeletedAssignments(t *testing.T) {
	existing := []Assignment{{ID: 1}, {ID: 2}}
	incoming := []Assignment{{ID: 2, Prompt: "kept"}}

	merged := mergeAssignments(incoming, existing)
	if len(merged) != 1 || merged[0].ID != 2 {
		t.Fatalf("merged = %+v, want only the assignment the platform still lists", merged)
	}
}

func TestTickScheduleComputesNextRunAtOnFirstSight(t *testing.T) {
	store := newTestStore(t)
	provider := &fakeProvider{script: []*llm.Response{endTurn("done")}}
	r := NewRunner(provider, &fakeHandler{}, store, 3, false)

	if err := store.SaveAssignments([]Assignment{{ID: 1, Schedule: "*/5 * * * *", Enabled: true}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}

	r.tickSchedule(context.Background())

	if provider.calls != 0 {
		t.Fatalf("provider calls = %d, want 0 — first sight schedules, it does not run", provider.calls)
	}
	stored, err := store.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if stored[0].NextRunAt == nil {
		t.Fatal("next run at was not computed")
	}
	if !stored[0].NextRunAt.After(time.Now().UTC()) {
		t.Fatalf("next run at = %v, want a future time", stored[0].NextRunAt)
	}
	if stored[0].LastRunAt != nil {
		t.Fatalf("last run at = %v, want nil — nothing ran", stored[0].LastRunAt)
	}
}

func TestTickScheduleRunsDueAssignment(t *testing.T) {
	store := newTestStore(t)
	provider := &fakeProvider{script: []*llm.Response{endTurn("nightly audit done")}}
	handler := &fakeHandler{}
	r := NewRunner(provider, handler, store, 3, false)

	due := time.Now().UTC().Add(-time.Minute)
	if err := store.SaveAssignments([]Assignment{{
		ID:        1,
		Prompt:    "audit",
		Schedule:  "*/5 * * * *",
		Enabled:   true,
		NextRunAt: ptrTime(due),
	}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}

	r.tickSchedule(context.Background())

	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	reports, err := store.ListReports(nil)
	if err != nil {
		t.Fatalf("ListReports: %v", err)
	}
	if len(reports) != 1 || reports[0].AssignmentID != 1 || reports[0].Summary != "nightly audit done" {
		t.Fatalf("unexpected reports: %+v", reports)
	}

	stored, err := store.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if stored[0].LastRunAt == nil {
		t.Fatal("last run at was not stamped")
	}
	if stored[0].NextRunAt == nil || !stored[0].NextRunAt.After(time.Now().UTC()) {
		t.Fatalf("next run at = %v, want a future time so the run does not repeat next tick", stored[0].NextRunAt)
	}
}

func TestTickScheduleSkipsDisabledOrManual(t *testing.T) {
	store := newTestStore(t)
	provider := &fakeProvider{script: []*llm.Response{endTurn("should not happen")}}
	r := NewRunner(provider, &fakeHandler{}, store, 3, false)

	due := time.Now().UTC().Add(-time.Minute)
	if err := store.SaveAssignments([]Assignment{
		{ID: 1, Schedule: "*/5 * * * *", Enabled: false, NextRunAt: ptrTime(due)},
		{ID: 2, Schedule: "", Enabled: true},
	}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}

	r.tickSchedule(context.Background())

	if provider.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", provider.calls)
	}
	stored, err := store.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if stored[0].LastRunAt != nil || !stored[0].NextRunAt.Equal(due) {
		t.Fatalf("disabled assignment was touched: %+v", stored[0])
	}
	if stored[1].NextRunAt != nil {
		t.Fatalf("manual assignment was scheduled: %+v", stored[1])
	}
}

func TestTickScheduleInvalidCronLogsAndContinues(t *testing.T) {
	store := newTestStore(t)
	provider := &fakeProvider{script: []*llm.Response{endTurn("ran")}}
	r := NewRunner(provider, &fakeHandler{}, store, 3, false)

	due := time.Now().UTC().Add(-time.Minute)
	if err := store.SaveAssignments([]Assignment{
		{ID: 1, Schedule: "not a cron expression", Enabled: true, NextRunAt: ptrTime(due)},
		{ID: 2, Schedule: "*/5 * * * *", Enabled: true, NextRunAt: ptrTime(due)},
	}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}

	r.tickSchedule(context.Background())

	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want the valid assignment to still run", provider.calls)
	}
	stored, err := store.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if stored[0].LastRunAt != nil {
		t.Fatalf("invalid assignment ran: %+v", stored[0])
	}
	if stored[1].LastRunAt == nil {
		t.Fatalf("valid assignment did not run: %+v", stored[1])
	}
}

func TestSyncOnceMergesRatherThanOverwrites(t *testing.T) {
	store := newTestStore(t)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 3, false)

	next := time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC)
	if err := store.SaveAssignments([]Assignment{{
		ID:        1,
		Prompt:    "old prompt",
		Schedule:  "0 9 * * *",
		Enabled:   true,
		NextRunAt: ptrTime(next),
	}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(syncResponse{Assignments: []Assignment{{
			ID:       1,
			Prompt:   "new prompt",
			Schedule: "0 9 * * *",
			Enabled:  true,
		}}})
	}))
	defer srv.Close()

	r.syncOnce(context.Background(), NewPlatformClient(srv.URL, "key", "base-1"), "test")

	stored, err := store.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if len(stored) != 1 || stored[0].Prompt != "new prompt" {
		t.Fatalf("platform content not applied: %+v", stored)
	}
	if stored[0].NextRunAt == nil || !stored[0].NextRunAt.Equal(next) {
		t.Fatalf("next run at = %v, want %v — sync must not erase schedule state", stored[0].NextRunAt, next)
	}
}
