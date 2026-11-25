package embassydb

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// legacyModels are the tables 0003 adopts from GORM AutoMigrate.
var legacyModels = []any{&models.EmbassyJob{}, &models.EmbassyJobEvent{}, &models.EmbassyNodeKey{}, &models.EmbassyLinkScope{},
	&models.EmbassyBlob{}, &models.EmbassyLink{}, &models.EmbassyScopeList{}, &models.EmbassyToolPolicy{},
	&models.EmbassyAudit{}, &models.EmbassyBlobSigUsed{}, &models.EmbassyRateBucket{}, &models.EmbassyNodeOp{}}

// ddlRecorder captures every SQL statement GORM executes.
type ddlRecorder struct {
	logger.Interface
	mu  sync.Mutex
	ddl []string
}

func (r *ddlRecorder) LogMode(logger.LogLevel) logger.Interface { return r }
func (r *ddlRecorder) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	sql, _ := fc()
	up := strings.ToUpper(strings.TrimSpace(sql))
	for _, p := range []string{"CREATE ", "ALTER ", "DROP "} {
		if strings.HasPrefix(up, p) {
			r.mu.Lock()
			r.ddl = append(r.ddl, sql)
			r.mu.Unlock()
		}
	}
}

// The baseline is GORM's own DDL: after Migrate, AutoMigrate of every legacy
// model is a no-op on both dialects. A model change without a new migration
// fails here.
func TestBaselineMatchesGORM(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		for _, m := range legacyModels {
			if !db.Migrator().HasTable(m) {
				t.Fatalf("baseline did not create %T", m)
			}
		}
		rec := &ddlRecorder{Interface: logger.Discard}
		if err := db.Session(&gorm.Session{Logger: rec}).AutoMigrate(legacyModels...); err != nil {
			t.Fatal(err)
		}
		if len(rec.ddl) > 0 {
			t.Fatalf("AutoMigrate wanted to change the baseline schema:\n%s", strings.Join(rec.ddl, "\n"))
		}
	})
	// The recorder does see DDL: on an empty database AutoMigrate creates tables.
	for name, db := range testDBs(t) {
		rec := &ddlRecorder{Interface: logger.Discard}
		if err := db.Session(&gorm.Session{Logger: rec}).AutoMigrate(&models.EmbassyNodeOp{}); err != nil {
			t.Fatal(err)
		}
		if len(rec.ddl) == 0 {
			t.Fatalf("%s: recorder captured no DDL — the no-op check above would be vacuous", name)
		}
	}
}

// A database that already had the tables (every node deployed before 0003)
// adopts them: 0003 runs without error and keeps the rows.
func TestBaselineAdoptsExistingTables(t *testing.T) {
	for name, db := range testDBs(t) {
		t.Run(name, func(t *testing.T) {
			if err := db.AutoMigrate(legacyModels...); err != nil {
				t.Fatal(err)
			}
			if err := db.Create(&models.EmbassyNodeOp{Op: "register", Status: "ok"}).Error; err != nil {
				t.Fatal(err)
			}
			if _, err := Migrate(context.Background(), db); err != nil {
				t.Fatalf("baseline over existing tables: %v", err)
			}
			var n int64
			db.Model(&models.EmbassyNodeOp{}).Count(&n)
			if n != 1 {
				t.Fatalf("rows = %d after adoption", n)
			}
		})
	}
}

// A node deployed before 0003 has the tables WITHOUT the concurrency columns:
// 0003 skips them (IF NOT EXISTS) and 0004 adds the columns (Postgres).
func TestVersionColumnsAddedToPreBaselineTables(t *testing.T) {
	db, ok := testDBs(t)["postgres"]
	if !ok {
		t.Skip("EMBASSY_PG_DSN not set")
	}
	if err := db.AutoMigrate(legacyModels...); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`ALTER TABLE embassy_jobs DROP COLUMN version`, `ALTER TABLE embassy_links DROP COLUMN row_version`} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasColumn(&models.EmbassyJob{}, "version") || !db.Migrator().HasColumn(&models.EmbassyLink{}, "row_version") {
		t.Fatal("0004 did not add the version columns")
	}
}
