// Package embassycrypto is the payload encryption of the chain federation
// (docs/mimari/rfc/zincir-federasyonu.md §6.1, E9 #16): an ECIES envelope over
// X25519 + HKDF-SHA256 + XChaCha20-Poly1305 whose additional data is built by
// the RECIPIENT from on-chain job data, never from the envelope.
//
// Envelope layout (fixed binary, ADR §6.1):
//
//	v(1) ‖ keyVersion(4, big-endian) ‖ ephPub(32) ‖ nonce(24) ‖ ciphertext
//
// The ciphertext seals len(plaintext) (uint32 BE) ‖ plaintext ‖ zero padding,
// sized so the whole envelope is a power of two of at least 1 KiB. The padding
// lives inside the AEAD, so it is authenticated and the on-chain payloadSize
// (= len(envelope)) leaks only the size bucket. payloadHash = keccak256(envelope).
//
// Key derivation:
//
//	shared = X25519(eph_priv, recipient_pub)       // rejects low-order points
//	key    = HKDF-SHA256(shared, salt = eph_pub ‖ recipient_pub, info = "agenttale-embassy-v1")
//
// Nothing produced here is ever written on-chain except PayloadHash(envelope),
// the random blob id and len(envelope) — see embassyblob.OnChainRef.
package embassycrypto

import (
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/bits"

	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
)

const (
	// Version is the envelope format version (the leading byte, also in AAD).
	Version byte = 1
	// HKDFInfo is the HKDF info string (ADR §6.1).
	HKDFInfo = "agenttale-embassy-v1"

	// HeaderSize = v(1) + keyVersion(4) + ephPub(32) + nonce(24).
	HeaderSize = 1 + 4 + 32 + chacha20poly1305.NonceSizeX
	// Overhead is everything in an envelope that is not plaintext or padding:
	// header, the inner uint32 length prefix and the Poly1305 tag.
	Overhead = HeaderSize + 4 + chacha20poly1305.Overhead

	// MinEnvelopeSize is the smallest size bucket (1 KiB, ADR §6.1).
	MinEnvelopeSize = 1 << 10
	// MaxEnvelopeSize is the largest bucket representable as the on-chain
	// uint32 payloadSize. Operational limits (EMBASSY_MAX_BLOB_BYTES, 8 MiB by
	// default) are far smaller and are enforced by the callers.
	MaxEnvelopeSize = 1 << 31
	// MaxPlaintextSize is the largest plaintext that fits MaxEnvelopeSize.
	MaxPlaintextSize = MaxEnvelopeSize - Overhead
)

var (
	// ErrMalformed: the bytes are not a well-formed envelope (size, bucket,
	// inner framing).
	ErrMalformed = errors.New("embassycrypto: malformed envelope")
	// ErrVersion: unknown envelope version.
	ErrVersion = errors.New("embassycrypto: unsupported envelope version")
	// ErrKeyVersion: the envelope's keyVersion differs from the one the job
	// names on-chain (job.toKeyVersion / the sender's key version for results).
	ErrKeyVersion = errors.New("embassycrypto: envelope key version does not match the job")
	// ErrDecrypt is the single opaque authentication failure: wrong private
	// key, tampered bytes and wrong AAD are deliberately indistinguishable.
	ErrDecrypt = errors.New("embassycrypto: decryption failed")
	// ErrTooLarge: the plaintext does not fit MaxEnvelopeSize.
	ErrTooLarge = errors.New("embassycrypto: plaintext too large")
	// ErrLowOrder: the peer public key is a low-order point (X25519 output 0).
	ErrLowOrder = errors.New("embassycrypto: low-order public key")
)

// Header is the parsed, unauthenticated envelope header. Use it only to route
// (which private key to try); Open authenticates every field through the AAD.
type Header struct {
	Version    byte
	KeyVersion uint32
	EphPub     PublicKey
	Nonce      [chacha20poly1305.NonceSizeX]byte
}

// ParseHeader splits the header off an envelope and checks the size bucket.
func ParseHeader(env []byte) (Header, error) {
	var h Header
	if !validBucket(len(env)) {
		return h, ErrMalformed
	}
	h.Version = env[0]
	if h.Version != Version {
		return h, ErrVersion
	}
	h.KeyVersion = binary.BigEndian.Uint32(env[1:5])
	copy(h.EphPub[:], env[5:37])
	copy(h.Nonce[:], env[37:HeaderSize])
	return h, nil
}

// BucketSize returns the envelope size for a plaintext of n bytes: the next
// power of two ≥ max(MinEnvelopeSize, n+Overhead).
func BucketSize(n int) (int, error) {
	if n < 0 || n > MaxPlaintextSize {
		return 0, ErrTooLarge
	}
	need := n + Overhead
	if need <= MinEnvelopeSize {
		return MinEnvelopeSize, nil
	}
	return 1 << bits.Len(uint(need-1)), nil
}

func validBucket(n int) bool {
	return n >= MinEnvelopeSize && n <= MaxEnvelopeSize && n&(n-1) == 0
}

// PayloadHash is the value the contract stores: keccak256 over the whole
// envelope (payloadHash for inputs, resultHash for results).
func PayloadHash(env []byte) [32]byte {
	var h [32]byte
	copy(h[:], crypto.Keccak256(env))
	return h
}

