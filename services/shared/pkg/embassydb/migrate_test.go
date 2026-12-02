package embassydb

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/testutil"
	"gorm.io/gorm"
)

// The 20 tables of plan §4 plus embassy_audit_anchors (ADR-K07).
var wantTables = []string{
	"embassy_node_identity_keys", "embassy_officers_and_roles", "embassy_auth_nonces",
	"embassy_mcp_tools",
	"embassy_peer_links", "embassy_peer_nonces", "embassy_tool_links", "embassy_remote_jobs",
	"embassy_report_templates", "embassy_report_agreements",
	"embassy_agent_assignments", "embassy_agent_runs", "embassy_reports", "embassy_approvals",
	"embassy_outbox_envelopes", "embassy_inbound_reports",
	"embassy_chain_tasks", "embassy_chain_events", "embassy_chain_checkpoint",
	"embassy_audit_entries",
	"embassy_audit_anchors",
}

// 0002: finalized chain read model (F-CHN-04).
var chainProjectionTables = []string{
	"embassy_chain_node_owners", "embassy_chain_officers", "embassy_chain_agreements", "embassy_chain_anchors",
	// 0003: legacy federation tables adopted from AutoMigrate.
	"embassy_jobs", "embassy_links", "embassy_audits", "embassy_node_keys",
	// 0007: finalized cancellation requests.
	"embassy_chain_cancel_requests",
	// 0008: node directory.
	"embassy_chain_nodes",
}

func TestMigrateCreatesSchemaOnce(t *testing.T) {
	for name, db := range testDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			applied, err := Migrate(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			all, _ := Migrations()
			if len(applied) != len(all) || applied[0] != 1 || applied[len(applied)-1] != all[len(all)-1].Version {
				t.Fatalf("applied = %v", applied)
			}
			for _, tbl := range append(wantTables, chainProjectionTables...) {
				if !db.Migrator().HasTable(tbl) {
					t.Errorf("missing table %s", tbl)
				}
			}
			if len(wantTables) != 21 {
				t.Fatalf("expected 20+1 tables, list has %d", len(wantTables))
			}
			again, err := Migrate(ctx, db)
			if err != nil || len(again) != 0 {
				t.Fatalf("second run: applied=%v err=%v", again, err)
			}
			st, err := CurrentStatus(ctx, db)
			if last := all[len(all)-1].Version; err != nil || st.Current != last || st.Latest != last || len(st.Pending) != 0 {
				t.Fatalf("status = %+v, %v", st, err)
			}
		})
	}
}

func TestMigrateRefusesNewerDatabase(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		if err := db.Exec(`INSERT INTO ` + MigrationsTable + ` (version, name, checksum, applied_at) VALUES (99, 'future', 'x', 0)`).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := Migrate(context.Background(), db); !errors.Is(err, embassyports.ErrSchemaTooNew) {
			t.Fatalf("err = %v, want ErrSchemaTooNew", err)
		}
		if _, err := CurrentStatus(context.Background(), db); !errors.Is(err, embassyports.ErrSchemaTooNew) {
			t.Fatalf("status err = %v", err)
		}
	})
}

func TestMigrateRefusesEditedMigration(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		db.Exec(`UPDATE ` + MigrationsTable + ` SET checksum = 'edited' WHERE version = 1`)
		if _, err := Migrate(context.Background(), db); !errors.Is(err, ErrChecksumMismatch) {
			t.Fatalf("err = %v, want ErrChecksumMismatch", err)
		}
	})
}

// A failing migration leaves neither its tables nor its version row behind.
func TestFailedMigrationRollsBack(t *testing.T) {
	fsys := fstest.MapFS{
		"migrations/0001_ok.sql":     {Data: []byte("CREATE TABLE t_ok (id INTEGER PRIMARY KEY);\n")},
		"migrations/0002_broken.sql": {Data: []byte("CREATE TABLE t_half (id INTEGER PRIMARY KEY);\nCREATE TABLE t_ok (id INTEGER);\n")},
	}
	for name, db := range testDBs(t) {
		t.Run(name, func(t *testing.T) {
			applied, err := migrate(context.Background(), db, fsys)
			if err == nil || !strings.Contains(err.Error(), "0002_broken") {
				t.Fatalf("err = %v", err)
			}
			if len(applied) != 1 {
				t.Fatalf("applied = %v", applied)
			}
			if db.Migrator().HasTable("t_half") {
				t.Fatal("partial migration was not rolled back")
			}
			var n int64
			db.Raw(`SELECT COUNT(*) FROM ` + MigrationsTable).Scan(&n)
			if n != 1 {
				t.Fatalf("recorded %d versions, want 1", n)
			}
		})
	}
}

