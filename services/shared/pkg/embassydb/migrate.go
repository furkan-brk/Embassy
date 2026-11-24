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
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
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
type Migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string // sha256 of the file as embedded
}

var fileRe = regexp.MustCompile(`^(\d{4})_([a-z0-9_]+)\.sql$`)

// Migrations returns the embedded migrations in version order.
func Migrations() ([]Migration, error) { return loadMigrations(migrationFS) }

func loadMigrations(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	var out []Migration
	seen := map[int]bool{}
	for _, path := range entries {
		name := path[strings.LastIndex(path, "/")+1:]
		m := fileRe.FindStringSubmatch(name)
		if m == nil {
			return nil, fmt.Errorf("embassydb: bad migration file name %q (want NNNN_name.sql)", name)
		}
		v, _ := strconv.Atoi(m[1])
		if seen[v] {
			return nil, fmt.Errorf("embassydb: duplicate migration version %d", v)
		}
		seen[v] = true
		body, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(body)
		out = append(out, Migration{Version: v, Name: m[2], SQL: string(body), Checksum: hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	for i, m := range out {
		if m.Version != i+1 {
			return nil, fmt.Errorf("embassydb: migration versions must be 1..n without gaps, got %d at position %d", m.Version, i+1)
		}
	}
	return out, nil
}

// Status is the database's migration state.
type Status struct {
	Current int // highest applied version (0 = empty)
	Latest  int // highest version this binary knows
	Pending []int
}

// Migrate applies pending migrations, each in its own transaction. It
// refuses to run when the database is ahead of the binary
// (embassyports.ErrSchemaTooNew — "DB kodu aşıyorsa başlama") or when an
// applied file's checksum changed. On Postgres a session advisory lock
// serialises concurrent starters.
func Migrate(ctx context.Context, db *gorm.DB) (applied []int, err error) {
	return migrate(ctx, db, migrationFS)
}

func migrate(ctx context.Context, db *gorm.DB, fsys fs.FS) (applied []int, err error) {
	migs, err := loadMigrations(fsys)
	if err != nil {
		return nil, err
	}
	dialect := db.Dialector.Name()
	err = db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		if dialect == "postgres" {
			if err := conn.Exec("SELECT pg_advisory_lock(?)", advisoryLockKey).Error; err != nil {
				return fmt.Errorf("embassydb: advisory lock: %w", err)
			}
			defer conn.Exec("SELECT pg_advisory_unlock(?)", advisoryLockKey)
		}
		if err := conn.Exec(`CREATE TABLE IF NOT EXISTS ` + MigrationsTable + ` (
			version    INTEGER PRIMARY KEY,
			name       TEXT    NOT NULL,
			checksum   TEXT    NOT NULL,
			applied_at BIGINT  NOT NULL
		)`).Error; err != nil {
			return fmt.Errorf("embassydb: create %s: %w", MigrationsTable, err)
		}
		done, err := appliedMigrations(conn)
		if err != nil {
			return err
		}
		if err := checkApplied(done, migs); err != nil {
			return err
		}
		for _, m := range migs {
			if _, ok := done[m.Version]; ok {
				continue
			}
			stmts, err := Statements(m.SQL, dialect)
			if err != nil {
				return fmt.Errorf("embassydb: migration %04d: %w", m.Version, err)
			}
			if err := conn.Transaction(func(tx *gorm.DB) error {
				for i, s := range stmts {
					if err := tx.Exec(s).Error; err != nil {
						return fmt.Errorf("statement %d: %w", i+1, err)
					}
				}
				return tx.Exec(`INSERT INTO `+MigrationsTable+` (version, name, checksum, applied_at) VALUES (?, ?, ?, ?)`,
					m.Version, m.Name, m.Checksum, time.Now().UnixMilli()).Error
			}); err != nil {
				return fmt.Errorf("embassydb: migration %04d_%s: %w", m.Version, m.Name, err)
			}
			applied = append(applied, m.Version)
		}
		return nil
	})
	return applied, err
}

// CurrentStatus reports applied vs. known migrations without changing
// anything. It fails like Migrate when the database is ahead of the binary.
func CurrentStatus(ctx context.Context, db *gorm.DB) (Status, error) {
	migs, err := Migrations()
	if err != nil {
		return Status{}, err
	}
	st := Status{Latest: len(migs)}
	if !db.Migrator().HasTable(MigrationsTable) {
		for _, m := range migs {
			st.Pending = append(st.Pending, m.Version)
		}
		return st, nil
	}
	done, err := appliedMigrations(db.WithContext(ctx))
	if err != nil {
		return st, err
	}
	if err := checkApplied(done, migs); err != nil {
		return st, err
	}
	for _, m := range migs {
		if _, ok := done[m.Version]; ok {
			st.Current = m.Version
		} else {
			st.Pending = append(st.Pending, m.Version)
		}
	}
	return st, nil
}

func appliedMigrations(db *gorm.DB) (map[int]string, error) {
	var rows []struct {
		Version  int
		Checksum string
	}
	if err := db.Raw(`SELECT version, checksum FROM ` + MigrationsTable).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("embassydb: read %s: %w", MigrationsTable, err)
	}
	out := make(map[int]string, len(rows))
	for _, r := range rows {
		out[r.Version] = r.Checksum
	}
	return out, nil
}

