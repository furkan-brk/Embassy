package embassydb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// Online backup and restore (F-STO-11, plan §8, [PoC-BASİT]).
//
// Backup writes a logical, dialect-neutral dump of every embassy_* table
// (rows as JSON) from one consistent read snapshot, so it runs while the
// node is serving. pg_dump would need a matching client binary in the node
// image; the logical dump works for both Postgres and the sqlite tests.
//
// Restore loads a dump into a freshly migrated, empty database (the node is
// stopped; run it from embassyrestore) and returns a gap report: whether
// the restored audit chain verifies, its head against the backup manifest,
// and which entries are missing compared with a head the operator knows
// (the last anchored index on chain, the last export, or the pre-failure
// head). Entries written after the backup are gone; the report says which.
//
// Limits: the whole dump is held in memory (fine for PoC sizes), files the
// node keeps outside the database (vault, inbox envelopes, file store) are
// not part of it.

// BackupFormatVersion is the dump layout version.
const BackupFormatVersion = 1

var (
	// ErrRestoreNotEmpty: restore only goes into an empty, migrated database.
	ErrRestoreNotEmpty = errors.New("embassydb: restore target is not empty")
	// ErrBackupCorrupt: the dump does not match its manifest.
	ErrBackupCorrupt = errors.New("embassydb: backup is corrupt or was edited")
	// ErrBackupSchema: the dump was taken at another schema version.
	ErrBackupSchema = errors.New("embassydb: backup schema version differs from the database")
)

// BackupManifest describes a dump.
type BackupManifest struct {
	FormatVersion int            `json:"format_version"`
	// SchemaVersion: last applied migration.
	SchemaVersion int            `json:"schema_version"`
	Dialect       string         `json:"dialect"`
	// CreatedAt: unix ms.
	CreatedAt     int64          `json:"created_at"`
	AuditHeadIdx  int64          `json:"audit_head_idx"`
	AuditHeadHash string         `json:"audit_head_hash"`
	LastAnchorIdx int64          `json:"last_anchor_idx"`
	// Tables: row counts per table.
	Tables        map[string]int `json:"tables"`
	// TablesSHA256: SHA-256 of the "tables" JSON bytes.
	TablesSHA256  string         `json:"tables_sha256"`
	// Order: restore order, foreign-key parents first.
	Order         []string       `json:"order"`
}

type backupFile struct {
	Manifest BackupManifest  `json:"manifest"`
	Tables   json.RawMessage `json:"tables"`
}

var createTableRe = regexp.MustCompile("(?i)CREATE\\s+TABLE\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?[`\"]?([a-z0-9_]+)")

// backupTables lists the embassy tables that exist, in the order the
// migrations create them (so foreign-key parents come first).
func backupTables(db *gorm.DB) ([]string, error) {
	migs, err := Migrations()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range migs {
		for _, g := range createTableRe.FindAllStringSubmatch(m.SQL, -1) {
			name := strings.ToLower(g[1])
			if seen[name] || name == MigrationsTable || !strings.HasPrefix(name, "embassy_") {
				continue
			}
			seen[name] = true
			if db.Migrator().HasTable(name) {
				out = append(out, name)
			}
		}
	}
	return out, nil
}

// Value encoding: JSON loses the type of bytes, times and big integers, so
// those are tagged and decoded back on restore.
func encodeValue(v any) any {
	switch x := v.(type) {
	case []byte:
		return map[string]string{"$b64": base64.StdEncoding.EncodeToString(x)}
	case time.Time:
		return map[string]string{"$time": x.UTC().Format(time.RFC3339Nano)}
	case *time.Time:
		if x == nil {
			return nil
		}
		return encodeValue(*x)
	case map[string]any, []any:
		// A driver that decodes JSON columns itself: keep the column's text.
		b, err := json.Marshal(x)
		if err != nil {
			return nil
		}
		return map[string]string{"$json": string(b)}
	}
	return v
}

func decodeValue(v any) (any, error) {
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i, nil
		}
		return x.Float64()
	case map[string]any:
		if s, ok := x["$b64"].(string); ok && len(x) == 1 {
			return base64.StdEncoding.DecodeString(s)
		}
		if s, ok := x["$time"].(string); ok && len(x) == 1 {
			return time.Parse(time.RFC3339Nano, s)
		}
		if s, ok := x["$json"].(string); ok && len(x) == 1 {
			return s, nil
		}
		return nil, fmt.Errorf("embassydb: unexpected object value in backup")
	}
	return v, nil
}

func schemaVersion(ctx context.Context, db *gorm.DB) (int, error) {
	var v sql.NullInt64
	if err := db.WithContext(ctx).Raw("SELECT MAX(version) FROM " + MigrationsTable).Scan(&v).Error; err != nil {
		return 0, err
	}
	return int(v.Int64), nil
}

