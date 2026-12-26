package outbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// realPostgres opens the database named by POSTGRES_INTEGRATION_DSN inside a
// throwaway schema, so the run cannot touch existing tables. sqlite has no row
// locks, so the FOR UPDATE SKIP LOCKED path only gets exercised here.
func realPostgres(t *testing.T) *gorm.DB {
	t.Helper()
	if os.Getenv("POSTGRES_INTEGRATION") != "1" {
		t.Skip("set POSTGRES_INTEGRATION=1 and POSTGRES_INTEGRATION_DSN to run real Postgres integration tests")
	}
	dsn := os.Getenv("POSTGRES_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_DSN is empty")
	}
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skipf("Postgres unavailable: %v", err)
	}
	schema := fmt.Sprintf("outbox_it_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if sqlDB, err := admin.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	db, err := gorm.Open(postgres.Open(dsn+" search_path="+schema), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open schema-scoped connection: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(16)
	}
	if err := db.AutoMigrate(&models.User{}, &models.OutboxEvent{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestPostgres_EmitRollsBackWithTheRecord(t *testing.T) {
	db := realPostgres(t)
	boom := errors.New("later step failed")

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.User{WalletAddress: "0xabc"}).Error; err != nil {
			return err
		}
		if err := Emit(tx, "agent.created", "1", map[string]int{"agent_id": 1}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("transaction err = %v", err)
	}
	var users, events int64
	db.Model(&models.User{}).Count(&users)
	db.Model(&models.OutboxEvent{}).Count(&events)
	if users != 0 || events != 0 {
		t.Fatalf("after rollback users=%d events=%d, want 0/0", users, events)
	}

	// An uncommitted event is invisible to a relay running alongside.
	rec := newRecorder()
	r := NewRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{})
	tx := db.Begin()
	if err := Emit(tx, "agent.created", "2", nil); err != nil {
		t.Fatalf("emit: %v", err)
	}
	if n, err := r.Sweep(context.Background()); err != nil || n != 0 {
		t.Fatalf("sweep saw %d uncommitted events (err %v), want 0", n, err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatalf("commit: %v", err)
	}
	if n, err := r.Sweep(context.Background()); err != nil || n != 1 {
		t.Fatalf("sweep after commit claimed %d (err %v), want 1", n, err)
	}
}

func TestPostgres_ClaimUsesSkipLocked(t *testing.T) {
	db := realPostgres(t)

	var sql string
	db.Callback().Query().After("gorm:query").Register("outbox_it:capture", func(d *gorm.DB) {
		if strings.Contains(d.Statement.SQL.String(), "outbox_events") {
			sql = d.Statement.SQL.String()
		}
	})
	t.Cleanup(func() { _ = db.Callback().Query().Remove("outbox_it:capture") })

	r := NewRelay(db, map[string]Handler{"agent.created": newRecorder().handle}, Options{})
	if _, err := r.Sweep(context.Background()); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if !strings.Contains(sql, "FOR UPDATE SKIP LOCKED") {
		t.Fatalf("claim query = %q, want FOR UPDATE SKIP LOCKED", sql)
	}
}

// Relays on separate connections, racing for real under row locks, must hand
// every event out exactly once.
func TestPostgres_ConcurrentRelaysDeliverEachEventOnce(t *testing.T) {
	db := realPostgres(t)
	rec := newRecorder()
	rec.fail = func(Event) error {
		time.Sleep(2 * time.Millisecond) // widen the window for overlapping claims
		return nil
	}
	handlers := map[string]Handler{"agent.created": rec.handle}

	const events = 200
	ids := make([]uint, 0, events)
	for i := 0; i < events; i++ {
		ids = append(ids, emit(t, db, "agent.created", strconv.Itoa(i)))
	}

	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		r := NewRelay(db, handlers, Options{BatchSize: 10})
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if _, err := r.Sweep(context.Background()); err != nil {
					t.Errorf("sweep: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()

	for _, id := range ids {
		if got := rec.count(id); got != 1 {
			t.Fatalf("event %d handled %d times, want exactly 1", id, got)
		}
	}
	var undelivered int64
	db.Model(&models.OutboxEvent{}).Where("state <> ?", models.OutboxStateDelivered).Count(&undelivered)
	if undelivered != 0 {
		t.Fatalf("%d events left undelivered", undelivered)
	}
}

func TestPostgres_RetryWaitsForBackoff(t *testing.T) {
	db := realPostgres(t)
	c := newClock()
	rec := newRecorder()
	rec.fail = func(ev Event) error {
		if ev.Attempt == 1 {
			return errors.New("temporal unavailable")
		}
		return nil
	}
	r := newTestRelay(db, map[string]Handler{"agent.created": rec.handle}, Options{}, c)

	id := emit(t, db, "agent.created", "1")
	sweep(t, r)
	if n := sweep(t, r); n != 0 {
		t.Fatalf("retry claimed before its backoff (%d)", n)
	}
	c.advance(time.Minute)
	sweep(t, r)
	if ev := load(t, db, id); ev.State != models.OutboxStateDelivered || ev.Attempts != 2 {
		t.Fatalf("state %q attempts %d, want delivered on attempt 2", ev.State, ev.Attempts)
	}
}
