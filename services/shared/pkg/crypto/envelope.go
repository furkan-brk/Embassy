// Package crypto provides envelope encryption for secrets stored at rest —
// currently the per-toolset API credentials the MCP bridge holds on behalf of
// toolset owners (pkg/models.ToolSet.CredentialEnc).
//
// The scheme is AES-256-GCM with a random 12-byte nonce prepended to the
// ciphertext, the whole blob base64 (std) encoded. The master key comes from
// the TOOLSET_ENCRYPTION_KEY env var; any-length input is normalised to 32
// bytes via SHA-256 so operators can use a human-typed passphrase or a raw
// 32-byte key interchangeably.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
)

// ErrNoKey is returned when encryption/decryption is attempted with an empty
// master key. Callers that store secrets MUST treat this as fatal config —
// silently storing plaintext would be worse than failing.
var ErrNoKey = errors.New("crypto: empty master key")

// ErrMalformed is returned when a ciphertext is too short or not valid base64.
var ErrMalformed = errors.New("crypto: malformed ciphertext")

// normaliseKey derives a fixed 32-byte AES-256 key from arbitrary master key
// material. A raw 32-byte key hashes to a stable 32-byte key; a passphrase does
// the same. Either way the result is deterministic for a given input.
func normaliseKey(master string) [32]byte {
	return sha256.Sum256([]byte(master))
}

// Encrypt seals plaintext with AES-256-GCM under master, returning a base64
// std-encoded (nonce || ciphertext || tag) blob. Empty plaintext is allowed
// (encrypts to a non-empty blob); empty master is an error.
func Encrypt(plaintext, master string) (string, error) {
	if master == "" {
		return "", ErrNoKey
	}
	key := normaliseKey(master)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt reverses Encrypt. A wrong key or tampered blob yields an error (GCM
// authentication failure) rather than garbage.
func Decrypt(encoded, master string) (string, error) {
	if master == "" {
		return "", ErrNoKey
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrMalformed
	}
	key := normaliseKey(master)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", ErrMalformed
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// DecryptWithKeys opens encoded with the first key that authenticates it and
// returns the plaintext together with that key's index in keys (empty keys are
// skipped but still count toward the index). It is how a service reads data
// across a master-key rotation: pass the current key first and the previous ones
// after it. When none opens the blob, the error is the one from the first
// non-empty key; ErrNoKey if every key is empty. The ciphertext and the keys
// never appear in the error.
func DecryptWithKeys(encoded string, keys ...string) (string, int, error) {
	var first error
	for i, key := range keys {
		if key == "" {
			continue
		}
		plain, err := Decrypt(encoded, key)
		if err == nil {
			return plain, i, nil
		}
		if first == nil {
			first = err
		}
	}
	if first == nil {
		first = ErrNoKey
	}
	return "", -1, first
}
