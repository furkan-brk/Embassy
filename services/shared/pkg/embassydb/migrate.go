// Package embassydb is the Embassy storage layer (F-STO-01..03, ADR-K13):
// a forward-only SQL migration runner, the plan §4 schema and the
// IRepository implementation over GORM.
//
// The schema is owned by the SQL files under migrations/, not by GORM
// AutoMigrate: the embassy_* tables of plan §4 are never AutoMigrate'd, so
// there is one schema owner. Postgres is the target; sqlite is supported so
// unit tests run on testutil.NewTestDB.
package embassydb

import (
	"context"
	"embed"
	"errors"
	"io/fs"

	"github.com/agenttale/shared/pkg/embassyports"
	sqlmigrate "github.com/agenttale/shared/pkg/migrate"
	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// MigrationsTable records applied migrations.
const MigrationsTable = "embassy_schema_migrations"

// advisoryLockKey serialises concurrent migrators on Postgres (two replicas
// starting at once). Arbitrary constant: "EMBASSY" in ASCII.
const advisoryLockKey int64 = 0x454d42415353

// ErrChecksumMismatch means an applied migration file was edited afterwards.
var ErrChecksumMismatch = errors.New("embassydb: applied migration was modified")

// Migration is one forward-only step.
type Migration = sqlmigrate.Migration

// Status is the database's migration state.
type Status = sqlmigrate.Status

// set describes the embassy schema for the shared runner (shared/pkg/migrate,
// which this package's runner was generalised into).
func set(fsys fs.FS) sqlmigrate.Set {
	return sqlmigrate.Set{
		Name:        "embassydb",
		FS:          fsys,
		Dir:         "migrations",
		Table:       MigrationsTable,
		LockKey:     advisoryLockKey,
		ChecksumErr: ErrChecksumMismatch,
		TooNewErr:   embassyports.ErrSchemaTooNew,
	}
}

// Migrations returns the embedded migrations in version order.
func Migrations() ([]Migration, error) { return loadMigrations(migrationFS) }

func loadMigrations(fsys fs.FS) ([]Migration, error) { return set(fsys).Load() }

// Migrate applies pending migrations, each in its own transaction. It
// refuses to run when the database is ahead of the binary
// (embassyports.ErrSchemaTooNew — "DB kodu aşıyorsa başlama") or when an
// applied file's checksum changed. On Postgres a session advisory lock
// serialises concurrent starters.
func Migrate(ctx context.Context, db *gorm.DB) (applied []int, err error) {
	return migrate(ctx, db, migrationFS)
}

func migrate(ctx context.Context, db *gorm.DB, fsys fs.FS) ([]int, error) {
	return set(fsys).Up(ctx, db)
}

// CurrentStatus reports applied vs. known migrations without changing
// anything. It fails like Migrate when the database is ahead of the binary.
func CurrentStatus(ctx context.Context, db *gorm.DB) (Status, error) {
	return set(migrationFS).Status(ctx, db)
}

// Statements renders a migration for dialect ("postgres" or "sqlite") and
// splits it into statements — see sqlmigrate.Statements.
func Statements(src, dialect string) ([]string, error) { return sqlmigrate.Statements(src, dialect) }
