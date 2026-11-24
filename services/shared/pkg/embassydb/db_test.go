package embassydb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// testDBs returns an empty database per dialect: always an in-memory sqlite
// with foreign keys on, plus a fresh Postgres schema when EMBASSY_PG_DSN is
// set (e.g. postgres://postgres:pw@localhost:5432/postgres?sslmode=disable).
func testDBs(t *testing.T) map[string]*gorm.DB {
	t.Helper()
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	out := map[string]*gorm.DB{}

	lite, err := gorm.Open(sqlite.Open("file::memory:?_pragma=foreign_keys(1)"), cfg)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := lite.DB()
	sqlDB.SetMaxOpenConns(1) // every pool connection would get its own :memory: DB
	t.Cleanup(func() { sqlDB.Close() })
	out["sqlite"] = lite

	if dsn := os.Getenv("EMBASSY_PG_DSN"); dsn != "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		schema := "embassy_test_" + hex.EncodeToString(b)
		admin, err := gorm.Open(postgres.Open(dsn), cfg)
		if err != nil {
			t.Fatalf("postgres: %v", err)
		}
		if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
			t.Fatal(err)
		}
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		pg, err := gorm.Open(postgres.Open(dsn+sep+"search_path="+schema), cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if d, err := pg.DB(); err == nil {
				d.Close()
			}
			admin.Exec("DROP SCHEMA " + schema + " CASCADE")
			if d, err := admin.DB(); err == nil {
				d.Close()
			}
		})
		out["postgres"] = pg
	}
	return out
}

// forEachDB runs fn against a freshly migrated database of every dialect.
func forEachDB(t *testing.T, fn func(t *testing.T, db *gorm.DB)) {
	for name, db := range testDBs(t) {
		t.Run(name, func(t *testing.T) {
			if _, err := Migrate(context.Background(), db); err != nil {
				t.Fatalf("migrate: %v", err)
			}
			fn(t, db)
		})
	}
}
