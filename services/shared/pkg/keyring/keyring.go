// Package keyring is the Embassy node's KeyringVault (F-STO-05, FR-N1,
// NFR-X4): one 32-byte secret per purpose (ADR-K01: purposes never share a
// key), sealed on disk with Argon2id(t=3, m=64 MiB, p=2) → AES-256-GCM via
// cryptox, opened in memory only while unlocked.
//
// Private keys never leave the vault: callers ask it to sign, MAC or agree
// on a shared secret. Lock zeroes every buffer it owns. The vault has no
// String/JSON form that contains key material, and it is elog.Redactable.
package keyring

import (
	"context"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"os"
	"slices"
	"sort"
	"sync"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/cryptox"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/crypto"
)

// MinPassphraseLen matches the node setup wizard (plan §3.13, UC-B1).
const MinPassphraseLen = 12

// formatVersion is the plaintext layout inside the sealed blob.
const formatVersion byte = 1

// aad binds the sealed file to its role; a blob sealed for another purpose
// does not open here.
var aad = []byte("embassy-keyring-v1")

// Purposes holds every key the vault generates, in file order.
var Purposes = []embassyports.KeyPurpose{
	embassyports.PurposePeerSigning,
	embassyports.PurposeEnvelope,
	embassyports.PurposeSession,
	embassyports.PurposeWallet,
}

var (
	ErrExists          = errors.New("keyring: vault file already exists")
	ErrNoVault         = errors.New("keyring: no vault file (run node init)")
	ErrPassphraseShort = fmt.Errorf("keyring: passphrase must be at least %d characters", MinPassphraseLen)
	ErrWrongPurpose    = errors.New("keyring: operation not supported for this key purpose")
	ErrCorrupt         = errors.New("keyring: vault contents are malformed")
)

// Vault implements embassyports.IKeyringVault.
type Vault struct {
	path string
	rand io.Reader

	mu       sync.RWMutex
	keys     map[embassyports.KeyPurpose][]byte // nil while locked
	wrapping []byte
	header   cryptox.Sealed
}

var _ embassyports.IKeyringVault = (*Vault)(nil)

// Open binds a vault to its sealed file; it starts locked.
func Open(path string) *Vault { return &Vault{path: path, rand: rand.Reader} }

// Exists reports whether the sealed file is present.
func (v *Vault) Exists() bool {
	_, err := os.Stat(v.path)
	return err == nil
}

// Create generates fresh keys, seals them under passphrase and leaves the
// vault unlocked. It refuses to overwrite an existing vault.
func (v *Vault) Create(_ context.Context, passphrase []byte) error {
	if len(passphrase) < MinPassphraseLen {
		return ErrPassphraseShort
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, err := os.Stat(v.path); err == nil {
		return ErrExists
	}
	keys := make(map[embassyports.KeyPurpose][]byte, len(Purposes))
	for _, p := range Purposes {
		k, err := v.newKey(p)
		if err != nil {
			wipeAll(keys)
			return err
		}
		keys[p] = k
	}
	plain := encode(keys)
	defer wipe(plain)
	sealed, err := cryptox.SealWithPassphrase(passphrase, plain, aad)
	if err != nil {
		wipeAll(keys)
		return err
	}
	if err := atomicfs.WriteFile(v.path, sealed, 0o600); err != nil {
		wipeAll(keys)
		return err
	}
	wipeAll(keys)
	return v.unlock(passphrase, sealed)
}

func (v *Vault) newKey(p embassyports.KeyPurpose) ([]byte, error) {
	if p == embassyports.PurposeWallet {
		// secp256k1 scalars must be in [1, n-1]; GenerateKey guarantees it.
		k, err := ecdsa.GenerateKey(crypto.S256(), v.rand)
		if err != nil {
			return nil, err
		}
		b := crypto.FromECDSA(k)
		zeroBig(k.D)
		return b, nil
	}
	b := make([]byte, 32)
	if _, err := io.ReadFull(v.rand, b); err != nil {
		return nil, err
	}
	return b, nil
}

// UnsealNodeKey opens the sealed file (SDD Table 35). A wrong passphrase
// returns embassyports.ErrPassphraseIncorrect.
func (v *Vault) UnsealNodeKey(_ context.Context, passphrase []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.readVault(passphrase)
}
func (v *Vault) readVault(passphrase []byte) error {
	sealed, err := os.ReadFile(v.path)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNoVault
	}
	if err != nil {
		return err
	}
	return v.unlock(passphrase, sealed)
}
func (v *Vault) unlock(passphrase, sealed []byte) error {
	plain, kek, err := cryptox.UnlockWithPassphrase(passphrase, sealed, aad)
	if errors.Is(err, cryptox.ErrDecrypt) || errors.Is(err, cryptox.ErrWeakPassphrase) {
		return embassyports.ErrPassphraseIncorrect
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	defer wipe(plain)
	keys, err := decode(plain)
	if err != nil {
		wipe(kek)
		return err
	}
	var header cryptox.Sealed
	if err := json.Unmarshal(sealed, &header); err != nil {
		wipe(kek)
		wipeAll(keys)
		return err
	}
	header.Data = nil
	wipe(v.wrapping)
	v.wrapping, v.header = kek, header
	wipeAll(v.keys)
	v.keys = keys
	return nil
}

// Lock zeroes and drops every key.
func (v *Vault) Lock() {
	v.mu.Lock()
	wipeAll(v.keys)
	v.keys = nil
	wipe(v.wrapping)
	v.wrapping = nil
	v.mu.Unlock()
}

// Unlocked reports whether the keys are available.
func (v *Vault) Unlocked() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.keys != nil
}

