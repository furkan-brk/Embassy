package embassy

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func newStore(t *testing.T, dir string) *FileStore {
	t.Helper()
	s, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return s
}

func sampleReport(uid string) Report {
	return Report{
		UID:           uid,
		AssignmentID:  7,
		AgentID:       42,
		PromptVersion: 3,
		Status:        StatusSuccess,
		State:         StateReportPendingApproval,
		Summary:       "ran three tools",
		OutputJSON:    `{"ok":true}`,
		ToolCalls: []ToolCall{
			{Name: "list_orders", ArgsSHA256: "aa", ArgsBytes: 11, ResultSHA256: "bb", ResultBytes: 2, IsError: false},
			{Name: "boom", ArgsSHA256: "cc", ArgsBytes: 2, ResultSHA256: "dd", ResultBytes: 8, IsError: true},
		},
		Provider:   "openai-compat",
		Model:      "qwen2.5:14b",
		StartedAt:  time.Date(2026, 8, 14, 10, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 8, 14, 10, 0, 30, 0, time.UTC),
	}
}

func TestSaveAndLoadReportRoundTrip(t *testing.T) {
	s := newStore(t, t.TempDir())
	want := sampleReport(NewUID())
	if err := s.SaveReport(want); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}

	got, ok, err := s.LoadReport(want.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport: ok=%v err=%v", ok, err)
	}
	if got.SchemaVersion != ReportSchemaVersion {
		t.Errorf("schema version = %d, want %d", got.SchemaVersion, ReportSchemaVersion)
	}
	if got.Summary != want.Summary || got.State != want.State || got.Status != want.Status {
		t.Errorf("scalar fields lost: %+v", got)
	}
	if len(got.ToolCalls) != 2 || got.ToolCalls[1].Name != "boom" || !got.ToolCalls[1].IsError {
		t.Errorf("tool calls lost: %+v", got.ToolCalls)
	}
	if !got.StartedAt.Equal(want.StartedAt) || !got.FinishedAt.Equal(want.FinishedAt) {
		t.Errorf("timestamps lost: %v / %v", got.StartedAt, got.FinishedAt)
	}
	if got.ApprovedAt != nil || got.DeliveredAt != nil {
		t.Errorf("nil pointers should stay nil: %+v", got)
	}
}

func TestLoadReportMissing(t *testing.T) {
	s := newStore(t, t.TempDir())
	if _, ok, err := s.LoadReport(NewUID()); ok || err != nil {
		t.Fatalf("missing report: ok=%v err=%v", ok, err)
	}
}

func TestSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	uid := NewUID()

	first := newStore(t, dir)
	if err := first.SaveAssignments([]Assignment{{
		ID: 1, AgentID: 9, AgentTitle: "Nightly auditor", Prompt: "audit", PromptVersion: 2,
		MaxTurns: 5, Enabled: true, UpdatedAt: time.Now().UTC().Truncate(time.Second),
	}}); err != nil {
		t.Fatalf("SaveAssignments: %v", err)
	}
	if err := first.SaveReport(sampleReport(uid)); err != nil {
		t.Fatalf("SaveReport: %v", err)
	}

	// A second process opening the same directory sees everything.
	second := newStore(t, dir)
	as, err := second.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments: %v", err)
	}
	if len(as) != 1 || as[0].AgentTitle != "Nightly auditor" || as[0].PromptVersion != 2 {
		t.Fatalf("assignments not restored: %+v", as)
	}
	r, ok, err := second.LoadReport(uid)
	if err != nil || !ok || r.Summary != "ran three tools" {
		t.Fatalf("report not restored: ok=%v err=%v r=%+v", ok, err, r)
	}
}

func TestLoadAssignmentsBeforeFirstSync(t *testing.T) {
	s := newStore(t, t.TempDir())
	as, err := s.LoadAssignments()
	if err != nil {
		t.Fatalf("LoadAssignments on fresh store: %v", err)
	}
	if len(as) != 0 {
		t.Fatalf("expected empty snapshot, got %+v", as)
	}
}

