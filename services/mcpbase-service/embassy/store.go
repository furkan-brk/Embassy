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
	dir string
	mu  sync.RWMutex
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
	return writeJSONAtomic(path, r)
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
	if err := readJSON(path, &r); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Report{}, false, nil
		}
		return Report{}, false, err
	}
	return r, true, nil
}

// ListReports scans the reports directory and returns matching records.
func (s *FileStore) ListReports(filter func(Report) bool) ([]Report, error) {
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
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var r Report
		if err := readJSON(filepath.Join(s.reportsDir(), e.Name()), &r); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue // removed between listing and reading
			}
			return nil, err
		}
		if filter == nil || filter(r) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].UID < out[j].UID
		}
		return out[i].StartedAt.Before(out[j].StartedAt)
	})
	return out, nil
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
	if err := readJSON(path, &r); err != nil {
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
	return writeJSONAtomic(path, r)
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
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}
	// CreateTemp already makes the file owner-only on POSIX; this restates the
	// intent and is a no-op on Windows.
	_ = tmp.Chmod(filePerm)
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		// Windows refuses the replace while another handle holds the target;
		// drop it first, then retry.
		if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			os.Remove(tmpName)
			return err
		}
		if err2 := os.Rename(tmpName, path); err2 != nil {
			os.Remove(tmpName)
			return err2
		}
	}
	return nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