// ChangePassphrase re-seals the current keys under a new passphrase. The
// old passphrase must open the file.
func (v *Vault) ChangePassphrase(ctx context.Context, oldPass, newPass []byte) error {
	if len(newPass) < MinPassphraseLen {
		return ErrPassphraseShort
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.readVault(oldPass); err != nil {
		return err
	}
	plain := encode(v.keys)
	defer wipe(plain)
	sealed, err := cryptox.SealWithPassphrase(newPass, plain, aad)
	if err != nil {
		return err
	}
	if err := atomicfs.WriteFile(v.path, sealed, 0600); err != nil {
		return err
	}
	return v.unlock(newPass, sealed)
}

// withKey runs fn with the key for p under the read lock. fn must not keep
// the slice.
func (v *Vault) withKey(p embassyports.KeyPurpose, fn func(k []byte) error) error {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if v.keys == nil {
		return embassyports.ErrSealed
	}
	k, ok := v.keys[p]
	if !ok {
		return embassyports.ErrKeyNotFound
	}
	return fn(k)
}

// PublicKey returns the public half: Ed25519 (32 B), X25519 (32 B) or the
// uncompressed secp256k1 key (65 B). The HMAC key has no public half.
func (v *Vault) PublicKey(p embassyports.KeyPurpose) ([]byte, error) {
	var out []byte
	err := v.withKey(p, func(k []byte) error {
		switch p {
		case embassyports.PurposePeerSigning:
			pub, priv, err := cryptox.Ed25519FromSeed(k)
			if err != nil {
				return err
			}
			wipe(priv)
			out = append([]byte(nil), pub...)
		case embassyports.PurposeEnvelope:
			pub, err := cryptox.X25519PublicKey(k)
			if err != nil {
				return err
			}
			out = pub
		case embassyports.PurposeWallet:
			return withECDSA(k, func(priv *ecdsa.PrivateKey) error {
				out = crypto.FromECDSAPub(&priv.PublicKey)
				return nil
			})
		default:
			return ErrWrongPurpose
		}
		return nil
	})
	return out, err
}

// Address is the node wallet's 0x address (EIP-55).
func (v *Vault) Address() (string, error) {
	pub, err := v.PublicKey(embassyports.PurposeWallet)
	if err != nil {
		return "", err
	}
	k, err := crypto.UnmarshalPubkey(pub)
	if err != nil {
		return "", err
	}
	return crypto.PubkeyToAddress(*k).Hex(), nil
}

// Sign signs msg with the key of purpose p (SDD Table 35): Ed25519 with the
// peer key (peer requests and exports, F-FED-01) or HMAC-SHA256 with the
// session key (F-GW-02).
func (v *Vault) Sign(p embassyports.KeyPurpose, msg []byte) ([]byte, error) {
	if p == embassyports.PurposeSession {
		return v.MAC(p, msg)
	}
	if p != embassyports.PurposePeerSigning {
		return nil, ErrWrongPurpose
	}
	var sig []byte
	err := v.withKey(p, func(k []byte) error {
		_, priv, err := cryptox.Ed25519FromSeed(k)
		if err != nil {
			return err
		}
		sig = cryptox.SignEd25519(priv, msg)
		wipe(priv)
		return nil
	})
	return sig, err
}

// MAC is HMAC-SHA256 with the JWT key (F-GW-02).
func (v *Vault) MAC(p embassyports.KeyPurpose, msg []byte) ([]byte, error) {
	if p != embassyports.PurposeSession {
		return nil, ErrWrongPurpose
	}
	var out []byte
	err := v.withKey(p, func(k []byte) error {
		m := hmac.New(sha256.New, k)
		m.Write(msg)
		out = m.Sum(nil)
		return nil
	})
	return out, err
}

// SharedSecret is X25519(envelope key, ephemeralPublicKey); low-order
// points are rejected (F-DLV-04).
func (v *Vault) SharedSecret(ephemeralPublicKey []byte) ([]byte, error) {
	var out []byte
	err := v.withKey(embassyports.PurposeEnvelope, func(k []byte) error {
		s, err := cryptox.X25519(k, ephemeralPublicKey)
		out = s
		return err
	})
	return out, err
}

// SignTransaction signs a 32-byte digest with the secp256k1 wallet key and
// returns [R ‖ S ‖ V] (V ∈ {0,1}) for the single chain signer (F-CHN-02).
func (v *Vault) SignTransaction(digest [32]byte) ([]byte, error) {
	var sig []byte
	err := v.withKey(embassyports.PurposeWallet, func(k []byte) error {
		return withECDSA(k, func(priv *ecdsa.PrivateKey) error {
			var err error
			sig, err = crypto.Sign(digest[:], priv)
			return err
		})
	})
	return sig, err
}

func (v *Vault) String() string   { return "keyring.Vault{redacted}" }
func (v *Vault) GoString() string { return v.String() }

// Format covers %v, %+v, %#v, %s, %x.
func (v *Vault) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, v.String()) }

