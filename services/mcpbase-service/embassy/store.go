// File store for assignments and reports.

package embassy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/google/uuid"
)

// ErrReportNotFound is returned by UpdateReport when no record carries the uid.
var ErrReportNotFound = errors.New("embassy: report not found")

// ErrInvalidUID guards the uid → filename mapping against traversal.
var ErrInvalidUID = errors.New("embassy: invalid report uid")

const (
	dirPerm  = 0o700
	filePerm = 0o600
)

// Store is the embassy's durable state. Implementations must be safe for
// concurrent use.
type Store interface {
	SaveAssignments(assignments []Assignment) error
	LoadAssignments() ([]Assignment, error)
	SaveReport(r Report) error
	LoadReport(uid string) (Report, bool, error)
	// ListReports returns every report matching filter (nil matches all),
	// ordered oldest run first.
	ListReports(filter func(Report) bool) ([]Report, error)
	// ListRunningReports reads startup markers without opening sealed reports.
	ListRunningReports() ([]Report, error)
	// UpdateReport applies mutate to the stored report and writes the result
	// back atomically while holding the store lock, giving approve/reject/
	// retry a compare-and-set point. A mutate error aborts the write.
	UpdateReport(uid string, mutate func(*Report) error) error
}

// NewUID returns a fresh report identifier.
func NewUID() string { return uuid.NewString() }

// FileStore keeps state as plain JSON under a state directory:
//
//	$dir/assignments.json     last sync snapshot
//	$dir/reports/<uid>.json   one file per report, so a write is per-record
//
// Every write goes to a temp file in the destination directory and is renamed
// into place after fsync, so a crash leaves either the old record or the new
// one — never a half-written file.
type FileStore struct {
	dir    string
	mu     sync.RWMutex
	sealer Sealer

	// cache keeps each report file's decoded (still sealed) record, keyed
	// by file name and checked against the directory listing's modification
	// time and size, so ListReports does not re-read unchanged files and an
	// edit on disk is still seen (F-DLV-01: 1000 drafts in < 2 s).
	cacheMu sync.Mutex
	cache   map[string]cachedReport
}

type cachedReport struct {
	mod  time.Time
	size int64
	rec  Report // as on disk (Sealed form)
}

// SetSealer encrypts report content at rest from now on (F-EXE-03). Records
// written before stay readable; they are sealed on their next write.
func (s *FileStore) SetSealer(sl Sealer) {
	s.mu.Lock()
	s.sealer = sl
	s.mu.Unlock()
}

var _ Store = (*FileStore)(nil)

// NewFileStore prepares dir (0700) and its reports/ subdirectory.
func NewFileStore(dir string) (*FileStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("embassy: state dir is empty")
	}
	s := &FileStore{dir: dir}
	if err := os.MkdirAll(s.reportsDir(), dirPerm); err != nil {
		return nil, fmt.Errorf("embassy: create state dir: %w", err)
	}
	return s, nil
}

func (s *FileStore) reportsDir() string { return filepath.Join(s.dir, "reports") }

func (s *FileStore) assignmentsPath() string { return filepath.Join(s.dir, "assignments.json") }

func (s *FileStore) reportPath(uid string) (string, error) {
	if !validUID(uid) {
		return "", ErrInvalidUID
	}
	return filepath.Join(s.reportsDir(), uid+".json"), nil
}

