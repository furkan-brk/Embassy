// Package cryptox wraps the cryptographic primitives the Embassy node is
// allowed to use (plan §7, SDD Table 9, F-FND-05). It composes standard
// library and golang.org/x/crypto primitives with the plan's fixed
// parameters; it implements no algorithm of its own.
//
//	key storage : Argon2id(t=3, m=64 MiB, p=2, 16 B salt) → KEK → AES-256-GCM (12 B nonce)
//	signatures  : Ed25519 (peer API, F-FED-01)
//	agreement   : X25519 (envelopes)
//	derivation  : HKDF-SHA256
package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
)

// Argon2id parameters fixed by plan §7.
const (
	ArgonTime    uint32 = 3
	ArgonMemory  uint32 = 64 * 1024 // KiB = 64 MiB
	ArgonThreads uint8  = 2
	SaltSize            = 16
	KeySize             = 32 // AES-256 and X25519
	NonceSize           = 12 // AES-GCM
)

// Errors returned by Open; they never say which part failed beyond this.
var (
	ErrDecrypt        = errors.New("cryptox: decryption failed (wrong key/passphrase or tampered data)")
	ErrBadSealed      = errors.New("cryptox: sealed blob is malformed")
	ErrWeakPassphrase = errors.New("cryptox: passphrase is empty")
	ErrLowOrderPoint  = errors.New("cryptox: X25519 produced an all-zero shared secret")
)

// DeriveKEK stretches a passphrase into a 32-byte key-encryption key with the
// plan's Argon2id parameters.
func DeriveKEK(passphrase, salt []byte) ([]byte, error) {
	if len(passphrase) == 0 {
		return nil, ErrWeakPassphrase
	}
	if len(salt) != SaltSize {
		return nil, fmt.Errorf("cryptox: salt must be %d bytes, got %d", SaltSize, len(salt))
	}
	return argon2.IDKey(passphrase, salt, ArgonTime, ArgonMemory, ArgonThreads, KeySize), nil
}

// SealWithKey encrypts plaintext with AES-256-GCM under key and a fresh random
// nonce; aad is authenticated but not encrypted. Output: nonce ‖ ciphertext.
func SealWithKey(key, plaintext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// OpenWithKey reverses SealWithKey.
func OpenWithKey(key, sealed, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(sealed) < NonceSize+gcm.Overhead() {
		return nil, ErrBadSealed
	}
	pt, err := gcm.Open(nil, sealed[:NonceSize], sealed[NonceSize:], aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return pt, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("cryptox: AES-256 key must be %d bytes, got %d", KeySize, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithNonceSize(block, NonceSize)
}

// Sealed is the on-disk form of passphrase-protected data (KeyringVault,
// F-STO-05): the KDF parameters travel with the blob so a later parameter
// change can still open old files.
type Sealed struct {
	V       int    `json:"v"`
	KDF     string `json:"kdf"`
	Time    uint32 `json:"t"`
	Memory  uint32 `json:"m"`
	Threads uint8  `json:"p"`
	Salt    []byte `json:"salt"`
	Data    []byte `json:"data"` // nonce ‖ AES-256-GCM ciphertext
}

// SealWithPassphrase derives a KEK from passphrase (fresh salt) and seals
// plaintext under it. aad binds the blob to its purpose (e.g. "jwt-hmac").
func SealWithPassphrase(passphrase, plaintext, aad []byte) ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	kek, err := DeriveKEK(passphrase, salt)
	if err != nil {
		return nil, err
	}
	defer wipe(kek)
	data, err := SealWithKey(kek, plaintext, aad)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Sealed{V: 1, KDF: "argon2id", Time: ArgonTime, Memory: ArgonMemory, Threads: ArgonThreads, Salt: salt, Data: data})
}

// OpenWithPassphrase reverses SealWithPassphrase. A wrong passphrase and a
// tampered blob both return ErrDecrypt.
func OpenWithPassphrase(passphrase, blob, aad []byte) ([]byte, error) {
	plain, kek, err := UnlockWithPassphrase(passphrase, blob, aad)
	wipe(kek)
	return plain, err
}

// UnlockWithPassphrase also returns the derived key for an unlocked vault.
// Callers must wipe it on lock. KDF parameters are validated before use.
func UnlockWithPassphrase(passphrase, blob, aad []byte) ([]byte, []byte, error) {
	var s Sealed
	if err := json.Unmarshal(blob, &s); err != nil || s.V != 1 || s.KDF != "argon2id" || len(s.Salt) != SaltSize {
		return nil, nil, ErrBadSealed
	}
	// Refuse parameters that would let a crafted file force a cheap KDF or
	// exhaust memory.
	if s.Time < 1 || s.Time > 10 || s.Memory < 19*1024 || s.Memory > 1024*1024 || s.Threads < 1 || s.Threads > 16 {
		return nil, nil, ErrBadSealed
	}
	if len(passphrase) == 0 {
		return nil, nil, ErrWeakPassphrase
	}
	kek := argon2.IDKey(passphrase, s.Salt, s.Time, s.Memory, s.Threads, KeySize)
	plain, err := OpenWithKey(kek, s.Data, aad)
	if err != nil {
		wipe(kek)
		return nil, nil, err
	}
	return plain, kek, nil
}

// NewEd25519 returns a fresh Ed25519 key pair.
func NewEd25519() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// Ed25519FromSeed returns the key pair for a 32-byte seed (RFC 8032).
func Ed25519FromSeed(seed []byte) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, nil, fmt.Errorf("cryptox: Ed25519 seed must be %d bytes", ed25519.SeedSize)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	return priv.Public().(ed25519.PublicKey), priv, nil
}