// MarshalJSON refuses to expose anything but the lock state.
func (v *Vault) MarshalJSON() ([]byte, error) {
	if v.Unlocked() {
		return []byte(`{"unlocked":true}`), nil
	}
	return []byte(`{"unlocked":false}`), nil
}

// LogValue / RedactInLogs: slog and elog print a placeholder.
func (v *Vault) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// RedactInLogs marks the vault as secret for the logger.
func (v *Vault) RedactInLogs() {}

// ─── plaintext layout: version ‖ count ‖ (len(name) ‖ name ‖ len(key) ‖ key)*

func encode(keys map[embassyports.KeyPurpose][]byte) []byte {
	var b []byte
	names := append([]embassyports.KeyPurpose{}, Purposes...)
	for p := range keys {
		if !slices.Contains(Purposes, p) {
			names = append(names, p)
		}
	}
	sort.Slice(names[len(Purposes):], func(i, j int) bool { return names[len(Purposes)+i] < names[len(Purposes)+j] })
	b = append(b, formatVersion, byte(len(names)))
	for _, p := range names {
		k := keys[p]
		b = append(b, byte(len(p)))
		b = append(b, p...)
		b = binary.BigEndian.AppendUint16(b, uint16(len(k)))
		b = append(b, k...)
	}
	return b
}

func decode(b []byte) (map[embassyports.KeyPurpose][]byte, error) {
	if len(b) < 2 || b[0] != formatVersion {
		return nil, ErrCorrupt
	}
	n := int(b[1])
	b = b[2:]
	keys := make(map[embassyports.KeyPurpose][]byte, n)
	for i := 0; i < n; i++ {
		if len(b) < 1 || len(b) < 1+int(b[0])+2 {
			wipeAll(keys)
			return nil, ErrCorrupt
		}
		name := embassyports.KeyPurpose(b[1 : 1+int(b[0])])
		b = b[1+int(b[0]):]
		kl := int(binary.BigEndian.Uint16(b))
		b = b[2:]
		if kl != 32 || len(b) < kl {
			wipeAll(keys)
			return nil, ErrCorrupt
		}
		keys[name] = append([]byte(nil), b[:kl]...)
		b = b[kl:]
	}
	if len(b) != 0 {
		wipeAll(keys)
		return nil, ErrCorrupt
	}
	for _, p := range Purposes {
		if _, ok := keys[p]; !ok {
			wipeAll(keys)
			return nil, ErrCorrupt
		}
	}
	return keys, nil
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// withECDSA parses the secp256k1 scalar k, runs fn and wipes the parsed
// scalar afterwards. fn must not keep priv.
func withECDSA(k []byte, fn func(priv *ecdsa.PrivateKey) error) error {
	priv, err := crypto.ToECDSA(k)
	if err != nil {
		return err
	}
	defer zeroBig(priv.D)
	return fn(priv)
}

// zeroBig overwrites the words of b before resetting it. b.SetInt64(0) alone
// only shortens the slice: the scalar's words stay in the backing array on
// the heap until it is reused or collected.
func zeroBig(b *big.Int) {
	if b == nil {
		return
	}
	w := b.Bits()
	for i := range w {
		w[i] = 0
	}
	b.SetInt64(0)
}

func wipeAll(keys map[embassyports.KeyPurpose][]byte) {
	for _, k := range keys {
		wipe(k)
	}
}
