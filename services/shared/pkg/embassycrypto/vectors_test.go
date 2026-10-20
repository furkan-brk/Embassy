package embassycrypto

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Known-answer vectors for other implementations (TUI/Rust, a future
// JS client). testdata/vectors.json is generated once and then frozen:
//
//	EMBASSYCRYPTO_WRITE_VECTORS=1 go test ./pkg/embassycrypto/ -run TestVectors
//
// Regenerating changes the published vectors — only do it for a format
// version bump.

type vector struct {
	Name          string `json:"name"`
	Kind          string `json:"kind"` // payload | result
	RecipientPriv string `json:"recipientPriv"`
	RecipientPub  string `json:"recipientPub"`
	// Randomness consumed by Seal, in order: ephemeral private key (32) ‖ nonce (24).
	Rand           string `json:"rand"`
	ChainID        string `json:"chainId"`
	Jobs           string `json:"jobs"`
	From           string `json:"from"`
	To             string `json:"to"`
	BlobID         string `json:"blobId"`
	KeyVersion     uint32 `json:"keyVersion"`
	JobID          string `json:"jobId,omitempty"`
	PayloadHashIn  string `json:"payloadHash,omitempty"` // result AAD input
	AAD            string `json:"aad"`
	Plaintext      string `json:"plaintext"`
	Envelope       string `json:"envelope"`
	EnvelopeHash   string `json:"envelopeHash"` // keccak256(envelope) = on-chain payloadHash/resultHash
	EnvelopeLength int    `json:"envelopeLength"`
}

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex %q: %v", s, err)
	}
	return b
}

func b32(t *testing.T, s string) (o [32]byte) {
	copy(o[:], unhex(t, s))
	return
}

func (v vector) aad(t *testing.T) AAD {
	cid, _ := new(big.Int).SetString(v.ChainID, 10)
	if v.Kind == "payload" {
		return PayloadAAD{ChainID: cid, Jobs: common.HexToAddress(v.Jobs), From: common.HexToAddress(v.From),
			To: common.HexToAddress(v.To), BlobID: b32(t, v.BlobID), ToKeyVersion: v.KeyVersion}
	}
	jid, _ := new(big.Int).SetString(v.JobID, 10)
	return ResultAAD{ChainID: cid, Jobs: common.HexToAddress(v.Jobs), From: common.HexToAddress(v.From),
		To: common.HexToAddress(v.To), ResultBlobID: b32(t, v.BlobID), FromKeyVersion: v.KeyVersion,
		JobID: jid, PayloadHash: b32(t, v.PayloadHashIn)}
}

func seq(start byte, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = start + byte(i)
	}
	return b
}

func generateVectors(t *testing.T) []vector {
	jobs := "0x9bB3a9D4b4E0AF3dCdC5a2a0e7b1Dd29C0DE1b05"
	from := "0x1111111111111111111111111111111111111111"
	to := "0x2222222222222222222222222222222222222222"
	specs := []struct {
		name, kind string
		priv       []byte
		rnd        []byte
		blob       []byte
		kv         uint32
		pt         []byte
	}{
		{"payload-empty", "payload", seq(0x01, 32), seq(0x40, 56), seq(0xa0, 32), 1, nil},
		{"payload-tool-call", "payload", seq(0x01, 32), seq(0x50, 56), seq(0xb0, 32), 2,
			[]byte(`{"tool":"crm/find_customer","args":{"email":"a@example.com"},"requestNonce":"0x01"}`)},
		{"payload-two-buckets", "payload", seq(0x21, 32), seq(0x60, 56), seq(0xc0, 32), 7, bytes.Repeat([]byte{0x5a}, 1500)},
		{"result-ok", "result", seq(0x31, 32), seq(0x70, 56), seq(0xd0, 32), 3, []byte(`{"ok":true,"content":"42"}`)},
	}
	var out []vector
	for _, s := range specs {
		var priv PrivateKey
		copy(priv[:], s.priv)
		pub, err := priv.Public()
		if err != nil {
			t.Fatal(err)
		}
		v := vector{Name: s.name, Kind: s.kind, RecipientPriv: hex.EncodeToString(priv[:]), RecipientPub: hex.EncodeToString(pub[:]),
			Rand: hex.EncodeToString(s.rnd), ChainID: "10143", Jobs: jobs, From: from, To: to,
			BlobID: hex.EncodeToString(s.blob), KeyVersion: s.kv, Plaintext: hex.EncodeToString(s.pt)}
		if s.kind == "result" {
			v.JobID = "81985529216486895"
			v.PayloadHashIn = hex.EncodeToString(seq(0xe0, 32))
		}
		ad, _ := v.aad(t).Bytes()
		v.AAD = hex.EncodeToString(ad)
		env, err := Seal(&fixedReader{bytes.Clone(s.rnd)}, pub, v.aad(t), s.pt)
		if err != nil {
			t.Fatal(err)
		}
		h := PayloadHash(env)
		v.Envelope, v.EnvelopeHash, v.EnvelopeLength = hex.EncodeToString(env), hex.EncodeToString(h[:]), len(env)
		out = append(out, v)
	}
	return out
}

func TestVectors(t *testing.T) {
	path := filepath.Join("testdata", "vectors.json")
	if os.Getenv("EMBASSYCRYPTO_WRITE_VECTORS") == "1" {
		b, _ := json.MarshalIndent(generateVectors(t), "", "  ")
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}
	var vs []vector
	if err := json.Unmarshal(raw, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range vs {
		t.Run(v.Name, func(t *testing.T) {
			var priv PrivateKey
			copy(priv[:], unhex(t, v.RecipientPriv))
			pub, _ := priv.Public()
			if hex.EncodeToString(pub[:]) != v.RecipientPub {
				t.Fatal("recipient public key")
			}
			ad, err := v.aad(t).Bytes()
			if err != nil || hex.EncodeToString(ad) != v.AAD {
				t.Fatalf("AAD bytes differ: %v", err)
			}
			env, err := Seal(&fixedReader{unhex(t, v.Rand)}, pub, v.aad(t), unhex(t, v.Plaintext))
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(env) != v.Envelope || len(env) != v.EnvelopeLength {
				t.Fatal("envelope differs from the published vector")
			}
			if h := PayloadHash(env); hex.EncodeToString(h[:]) != v.EnvelopeHash {
				t.Fatal("envelope hash differs")
			}
			pt, err := Open(unhex(t, v.Envelope), priv, v.aad(t))
			if err != nil || hex.EncodeToString(pt) != v.Plaintext {
				t.Fatalf("open vector: %v", err)
			}
		})
	}
}
