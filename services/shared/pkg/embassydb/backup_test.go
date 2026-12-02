package embassydb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/gorm"
)

// seedForBackup fills a migrated database with audit entries, an anchor, a
// chain task carrying bytes, a NULL and an int64 beyond 2^53, and a legacy
// row with a datetime.
func seedForBackup(t *testing.T, db *gorm.DB, entries int) {
	t.Helper()
	ctx := context.Background()
	l := NewAuditLog(db)
	for i := 0; i < entries; i++ {
		if _, err := l.Append(ctx, rec("RUN_STARTED", i)); err != nil {
			t.Fatal(err)
		}
	}
	idx, head, _ := l.Head(ctx)
	if err := l.RecordAnchor(ctx, AnchorRecord{Idx: idx, HeadHash: head, TxHash: "0xanchor", AnchoredAt: 1}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO embassy_chain_tasks (task_id, kind, ref_id, calldata, nonce, gas_limit, status, created_at)
		VALUES (?, ?, ?, ?, ?, NULL, ?, ?)`, "t-1", "anchorAuditHead", "ref-1", []byte{0x00, 0xff, 0x10, 0x80}, int64(9007199254740993), "pending", int64(1700000000123)).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO embassy_audits (at, actor, action, result) VALUES (?, ?, ?, ?)`,
		time.Date(2026, 11, 1, 10, 30, 0, 0, time.UTC), "0xabc", "link.approve", "ok").Error; err != nil {
		t.Fatal(err)
	}
}

func freshDB(t *testing.T, dialect string) *gorm.DB {
	t.Helper()
	db := testDBs(t)[dialect]
	if _, err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestBackupRestore_RoundTripAndGapReport(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		seedForBackup(t, db, 25)

		path := filepath.Join(t.TempDir(), "embassy.db.json")
		m, err := BackupFile(ctx, db, path)
		if err != nil {
			t.Fatal(err)
		}
		if m.AuditHeadIdx != 25 || m.LastAnchorIdx != 25 || m.Tables["embassy_audit_entries"] != 25 ||
			m.Tables["embassy_chain_tasks"] != 1 || m.SchemaVersion == 0 || m.TablesSHA256 == "" {
			t.Fatalf("manifest: %+v", m)
		}

		// The live node keeps writing after the backup: entries 26..30.
		l := NewAuditLog(db)
		for i := 25; i < 30; i++ {
			if _, err := l.Append(ctx, rec("RUN_FINISHED", i)); err != nil {
				t.Fatal(err)
			}
		}

		// Disaster: restore into a fresh database of the same dialect.
		target := freshDB(t, db.Dialector.Name())
		rep, err := RestoreFile(ctx, target, path, RestoreOptions{ExpectedHeadIdx: 30})
		if err != nil {
			t.Fatal(err)
		}
		if !rep.Verify.Valid || rep.Verify.CheckedCount != 25 || !rep.HeadMatches || rep.RestoredHeadIdx != 25 || rep.LastAnchorIdx != 25 {
			t.Fatalf("restored chain: %+v", rep)
		}
		if !rep.GapDetected || rep.MissingFromIdx != 26 || rep.MissingToIdx != 30 || rep.MissingCount != 5 {
			t.Fatalf("gap: %+v", rep)
		}
		for tbl, n := range m.Tables {
			if rep.Restored[tbl] != n {
				t.Errorf("%s restored %d of %d", tbl, rep.Restored[tbl], n)
			}
		}

		// Values survived: bytes, NULL, an int64 > 2^53, the datetime.
		var task struct {
			Calldata []byte
			Nonce    int64
			GasLimit *int64
		}
		if err := target.Raw(`SELECT calldata, nonce, gas_limit FROM embassy_chain_tasks WHERE task_id = 't-1'`).Scan(&task).Error; err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(task.Calldata, []byte{0x00, 0xff, 0x10, 0x80}) || task.Nonce != 9007199254740993 || task.GasLimit != nil {
			t.Fatalf("chain task: %+v", task)
		}
		var legacy struct {
			At     time.Time
			Action string
		}
		if err := target.Raw(`SELECT at, action FROM embassy_audits`).Scan(&legacy).Error; err != nil {
			t.Fatal(err)
		}
		if !legacy.At.Equal(time.Date(2026, 11, 1, 10, 30, 0, 0, time.UTC)) || legacy.Action != "link.approve" {
			t.Fatalf("legacy row: %+v", legacy)
		}

		// The restored chain keeps growing from its head.
		e, err := NewAuditLog(target).Append(ctx, rec("NODE_UPDATED", 99))
		if err != nil || e.Idx != 26 {
			t.Fatalf("append after restore: %+v %v", e, err)
		}

		// Without an expected head nothing can be counted, but it is said.
		other := freshDB(t, db.Dialector.Name())
		rep2, err := RestoreFile(ctx, other, path, RestoreOptions{})
		if err != nil || rep2.GapDetected || rep2.MissingCount != 0 || len(rep2.Notes) == 0 {
			t.Fatalf("no expected head: %+v %v", rep2, err)
		}
	})
}

func TestBackupRestore_Refusals(t *testing.T) {
	db := freshDB(t, "sqlite")
	ctx := context.Background()
	seedForBackup(t, db, 3)
	var buf bytes.Buffer
	if _, err := Backup(ctx, db, &buf); err != nil {
		t.Fatal(err)
	}
	dump := buf.Bytes()

	// Not empty: the source itself.
	if _, err := Restore(ctx, db, bytes.NewReader(dump), RestoreOptions{}); !errors.Is(err, ErrRestoreNotEmpty) {
		t.Fatalf("non-empty target: %v", err)
	}
	// Edited dump.
	edited := bytes.Replace(dump, []byte(`RUN_STARTED`), []byte(`RUN_STARTEX`), 1)
	if _, err := Restore(ctx, freshDB(t, "sqlite"), bytes.NewReader(edited), RestoreOptions{}); !errors.Is(err, ErrBackupCorrupt) {
		t.Fatalf("edited dump: %v", err)
	}
	if _, err := Restore(ctx, freshDB(t, "sqlite"), bytes.NewReader([]byte("{not json")), RestoreOptions{}); !errors.Is(err, ErrBackupCorrupt) {
		t.Fatalf("garbage: %v", err)
	}
	// Schema version mismatch.
	target := freshDB(t, "sqlite")
	if err := target.Exec(fmt.Sprintf("INSERT INTO %s (version, name, checksum, applied_at) VALUES (9999, 'future', 'x', 0)", MigrationsTable)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(ctx, target, bytes.NewReader(dump), RestoreOptions{}); !errors.Is(err, ErrBackupSchema) {
		t.Fatalf("schema: %v", err)
	}
	// A failed restore leaves the target empty.
	var n int64
	target.Table("embassy_audit_entries").Count(&n)
	if n != 0 {
		t.Fatalf("partial restore left %d rows", n)
	}
}

// Two dumps of the same data are identical (stable row order), so a
// backup's hash can be compared over time.
func TestBackup_Deterministic(t *testing.T) {
	db := freshDB(t, "sqlite")
	seedForBackup(t, db, 4)
	var a, b bytes.Buffer
	ma, err := Backup(context.Background(), db, &a)
	if err != nil {
		t.Fatal(err)
	}
	mb, _ := Backup(context.Background(), db, &b)
	if ma.TablesSHA256 != mb.TablesSHA256 {
		t.Fatal("same data, different dump hash")
	}
}
