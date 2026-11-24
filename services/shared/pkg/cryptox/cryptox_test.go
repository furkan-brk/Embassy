package cryptox

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RFC 7748 §6.1.
func TestX25519RFC7748(t *testing.T) {
	alicePriv := mustHex(t, "77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
	bobPub := mustHex(t, "de9edb7d7b7dc1b4d35b61c2ece435373f8343c85b78674dadfc7e146f882b4f")
	bobPriv := mustHex(t, "5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb")
	alicePub := mustHex(t, "8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a")
	want := "4a5d9d5ba4ce2de1728e3bf480350f25e07e21c947d19e3376f09b3c1e161742"

	ab, err := X25519(alicePriv, bobPub)
	if err != nil || hex.EncodeToString(ab) != want {
		t.Fatalf("alice·bob = %x, %v", ab, err)
	}
	ba, _ := X25519(bobPriv, alicePub)
	if !bytes.Equal(ab, ba) {
		t.Fatal("shared secrets differ")
	}
	if _, err := X25519(alicePriv, make([]byte, 32)); !errors.Is(err, ErrLowOrderPoint) {
		t.Fatalf("low-order point err = %v", err)
	}
}

// RFC 8032 §7.1 test 1 (empty message).
func TestEd25519RFC8032(t *testing.T) {
	pub, priv, err := Ed25519FromSeed(mustHex(t, "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60"))
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(pub) != "d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a" {
		t.Fatalf("pub = %x", pub)
	}
	sig := SignEd25519(priv, nil)
	want := "e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b"
	if hex.EncodeToString(sig) != want {
		t.Fatalf("sig = %x", sig)
	}
	if !VerifyEd25519(pub, nil, sig) || VerifyEd25519(pub, []byte("x"), sig) || VerifyEd25519(pub[:5], nil, sig) {
		t.Fatal("verify results wrong")
	}
}

// RFC 5869 test case 1.
func TestHKDFRFC5869(t *testing.T) {
	okm, err := HKDF(bytes.Repeat([]byte{0x0b}, 22), mustHex(t, "000102030405060708090a0b0c"), mustHex(t, "f0f1f2f3f4f5f6f7f8f9"), 42)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(okm) != "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865" {
		t.Fatalf("okm = %x", okm)
	}
	if _, err := HKDF([]byte("s"), nil, nil, 0); err == nil {
		t.Fatal("zero length accepted")
	}
}

// Argon2id with the plan's parameters. No published vector uses t=3,
// m=64 MiB, p=2 without secret/AD, so this pins the value: a change of
// parameters or library behaviour must be deliberate.
func TestDeriveKEKPinned(t *testing.T) {
	kek, err := DeriveKEK([]byte("correct horse battery staple"), []byte("0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(kek); got != pinnedKEK {
		t.Fatalf("Argon2id KEK = %s, want %s", got, pinnedKEK)
	}
	if _, err := DeriveKEK(nil, make([]byte, 16)); !errors.Is(err, ErrWeakPassphrase) {
		t.Fatal("empty passphrase accepted")
	}
	if _, err := DeriveKEK([]byte("p"), make([]byte, 8)); err == nil {
		t.Fatal("short salt accepted")
	}
}

func TestSealWithKeyRoundTripAndTamper(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	sealed, err := SealWithKey(key, []byte("secret"), []byte("purpose"))
	if err != nil {
		t.Fatal(err)
	}
	pt, err := OpenWithKey(key, sealed, []byte("purpose"))
	if err != nil || string(pt) != "secret" {
		t.Fatalf("open = %q, %v", pt, err)
	}
	if _, err := OpenWithKey(key, sealed, []byte("other")); !errors.Is(err, ErrDecrypt) {
		t.Fatal("wrong AAD accepted")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := OpenWithKey(key, sealed, []byte("purpose")); !errors.Is(err, ErrDecrypt) {
		t.Fatal("tampered ciphertext accepted")
	}
	if _, err := OpenWithKey(key, []byte("short"), nil); !errors.Is(err, ErrBadSealed) {
		t.Fatal("truncated blob accepted")
	}
	if _, err := SealWithKey(key[:16], nil, nil); err == nil {
		t.Fatal("AES-128 key accepted")
	}
	a, _ := SealWithKey(key, []byte("same"), nil)
	b, _ := SealWithKey(key, []byte("same"), nil)
	if bytes.Equal(a, b) {
		t.Fatal("nonce reuse: two seals are identical")
	}
}

func TestSealWithPassphrase(t *testing.T) {
	blob, err := SealWithPassphrase([]byte("pass"), []byte("jwt-key"), []byte("jwt-hmac"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, []byte("jwt-key")) {
		t.Fatal("plaintext visible in the sealed blob")
	}
	pt, err := OpenWithPassphrase([]byte("pass"), blob, []byte("jwt-hmac"))
	if err != nil || string(pt) != "jwt-key" {
		t.Fatalf("open = %q, %v", pt, err)
	}
	if _, err := OpenWithPassphrase([]byte("wrong"), blob, []byte("jwt-hmac")); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong passphrase err = %v", err)
	}
	for name, b := range map[string][]byte{
		"garbage":    []byte("{"),
		"cheap kdf":  []byte(`{"v":1,"kdf":"argon2id","t":1,"m":8,"p":1,"salt":"AAAAAAAAAAAAAAAAAAAAAA==","data":""}`),
		"huge mem":   []byte(`{"v":1,"kdf":"argon2id","t":3,"m":99999999,"p":2,"salt":"AAAAAAAAAAAAAAAAAAAAAA==","data":""}`),
		"other kdf":  []byte(`{"v":1,"kdf":"scrypt","t":3,"m":65536,"p":2,"salt":"AAAAAAAAAAAAAAAAAAAAAA==","data":""}`),
		"short salt": []byte(`{"v":1,"kdf":"argon2id","t":3,"m":65536,"p":2,"salt":"AAA=","data":""}`),
	} {
		if _, err := OpenWithPassphrase([]byte("pass"), b, nil); !errors.Is(err, ErrBadSealed) {
			t.Errorf("%s: err = %v, want ErrBadSealed", name, err)
		}
	}
}

func TestNewKeyPairs(t *testing.T) {
	pub, priv, err := NewEd25519()
	if err != nil || !VerifyEd25519(pub, []byte("m"), SignEd25519(priv, []byte("m"))) {
		t.Fatal("fresh Ed25519 pair does not verify")
	}
	ap, aP, _ := NewX25519()
	bp, bP, _ := NewX25519()
	s1, err1 := X25519(ap, bP)
	s2, err2 := X25519(bp, aP)
	if err1 != nil || err2 != nil || !bytes.Equal(s1, s2) {
		t.Fatal("fresh X25519 pairs disagree")
	}
}

func TestX25519PublicKeyMatchesNewX25519(t *testing.T) {
	priv, pub, err := NewX25519()
	if err != nil {
		t.Fatal(err)
	}
	got, err := X25519PublicKey(priv)
	if err != nil || !bytes.Equal(got, pub) {
		t.Fatalf("pub = %x, want %x (%v)", got, pub, err)
	}
}
