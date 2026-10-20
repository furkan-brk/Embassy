package embassycrypto

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/crypto/chacha20poly1305"
)

func mustKey(t *testing.T) (PrivateKey, PublicKey) {
	t.Helper()
	priv, err := GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := priv.Public()
	if err != nil {
		t.Fatal(err)
	}
	return priv, pub
}

func samplePayloadAAD() PayloadAAD {
	return PayloadAAD{
		ChainID:      big.NewInt(10143),
		Jobs:         common.HexToAddress("0x00000000000000000000000000000000000E1b05"),
		From:         common.HexToAddress("0x000000000000000000000000000000000000A11A"),
		To:           common.HexToAddress("0x000000000000000000000000000000000000B0B0"),
		BlobID:       [32]byte{1, 2, 3},
		ToKeyVersion: 2,
	}
}

func sampleResultAAD() ResultAAD {
	p := samplePayloadAAD()
	return ResultAAD{
		ChainID: p.ChainID, Jobs: p.Jobs, From: p.From, To: p.To,
		ResultBlobID:   [32]byte{9, 9},
		FromKeyVersion: 5,
		JobID:          big.NewInt(424242),
		PayloadHash:    [32]byte{0xaa},
	}
}

func TestRoundTrip_PayloadAndResult(t *testing.T) {
	priv, pub := mustKey(t)
	for _, n := range []int{0, 1, MinEnvelopeSize - Overhead, MinEnvelopeSize - Overhead + 1, 5000, 1 << 16} {
		pt := make([]byte, n)
		_, _ = rand.Read(pt)
		for _, aad := range []AAD{samplePayloadAAD(), sampleResultAAD()} {
			env, err := Seal(nil, pub, aad, pt)
			if err != nil {
				t.Fatalf("seal n=%d: %v", n, err)
			}
			want, _ := BucketSize(n)
			if len(env) != want || !validBucket(len(env)) {
				t.Fatalf("n=%d: envelope %d bytes, want bucket %d", n, len(env), want)
			}
			h, err := ParseHeader(env)
			if err != nil || h.KeyVersion != aad.KeyVersion() || h.Version != Version {
				t.Fatalf("header %+v err %v", h, err)
			}
			got, err := Open(env, priv, aad)
			if err != nil {
				t.Fatalf("open n=%d: %v", n, err)
			}
			if !bytes.Equal(got, pt) {
				t.Fatalf("n=%d: round trip mismatch", n)
			}
		}
	}
}

func TestBucketSize(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1024}, {1024 - Overhead, 1024}, {1024 - Overhead + 1, 2048},
		{2048 - Overhead, 2048}, {2048 - Overhead + 1, 4096}, {8<<20 - Overhead, 8 << 20},
	}
	for _, c := range cases {
		got, err := BucketSize(c.n)
		if err != nil || got != c.want {
			t.Errorf("BucketSize(%d) = %d, %v; want %d", c.n, got, err, c.want)
		}
	}
	if _, err := BucketSize(MaxPlaintextSize + 1); !errors.Is(err, ErrTooLarge) {
		t.Errorf("oversize: %v", err)
	}
	if _, err := BucketSize(-1); !errors.Is(err, ErrTooLarge) {
		t.Errorf("negative: %v", err)
	}
}

