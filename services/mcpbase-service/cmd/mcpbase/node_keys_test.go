package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const devPass = "correct-horse-battery-staple"

func clearKeyEnv(t *testing.T) {
	for _, k := range []string{"EMBASSY_ENV", "APP_ENV", "MCP_ENV", "EMBASSY_DEV_KEYS", "EMBASSY_KEYRING_PASSPHRASE",
		"EMBASSY_JWT_SECRET", "EMBASSY_UPSTREAM_AUTH_VALUE", "EMBASSY_UPSTREAM_AUTH_HEADER", "EMBASSY_UPSTREAM_BEARER"} {
		t.Setenv(k, "")
	}
}

// ADR-K01 §5 / ADR-K14: the passphrase is taken from the environment only on
// a non-production dev node; in production it is a start-up error.
func TestOpenKeys_EnvPassphraseOnlyInDevMode(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, env, dev string
		wantErr        bool
	}{
		{"no dev flag", "", "", true},
		{"production", "prod", "true", true},
		{"dev", "", "true", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearKeyEnv(t)
			t.Setenv("EMBASSY_ENV", tc.env)
			t.Setenv("EMBASSY_DEV_KEYS", tc.dev)
			t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
			n, _ := newNodeAPI()
			err := n.openKeys(ctx, t.TempDir())
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && !n.wizard.Vault().Unlocked() {
				t.Fatal("dev passphrase did not open the vault")
			}
		})
	}
}

// Without a passphrase the vault stays locked; a second dev start unlocks
// the vault created by the first one (same operator address).
func TestOpenKeys_LockedByDefaultAndReopened(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	dir := t.TempDir()
	n, _ := newNodeAPI()
	if err := n.openKeys(ctx, dir); err != nil || n.wizard.Vault().Unlocked() {
		t.Fatalf("default start: %v unlocked=%v", err, n.wizard.Vault().Unlocked())
	}
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
	n1, _ := newNodeAPI()
	if err := n1.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	a1, _ := n1.wizard.Vault().Address()
	n2, _ := newNodeAPI()
	if err := n2.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	a2, _ := n2.wizard.Vault().Address()
	if a1 == "" || a1 != a2 {
		t.Fatalf("vault not reopened: %q vs %q", a1, a2)
	}
	if _, err := os.Stat(filepath.Join(dir, "node", "keyring.vault")); err != nil {
		t.Fatalf("vault file: %v", err)
	}
}

// F-MCP-04: an env upstream credential is sealed into the store when the
// vault opens and is never written to disk in plain text.
func TestOpenKeys_SealsEnvUpstreamCredential(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
	t.Setenv("EMBASSY_UPSTREAM_BEARER", "plain-upstream-token-42")
	dir := t.TempDir()
	n, _ := newNodeAPI()
	if err := n.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	got, err := n.creds.Get(ctx, upstreamServiceID)
	if err != nil || got.Empty() {
		t.Fatalf("credential not sealed: %v", err)
	}
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			if raw, _ := os.ReadFile(p); strings.Contains(string(raw), "plain-upstream-token-42") {
				t.Errorf("%s holds the upstream token in plain text", p)
			}
		}
		return nil
	})
}

// F-GW-02: production refuses EMBASSY_JWT_SECRET and, with a locked vault,
// has no key at all (no random fallback); dev falls back while locked and
// switches to the vault key once it opens.
func TestJWTKeys_ProductionFailsClosed(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("EMBASSY_ENV", "prod")
	t.Setenv("EMBASSY_JWT_SECRET", strings.Repeat("k", minJWTSecretBytes))
	n, _ := newNodeAPI()
	_ = n.openKeys(ctx, t.TempDir())
	if _, _, err := n.jwtKeys(); err == nil {
		t.Fatal("production accepted EMBASSY_JWT_SECRET")
	}
	t.Setenv("EMBASSY_JWT_SECRET", "")
	_, prov, err := n.jwtKeys()
	if err != nil || prov == nil {
		t.Fatalf("prod provider: %v", err)
	}
	if _, err := prov(); err == nil {
		t.Fatal("locked vault produced a JWT key in production")
	}

	clearKeyEnv(t)
	dir := t.TempDir()
	dn, _ := newNodeAPI()
	_ = dn.openKeys(ctx, dir)
	_, dprov, _ := dn.jwtKeys()
	locked, err := dprov()
	if err != nil || len(locked) != minJWTSecretBytes {
		t.Fatalf("dev fallback: %v", err)
	}
	if err := dn.wizard.Vault().Create(ctx, []byte(devPass)); err != nil {
		t.Fatal(err)
	}
	open, _ := dprov()
	if string(open) == string(locked) {
		t.Fatal("dev provider kept the random key after the vault opened")
	}
}
