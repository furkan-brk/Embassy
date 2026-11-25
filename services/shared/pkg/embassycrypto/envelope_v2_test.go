package embassycrypto

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func sampleReportAAD() ReportAAD {
	return ReportAAD{
		ChainID:      big.NewInt(10143),
		Agreements:   common.HexToAddress("0x2222222222222222222222222222222222222222"),
		AgreementID:  [32]byte{0xa1},
		ReportID:     [32]byte{0xb2},
		ReportHash:   [32]byte{0xc3},
		ToKeyVersion: 3,
	}
}

func walletSigner(t *testing.T) (SignFunc, common.Address) {
	t.Helper()
	k, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	return func(d [32]byte) ([]byte, error) { return crypto.Sign(d[:], k) }, crypto.PubkeyToAddress(k.PublicKey)
}

// F-DLV-04: seal → signer check → open; every tampering fails.
func TestSignedEnvelope_RoundTripAndRejections(t *testing.T) {
	priv, pub := mustKey(t)
	sign, sender := walletSigner(t)
	aad := sampleReportAAD()
	msg := []byte(`{"sku":"SKU-1001","qty":42}`)

	env, err := SealSigned(nil, pub, aad, msg, sign)
	if err != nil {
		t.Fatal(err)
	}
	if env[0] != VersionSigned || !validBucket(len(env)) {
		t.Fatalf("bad envelope framing: v=%d len=%d", env[0], len(env))
	}
	got, err := OpenSigned(env, PrivateECDH(priv), pub, aad, sender)
	if err != nil || !bytes.Equal(got, msg) {
		t.Fatalf("open: %q %v", got, err)
	}
	if s, err := EnvelopeSigner(env, aad); err != nil || s != sender {
		t.Fatalf("signer %s %v", s.Hex(), err)
	}

	// Another sender.
	_, other := walletSigner(t)
	if _, err := OpenSigned(env, PrivateECDH(priv), pub, aad, other); !errors.Is(err, ErrSignature) {
		t.Fatalf("wrong sender: %v", err)
	}
	// Ciphertext flipped: the signature no longer matches.
	bad := append([]byte(nil), env...)
	bad[len(bad)-1] ^= 1
	if _, err := OpenSigned(bad, PrivateECDH(priv), pub, aad, sender); !errors.Is(err, ErrSignature) {
		t.Fatalf("tampered: %v", err)
	}
	// Another report hash in the AAD (e.g. a different anchored hash).
	aad2 := aad
	aad2.ReportHash[0] ^= 1
	if _, err := OpenSigned(env, PrivateECDH(priv), pub, aad2, sender); !errors.Is(err, ErrSignature) {
		t.Fatalf("wrong AAD: %v", err)
	}
	// Wrong recipient key.
	priv2, _ := mustKey(t)
	if _, err := OpenSigned(env, PrivateECDH(priv2), pub, aad, sender); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong key: %v", err)
	}
	// v1 stays readable by Open, and Open refuses v2.
	v1, err := Seal(nil, pub, samplePayloadAAD(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := Open(v1, priv, samplePayloadAAD()); err != nil || !bytes.Equal(out, msg) {
		t.Fatalf("v1 open: %v", err)
	}
	if _, err := Open(env, priv, aad); !errors.Is(err, ErrVersion) {
		t.Fatalf("v1 Open on v2: %v", err)
	}
	if _, err := EnvelopeSigner(v1, aad); !errors.Is(err, ErrVersion) {
		t.Fatalf("signer of v1: %v", err)
	}
}

type v2Vector struct {
	RecipientPriv string `json:"recipient_priv"`
	SenderKey     string `json:"sender_key"`
	Sender        string `json:"sender"`
	Random        string `json:"random"`
	AAD           string `json:"aad"`
	Plaintext     string `json:"plaintext"`
	Envelope      string `json:"envelope"`
}

// Deterministic vector (fixed keys and randomness; RFC 6979 signature).
// Regenerate with EMBASSY_WRITE_ENVELOPE_V2=1.
func TestSignedEnvelope_Vector(t *testing.T) {
	path := filepath.Join("testdata", "envelope_v2.json")
	var recip PrivateKey
	copy(recip[:], bytes.Repeat([]byte{0x42}, 32))
	recipPub, _ := recip.Public()
	senderKey, _ := crypto.ToECDSA(bytes.Repeat([]byte{0x07}, 32))
	sign := func(d [32]byte) ([]byte, error) { return crypto.Sign(d[:], senderKey) }
	random := bytes.Repeat([]byte{0x11}, 32+24)
	aad := sampleReportAAD()
	ad, _ := aad.Bytes()
	plain := []byte(`{"region":"Moda","count":12}`)
	env, err := SealSigned(bytes.NewReader(random), recipPub, aad, plain, sign)
	if err != nil {
		t.Fatal(err)
	}
	v := v2Vector{RecipientPriv: hex.EncodeToString(recip[:]), SenderKey: hex.EncodeToString(crypto.FromECDSA(senderKey)),
		Sender: crypto.PubkeyToAddress(senderKey.PublicKey).Hex(), Random: hex.EncodeToString(random),
		AAD: hex.EncodeToString(ad), Plaintext: string(plain), Envelope: hex.EncodeToString(env)}
	if os.Getenv("EMBASSY_WRITE_ENVELOPE_V2") == "1" {
		raw, _ := json.MarshalIndent(v, "", "  ")
		if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want v2Vector
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if want != v {
		t.Fatalf("v2 envelope vector drifted:\n got %+v\nwant %+v", v, want)
	}
	envBytes, _ := hex.DecodeString(want.Envelope)
	out, err := OpenSigned(envBytes, PrivateECDH(recip), recipPub, aad, common.HexToAddress(want.Sender))
	if err != nil || string(out) != want.Plaintext {
		t.Fatalf("vector open: %q %v", out, err)
	}
}
