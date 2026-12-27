// X25519 key pairs, and sealing the private key.

package embassycrypto

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	sharedcrypto "github.com/agenttale/shared/pkg/crypto"
	"golang.org/x/crypto/curve25519"
)

// PublicKey is an X25519 public key — the bytes32 encPubKey of
// EmbassyRegistry.Node (ADR §3.1), byte for byte.
type PublicKey [32]byte

// PrivateKey is an X25519 private key. It never prints: every fmt verb
// renders a redacted placeholder, so a stray log line cannot leak it.
type PrivateKey [32]byte

// ErrKeyRecord: a sealed private-key record failed to decode, or names a
// different key version than the caller expected.
var ErrKeyRecord = errors.New("embassycrypto: invalid sealed key record")

// GenerateKey draws a new X25519 private key from r (nil → crypto/rand).
func GenerateKey(r io.Reader) (PrivateKey, error) {
	var k PrivateKey
	if r == nil {
		r = rand.Reader
	}
	if _, err := io.ReadFull(r, k[:]); err != nil {
		return k, fmt.Errorf("embassycrypto: key generation: %w", err)
	}
	return k, nil
}

// Public returns X25519(k, basepoint) — the value registered on-chain.
func (k PrivateKey) Public() (PublicKey, error) {
	var p PublicKey
	out, err := curve25519.X25519(k[:], curve25519.Basepoint)
	if err != nil {
		return p, err
	}
	copy(p[:], out)
	return p, nil
}

// Destroy zeroes the key in place.
func (k *PrivateKey) Destroy() { clear(k[:]) }

// Format implements fmt.Formatter so %v/%s/%x/%q/%#v never reveal the key.
func (k PrivateKey) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, "embassycrypto.PrivateKey(redacted)")
}

// String returns the redacted placeholder.
func (k PrivateKey) String() string { return "embassycrypto.PrivateKey(redacted)" }

// Hex is the 0x-prefixed lower-case hex form (as stored on-chain and in logs).
func (p PublicKey) Hex() string { return "0x" + hex.EncodeToString(p[:]) }

// ParsePublicKey accepts 64 hex characters, with or without 0x.
func ParsePublicKey(s string) (PublicKey, error) {
	var p PublicKey
	b, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X"))
	if err != nil || len(b) != 32 {
		return p, fmt.Errorf("embassycrypto: public key must be 32 hex bytes")
	}
	copy(p[:], b)
	return p, nil
}

const keyRecordPrefix = "embassy-x25519:v1:"

// SealPrivateKey encrypts priv for storage at rest with the shared AES-GCM
// envelope (shared/pkg/crypto). kek is the key-encryption key, which must NOT
// live next to the database (ADR §6.3) — e.g. EMBASSY_KEY_ENCRYPTION_KEY from
// env/secret. keyVersion is sealed together with the key so a row swapped to
// another version is rejected by OpenPrivateKey.
func SealPrivateKey(priv PrivateKey, keyVersion uint32, kek string) (string, error) {
	plain := keyRecordPrefix + strconv.FormatUint(uint64(keyVersion), 10) + ":" + hex.EncodeToString(priv[:])
	return sharedcrypto.Encrypt(plain, kek)
}

// OpenPrivateKey reverses SealPrivateKey and checks the sealed key version.
func OpenPrivateKey(sealed string, keyVersion uint32, kek string) (PrivateKey, error) {
	var k PrivateKey
	plain, err := sharedcrypto.Decrypt(sealed, kek)
	if err != nil {
		return k, err
	}
	rest, ok := strings.CutPrefix(plain, keyRecordPrefix)
	if !ok {
		return k, ErrKeyRecord
	}
	ver, hexKey, ok := strings.Cut(rest, ":")
	if !ok || ver != strconv.FormatUint(uint64(keyVersion), 10) {
		return k, ErrKeyRecord
	}
	b, err := hex.DecodeString(hexKey)
	if err != nil || len(b) != 32 {
		return k, ErrKeyRecord
	}
	copy(k[:], b)
	clear(b)
	return k, nil
}
