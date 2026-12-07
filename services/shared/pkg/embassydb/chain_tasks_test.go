package embassydb

import (
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

func TestChainTaskStore_RetryMovesTaskToBackOfQueue(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := t.Context()
		store := NewChainTaskStore(db)
		now := time.UnixMilli(1000)
		store.Now = func() time.Time { return now }
		first := embassyports.ChainTask{TaskID: "first", Kind: "write", RefID: "ref-1"}
		created, inserted, err := store.CreateOrGet(ctx, first, []byte("old payload"))
		if err != nil || !inserted || created.Status != "queued" || created.Version != 1 || created.CreatedAt != 1000 {
			t.Fatalf("initial task: %+v, inserted=%v, err=%v", created, inserted, err)
		}
		if _, inserted, err := store.CreateOrGet(ctx, first, []byte("ignored duplicate")); err != nil || inserted {
			t.Fatalf("duplicate inserted=%v, err=%v", inserted, err)
		}
		now = now.Add(time.Second)
		if _, inserted, err := store.CreateOrGet(ctx, embassyports.ChainTask{TaskID: "second", Kind: "write", RefID: "ref-2"}, nil); err != nil || !inserted {
			t.Fatalf("second task inserted=%v, err=%v", inserted, err)
		}
		attempts := 1
		txHash := "0x123"
		if _, err := store.Transition(ctx, first.TaskID, 1, ChainTaskUpdate{Status: "failed", Attempts: &attempts, TxHash: &txHash}); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Transition(ctx, first.TaskID, 1, ChainTaskUpdate{Status: "sent"}); !errors.Is(err, embassyports.ErrConflict) {
			t.Fatalf("stale worker transition: %v", err)
		}
		now = now.Add(time.Second)
		retry, inserted, err := store.CreateOrGet(ctx, first, []byte("new payload"))
		if err != nil || !inserted || retry.Status != "queued" || retry.Version != 3 || retry.TxHash != "" || retry.Attempts != 1 || retry.CreatedAt != 3000 {
			t.Fatalf("retried task: %+v, inserted=%v, err=%v", retry, inserted, err)
		}
		stored, payload, err := store.GetTaskPayload(ctx, first.TaskID)
		if err != nil || stored != retry || string(payload) != "new payload" {
			t.Fatalf("persisted retry: %+v, payload=%q, err=%v", stored, payload, err)
		}
		tasks, err := store.ListPending(ctx, 2)
		if err != nil || len(tasks) != 2 || tasks[0].TaskID != "second" || tasks[1].TaskID != "first" {
			t.Fatalf("pending tasks out of order: %+v, %v", tasks, err)
		}
	})
}
