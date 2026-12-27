// Signed and encrypted envelope that carries a report to the partner node.

package embassycrypto

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"math/bits"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
)

// Signed envelope v2 (F-DLV-04): the v1 ECIES envelope with the sender's
// signature in the header, for report delivery between nodes.
//
//	v=2(1) ‖ keyVersion(4) ‖ ephPub(32) ‖ nonce(24) ‖ sig(65) ‖ ciphertext
//
// sig is the sender node wallet's secp256k1 signature (r ‖ s ‖ v, v ∈ {0,1})
// over
//
//	keccak256("agenttale-embassy-envelope-v2" ‖ v ‖ keyVersion ‖ ephPub ‖ nonce ‖ ciphertext ‖ aad)
//
// so the recipient checks who sent it before decrypting. ADR-K16: node
// identity is the registered wallet; the registry holds no Ed25519 key, so
// the plan's Ed25519 header signature is a secp256k1 one. v1 envelopes keep
// opening with Open.

const (
	// VersionSigned is the leading byte of a signed envelope.
	VersionSigned byte = 2
	// SigSize is r ‖ s ‖ v.
	SigSize = 65
	// HeaderSizeV2 = v1 header + signature.
	HeaderSizeV2 = HeaderSize + SigSize
	// OverheadV2 is the non-plaintext part of a v2 envelope.
	OverheadV2 = HeaderSizeV2 + 4 + chacha20poly1305.Overhead

	sigDomain = "agenttale-embassy-envelope-v2"
)

// ErrSignature: the envelope's signature does not recover to the expected
// sender.
var ErrSignature = errors.New("embassycrypto: envelope signature does not match the sender")

// SignFunc signs a 32-byte digest with the sender wallet, returning 65 bytes.
type SignFunc func(digest [32]byte) ([]byte, error)

// ECDHFunc returns X25519(own envelope key, peer) — the vault does this
// without the private key leaving it.
type ECDHFunc func(peer PublicKey) ([]byte, error)

// ReportAAD binds a delivered report:
//
//	v ‖ chainId ‖ agreementsContract ‖ agreementId ‖ reportId ‖ reportHash ‖ keyVersion ‖ "report"
//
// The recipient builds it from its own agreement row and the finalized
// anchor, never from the envelope.
type ReportAAD struct {
	ChainID      *big.Int
	Agreements   common.Address
	AgreementID  [32]byte
	ReportID     [32]byte
	ReportHash   [32]byte // contentHash
	ToKeyVersion uint32   // recipient EmbassyRegistry keyVersion
}

const tagReport = "report"

func (a ReportAAD) KeyVersion() uint32 { return a.ToKeyVersion }

func (a ReportAAD) Bytes() ([]byte, error) {
	b := make([]byte, 0, 1+32+20+32*3+4+len(tagReport))
	b = append(b, VersionSigned)
	b, err := appendUint256(b, a.ChainID)
	if err != nil {
		return nil, err
	}
	b = append(b, a.Agreements.Bytes()...)
	b = append(b, a.AgreementID[:]...)
	b = append(b, a.ReportID[:]...)
	b = append(b, a.ReportHash[:]...)
	b = binary.BigEndian.AppendUint32(b, a.ToKeyVersion)
	return append(b, tagReport...), nil
}

// BucketSizeV2 is BucketSize for a v2 envelope.
func BucketSizeV2(n int) (int, error) {
	if n < 0 || n > MaxEnvelopeSize-OverheadV2 {
		return 0, ErrTooLarge
	}
	need := n + OverheadV2
	if need <= MinEnvelopeSize {
		return MinEnvelopeSize, nil
	}
	return 1 << bits.Len(uint(need-1)), nil
}

func signedDigest(env []byte, ad []byte) [32]byte {
	var b bytes.Buffer
	b.WriteString(sigDomain)
	b.Write(env[:HeaderSize])
	b.Write(env[HeaderSizeV2:])
	b.Write(ad)
	var d [32]byte
	copy(d[:], crypto.Keccak256(b.Bytes()))
	return d
}

