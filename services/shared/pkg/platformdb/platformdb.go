// Package platformdb owns the platform schema's versioned SQL migrations
// (platform-parity RFC B.1). The files in migrations/ are applied by
// `ops-tools migrate` (the compose `migrate` job) through shared/pkg/migrate.
//
// Transition: services still run GORM AutoMigrate on start unless
// SKIP_AUTOMIGRATE=true (see AutoMigrateEnabled). A database AutoMigrate
// already built is adopted with `migrate stamp 1`; from then on schema
// changes ship as new NNNN_name.sql files here, and the AutoMigrate calls go
// away once every environment runs the migrate job.
//
// The Embassy tables are a separate set (shared/pkg/embassydb).
package platformdb

import (
	"embed"
	"os"
	"strings"

	"github.com/agenttale/shared/pkg/migrate"
	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// MigrationsTable records applied platform migrations.
const MigrationsTable = "schema_migrations"

// advisoryLockKey: "PLATFRM" in ASCII.
const advisoryLockKey int64 = 0x504c415446524d

// Set is the platform schema for the shared runner.
func Set() migrate.Set {
	return migrate.Set{
		Name:    "platformdb",
		FS:      migrationFS,
		Dir:     "migrations",
		Table:   MigrationsTable,
		LockKey: advisoryLockKey,
	}
}

// RenameDungeonMasterTables gives the guild_master_* tables their new names.
// AutoMigrate would otherwise create empty dungeon_master_* tables beside the
// old ones. It runs migration 0024, which does nothing once applied.
func RenameDungeonMasterTables(db *gorm.DB) error {
	src, err := migrationFS.ReadFile("migrations/0024_dungeon_master_tables.sql")
	if err != nil {
		return err
	}
	stmts, err := migrate.Statements(string(src), db.Dialector.Name())
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, stmt := range stmts {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// AutoMigrateEnabled reports whether a service should run its GORM
// AutoMigrate on start. SKIP_AUTOMIGRATE=true (or 1) turns it off once the
// migrate job owns the schema.
func AutoMigrateEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SKIP_AUTOMIGRATE"))) {
	case "1", "true", "yes":
		return false
	}
	return true
}
