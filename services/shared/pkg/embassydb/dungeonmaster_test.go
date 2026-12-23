package embassydb

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestDungeonMasterStore(t *testing.T) { forEachDB(t, testDungeonMasterStore) }

func testDungeonMasterStore(t *testing.T, db *gorm.DB) {
	ctx := context.Background()
	g := NewDungeonMaster(db)
	const me, other = "0xAB", "0xcd"
	p, err := g.CreateProject(ctx, me, "Stock", "Weekly report")
	if err != nil {
		t.Fatal(err)
	}
	turn := []DungeonMasterMessage{{Role: "user", Content: "hi"}, {Role: "agent", Content: "hello"}}
	id, err := g.SaveTurn(ctx, me, DungeonMasterSession{Title: "T", Problem: "hi", ProjectID: &p.ID}, turn)
	if err != nil || id <= 0 || id >= 1<<53 {
		t.Fatalf("save = %d %v", id, err)
	}
	if _, err := g.SaveTurn(ctx, "0xab", DungeonMasterSession{ID: id, Suggestion: "{}"}, turn); err != nil {
		t.Fatal(err)
	}
	s, err := g.Session(ctx, "0xab", id)
	if err != nil || len(s.Messages) != 4 || s.Messages[3].Content != "hello" || s.Suggestion != "{}" || s.Title != "T" {
		t.Fatalf("session = %+v %v", s, err)
	}

	// Another wallet sees nothing and changes nothing.
	title, zero := "stolen", int64(0)
	for name, err := range map[string]error{
		"read":           func() error { _, err := g.Session(ctx, other, id); return err }(),
		"patch":          g.UpdateSession(ctx, other, id, DungeonMasterPatch{Title: &title}),
		"empty patch":    g.UpdateSession(ctx, other, id, DungeonMasterPatch{}),
		"delete":         g.DeleteSession(ctx, other, id),
		"append":         func() error { _, err := g.SaveTurn(ctx, other, DungeonMasterSession{ID: id}, turn); return err }(),
		"project":        g.UpdateProject(ctx, other, p.ID, title, ""),
		"delete project": g.DeleteProject(ctx, other, p.ID),
	} {
		if !errors.Is(err, ErrDungeonMasterNotFound) {
			t.Errorf("%s by another wallet = %v", name, err)
		}
	}
	foreign, _ := g.CreateProject(ctx, other, "Theirs", "")
	if err := g.UpdateSession(ctx, me, id, DungeonMasterPatch{ProjectID: &foreign.ID}); !errors.Is(err, ErrDungeonMasterNotFound) {
		t.Fatalf("moved into another wallet's project: %v", err)
	}
	if rows, _ := g.Sessions(ctx, other); len(rows) != 0 {
		t.Fatalf("other wallet lists %+v", rows)
	}

	pinned := true
	if err := g.UpdateSession(ctx, me, id, DungeonMasterPatch{Pinned: &pinned}); err != nil {
		t.Fatal(err)
	}
	if ps, err := g.Projects(ctx, me); err != nil || len(ps) != 1 || ps[0].SessionCount != 1 {
		t.Fatalf("projects = %+v %v", ps, err)
	}
	if err := g.DeleteProject(ctx, me, p.ID); err != nil {
		t.Fatal(err)
	}
	rows, err := g.Sessions(ctx, me)
	if err != nil || len(rows) != 1 || rows[0].ProjectID != nil || !rows[0].Pinned || rows[0].MessageCount != 4 {
		t.Fatalf("sessions = %+v %v", rows, err)
	}
	if err := g.UpdateSession(ctx, me, id, DungeonMasterPatch{ProjectID: &zero}); err != nil {
		t.Fatal(err)
	}

	// The message cap rejects the whole turn.
	big := make([]DungeonMasterMessage, DungeonMasterMaxMessages)
	for i := range big {
		big[i] = DungeonMasterMessage{Role: "user", Content: "x"}
	}
	if _, err := g.SaveTurn(ctx, me, DungeonMasterSession{ID: id}, big); !errors.Is(err, ErrDungeonMasterLimit) {
		t.Fatalf("cap = %v", err)
	}
	if err := g.DeleteSession(ctx, me, id); err != nil {
		t.Fatal(err)
	}
	if _, err := g.SaveTurn(ctx, me, DungeonMasterSession{ID: id}, turn); !errors.Is(err, ErrDungeonMasterNotFound) {
		t.Fatalf("deleted session came back: %v", err)
	}
	var left int64
	if err := db.Raw("SELECT COUNT(*) FROM embassy_gm_messages").Scan(&left).Error; err != nil || left != 0 {
		t.Fatalf("messages left = %d %v", left, err)
	}
}
