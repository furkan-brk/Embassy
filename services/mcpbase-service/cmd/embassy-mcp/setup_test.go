package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
)

func testCA(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestInstall(t *testing.T) {
	ca := testCA(t)
	// The mark inside the program text must not win over the appended one.
	download := bytes.Join([][]byte{[]byte("program"), caMark, []byte("more program"), caMark, ca}, nil)
	if !bytes.Equal(embeddedCA(download), ca) {
		t.Fatal("wrong certificate")
	}
	src := filepath.Join(t.TempDir(), "embassy-mcp-setup.exe")
	dir := filepath.Join(t.TempDir(), "Embassy", "MCP")
	if err := os.WriteFile(src, download, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second run replaces the first copy
		target, err := install(src, dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(target)
		if err != nil || !bytes.Equal(got, download) || filepath.Base(target) != "embassy-mcp.exe" {
			t.Fatal(target, err)
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatal("left files behind", files)
	}
	if err := os.WriteFile(src, []byte("program without a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := install(src, dir); err == nil {
		t.Fatal("installed without a certificate")
	}
}