func TestMigrationFilesValidated(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"gap":      {"migrations/0001_a.sql": {Data: []byte("SELECT 1;\n")}, "migrations/0003_c.sql": {Data: []byte("SELECT 1;\n")}},
		"bad name": {"migrations/1_a.sql": {Data: []byte("SELECT 1;\n")}},
	}
	for name, fsys := range cases {
		if _, err := loadMigrations(fsys); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

// Two replicas starting together must not apply a migration twice
// (Postgres advisory lock; sqlite has a single connection anyway).
func TestConcurrentMigrate(t *testing.T) {
	for name, db := range testDBs(t) {
		if name != "postgres" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			var wg sync.WaitGroup
			errs := make([]error, 4)
			for i := range errs {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					_, errs[i] = Migrate(context.Background(), db)
				}(i)
			}
			wg.Wait()
			for _, err := range errs {
				if err != nil {
					t.Fatal(err)
				}
			}
			migs, err := Migrations()
			if err != nil {
				t.Fatal(err)
			}
			var n int64
			db.Raw(`SELECT COUNT(*) FROM ` + MigrationsTable).Scan(&n)
			if n != int64(len(migs)) {
				t.Fatalf("versions recorded = %d, want %d", n, len(migs))
			}
		})
	}
}

func TestStatementsSplitting(t *testing.T) {
	migs, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := Statements(migs[0].SQL, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	lite, err := Statements(migs[0].SQL, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	// 21 tables + 6 indexes, then 4 postgres statements (function + 3
	// triggers) vs 4 sqlite triggers.
	if len(pg) != 31 || len(lite) != 31 {
		t.Fatalf("statements: postgres=%d sqlite=%d", len(pg), len(lite))
	}
	for _, s := range pg {
		if strings.Contains(s, "{{") || strings.Contains(s, "RAISE(ABORT") {
			t.Fatalf("postgres statement leaked a placeholder or sqlite section: %q", s)
		}
	}
	for _, s := range lite {
		if strings.Contains(s, "plpgsql") || strings.Contains(s, "JSONB") {
			t.Fatalf("sqlite statement leaked postgres syntax: %q", s)
		}
	}

	for name, src := range map[string]string{
		"unterminated section": "-- @postgres\nSELECT 1;\n",
		"dangling @end":        "-- @end\n",
		"no semicolon":         "SELECT 1\n",
		"open dollar":          "CREATE FUNCTION f() RETURNS int AS $$\nSELECT 1;\n",
	} {
		if _, err := Statements(src, "postgres"); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := Statements("SELECT 1;", "mysql"); err == nil {
		t.Error("unknown dialect accepted")
	}
}

func TestAuditTablesAreAppendOnly(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ins := `INSERT INTO embassy_audit_entries (idx, ts, event_type, actor, payload_refs, payload_hash, prev_hash, entry_hash)
		        VALUES (1, 1, 'node.init', 'system', '{}', 'aa', '00', 'bb')`
		if err := db.Exec(ins).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(`INSERT INTO embassy_audit_anchors (idx, head_hash, tx_hash, anchored_at) VALUES (1, 'bb', '0x1', 2)`).Error; err != nil {
			t.Fatal(err)
		}
		for _, stmt := range []string{
			`UPDATE embassy_audit_entries SET actor = 'x' WHERE idx = 1`,
			`DELETE FROM embassy_audit_entries WHERE idx = 1`,
			`UPDATE embassy_audit_anchors SET tx_hash = '0x2' WHERE idx = 1`,
			`DELETE FROM embassy_audit_anchors WHERE idx = 1`,
		} {
			err := db.Exec(stmt).Error
			if err == nil || !strings.Contains(err.Error(), "append-only") {
				t.Errorf("%s: err = %v, want append-only rejection", stmt, err)
			}
		}
		if db.Dialector.Name() == "postgres" {
			if err := db.Exec(`TRUNCATE embassy_audit_entries CASCADE`).Error; err == nil || !strings.Contains(err.Error(), "append-only") {
				t.Errorf("TRUNCATE: err = %v", err)
			}
		}
	})
}

func TestConstraints(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		bad := map[string]string{
			"role check":        `INSERT INTO embassy_officers_and_roles (wallet_addr, role, created_at) VALUES ('0xa', 'root', 1)`,
			"envelope status":   `INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at) VALUES (1, 1, 1); INSERT INTO embassy_outbox_envelopes (envelope_id, report_id, idempotency_key, blob_path, next_attempt_at, status, expires_at) VALUES ('e', 'missing', 'k', 'p', 1, 'pending', 1)`,
			"agreement no peer": `INSERT INTO embassy_report_agreements (agreement_id, local_role, counterparty_wallet, requester_wallet, provider_wallet, template_hash, terms, terms_hash, valid_from, valid_until, max_runs, status) VALUES ('a', 'provider', '0xnone', '0x1', '0x2', 'nohash', '{}', 'h', 1, 2, 1, 'proposed')`,
		}
		for name, stmt := range bad {
			// The multi-statement case only needs its last statement to fail.
			parts := strings.Split(stmt, "; ")
			var err error
			for _, p := range parts {
				err = db.Exec(p).Error
			}
			if err == nil {
				t.Errorf("%s: accepted", name)
			}
		}
	})
}

// The embassy_* schema must coexist with every platform table (the whole
// production AutoMigrate list, embassyjobs' AutoMigrate'd tables included).
func TestNoCollisionWithPlatformTables(t *testing.T) {
	db := testutil.NewTestDB(t)
	if _, err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate on top of platform schema: %v", err)
	}
}
