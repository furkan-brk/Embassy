package embassydb

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestNotificationReads(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:notifreads?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := NewNotificationReads(db)
	for _, idx := range []int64{3, 3, 9} {
		if err := r.MarkRead(ctx, "0xAB", idx); err != nil {
			t.Fatal(err)
		}
	}
	if through, read, err := r.ReadState(ctx, "0xab"); err != nil || through != 0 || len(read) != 2 || !read[3] || !read[9] {
		t.Fatalf("read state = %d %v %v", through, read, err)
	}
	if err := r.MarkAllRead(ctx, "0xab", 5); err != nil {
		t.Fatal(err)
	}
	// The cursor never moves back.
	if err := r.MarkAllRead(ctx, "0xab", 2); err != nil {
		t.Fatal(err)
	}
	if through, read, err := r.ReadState(ctx, "0xAB"); err != nil || through != 5 || len(read) != 1 || !read[9] {
		t.Fatalf("after read-all = %d %v %v", through, read, err)
	}
	if through, read, err := r.ReadState(ctx, "0xcd"); err != nil || through != 0 || len(read) != 0 {
		t.Fatalf("other wallet = %d %v %v", through, read, err)
	}

	// Cleared rows are kept apart from read ones.
	if err := r.Dismiss(ctx, "0xAB", 9); err != nil {
		t.Fatal(err)
	}
	if err := r.DismissAll(ctx, "0xab", 7); err != nil {
		t.Fatal(err)
	}
	if through, gone, err := r.DismissState(ctx, "0xab"); err != nil || through != 7 || len(gone) != 1 || !gone[9] {
		t.Fatalf("dismiss state = %d %v %v", through, gone, err)
	}
	if through, _, err := r.ReadState(ctx, "0xab"); err != nil || through != 5 {
		t.Fatalf("clearing moved the read cursor to %d (%v)", through, err)
	}
}

func TestAuditQueryEventTypes(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:auditevents?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	l := NewAuditLog(db)
	for _, ev := range []string{"A", "B", "C", "A"} {
		if _, err := l.Append(ctx, embassyports.AuditRecord{EventType: ev, Actor: "system"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := l.Query(ctx, embassyports.AuditFilter{EventTypes: []string{"A", "C"}, Descending: true})
	if err != nil || len(got) != 3 || got[0].Idx != 4 || got[1].EventType != "C" {
		t.Fatalf("query = %+v %v", got, err)
	}
}
