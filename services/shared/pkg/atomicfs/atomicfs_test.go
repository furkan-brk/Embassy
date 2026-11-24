package atomicfs

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

var ctx = context.Background()

func TestWriteReadListDelete(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"reports/a.json": "A", "reports/b.json": "B", "outbox/x.env": "X"} {
		if err := s.Write(ctx, name, []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Read(ctx, "reports/a.json")
	if err != nil || string(got) != "A" {
		t.Fatalf("read = %q, %v", got, err)
	}
	list, err := s.List(ctx, "reports/")
	if err != nil || strings.Join(list, ",") != "reports/a.json,reports/b.json" {
		t.Fatalf("list = %v, %v", list, err)
	}
	if err := s.Delete(ctx, "reports/a.json"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "reports/a.json"); err != nil {
		t.Fatalf("second delete must be a no-op: %v", err)
	}
	if _, err := s.Read(ctx, "reports/a.json"); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestRejectsTraversal(t *testing.T) {
	s, _ := New(t.TempDir())
	for _, name := range []string{"", "../x", "a/../../x", "/etc/passwd", `a\b`, "a//b", "./a", ".tmp-123", "a/.tmp-x", "a b", "a/é"} {
		if err := s.Write(ctx, name, []byte("x")); !errors.Is(err, ErrInvalidName) {
			t.Errorf("%q: err = %v", name, err)
		}
	}
}

// Crash between fsync and rename: the old content survives, the temp file
// is invisible to Read/List and CleanTemp removes it.
func TestCrashBeforeRenameKeepsOldContent(t *testing.T) {
	s, _ := New(t.TempDir())
	if err := s.Write(ctx, "state.json", []byte("old")); err != nil {
		t.Fatal(err)
	}
	crash := errors.New("power loss")
	beforeRename = func(string) error { return crash }
	err := s.Write(ctx, "state.json", []byte("new-but-never-renamed"))
	beforeRename = nil
	if !errors.Is(err, crash) {
		t.Fatalf("err = %v", err)
	}
	got, _ := s.Read(ctx, "state.json")
	if string(got) != "old" {
		t.Fatalf("after crash = %q", got)
	}
	list, _ := s.List(ctx, "")
	if len(list) != 1 || list[0] != "state.json" {
		t.Fatalf("temp file visible: %v", list)
	}
	n, err := s.CleanTemp()
	if err != nil || n != 1 {
		t.Fatalf("CleanTemp = %d, %v", n, err)
	}
	entries, _ := os.ReadDir(s.Root())
	if len(entries) != 1 {
		t.Fatalf("dir still has %d entries", len(entries))
	}
}

// Concurrent writers to one name: every read sees one complete version.
func TestConcurrentWritesNeverTear(t *testing.T) {
	s, _ := New(t.TempDir())
	a := bytes.Repeat([]byte("a"), 64<<10)
	b := bytes.Repeat([]byte("b"), 64<<10)
	_ = s.Write(ctx, "f", a)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			data := a
			if i%2 == 1 {
				data = b
			}
			for j := 0; j < 10; j++ {
				_ = s.Write(ctx, "f", data) // Windows may refuse a replace under contention
			}
		}(i)
	}
	wg.Wait()
	got, err := s.Read(ctx, "f")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, a) && !bytes.Equal(got, b) {
		t.Fatal("torn file")
	}
	if n, _ := s.CleanTemp(); n != 0 {
		t.Fatalf("%d temp files leaked", n)
	}
}

func TestWriteFileCreatesParents(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "y", "z.bin")
	if err := WriteFile(p, []byte{1, 2, 3}, 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatal(got)
	}
}
