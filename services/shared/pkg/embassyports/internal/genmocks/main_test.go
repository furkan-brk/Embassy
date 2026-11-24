package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The committed mocks must match ports.go: change an interface without
// running `go generate ./pkg/embassyports/` and this fails (plan §9: mocks
// change in the same PR as the signature).
func TestMocksAreUpToDate(t *testing.T) {
	want, err := Generate(filepath.Join("..", "..", "ports.go"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", "mocks", "mocks.go"))
	if err != nil {
		t.Fatal(err)
	}
	norm := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	if !bytes.Equal(norm(want), norm(got)) {
		t.Fatal("mocks/mocks.go is stale — run: go generate ./pkg/embassyports/")
	}
}
