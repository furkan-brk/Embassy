package keyring

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/cryptox"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/crypto"
)

var ctx = context.Background()

const pass = "correct horse battery"

func newVault(t *testing.T) (*Vault, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "keyring.seal")
	v := Open(path)
	if err := v.Create(ctx, []byte(pass)); err != nil {
		t.Fatal(err)
	}
	return v, path
}

func TestCreateUnlockLock(t *testing.T) {
	v, path := newVault(t)
	if !v.Unlocked() {
		t.Fatal("Create must leave the vault unlocked")
	}
	pub1, err := v.PublicKey(embassyports.PurposePeerSigning)
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if v.Unlocked() {
		t.Fatal("still unlocked")
	}
	if _, err := v.Sign(embassyports.PurposePeerSigning, []byte("m")); !errors.Is(err, embassyports.ErrSealed) {
		t.Fatalf("locked sign err = %v", err)
	}

	// A fresh process opening the same file gets the same keys.
	v2 := Open(path)
	if err := v2.UnsealNodeKey(ctx, []byte(pass)); err != nil {
		t.Fatal(err)
	}
	pub2, _ := v2.PublicKey(embassyports.PurposePeerSigning)
	if !bytes.Equal(pub1, pub2) {
		t.Fatal("keys changed across unlock")
	}
}

func TestWrongPassphrase(t *testing.T) {
	_, path := newVault(t)
	v := Open(path)
	if err := v.UnsealNodeKey(ctx, []byte("wrong passphrase!!")); !errors.Is(err, embassyports.ErrPassphraseIncorrect) {
		t.Fatalf("err = %v, want ErrPassphraseIncorrect", err)
	}
	if err := v.UnsealNodeKey(ctx, nil); !errors.Is(err, embassyports.ErrPassphraseIncorrect) {
		t.Fatalf("empty passphrase err = %v", err)
	}
	if v.Unlocked() {
		t.Fatal("unlocked with a wrong passphrase")
	}
}

func TestCreateGuards(t *testing.T) {
	v, path := newVault(t)
	if err := v.Create(ctx, []byte(pass)); !errors.Is(err, ErrExists) {
		t.Fatalf("second create err = %v", err)
	}
	if err := Open(filepath.Join(filepath.Dir(path), "other")).Create(ctx, []byte("short")); !errors.Is(err, ErrPassphraseShort) {
		t.Fatalf("short passphrase err = %v", err)
	}
	if err := Open(filepath.Join(t.TempDir(), "none")).UnsealNodeKey(ctx, []byte(pass)); !errors.Is(err, ErrNoVault) {
		t.Fatalf("missing file err = %v", err)
	}
}

func TestTamperedFileDoesNotOpen(t *testing.T) {
	_, path := newVault(t)
	raw, _ := os.ReadFile(path)
	var s cryptox.Sealed
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	s.Data[len(s.Data)-1] ^= 1
	tampered, _ := json.Marshal(s)
	_ = os.WriteFile(path, tampered, 0o600)
	if err := Open(path).UnsealNodeKey(ctx, []byte(pass)); !errors.Is(err, embassyports.ErrPassphraseIncorrect) {
		t.Fatalf("err = %v", err)
	}
}