func TestOpen_WrongKey(t *testing.T) {
	_, pub := mustKey(t)
	other, _ := mustKey(t)
	env, err := Seal(nil, pub, samplePayloadAAD(), []byte("tool call"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(env, other, samplePayloadAAD()); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestOpen_Tampered(t *testing.T) {
	priv, pub := mustKey(t)
	aad := samplePayloadAAD()
	env, err := Seal(nil, pub, aad, []byte(`{"tool":"crm/find","args":{"tc":"x"}}`))
	if err != nil {
		t.Fatal(err)
	}
	for name, off := range map[string]int{
		"ephPub": 5, "nonce": 40, "ciphertext": HeaderSize + 3, "padding": len(env) - 20, "tag": len(env) - 1,
	} {
		bad := bytes.Clone(env)
		bad[off] ^= 0x01
		if _, err := Open(bad, priv, aad); !errors.Is(err, ErrDecrypt) {
			t.Errorf("%s flipped: %v", name, err)
		}
	}
	// keyVersion header byte: rejected before decryption against the job.
	bad := bytes.Clone(env)
	bad[4] ^= 0x01
	if _, err := Open(bad, priv, aad); !errors.Is(err, ErrKeyVersion) {
		t.Errorf("keyVersion flipped: %v", err)
	}
	// ...and if an attacker also lies about the job, the AAD still fails it.
	lied := aad
	lied.ToKeyVersion = binary.BigEndian.Uint32(bad[1:5])
	if _, err := Open(bad, priv, lied); !errors.Is(err, ErrDecrypt) {
		t.Errorf("keyVersion flipped + matching AAD: %v", err)
	}
	bad = bytes.Clone(env)
	bad[0] = 2
	if _, err := Open(bad, priv, aad); !errors.Is(err, ErrVersion) {
		t.Errorf("version byte: %v", err)
	}
	for _, n := range []int{len(env) - 1, len(env) + 1, 0, 512} {
		b := make([]byte, n)
		copy(b, env)
		if _, err := Open(b, priv, aad); !errors.Is(err, ErrMalformed) {
			t.Errorf("length %d: %v", n, err)
		}
	}
}

func TestOpen_WrongAAD(t *testing.T) {
	priv, pub := mustKey(t)
	base := samplePayloadAAD()
	env, err := Seal(nil, pub, base, []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	mut := map[string]func(*PayloadAAD){
		"chainId": func(a *PayloadAAD) { a.ChainID = big.NewInt(1) },
		"jobs":    func(a *PayloadAAD) { a.Jobs = common.HexToAddress("0x1") },
		"from":    func(a *PayloadAAD) { a.From = common.HexToAddress("0x2") },
		"to":      func(a *PayloadAAD) { a.To = common.HexToAddress("0x3") },
		"blobId":  func(a *PayloadAAD) { a.BlobID[31] = 7 },
		"swapped": func(a *PayloadAAD) { a.From, a.To = a.To, a.From },
	}
	for name, m := range mut {
		a := base
		a.ChainID = new(big.Int).Set(base.ChainID)
		m(&a)
		if _, err := Open(env, priv, a); !errors.Is(err, ErrDecrypt) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A payload envelope never opens as a result, even with matching fields.
	r := sampleResultAAD()
	r.FromKeyVersion = base.ToKeyVersion
	if _, err := Open(env, priv, r); !errors.Is(err, ErrDecrypt) {
		t.Errorf("payload opened as result: %v", err)
	}
	// Result AAD binds jobId and payloadHash.
	renv, err := Seal(nil, pub, sampleResultAAD(), []byte("result"))
	if err != nil {
		t.Fatal(err)
	}
	for name, m := range map[string]func(*ResultAAD){
		"jobId":       func(a *ResultAAD) { a.JobID = big.NewInt(1) },
		"payloadHash": func(a *ResultAAD) { a.PayloadHash[0] = 0xbb },
		"resultBlob":  func(a *ResultAAD) { a.ResultBlobID[0] = 0 },
	} {
		a := sampleResultAAD()
		m(&a)
		if _, err := Open(renv, priv, a); !errors.Is(err, ErrDecrypt) {
			t.Errorf("result %s: %v", name, err)
		}
	}
}

func TestOpen_WrongKeyVersion(t *testing.T) {
	priv, pub := mustKey(t)
	aad := samplePayloadAAD()
	env, err := Seal(nil, pub, aad, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	aad.ToKeyVersion++
	if _, err := Open(env, priv, aad); !errors.Is(err, ErrKeyVersion) {
		t.Fatalf("got %v", err)
	}
}

func TestAAD_InvalidNumbers(t *testing.T) {
	_, pub := mustKey(t)
	a := samplePayloadAAD()
	a.ChainID = nil
	if _, err := Seal(nil, pub, a, nil); !errors.Is(err, ErrAADField) {
		t.Errorf("nil chainId: %v", err)
	}
	r := sampleResultAAD()
	r.JobID = new(big.Int).Lsh(big.NewInt(1), 256)
	if _, err := Seal(nil, pub, r, nil); !errors.Is(err, ErrAADField) {
		t.Errorf("257-bit jobId: %v", err)
	}
	r.JobID = big.NewInt(-1)
	if _, err := Seal(nil, pub, r, nil); !errors.Is(err, ErrAADField) {
		t.Errorf("negative jobId: %v", err)
	}
}

func TestLowOrderPoints(t *testing.T) {
	priv, pub := mustKey(t)
	var zero PublicKey // the identity — a low-order point
	if _, err := Seal(nil, zero, samplePayloadAAD(), []byte("x")); !errors.Is(err, ErrLowOrder) {
		t.Errorf("seal to low-order key: %v", err)
	}
	env, err := Seal(nil, pub, samplePayloadAAD(), []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	copy(env[5:37], zero[:])
	if _, err := Open(env, priv, samplePayloadAAD()); !errors.Is(err, ErrDecrypt) {
		t.Errorf("low-order ephemeral key: %v", err)
	}
}

// craft seals an arbitrary inner block, bypassing Seal's framing.
func craft(t *testing.T, recipient PublicKey, aad AAD, inner []byte) []byte {
	t.Helper()
	eph, _ := GenerateKey(nil)
	ephPub, _ := eph.Public()
	aead, err := deriveAEAD(eph, recipient, ephPub, recipient)
	if err != nil {
		t.Fatal(err)
	}
	ad, _ := aad.Bytes()
	env := make([]byte, HeaderSize)
	env[0] = Version
	binary.BigEndian.PutUint32(env[1:5], aad.KeyVersion())
	copy(env[5:37], ephPub[:])
	_, _ = rand.Read(env[37:HeaderSize])
	return aead.Seal(env, env[37:HeaderSize], inner, ad)
}

func TestOpen_RejectsBadInnerFraming(t *testing.T) {
	priv, pub := mustKey(t)
	aad := samplePayloadAAD()
	innerLen := MinEnvelopeSize - HeaderSize - chacha20poly1305.Overhead

	inner := make([]byte, innerLen)
	binary.BigEndian.PutUint32(inner, 3)
	copy(inner[4:], "abc")
	inner[innerLen-1] = 1 // non-zero padding
	if _, err := Open(craft(t, pub, aad, inner), priv, aad); !errors.Is(err, ErrMalformed) {
		t.Errorf("non-zero padding: %v", err)
	}

	inner = make([]byte, innerLen)
	binary.BigEndian.PutUint32(inner, uint32(innerLen)) // longer than the block
	if _, err := Open(craft(t, pub, aad, inner), priv, aad); !errors.Is(err, ErrMalformed) {
		t.Errorf("oversized length prefix: %v", err)
	}
}

// fixedReader replays a fixed byte string (deterministic Seal).
type fixedReader struct{ b []byte }

func (r *fixedReader) Read(p []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, fmt.Errorf("fixedReader exhausted")
	}
	n := copy(p, r.b)
	r.b = r.b[n:]
	return n, nil
}

func TestSeal_DeterministicWithInjectedRandomness(t *testing.T) {
	_, pub := mustKey(t)
	seed := bytes.Repeat([]byte{0x42}, 32+24)
	a, err := Seal(&fixedReader{bytes.Clone(seed)}, pub, samplePayloadAAD(), []byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Seal(&fixedReader{bytes.Clone(seed)}, pub, samplePayloadAAD(), []byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("same randomness must give the same envelope")
	}
	c, _ := Seal(nil, pub, samplePayloadAAD(), []byte("same"))
	if bytes.Equal(a, c) || PayloadHash(a) == PayloadHash(c) {
		t.Fatal("fresh randomness must give a different envelope and hash")
	}
	if _, err := Seal(&fixedReader{seed[:40]}, pub, samplePayloadAAD(), nil); err == nil {
		t.Fatal("short randomness must fail, not fall back")
	}
}

func TestPayloadHash_IsKeccakOfEnvelope(t *testing.T) {
	// keccak256("") — distinguishes Keccak-256 from NIST SHA3-256.
	got := PayloadHash(nil)
	if hex.EncodeToString(got[:]) != "c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470" {
		t.Fatalf("PayloadHash is not legacy keccak256: %x", got)
	}
}

func TestNewBlobID_Random(t *testing.T) {
	a, _ := NewBlobID(nil)
	b, _ := NewBlobID(nil)
	if a == b || a == ([32]byte{}) {
		t.Fatal("blob ids must be random")
	}
}

// RFC 7748 §6.1 — confirms PrivateKey.Public is plain X25519.
func TestRFC7748Vector(t *testing.T) {
	var alice PrivateKey
	b, _ := hex.DecodeString("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
	copy(alice[:], b)
	pub, err := alice.Public()
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(pub[:]) != "8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a" {
		t.Fatalf("got %x", pub)
	}
}