// SaveAssignments replaces the stored snapshot with assignments.
func (s *FileStore) SaveAssignments(assignments []Assignment) error {
	if assignments == nil {
		assignments = []Assignment{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSONAtomic(s.assignmentsPath(), assignments)
}

// LoadAssignments returns the last synced snapshot; an absent file is an empty
// snapshot, not an error — a fresh embassy has simply never synced.
func (s *FileStore) LoadAssignments() ([]Assignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Assignment
	if err := readJSON(s.assignmentsPath(), &out); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return out, nil
}

// SaveReport writes r, stamping the schema version when the caller left it zero.
func (s *FileStore) SaveReport(r Report) error {
	path, err := s.reportPath(r.UID)
	if err != nil {
		return err
	}
	if r.SchemaVersion == 0 {
		r.SchemaVersion = ReportSchemaVersion
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeReport(path, r)
}

func (s *FileStore) writeReport(path string, r Report) error {
	if err := sealReport(s.sealer, &r); err != nil {
		return err
	}
	if err := writeJSONAtomic(path, r); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil {
		s.cacheMu.Lock()
		if s.cache == nil {
			s.cache = map[string]cachedReport{}
		}
		s.cache[filepath.Base(path)] = cachedReport{mod: info.ModTime(), size: info.Size(), rec: r}
		s.cacheMu.Unlock()
	}
	return nil
}

func (s *FileStore) readReport(path string, r *Report) error {
	if err := readJSON(path, r); err != nil {
		return err
	}
	return openReport(s.sealer, r)
}

// LoadReport reports whether uid exists alongside its record.
func (s *FileStore) LoadReport(uid string) (Report, bool, error) {
	path, err := s.reportPath(uid)
	if err != nil {
		return Report{}, false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var r Report
	if err := s.readReport(path, &r); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Report{}, false, nil
		}
		return Report{}, false, err
	}
	return r, true, nil
}

// ListReports scans the reports directory and returns matching records.
func (s *FileStore) ListReports(filter func(Report) bool) ([]Report, error) {
	return s.listReports(filter, true)
}

// ListRunningReports lists runs that were not finished, to recover after a
// restart.
func (s *FileStore) ListRunningReports() ([]Report, error) {
	return s.listReports(func(r Report) bool { return r.State == StateReportRunning }, false)
}

func (s *FileStore) listReports(filter func(Report) bool, includeContent bool) ([]Report, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.reportsDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Report
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		seen[e.Name()] = true
		r, err := s.cachedRead(e)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue // removed between listing and reading
			}
			return nil, err
		}
		if includeContent {
			if err := openReport(s.sealer, &r); err != nil {
				return nil, err
			}
		}
		if filter == nil || filter(r) {
			out = append(out, r)
		}
	}
	s.cacheMu.Lock()
	for name := range s.cache {
		if !seen[name] {
			delete(s.cache, name)
		}
	}
	s.cacheMu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].UID < out[j].UID
		}
		return out[i].StartedAt.Before(out[j].StartedAt)
	})
	return out, nil
}

// cachedRead returns the on-disk record of a directory entry, re-reading
// the file only when its modification time or size changed.
func (s *FileStore) cachedRead(e os.DirEntry) (Report, error) {
	info, err := e.Info()
	if err != nil {
		return Report{}, err
	}
	s.cacheMu.Lock()
	c, ok := s.cache[e.Name()]
	s.cacheMu.Unlock()
	if ok && c.mod.Equal(info.ModTime()) && c.size == info.Size() {
		return c.rec, nil
	}
	var r Report
	if err := readJSON(filepath.Join(s.reportsDir(), e.Name()), &r); err != nil {
		return Report{}, err
	}
	s.cacheMu.Lock()
	if s.cache == nil {
		s.cache = map[string]cachedReport{}
	}
	s.cache[e.Name()] = cachedReport{mod: info.ModTime(), size: info.Size(), rec: r}
	s.cacheMu.Unlock()
	return r, nil
}

// UpdateReport reads, mutates and rewrites a report under a single lock.
func (s *FileStore) UpdateReport(uid string, mutate func(*Report) error) error {
	path, err := s.reportPath(uid)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var r Report
	if err := s.readReport(path, &r); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrReportNotFound
		}
		return err
	}
	if err := mutate(&r); err != nil {
		return err
	}
	r.UID = uid
	if r.SchemaVersion == 0 {
		r.SchemaVersion = ReportSchemaVersion
	}
	return s.writeReport(path, r)
}

// validUID keeps a uid usable as a filename: uuid-shaped characters only, so
// no separators, no "..", no empty name.
func validUID(uid string) bool {
	if uid == "" || len(uid) > 128 {
		return false
	}
	for _, c := range uid {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// writeJSONAtomic writes v to path via a same-directory temp file, fsync and
// rename, leaving no partial file behind on failure.
func writeJSONAtomic(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(path, append(data, '\n'), filePerm)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
