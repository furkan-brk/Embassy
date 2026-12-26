// Package migrate is the forward-only SQL migration runner shared by every
// schema owner (platform-parity RFC B.1). It started life in embassydb
// (F-STO-01, ADR-K13); a Set describes one schema: where its NNNN_name.sql
// files live, which table records them and which advisory lock serialises
// concurrent migrators.
//
// Rules:
//   - files are NNNN_name.sql, versions 1..n without gaps;
//   - each file runs in its own transaction and is recorded with its sha256;
//   - an applied file must never change (checksum mismatch → refuse);
//   - a database ahead of the binary is refused ("DB kodu aşıyorsa başlama").
//
// Postgres is the target; sqlite is supported so unit tests run on
// testutil.NewTestDB. See Statements for the dialect sections.
package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ErrChecksumMismatch means an applied migration file was edited afterwards.
var ErrChecksumMismatch = errors.New("migrate: applied migration was modified")

// ErrSchemaTooNew means the database has migrations this binary does not know.
var ErrSchemaTooNew = errors.New("migrate: database schema is newer than this binary")

// Migration is one forward-only step.
type Migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string // sha256 of the file as embedded
}

// Status is the database's migration state.
type Status struct {
	Current int // highest applied version (0 = empty)
	Latest  int // highest version this binary knows
	Pending []int
}

// Set is one schema's migrations.
type Set struct {
	// Name prefixes error messages ("embassydb", "platform").
	Name string
	// FS holds the files; Dir is the directory inside it ("migrations").
	FS  fs.FS
	Dir string
	// Table records applied versions.
	Table string
	// LockKey is the Postgres advisory lock key.
	LockKey int64
	// ChecksumErr / TooNewErr are the sentinels wrapped into those errors
	// (defaults: ErrChecksumMismatch / ErrSchemaTooNew), so a caller keeps
	// its own errors.Is targets.
	ChecksumErr error
	TooNewErr   error
}

var fileRe = regexp.MustCompile(`^(\d{4})_([a-z0-9_]+)\.sql$`)

func (s Set) checksumErr() error {
	if s.ChecksumErr != nil {
		return s.ChecksumErr
	}
	return ErrChecksumMismatch
}

func (s Set) tooNewErr() error {
	if s.TooNewErr != nil {
		return s.TooNewErr
	}
	return ErrSchemaTooNew
}

