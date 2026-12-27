// Package atomicfs is crash-safe file storage for the Embassy node
// (F-STO-04): every write goes to a temp file in the destination directory,
// is fsync'ed, renamed over the target and the directory is fsync'ed, so a
// crash leaves either the old content or the new one, never a torn file.
//
// Store implements embassyports.IFileStore over a root directory; names are
// slash-separated relative paths validated against traversal.
package atomicfs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
)

// TempPrefix marks in-flight writes; Read/List never return such files and
// CleanTemp removes the ones a crash left behind.
const TempPrefix = ".tmp-"

// ErrInvalidName rejects absolute paths, "..", empty segments and temp names.
var ErrInvalidName = errors.New("atomicfs: invalid file name")

// beforeRename is a test hook that simulates a crash between fsync and
// rename.
var beforeRename func(tmp string) error

// WriteFile atomically replaces path with data (mode perm).
func WriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, TempPrefix+"*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	fail := func(err error) error {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil && runtime.GOOS != "windows" {
		return fail(err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if beforeRename != nil {
		if err := beforeRename(tmpName); err != nil {
			return err // simulated crash: temp stays, target untouched
		}
	}
	if err := os.Rename(tmpName, path); err != nil {
		// Windows refuses to replace a file another handle holds; drop the
		// target and retry once.
		if rmErr := os.Remove(path); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			os.Remove(tmpName)
			return err
		}
		if err := os.Rename(tmpName, path); err != nil {
			os.Remove(tmpName)
			return err
		}
	}
	return SyncDir(dir)
}

// SyncDir makes changes to the entries of dir durable, such as a rename. Windows cannot open a directory for
// fsync; NTFS journals the rename itself.
func SyncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// Store is a directory of named files.
type Store struct {
	root string
	perm os.FileMode
}

var _ embassyports.IFileStore = (*Store)(nil)

// New prepares root (0700). Files are written 0600.
func New(root string) (*Store, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("atomicfs: root is empty")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return &Store{root: abs, perm: 0o600}, nil
}

// Root returns the absolute root directory.
func (s *Store) Root() string { return s.root }

// Path resolves name inside the root.
func (s *Store) Path(name string) (string, error) {
	if !ValidName(name) {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	return filepath.Join(s.root, filepath.FromSlash(name)), nil
}

// ValidName accepts relative slash paths of [A-Za-z0-9._-] segments that are
// not "." / "..", not hidden temp files and not empty.
func ValidName(name string) bool {
	if name == "" || len(name) > 512 || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	for seg := range strings.SplitSeq(name, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, TempPrefix) {
			return false
		}
		for _, r := range seg {
			ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
			if !ok {
				return false
			}
		}
	}
	return true
}

func (s *Store) Write(_ context.Context, name string, data []byte) error {
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	return WriteFile(p, data, s.perm)
}

// Read returns the content of name.
func (s *Store) Read(_ context.Context, name string) ([]byte, error) {
	p, err := s.Path(name)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, embassyports.ErrNotFound
	}
	return b, err
}

// List returns names under the slash prefix ("" = all), sorted.
func (s *Store) List(_ context.Context, prefix string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(s.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), TempPrefix) {
			return nil
		}
		rel, err := filepath.Rel(s.root, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if strings.HasPrefix(name, prefix) {
			out = append(out, name)
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

// Delete removes name.
func (s *Store) Delete(_ context.Context, name string) error {
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// CleanTemp removes temp files a crash left behind; call it at startup.
func (s *Store) CleanTemp() (int, error) {
	n := 0
	err := filepath.WalkDir(s.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasPrefix(d.Name(), TempPrefix) {
			if err := os.Remove(p); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