// SealSigned encrypts plaintext to recipient and signs the envelope with
// sign. Randomness order matches Seal (ephemeral key, then nonce).
func SealSigned(r io.Reader, recipient PublicKey, aad AAD, plaintext []byte, sign SignFunc) ([]byte, error) {
	if r == nil {
		r = rand.Reader
	}
	if sign == nil {
		return nil, errors.New("embassycrypto: no signer")
	}
	ad, err := aad.Bytes()
	if err != nil {
		return nil, err
	}
	size, err := BucketSizeV2(len(plaintext))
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
	env := make([]byte, HeaderSizeV2, size)
	env[0] = VersionSigned
	binary.BigEndian.PutUint32(env[1:5], aad.KeyVersion())
	copy(env[5:37], ephPub[:])
	if _, err := io.ReadFull(r, env[37:HeaderSize]); err != nil {
		return nil, fmt.Errorf("embassycrypto: nonce: %w", err)
	}
	inner := make([]byte, size-HeaderSizeV2-chacha20poly1305.Overhead)
	binary.BigEndian.PutUint32(inner[:4], uint32(len(plaintext)))
	copy(inner[4:], plaintext)
	env = aead.Seal(env, env[37:HeaderSize], inner, ad)
	clear(inner)

	sig, err := sign(signedDigest(env, ad))
	if err != nil {
		return nil, fmt.Errorf("embassycrypto: sign envelope: %w", err)
	}
	if len(sig) != SigSize {
		return nil, fmt.Errorf("embassycrypto: signature must be %d bytes", SigSize)
	}
	copy(env[HeaderSize:HeaderSizeV2], sig)
	if env[HeaderSize+64] >= 27 {
		env[HeaderSize+64] -= 27
	}
	return env, nil
}

// EnvelopeSigner recovers the sender address of a v2 envelope under aad.
func EnvelopeSigner(env []byte, aad AAD) (common.Address, error) {
	if !validBucket(len(env)) || len(env) < OverheadV2 {
		return common.Address{}, ErrMalformed
	}
	if env[0] != VersionSigned {
		return common.Address{}, ErrVersion
	}
	ad, err := aad.Bytes()
	if err != nil {
		return common.Address{}, err
	}
	sig := append([]byte(nil), env[HeaderSize:HeaderSizeV2]...)
	if sig[64] >= 27 {
		sig[64] -= 27
	}
	d := signedDigest(env, ad)
	pub, err := crypto.SigToPub(d[:], sig)
	if err != nil {
		return common.Address{}, ErrSignature
	}
	return crypto.PubkeyToAddress(*pub), nil
}

// OpenSigned checks that env was signed by sender, then decrypts it with
// the recipient's ECDH. ownPub is the recipient's public envelope key.
func OpenSigned(env []byte, ecdh ECDHFunc, ownPub PublicKey, aad AAD, sender common.Address) ([]byte, error) {
	signer, err := EnvelopeSigner(env, aad)
	if err != nil {
		return nil, err
	}
	if signer != sender {
		return nil, ErrSignature
	}
	if binary.BigEndian.Uint32(env[1:5]) != aad.KeyVersion() {
		return nil, ErrKeyVersion
	}
	ad, _ := aad.Bytes()
	var ephPub PublicKey
	copy(ephPub[:], env[5:37])
	shared, err := ecdh(ephPub)
	if err != nil || len(shared) != 32 {
		return nil, ErrDecrypt
	}
	aead, err := aeadFromShared(shared, ephPub, ownPub)
	clear(shared)
	if err != nil {
		return nil, ErrDecrypt
	}
	inner, err := aead.Open(nil, env[37:HeaderSize], env[HeaderSizeV2:], ad)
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

// PrivateECDH adapts a raw private key to ECDHFunc (tests, dev keys).
func PrivateECDH(priv PrivateKey) ECDHFunc {
	return func(peer PublicKey) ([]byte, error) {
		var zero PublicKey
		if peer == zero {
			return nil, ErrLowOrder
		}
		return x25519(priv, peer)
	}
}

func aeadFromShared(shared []byte, ephPub, recipientPub PublicKey) (cipher.AEAD, error) {
	salt := make([]byte, 0, 64)
	salt = append(salt, ephPub[:]...)
	salt = append(salt, recipientPub[:]...)
	key := make([]byte, chacha20poly1305.KeySize)
	defer clear(key)
	if _, err := io.ReadFull(hkdf.New(sha256.New, shared, salt, []byte(HKDFInfo)), key); err != nil {
		return nil, fmt.Errorf("embassycrypto: hkdf: %w", err)
	}
	return chacha20poly1305.NewX(key)
}

func x25519(priv PrivateKey, peer PublicKey) ([]byte, error) {
	s, err := curve25519.X25519(priv[:], peer[:])
	if err != nil {
		return nil, ErrLowOrder
	}
	return s, nil
}