// NewBlobID draws a 32-byte blob id from r (nil → crypto/rand). ADR §6.1: the
// id is random, never derived from the content.
func NewBlobID(r io.Reader) ([32]byte, error) {
	var id [32]byte
	if r == nil {
		r = rand.Reader
	}
	if _, err := io.ReadFull(r, id[:]); err != nil {
		return id, fmt.Errorf("embassycrypto: blob id: %w", err)
	}
	return id, nil
}

// Seal encrypts plaintext to recipient under aad. r supplies the randomness
// (nil → crypto/rand); it is read in a fixed order — 32 bytes of ephemeral
// private key, then the 24-byte nonce — so tests can inject a deterministic
// stream. The envelope's keyVersion is aad.KeyVersion().
func Seal(r io.Reader, recipient PublicKey, aad AAD, plaintext []byte) ([]byte, error) {
	if r == nil {
		r = rand.Reader
	}
	ad, err := aad.Bytes()
	if err != nil {
		return nil, err
	}
	size, err := BucketSize(len(plaintext))
	if err != nil {
		return nil, err
	}
	eph, err := GenerateKey(r)
	if err != nil {
		return nil, err
	}
	defer eph.Destroy()
	ephPub, err := eph.Public()
	if err != nil {
		return nil, err
	}
	aead, err := deriveAEAD(eph, recipient, ephPub, recipient)
	if err != nil {
		return nil, err
	}

	env := make([]byte, HeaderSize, size)
	env[0] = Version
	binary.BigEndian.PutUint32(env[1:5], aad.KeyVersion())
	copy(env[5:37], ephPub[:])
	if _, err := io.ReadFull(r, env[37:HeaderSize]); err != nil {
		return nil, fmt.Errorf("embassycrypto: nonce: %w", err)
	}

	inner := make([]byte, size-HeaderSize-chacha20poly1305.Overhead)
	binary.BigEndian.PutUint32(inner[:4], uint32(len(plaintext)))
	copy(inner[4:], plaintext)
	env = aead.Seal(env, env[37:HeaderSize], inner, ad)
	clear(inner)
	return env, nil
}

// Open authenticates and decrypts env with priv. aad MUST be built from the
// on-chain job (ADR §6.1), not from anything in the envelope; the envelope's
// keyVersion must equal aad.KeyVersion(). Every authentication failure is
// ErrDecrypt.
func Open(env []byte, priv PrivateKey, aad AAD) ([]byte, error) {
	pub, err := priv.Public()
	if err != nil {
		return nil, err
	}
	return openWith(env, aad, pub, func(eph PublicKey) ([]byte, error) {
		s, err := curve25519.X25519(priv[:], eph[:])
		if err != nil {
			return nil, ErrLowOrder
		}
		return s, nil
	})
}

// OpenECDH is Open for a recipient whose private key never leaves its vault:
// ecdh returns X25519(own key, peer) and ownPub is the matching public key
// (F-STO-05, ADR-K18). The envelope format is the same, so a sender cannot
// tell which form the recipient used.
func OpenECDH(env []byte, ecdh ECDHFunc, ownPub PublicKey, aad AAD) ([]byte, error) {
	if ecdh == nil {
		return nil, errors.New("embassycrypto: no ECDH function")
	}
	return openWith(env, aad, ownPub, func(eph PublicKey) ([]byte, error) { return ecdh(eph) })
}

func openWith(env []byte, aad AAD, ownPub PublicKey, shared func(eph PublicKey) ([]byte, error)) ([]byte, error) {
	h, err := ParseHeader(env)
	if err != nil {
		return nil, err
	}
	if h.KeyVersion != aad.KeyVersion() {
		return nil, ErrKeyVersion
	}
	ad, err := aad.Bytes()
	if err != nil {
		return nil, err
	}
	sec, err := shared(h.EphPub)
	if err != nil || len(sec) != 32 {
		// A low-order ephemeral key cannot come from an honest sender.
		return nil, ErrDecrypt
	}
	aead, err := aeadFromShared(sec, h.EphPub, ownPub)
	clear(sec)
	if err != nil {
		return nil, ErrDecrypt
	}
	inner, err := aead.Open(nil, h.Nonce[:], env[HeaderSize:], ad)
	if err != nil {
		return nil, ErrDecrypt
	}
	n := binary.BigEndian.Uint32(inner[:4])
	if uint64(n) > uint64(len(inner)-4) {
		return nil, ErrMalformed
	}
	for _, b := range inner[4+n:] {
		if b != 0 {
			return nil, ErrMalformed
		}
	}
	out := make([]byte, n)
	copy(out, inner[4:4+n])
	clear(inner)
	return out, nil
}

// deriveAEAD runs X25519(priv, peer) (X25519 rejects low-order points, unlike
// ScalarMult) and HKDF with salt = ephPub ‖ recipientPub. The sender passes
// (eph, recipient, ephPub, recipient); the recipient passes (priv, ephPub,
// ephPub, ownPub).
func deriveAEAD(priv PrivateKey, peer, ephPub, recipientPub PublicKey) (cipher.AEAD, error) {
	shared, err := curve25519.X25519(priv[:], peer[:])
	if err != nil {
		return nil, ErrLowOrder
	}
	defer clear(shared)
	return aeadFromShared(shared, ephPub, recipientPub)
}
