package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPushKeysSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	first, err := loadPushKeys(dir)
	if err != nil || first.Public == "" || first.Private == "" {
		t.Fatalf("keys = %v %v", first.Public, err)
	}
	if again, err := loadPushKeys(dir); err != nil || again != first {
		t.Fatalf("keys changed after a restart (%v)", err)
	}
	// A damaged file is reported, never silently replaced.
	if err := os.WriteFile(filepath.Join(dir, "node", pushKeyFile), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPushKeys(dir); err == nil {
		t.Fatal("damaged key file accepted")
	}
}