// Load returns the migrations in version order.
func (s Set) Load() ([]Migration, error) {
	entries, err := fs.Glob(s.FS, s.Dir+"/*.sql")
	if err != nil {
		return nil, err
	}
	var out []Migration
	seen := map[int]bool{}
	for _, path := range entries {
		name := path[strings.LastIndex(path, "/")+1:]
		m := fileRe.FindStringSubmatch(name)
		if m == nil {
			return nil, fmt.Errorf("%s: bad migration file name %q (want NNNN_name.sql)", s.Name, name)
		}
		v, _ := strconv.Atoi(m[1])
		if seen[v] {
			return nil, fmt.Errorf("%s: duplicate migration version %d", s.Name, v)
		}
		seen[v] = true
		body, err := fs.ReadFile(s.FS, path)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(body)
		out = append(out, Migration{Version: v, Name: m[2], SQL: string(body), Checksum: hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	for i, m := range out {
		if m.Version != i+1 {
			return nil, fmt.Errorf("%s: migration versions must be 1..n without gaps, got %d at position %d", s.Name, m.Version, i+1)
		}
	}
	return out, nil
}

// SQLite lacks ADD COLUMN IF NOT EXISTS. Translate only this explicit
// form for simple identifiers when adopting legacy AutoMigrate tables.
var optionalColumn = regexp.MustCompile(`(?i)^ALTER TABLE ([a-z_][a-z_0-9]*) ADD COLUMN IF NOT EXISTS ([a-z_][a-z_0-9]*) (.+)$`)

// Up applies pending migrations, each in its own transaction, and returns
// the versions it applied.
func (s Set) Up(ctx context.Context, db *gorm.DB) (applied []int, err error) {
	migs, err := s.Load()
	if err != nil {
		return nil, err
	}
	dialect := db.Dialector.Name()
	err = s.locked(ctx, db, func(conn *gorm.DB) error {
		done, err := s.applied(conn)
		if err != nil {
			return err
		}
		if err := s.check(done, migs); err != nil {
			return err
		}
		for _, m := range migs {
			if _, ok := done[m.Version]; ok {
				continue
			}
			stmts, err := Statements(m.SQL, dialect)
			if err != nil {
				return fmt.Errorf("%s: migration %04d: %w", s.Name, m.Version, err)
			}
			if err := conn.Transaction(func(tx *gorm.DB) error {
				for i, st := range stmts {
					if dialect == "sqlite" {
						if parts := optionalColumn.FindStringSubmatch(strings.TrimSpace(st)); parts != nil {
							if tx.Migrator().HasColumn(parts[1], parts[2]) {
								continue
							}
							st = "ALTER TABLE " + parts[1] + " ADD COLUMN " + parts[2] + " " + parts[3]
						}
					}
					if err := tx.Exec(st).Error; err != nil {
						return fmt.Errorf("statement %d: %w", i+1, err)
					}
				}
				return s.record(tx, m)
			}); err != nil {
				return fmt.Errorf("%s: migration %04d_%s: %w", s.Name, m.Version, m.Name, err)
			}
			applied = append(applied, m.Version)
		}
		return nil
	})
	return applied, err
}

// Stamp records versions 1..version as applied WITHOUT running them — for a
// database whose schema already exists (created by GORM AutoMigrate before
// versioned migrations). It refuses a version the binary does not know.
func (s Set) Stamp(ctx context.Context, db *gorm.DB, version int) (stamped []int, err error) {
	migs, err := s.Load()
	if err != nil {
		return nil, err
	}
	if version < 1 || version > len(migs) {
		return nil, fmt.Errorf("%s: cannot stamp version %d (known 1..%d)", s.Name, version, len(migs))
	}
	err = s.locked(ctx, db, func(conn *gorm.DB) error {
		done, err := s.applied(conn)
		if err != nil {
			return err
		}
		if err := s.check(done, migs); err != nil {
			return err
		}
		for _, m := range migs[:version] {
			if _, ok := done[m.Version]; ok {
				continue
			}
			if err := s.record(conn, m); err != nil {
				return err
			}
			stamped = append(stamped, m.Version)
		}
		return nil
	})
	return stamped, err
}

// Status reports applied vs. known migrations without changing anything. It
// fails like Up when the database is ahead of the binary or a file changed.
func (s Set) Status(ctx context.Context, db *gorm.DB) (Status, error) {
	migs, err := s.Load()
	if err != nil {
		return Status{}, err
	}
	st := Status{Latest: len(migs)}
	if !db.Migrator().HasTable(s.Table) {
		for _, m := range migs {
			st.Pending = append(st.Pending, m.Version)
		}
		return st, nil
	}
	done, err := s.applied(db.WithContext(ctx))
	if err != nil {
		return st, err
	}
	if err := s.check(done, migs); err != nil {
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

// locked runs fn on one connection holding the advisory lock (Postgres) with
// the bookkeeping table in place.
func (s Set) locked(ctx context.Context, db *gorm.DB, fn func(conn *gorm.DB) error) error {
	dialect := db.Dialector.Name()
	return db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		if dialect == "postgres" {
			if err := conn.Exec("SELECT pg_advisory_lock(?)", s.LockKey).Error; err != nil {
				return fmt.Errorf("%s: advisory lock: %w", s.Name, err)
			}
			defer conn.Exec("SELECT pg_advisory_unlock(?)", s.LockKey)
		}
		if err := conn.Exec(`CREATE TABLE IF NOT EXISTS ` + s.Table + ` (
			version    INTEGER PRIMARY KEY,
			name       TEXT    NOT NULL,
			checksum   TEXT    NOT NULL,
			applied_at BIGINT  NOT NULL
		)`).Error; err != nil {
			return fmt.Errorf("%s: create %s: %w", s.Name, s.Table, err)
		}
		return fn(conn)
	})
}

func (s Set) record(db *gorm.DB, m Migration) error {
	return db.Exec(`INSERT INTO `+s.Table+` (version, name, checksum, applied_at) VALUES (?, ?, ?, ?)`,
		m.Version, m.Name, m.Checksum, time.Now().UnixMilli()).Error
}

func (s Set) applied(db *gorm.DB) (map[int]string, error) {
	var rows []struct {
		Version  int
		Checksum string
	}
	if err := db.Raw(`SELECT version, checksum FROM ` + s.Table).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("%s: read %s: %w", s.Name, s.Table, err)
	}
	out := make(map[int]string, len(rows))
	for _, r := range rows {
		out[r.Version] = r.Checksum
	}
	return out, nil
}

func (s Set) check(done map[int]string, migs []Migration) error {
	known := make(map[int]Migration, len(migs))
	for _, m := range migs {
		known[m.Version] = m
	}
	for v, sum := range done {
		m, ok := known[v]
		if !ok {
			return fmt.Errorf("%w: database has migration %d, this binary knows up to %d",
				s.tooNewErr(), v, len(migs))
		}
		if m.Checksum != sum {
			return fmt.Errorf("%w: %04d_%s", s.checksumErr(), m.Version, m.Name)
		}
	}
	return nil
}

// Statements renders a migration for dialect ("postgres" or "sqlite") and
// splits it into statements: placeholders are substituted, @postgres/@sqlite
// sections for the other dialect are dropped, and a statement ends at a line
// ending in ';' outside a $$ body and outside BEGIN…END.
//
// Placeholders: {{BLOB}} → BYTEA/BLOB, {{JSON}} → JSONB/TEXT.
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