func checkApplied(done map[int]string, migs []Migration) error {
	known := make(map[int]Migration, len(migs))
	for _, m := range migs {
		known[m.Version] = m
	}
	for v, sum := range done {
		m, ok := known[v]
		if !ok {
			return fmt.Errorf("%w: database has migration %d, this binary knows up to %d",
				embassyports.ErrSchemaTooNew, v, len(migs))
		}
		if m.Checksum != sum {
			return fmt.Errorf("%w: %04d_%s", ErrChecksumMismatch, m.Version, m.Name)
		}
	}
	return nil
}

// Statements renders a migration for dialect ("postgres" or "sqlite") and
// splits it into statements: placeholders are substituted, @postgres/@sqlite
// sections for the other dialect are dropped, and a statement ends at a line
// ending in ';' outside a $$ body and outside BEGIN…END.
func Statements(src, dialect string) ([]string, error) {
	var blob, jsonT string
	switch dialect {
	case "postgres":
		blob, jsonT = "BYTEA", "JSONB"
	case "sqlite":
		blob, jsonT = "BLOB", "TEXT"
	default:
		return nil, fmt.Errorf("unsupported dialect %q", dialect)
	}
	src = strings.NewReplacer("{{BLOB}}", blob, "{{JSON}}", jsonT).Replace(strings.ReplaceAll(src, "\r\n", "\n"))

	var out []string
	var cur strings.Builder
	section := "" // "", "postgres", "sqlite"
	inDollar := false
	depth := 0
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		switch trim {
		case "-- @postgres", "-- @sqlite":
			if section != "" {
				return nil, errors.New("nested dialect section")
			}
			section = strings.TrimPrefix(trim, "-- @")
			continue
		case "-- @end":
			if section == "" {
				return nil, errors.New("@end without section")
			}
			section = ""
			continue
		}
		if section != "" && section != dialect {
			continue
		}
		if !inDollar && strings.HasPrefix(trim, "--") {
			continue
		}
		if trim == "" && cur.Len() == 0 {
			continue
		}
		cur.WriteString(line)
		cur.WriteByte('\n')
		if strings.Count(line, "$$")%2 == 1 {
			inDollar = !inDollar
		}
		if !inDollar {
			for _, w := range strings.FieldsFunc(strings.ToUpper(trim), func(r rune) bool {
				return !(r >= 'A' && r <= 'Z' || r == '_')
			}) {
				switch w {
				case "BEGIN":
					depth++
				case "END":
					depth--
				}
			}
		}
		if !inDollar && depth <= 0 && strings.HasSuffix(trim, ";") {
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
			depth = 0
		}
	}
	if section != "" {
		return nil, errors.New("unterminated dialect section")
	}
	if inDollar {
		return nil, errors.New("unterminated $$ block")
	}
	if strings.TrimSpace(cur.String()) != "" {
		return nil, errors.New("trailing statement without ';'")
	}
	return out, nil
}