func TestOperations(t *testing.T) {
	v, _ := newVault(t)
	msg := []byte("peer/v1 request")

	// Ed25519
	sig, err := v.Sign(embassyports.PurposePeerSigning, msg)
	if err != nil {
		t.Fatal(err)
	}
	edPub, _ := v.PublicKey(embassyports.PurposePeerSigning)
	if !ed25519.Verify(edPub, msg, sig) {
		t.Fatal("ed25519 signature does not verify")
	}

	// HMAC
	m1, _ := v.MAC(embassyports.PurposeSession, msg)
	m2, _ := v.MAC(embassyports.PurposeSession, msg)
	if len(m1) != 32 || !bytes.Equal(m1, m2) {
		t.Fatal("MAC not deterministic 32 bytes")
	}

	// X25519 agreement is symmetric.
	peerPriv, peerPub, _ := cryptox.NewX25519()
	ours, err := v.SharedSecret(peerPub)
	if err != nil {
		t.Fatal(err)
	}
	xPub, _ := v.PublicKey(embassyports.PurposeEnvelope)
	theirs, _ := cryptox.X25519(peerPriv, xPub)
	if !bytes.Equal(ours, theirs) {
		t.Fatal("shared secret mismatch")
	}
	if _, err := v.SharedSecret(make([]byte, 32)); err == nil {
		t.Fatal("low-order point accepted")
	}

	// secp256k1: the signature recovers to the vault's address.
	digest := sha256.Sum256(msg)
	txSig, err := v.SignTransaction(digest)
	if err != nil || len(txSig) != 65 {
		t.Fatalf("sig len %d, %v", len(txSig), err)
	}
	recovered, err := crypto.SigToPub(digest[:], txSig)
	if err != nil {
		t.Fatal(err)
	}
	addr, _ := v.Address()
	if crypto.PubkeyToAddress(*recovered).Hex() != addr {
		t.Fatal("recovered address mismatch")
	}

	// Purposes are not interchangeable (ADR-K01).
	// Sign with the session purpose is the session HMAC (SDD Table 35), never
	// the peer key.
	if got, err := v.Sign(embassyports.PurposeSession, msg); err != nil {
		t.Errorf("sign with session key: %v", err)
	} else if want, _ := v.MAC(embassyports.PurposeSession, msg); string(got) != string(want) {
		t.Error("Sign(session) must equal MAC(session)")
	}
	if _, err := v.MAC(embassyports.PurposePeerSigning, msg); !errors.Is(err, ErrWrongPurpose) {
		t.Errorf("mac with peer key: %v", err)
	}
	if _, err := v.PublicKey(embassyports.PurposeSession); !errors.Is(err, ErrWrongPurpose) {
		t.Errorf("jwt public key: %v", err)
	}
	if _, err := v.Sign("nope", msg); !errors.Is(err, ErrWrongPurpose) {
		t.Errorf("unknown purpose: %v", err)
	}
}

func TestChangePassphrase(t *testing.T) {
	v, path := newVault(t)
	before, _ := v.Address()
	newPass := []byte("a much longer new passphrase")
	if err := v.ChangePassphrase(ctx, []byte("wrong passphrase!!"), newPass); !errors.Is(err, embassyports.ErrPassphraseIncorrect) {
		t.Fatalf("err = %v", err)
	}
	if err := v.ChangePassphrase(ctx, []byte(pass), newPass); err != nil {
		t.Fatal(err)
	}
	v2 := Open(path)
	if err := v2.UnsealNodeKey(ctx, []byte(pass)); !errors.Is(err, embassyports.ErrPassphraseIncorrect) {
		t.Fatal("old passphrase still opens the vault")
	}
	if err := v2.UnsealNodeKey(ctx, newPass); err != nil {
		t.Fatal(err)
	}
	after, _ := v2.Address()
	if before != after {
		t.Fatal("keys changed")
	}
}

// Private key bytes appear in no output: the sealed file, any fmt verb,
// JSON, slog and elog. After Lock the buffers the vault held are zero.
func TestKeysNeverLeak(t *testing.T) {
	v, path := newVault(t)

	v.mu.RLock()
	held := map[embassyports.KeyPurpose][]byte{}
	var needles [][]byte
	for p, k := range v.keys {
		held[p] = k // same backing array the vault owns
		needles = append(needles, append([]byte(nil), k...))
	}
	v.mu.RUnlock()
	if len(needles) != len(Purposes) {
		t.Fatalf("held %d keys", len(needles))
	}

	var outputs [][]byte
	sealed, _ := os.ReadFile(path)
	outputs = append(outputs, sealed)
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%x", "%q"} {
		outputs = append(outputs, []byte(fmt.Sprintf(verb, v)))
	}
	js, _ := json.Marshal(map[string]any{"vault": v})
	outputs = append(outputs, js)

	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("vault", "v", v, "keyring", v)
	elog.New(&buf, elog.Options{Subsystem: "test", Level: slog.LevelDebug}).Info("vault", "vault", v, "anything", v)
	outputs = append(outputs, buf.Bytes())

	for _, out := range outputs {
		for _, k := range needles {
			if bytes.Contains(out, k) || bytes.Contains(bytes.ToLower(out), []byte(hex.EncodeToString(k))) {
				t.Fatalf("key material leaked in %q", out)
			}
		}
	}
	if !strings.Contains(buf.String(), "REDACTED") {
		t.Fatalf("log did not redact: %s", buf.String())
	}

	v.Lock()
	for p, k := range held {
		if !bytes.Equal(k, make([]byte, len(k))) {
			t.Errorf("%s buffer not zeroed after Lock", p)
		}
	}
}

