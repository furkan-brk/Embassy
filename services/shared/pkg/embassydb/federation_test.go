package embassydb

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

func TestJobs_CRUDAndOptimisticVersion(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		jobs := NewJobs(db)
		row := &models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: "0xpeer", State: models.EmbassyJobSubmitted}
		if err := jobs.Create(ctx, row); err != nil || row.ID == 0 || row.Version != 1 {
			t.Fatalf("create: %+v %v", row, err)
		}
		if err := jobs.Create(ctx, row); err == nil {
			t.Fatal("re-create accepted")
		}
		got, err := jobs.Get(ctx, row.ID, models.EmbassyJobOut)
		if err != nil || got.State != models.EmbassyJobSubmitted {
			t.Fatalf("get: %+v %v", got, err)
		}
		if _, err := jobs.Get(ctx, row.ID, models.EmbassyJobIn); !errors.Is(err, ErrNotFound) {
			t.Fatalf("wrong direction: %v", err)
		}
		// Two sequential updates on the same loaded row both work.
		if err := jobs.Update(ctx, got, map[string]any{"state": models.EmbassyJobAccepted}); err != nil {
			t.Fatal(err)
		}
		if err := jobs.Update(ctx, got, map[string]any{"tool": "wms/get_stock"}); err != nil {
			t.Fatal(err)
		}
		// A stale copy (version 1) is refused.
		if err := jobs.Update(ctx, row, map[string]any{"state": models.EmbassyJobRejected}); !errors.Is(err, ErrConflict) {
			t.Fatalf("stale update: %v", err)
		}
		fresh, _ := jobs.Get(ctx, row.ID, "")
		if fresh.State != models.EmbassyJobAccepted || fresh.Tool != "wms/get_stock" || fresh.Version != 3 {
			t.Fatalf("after updates: %+v", fresh)
		}
		if err := jobs.Update(ctx, fresh, map[string]any{"version": 9}); err == nil {
			t.Fatal("caller-supplied version accepted")
		}
		jid := "42"
		_ = jobs.Update(ctx, fresh, map[string]any{"job_id": &jid})
		if byID, err := jobs.ByChainID(ctx, models.EmbassyJobOut, "42"); err != nil || byID.ID != row.ID {
			t.Fatalf("by chain id: %v %v", byID, err)
		}
		list, err := jobs.List(ctx, JobFilter{Direction: models.EmbassyJobOut, Limit: 10})
		if err != nil || len(list) != 1 {
			t.Fatalf("list: %v %v", list, err)
		}
		// In(tx) rolls back with the transaction.
		_ = db.Transaction(func(tx *gorm.DB) error {
			_ = jobs.In(tx).Create(ctx, &models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: "0xp", State: "x"})
			return errors.New("abort")
		})
		if all, _ := jobs.List(ctx, JobFilter{}); len(all) != 1 {
			t.Fatalf("rolled-back insert visible: %d rows", len(all))
		}
	})
}

// F-STO-03 acceptance: two goroutines updating the same job — exactly one wins.
func TestJobs_ConcurrentUpdateOneWins(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		jobs := NewJobs(db)
		row := &models.EmbassyJob{Direction: models.EmbassyJobIn, Peer: "0xpeer", State: models.EmbassyJobSubmitted}
		if err := jobs.Create(ctx, row); err != nil {
			t.Fatal(err)
		}
		a, _ := jobs.Get(ctx, row.ID, "")
		b, _ := jobs.Get(ctx, row.ID, "")
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, r := range []*models.EmbassyJob{a, b} {
			wg.Add(1)
			go func(i int, r *models.EmbassyJob) {
				defer wg.Done()
				errs[i] = jobs.Update(ctx, r, map[string]any{"state": []string{models.EmbassyJobAccepted, models.EmbassyJobRejected}[i]})
			}(i, r)
		}
		wg.Wait()
		ok, conflicts := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case errors.Is(err, ErrConflict):
				conflicts++
			default:
				t.Fatal(err)
			}
		}
		if ok != 1 || conflicts != 1 {
			t.Fatalf("ok=%d conflicts=%d, want exactly one winner", ok, conflicts)
		}
	})
}

func TestLinks_SaveVersioned(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		links := NewLinks(db)
		l := &models.EmbassyLink{FromNode: "0xa", ToNode: "0xb", State: "none", Pending: "proposed"}
		if err := links.Save(ctx, l); err != nil || l.RowVersion != 1 {
			t.Fatalf("insert: %+v %v", l, err)
		}
		stale, _ := links.Get(ctx, "0xa", "0xb")
		l.State = "active"
		if err := links.Save(ctx, l); err != nil || l.RowVersion != 2 {
			t.Fatalf("update: %+v %v", l, err)
		}
		stale.Pending = "none"
		if err := links.Save(ctx, stale); !errors.Is(err, ErrConflict) || stale.RowVersion != 1 {
			t.Fatalf("stale save: %v rv=%d", err, stale.RowVersion)
		}
		got, _ := links.GetForUpdate(ctx, "0xa", "0xb")
		if got.State != "active" || got.Pending != "proposed" {
			t.Fatalf("stale write leaked: %+v", got)
		}
		inv, err := links.Involving(ctx, "0xb")
		if err != nil || len(inv) != 1 {
			t.Fatalf("involving: %v %v", inv, err)
		}
		if _, err := links.Get(ctx, "0xb", "0xa"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("reverse: %v", err)
		}
	})
}