// Backup writes a dump of the database to w and returns its manifest.
func Backup(ctx context.Context, db *gorm.DB, w io.Writer) (BackupManifest, error) {
	var m BackupManifest
	var tablesJSON []byte
	run := func(tx *gorm.DB) error {
		tables, err := backupTables(tx)
		if err != nil {
			return err
		}
		sv, err := schemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		m = BackupManifest{FormatVersion: BackupFormatVersion, SchemaVersion: sv, Dialect: tx.Dialector.Name(),
			CreatedAt: time.Now().UTC().UnixMilli(), Tables: map[string]int{}, Order: tables}
		data := make(map[string][]map[string]any, len(tables))
		for _, t := range tables {
			var rows []map[string]any
			if err := tx.WithContext(ctx).Table(t).Find(&rows).Error; err != nil {
				return fmt.Errorf("embassydb: backup %s: %w", t, err)
			}
			for _, r := range rows {
				for k, v := range r {
					r[k] = encodeValue(v)
				}
			}
			sort.SliceStable(rows, func(i, j int) bool { return rowKey(rows[i]) < rowKey(rows[j]) })
			if rows == nil {
				rows = []map[string]any{}
			}
			data[t] = rows
			m.Tables[t] = len(rows)
		}
		log := NewAuditLog(tx)
		if m.AuditHeadIdx, m.AuditHeadHash, err = log.Head(ctx); err != nil {
			return err
		}
		if a, ok, err := log.LastAnchor(ctx); err != nil {
			return err
		} else if ok {
			m.LastAnchorIdx = a.Idx
		}
		tablesJSON, err = json.Marshal(data)
		return err
	}
	var err error
	if db.Dialector.Name() == "postgres" {
		err = db.WithContext(ctx).Transaction(run, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	} else {
		err = db.WithContext(ctx).Transaction(run)
	}
	if err != nil {
		return BackupManifest{}, err
	}
	sum := sha256.Sum256(tablesJSON)
	m.TablesSHA256 = hex.EncodeToString(sum[:])
	out, err := json.Marshal(backupFile{Manifest: m, Tables: tablesJSON})
	if err != nil {
		return BackupManifest{}, err
	}
	if _, err := w.Write(out); err != nil {
		return BackupManifest{}, err
	}
	return m, nil
}

// rowKey orders rows stably (by their primary-ish columns) so two dumps of
// the same data are byte-identical.
func rowKey(r map[string]any) string {
	b, _ := json.Marshal(r)
	for _, k := range []string{"idx", "id"} {
		if v, ok := r[k]; ok {
			return fmt.Sprintf("%020v|%s", v, b)
		}
	}
	return string(b)
}

// BackupFile writes the dump atomically to path (0600).
func BackupFile(ctx context.Context, db *gorm.DB, path string) (BackupManifest, error) {
	var buf bytes.Buffer
	m, err := Backup(ctx, db, &buf)
	if err != nil {
		return m, err
	}
	return m, atomicfs.WriteFile(path, buf.Bytes(), 0o600)
}

// RestoreOptions tunes the gap report.
type RestoreOptions struct {
	// ExpectedHeadIdx is the audit head the operator knows existed before the
	// failure (e.g. lastAuditHead's index on chain, or the last export). 0 =
	// unknown: the report then cannot name lost entries.
	ExpectedHeadIdx int64
}

// GapReport is the post-restore audit report.
type GapReport struct {
	Manifest        BackupManifest                 `json:"manifest"`
	Restored        map[string]int                 `json:"restored"`
	Verify          embassyports.AuditVerifyResult `json:"verify"`
	RestoredHeadIdx int64                          `json:"restored_head_idx"`
	RestoredHead    string                         `json:"restored_head_hash"`
	HeadMatches     bool                           `json:"head_matches_manifest"`
	LastAnchorIdx   int64                          `json:"last_anchor_idx"`
	ExpectedHeadIdx int64                          `json:"expected_head_idx,omitempty"`
	MissingFromIdx  int64                          `json:"missing_from_idx,omitempty"`
	MissingToIdx    int64                          `json:"missing_to_idx,omitempty"`
	MissingCount    int64                          `json:"missing_count"`
	GapDetected     bool                           `json:"gap_detected"`
	Notes           []string                       `json:"notes,omitempty"`
}

const restoreBatch = 200

// Restore loads the dump from r into db, which must be migrated to the same
// schema version and hold no embassy rows. Everything is inserted in one
// transaction; on any error nothing is written.
func Restore(ctx context.Context, db *gorm.DB, r io.Reader, opt RestoreOptions) (GapReport, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return GapReport{}, err
	}
	var f backupFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return GapReport{}, fmt.Errorf("%w: %v", ErrBackupCorrupt, err)
	}
	m := f.Manifest
	sum := sha256.Sum256(f.Tables)
	if m.FormatVersion != BackupFormatVersion || hex.EncodeToString(sum[:]) != m.TablesSHA256 {
		return GapReport{}, ErrBackupCorrupt
	}
	sv, err := schemaVersion(ctx, db)
	if err != nil {
		return GapReport{}, err
	}
	if sv != m.SchemaVersion {
		return GapReport{}, fmt.Errorf("%w (backup %d, database %d)", ErrBackupSchema, m.SchemaVersion, sv)
	}
	dec := json.NewDecoder(bytes.NewReader(f.Tables))
	dec.UseNumber()
	var data map[string][]map[string]any
	if err := dec.Decode(&data); err != nil {
		return GapReport{}, fmt.Errorf("%w: %v", ErrBackupCorrupt, err)
	}
	for t, n := range m.Tables {
		if len(data[t]) != n {
			return GapReport{}, fmt.Errorf("%w: %s has %d rows, manifest says %d", ErrBackupCorrupt, t, len(data[t]), n)
		}
	}
	rep := GapReport{Manifest: m, Restored: map[string]int{}, ExpectedHeadIdx: opt.ExpectedHeadIdx}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, t := range m.Order {
			if !tx.Migrator().HasTable(t) {
				return fmt.Errorf("embassydb: restore: table %s does not exist in the target", t)
			}
			var n int64
			if err := tx.Table(t).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%w: %s has %d rows", ErrRestoreNotEmpty, t, n)
			}
		}
		for _, t := range m.Order {
			rows := data[t]
			for _, row := range rows {
				for k, v := range row {
					if row[k], err = decodeValue(v); err != nil {
						return fmt.Errorf("embassydb: restore %s.%s: %w", t, k, err)
					}
				}
			}
			for i := 0; i < len(rows); i += restoreBatch {
				end := min(i+restoreBatch, len(rows))
				if err := tx.Table(t).Create(rows[i:end]).Error; err != nil {
					return fmt.Errorf("embassydb: restore %s: %w", t, err)
				}
			}
			rep.Restored[t] = len(rows)
			if tx.Dialector.Name() == "postgres" && len(rows) > 0 {
				if _, ok := rows[0]["id"].(int64); ok {
					// Serial ids were inserted explicitly; move the sequence past
					// them. In a savepoint: a table without a sequence must not
					// abort the restore transaction.
					tx.SavePoint("seq")
					if err := tx.Exec(fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%s','id'), (SELECT MAX(id) FROM %s) + 1, false)`, t, t)).Error; err != nil {
						tx.RollbackTo("seq")
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return GapReport{}, err
	}
	return finishGapReport(ctx, db, rep)
}

// RestoreFile restores the dump at path.
func RestoreFile(ctx context.Context, db *gorm.DB, path string, opt RestoreOptions) (GapReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return GapReport{}, err
	}
	defer f.Close()
	return Restore(ctx, db, f, opt)
}

func finishGapReport(ctx context.Context, db *gorm.DB, rep GapReport) (GapReport, error) {
	log := NewAuditLog(db)
	v, err := log.Verify(ctx, 0, 0)
	if err != nil {
		return rep, err
	}
	rep.Verify = v
	if rep.RestoredHeadIdx, rep.RestoredHead, err = log.Head(ctx); err != nil {
		return rep, err
	}
	if a, ok, err := log.LastAnchor(ctx); err != nil {
		return rep, err
	} else if ok {
		rep.LastAnchorIdx = a.Idx
	}
	rep.HeadMatches = rep.RestoredHeadIdx == rep.Manifest.AuditHeadIdx && rep.RestoredHead == rep.Manifest.AuditHeadHash
	if !v.Valid {
		rep.GapDetected = true
		rep.Notes = append(rep.Notes, fmt.Sprintf("restored audit chain is broken at entry %d", *v.FirstBrokenIdx))
	}
	if !rep.HeadMatches {
		rep.GapDetected = true
		rep.Notes = append(rep.Notes, "restored audit head does not match the backup manifest")
	}
	if rep.ExpectedHeadIdx > rep.RestoredHeadIdx {
		rep.GapDetected = true
		rep.MissingFromIdx, rep.MissingToIdx = rep.RestoredHeadIdx+1, rep.ExpectedHeadIdx
		rep.MissingCount = rep.ExpectedHeadIdx - rep.RestoredHeadIdx
		rep.Notes = append(rep.Notes, fmt.Sprintf("audit entries %d..%d were written after the backup and are lost; "+
			"the chain head anchored after the backup will not match this log (the node's integrity check reports it)",
			rep.MissingFromIdx, rep.MissingToIdx))
	} else if rep.ExpectedHeadIdx == 0 {
		rep.Notes = append(rep.Notes, "no expected head given: entries written after the backup cannot be counted "+
			"(pass the on-chain lastAuditHead index or the last known head)")
	}
	return rep, nil
}