func TestConcurrentUse(t *testing.T) {
	v, _ := newVault(t)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i == 15 {
				v.Lock()
				return
			}
			_, err := v.Sign(embassyports.PurposePeerSigning, []byte{byte(i)})
			if err != nil && !errors.Is(err, embassyports.ErrSealed) {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
}

func TestDecodeRejectsMalformed(t *testing.T) {
	good := encode(map[embassyports.KeyPurpose][]byte{
		embassyports.PurposePeerSigning: make([]byte, 32), embassyports.PurposeEnvelope: make([]byte, 32),
		embassyports.PurposeSession: make([]byte, 32), embassyports.PurposeWallet: make([]byte, 32),
	})
	if _, err := decode(good); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{
		"empty":     {},
		"version":   append([]byte{9}, good[1:]...),
		"truncated": good[:len(good)-1],
		"trailing":  append(append([]byte(nil), good...), 0),
		"missing":   {formatVersion, 0},
	} {
		if _, err := decode(b); !errors.Is(err, ErrCorrupt) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// The parsed secp256k1 scalar is wiped word by word, not only shortened:
// big.Int.SetInt64(0) leaves the old words in the backing array (F-STO-05
// zeroize guarantee).
func TestWalletScalarWipedAfterUse(t *testing.T) {
	k, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	raw := crypto.FromECDSA(k)
	var words []big.Word
	if err := withECDSA(raw, func(priv *ecdsa.PrivateKey) error {
		words = priv.D.Bits()[:cap(priv.D.Bits())]
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for i, w := range words {
		if w != 0 {
			t.Fatalf("scalar word %d survived: %x", i, w)
		}
	}

	b := new(big.Int).SetBytes(raw)
	words = b.Bits()[:cap(b.Bits())]
	zeroBig(b)
	if b.Sign() != 0 {
		t.Fatal("zeroBig left a non-zero value")
	}
	for i, w := range words {
		if w != 0 {
			t.Fatalf("zeroBig word %d survived", i)
		}
	}
	zeroBig(nil) // no panic

	// The vault still signs and derives the address through withECDSA.
	v, _ := newVault(t)
	digest := sha256.Sum256([]byte("tx"))
	sig, err := v.SignTransaction(digest)
	if err != nil || len(sig) != 65 {
		t.Fatalf("sign: %v %d", err, len(sig))
	}
	pub, err := crypto.SigToPub(digest[:], sig)
	if err != nil {
		t.Fatal(err)
	}
	addr, _ := v.Address()
	if crypto.PubkeyToAddress(*pub).Hex() != addr {
		t.Fatal("signature does not recover to the vault address")
	}
}

func TestVault_RotateKeys(t *testing.T) {
	ctx := context.Background()
	v := Open(filepath.Join(t.TempDir(), "k.vault"))
	if _, err := v.RotateKeys(ctx, embassyports.RotationScheduled); !errors.Is(err, embassyports.ErrSealed) {
		t.Fatalf("sealed: %v", err)
	}
	if err := v.Create(ctx, []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	wallet, _ := v.Address()
	old, _ := v.PublicKey(embassyports.PurposeEnvelope)
	if err := v.EnsureArchive(); err != nil {
		t.Fatal(err)
	}
	sealed, err := v.Archive([]byte("verified"), []byte("report"), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.RotateKeys(ctx, embassyports.RotationScheduled); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Envelope(1, nil); err != nil || string(got) != string(old) {
		t.Fatal("grace key missing")
	}
	if _, err := v.RotateKeys(ctx, embassyports.RotationCompromised); err != nil {
		t.Fatalf("unsealed: %v", err)
	}
	v.Lock()
	if err := v.UnsealNodeKey(ctx, []byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Address(); got != wallet {
		t.Fatal("changed wallet")
	}
	if _, err := v.Envelope(2, nil); err == nil {
		t.Fatal("revoked key survived restart")
	}
	if plain, err := v.Archive(sealed, []byte("report"), true); err != nil || string(plain) != "verified" {
		t.Fatal("archive lost")
	}
}