// SignEd25519 signs msg.
func SignEd25519(priv ed25519.PrivateKey, msg []byte) []byte { return ed25519.Sign(priv, msg) }

// VerifyEd25519 reports whether sig is a valid signature of msg by pub; a key
// of the wrong length is simply invalid.
func VerifyEd25519(pub ed25519.PublicKey, msg, sig []byte) bool {
	if len(pub) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(pub, msg, sig)
}

// NewX25519 returns a fresh X25519 key pair (private scalar, public point).
func NewX25519() (priv, pub []byte, err error) {
	priv = make([]byte, curve25519.ScalarSize)
	if _, err := io.ReadFull(rand.Reader, priv); err != nil {
		return nil, nil, err
	}
	pub, err = curve25519.X25519(priv, curve25519.Basepoint)
	if err != nil {
		return nil, nil, err
	}
	return priv, pub, nil
}

// X25519PublicKey returns the public point for a private scalar.
func X25519PublicKey(priv []byte) ([]byte, error) {
	return curve25519.X25519(priv, curve25519.Basepoint)
}

// X25519 computes the shared secret, refusing the all-zero output a
// low-order peer point produces (RFC 7748 §6.1).
func X25519(priv, peerPub []byte) ([]byte, error) {
	out, err := curve25519.X25519(priv, peerPub)
	if err != nil {
		return nil, ErrLowOrderPoint
	}
	var zero [curve25519.PointSize]byte
	if subtle.ConstantTimeCompare(out, zero[:]) == 1 {
		return nil, ErrLowOrderPoint
	}
	return out, nil
}

// HKDF derives n bytes with HKDF-SHA256 (RFC 5869).
func HKDF(secret, salt, info []byte, n int) ([]byte, error) {
	if n <= 0 || n > 255*sha256.Size {
		return nil, fmt.Errorf("cryptox: HKDF length %d out of range", n)
	}
	out := make([]byte, n)
	if _, err := io.ReadFull(hkdf.New(sha256.New, secret, salt, info), out); err != nil {
		return nil, err
	}
	return out, nil
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