func TestSaveAssignmentsReplacesSnapshot(t *testing.T) {
	s := newStore(t, t.TempDir())
	if err := s.SaveAssignments([]Assignment{{ID: 1}, {ID: 2}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveAssignments([]Assignment{{ID: 3}}); err != nil {
		t.Fatal(err)
	}
	as, err := s.LoadAssignments()
	if err != nil {
		t.Fatal(err)
	}
	if len(as) != 1 || as[0].ID != 3 {
		t.Fatalf("snapshot not replaced: %+v", as)
	}
}

func TestListReportsFiltersAndOrders(t *testing.T) {
	s := newStore(t, t.TempDir())
	base := time.Date(2026, 8, 14, 12, 0, 0, 0, time.UTC)
	states := []ReportState{StateReportPendingApproval, StateReportApproved, StateReportPendingApproval, StateReportDead}
	for i, st := range states {
		r := sampleReport(NewUID())
		r.State = st
		// Written newest-first so ordering cannot come from write order.
		r.StartedAt = base.Add(time.Duration(-i) * time.Minute)
		if err := s.SaveReport(r); err != nil {
			t.Fatal(err)
		}
	}

	all, err := s.ListReports(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("expected 4 reports, got %d", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i].StartedAt.Before(all[i-1].StartedAt) {
			t.Fatalf("not ordered oldest first: %v", all)
		}
	}

	pending, err := s.ListReports(func(r Report) bool { return r.State == StateReportPendingApproval })
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 {
		t.Fatalf("expected 2 pending, got %d", len(pending))
	}
}

func TestListReportsOnFreshStore(t *testing.T) {
	s := newStore(t, t.TempDir())
	rs, err := s.ListReports(nil)
	if err != nil {
		t.Fatalf("ListReports: %v", err)
	}
	if len(rs) != 0 {
		t.Fatalf("expected none, got %d", len(rs))
	}
}

func TestUpdateReportMutatesAndPersists(t *testing.T) {
	s := newStore(t, t.TempDir())
	r := sampleReport(NewUID())
	if err := s.SaveReport(r); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 8, 14, 11, 0, 0, 0, time.UTC)
	err := s.UpdateReport(r.UID, func(cur *Report) error {
		if cur.State != StateReportPendingApproval {
			t.Fatalf("mutate saw unexpected state %q", cur.State)
		}
		cur.State = StateReportApproved
		cur.ApprovedBy = "operator@site"
		cur.ApprovedAt = &now
		return nil
	})
	if err != nil {
		t.Fatalf("UpdateReport: %v", err)
	}

	got, ok, err := s.LoadReport(r.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport: ok=%v err=%v", ok, err)
	}
	if got.State != StateReportApproved || got.ApprovedBy != "operator@site" {
		t.Fatalf("mutation not persisted: %+v", got)
	}
	if got.ApprovedAt == nil || !got.ApprovedAt.Equal(now) {
		t.Fatalf("approved_at not persisted: %v", got.ApprovedAt)
	}
	if got.Summary != r.Summary {
		t.Errorf("untouched field changed: %q", got.Summary)
	}
}

func TestUpdateReportMutateErrorAborts(t *testing.T) {
	s := newStore(t, t.TempDir())
	r := sampleReport(NewUID())
	if err := s.SaveReport(r); err != nil {
		t.Fatal(err)
	}

	wantErr := os.ErrPermission
	err := s.UpdateReport(r.UID, func(cur *Report) error {
		cur.State = StateReportDelivered
		return wantErr
	})
	if err != wantErr {
		t.Fatalf("expected mutate error to propagate, got %v", err)
	}
	got, _, _ := s.LoadReport(r.UID)
	if got.State != StateReportPendingApproval {
		t.Fatalf("aborted mutation was written: %q", got.State)
	}
}

func TestUpdateReportMissing(t *testing.T) {
	s := newStore(t, t.TempDir())
	err := s.UpdateReport(NewUID(), func(*Report) error { return nil })
	if err != ErrReportNotFound {
		t.Fatalf("expected ErrReportNotFound, got %v", err)
	}
}

func TestRejectsTraversalUID(t *testing.T) {
	s := newStore(t, t.TempDir())
	for _, uid := range []string{"", "../escape", "a/b", `a\b`, "with space", strings.Repeat("x", 200)} {
		if err := s.SaveReport(Report{UID: uid}); err != ErrInvalidUID {
			t.Errorf("SaveReport(%q): expected ErrInvalidUID, got %v", uid, err)
		}
		if _, _, err := s.LoadReport(uid); err != ErrInvalidUID {
			t.Errorf("LoadReport(%q): expected ErrInvalidUID, got %v", uid, err)
		}
		if err := s.UpdateReport(uid, func(*Report) error { return nil }); err != ErrInvalidUID {
			t.Errorf("UpdateReport(%q): expected ErrInvalidUID, got %v", uid, err)
		}
	}
}

func TestNoTempFilesLeftBehind(t *testing.T) {
	dir := t.TempDir()
	s := newStore(t, dir)
	uid := NewUID()
	if err := s.SaveReport(sampleReport(uid)); err != nil {
		t.Fatal(err)
	}
	// Overwrite repeatedly: each write renames a fresh temp file into place.
	for i := 0; i < 5; i++ {
		if err := s.UpdateReport(uid, func(r *Report) error { r.Attempts++; return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveAssignments([]Assignment{{ID: 1}}); err != nil {
		t.Fatal(err)
	}

	for _, d := range []string{dir, filepath.Join(dir, "reports")} {
		entries, err := os.ReadDir(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".tmp-") {
				t.Errorf("temp file left behind in %s: %s", d, e.Name())
			}
		}
	}
	reports, err := os.ReadDir(filepath.Join(dir, "reports"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 {
		t.Fatalf("expected exactly one report file, got %d", len(reports))
	}
	got, _, _ := s.LoadReport(uid)
	if got.Attempts != 5 {
		t.Fatalf("attempts = %d, want 5", got.Attempts)
	}
}

func TestStateDirPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits are not meaningful on Windows")
	}
	dir := filepath.Join(t.TempDir(), "state")
	s := newStore(t, dir)
	uid := NewUID()
	if err := s.SaveReport(sampleReport(uid)); err != nil {
		t.Fatal(err)
	}

	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if di.Mode().Perm() != dirPerm {
		t.Errorf("state dir mode = %o, want %o", di.Mode().Perm(), dirPerm)
	}
	fi, err := os.Stat(filepath.Join(dir, "reports", uid+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != filePerm {
		t.Errorf("report file mode = %o, want %o", fi.Mode().Perm(), filePerm)
	}
}

func TestConcurrentWritesAndReads(t *testing.T) {
	s := newStore(t, t.TempDir())

	const writers = 8
	const bumps = 25

	shared := sampleReport(NewUID())
	if err := s.SaveReport(shared); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, writers*3)

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < bumps; j++ {
				if err := s.UpdateReport(shared.UID, func(r *Report) error {
					r.Attempts++
					return nil
				}); err != nil {
					errCh <- err
					return
				}
			}
		}()
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			r := sampleReport(NewUID())
			r.AssignmentID = uint(n)
			if err := s.SaveReport(r); err != nil {
				errCh <- err
			}
		}(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < bumps; j++ {
				if _, err := s.ListReports(nil); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent access failed: %v", err)
	}

	got, ok, err := s.LoadReport(shared.UID)
	if err != nil || !ok {
		t.Fatalf("LoadReport: ok=%v err=%v", ok, err)
	}
	if got.Attempts != writers*bumps {
		t.Fatalf("lost updates: attempts = %d, want %d", got.Attempts, writers*bumps)
	}
	all, err := s.ListReports(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != writers+1 {
		t.Fatalf("expected %d reports, got %d", writers+1, len(all))
	}
}

func TestNewFileStoreRejectsEmptyDir(t *testing.T) {
	if _, err := NewFileStore("  "); err == nil {
		t.Fatal("expected an error for an empty state dir")
	}
}
