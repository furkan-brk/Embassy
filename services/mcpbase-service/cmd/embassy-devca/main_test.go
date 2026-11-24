package main

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
)

func TestRunIssuesLeavesTheNodeEdgeAccepts(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir, []string{"node-a", "node-b"}, []string{"10.0.0.5"}, 30, time.Now()); err != nil {
		t.Fatalf("run: %v", err)
	}

	caPEM, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("ca.pem not parsable")
	}

	// The node loads its leaf exactly as mcpbase does with EMBASSY_TLS_CERT/KEY.
	cfg, err := gateway.LoadTLSConfig(filepath.Join(dir, "node-b.pem"), filepath.Join(dir, "node-b-key.pem"))
	if err != nil {
		t.Fatalf("LoadTLSConfig: %v", err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	srv.TLS = cfg
	srv.StartTLS()
	defer srv.Close()

	for _, name := range []string{"node-b", "embassy-node-b", "localhost"} {
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: name, MinVersion: tls.VersionTLS12}}}
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatalf("TLS as %q against the dev CA: %v", name, err)
		}
		resp.Body.Close()
	}

	// A name not on the certificate is refused.
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "node-a"}}}
	if _, err := client.Get(srv.URL); err == nil {
		t.Fatal("node-b's certificate was accepted for node-a")
	}
}

func TestRunReusesTheCA(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir, []string{"node-a"}, nil, 30, time.Now()); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err := run(dir, []string{"node-b"}, nil, 30, time.Now()); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if string(first) != string(second) {
		t.Fatal("a second run replaced the CA; existing node certificates would stop verifying")
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		nodes []string
		days  int
	}{
		{"no nodes", nil, 30},
		{"zero days", []string{"node-a"}, 0},
		{"path in name", []string{"../evil"}, 30},
		{"reserved name", []string{"ca"}, 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := run(t.TempDir(), tc.nodes, nil, tc.days, time.Now()); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestRunRefusesAnExpiredCA(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir, []string{"node-a"}, nil, 30, time.Now().AddDate(-6, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, []string{"node-a"}, nil, 30, time.Now()); err == nil {
		t.Fatal("an expired dev CA was reused")
	}
}
