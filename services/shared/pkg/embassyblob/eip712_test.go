package embassyblob

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// Cross-check BlobFetchDigest against go-ethereum's generic EIP-712 encoder
// (the one wallets and eth_signTypedData_v4 use).
func TestBlobFetchDigest_MatchesGethTypedData(t *testing.T) {
	jobID, _ := new(big.Int).SetString("81985529216486895000000000000000000000001", 10)
	blobID := [32]byte{0xb1, 0x0b}
	ts := uint64(1760961600)
	got, err := BlobFetchDigest(testDomain, jobID, blobID, KindResult, ts)
	if err != nil {
		t.Fatal(err)
	}
	td := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {
				{Name: "name", Type: "string"}, {Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"},
			},
			"BlobFetch": {
				{Name: "jobId", Type: "uint256"}, {Name: "blobId", Type: "bytes32"},
				{Name: "kind", Type: "uint8"}, {Name: "ts", Type: "uint64"},
			},
		},
		PrimaryType: "BlobFetch",
		Domain: apitypes.TypedDataDomain{Name: "AgentTaleEmbassy", Version: "1",
			ChainId: math.NewHexOrDecimal256(10143), VerifyingContract: testJobs.Hex()},
		Message: apitypes.TypedDataMessage{
			"jobId": jobID.String(), "blobId": "0x" + hex.EncodeToString(blobID[:]),
			"kind": "2", "ts": "1760961600",
		},
	}
	want, _, err := apitypes.TypedDataAndHash(td)
	if err != nil {
		t.Fatal(err)
	}
	if !bytesEq(got[:], want) {
		t.Fatalf("digest %x, geth %x", got, want)
	}
}

func bytesEq(a, b []byte) bool { return hex.EncodeToString(a) == hex.EncodeToString(b) }

func TestBlobFetchDigest_BindsEveryField(t *testing.T) {
	base, _ := BlobFetchDigest(testDomain, big.NewInt(1), [32]byte{1}, KindPayload, 100)
	variants := map[string][32]byte{}
	variants["job"], _ = BlobFetchDigest(testDomain, big.NewInt(2), [32]byte{1}, KindPayload, 100)
	variants["blob"], _ = BlobFetchDigest(testDomain, big.NewInt(1), [32]byte{2}, KindPayload, 100)
	variants["kind"], _ = BlobFetchDigest(testDomain, big.NewInt(1), [32]byte{1}, KindResult, 100)
	variants["ts"], _ = BlobFetchDigest(testDomain, big.NewInt(1), [32]byte{1}, KindPayload, 101)
	variants["chain"], _ = BlobFetchDigest(Domain{ChainID: big.NewInt(1), Jobs: testJobs}, big.NewInt(1), [32]byte{1}, KindPayload, 100)
	variants["redeploy"], _ = BlobFetchDigest(Domain{ChainID: testChainID, Jobs: common.HexToAddress("0x1")}, big.NewInt(1), [32]byte{1}, KindPayload, 100)
	for name, d := range variants {
		if d == base {
			t.Errorf("%s not bound", name)
		}
	}
	if _, err := BlobFetchDigest(Domain{}, big.NewInt(1), [32]byte{}, KindPayload, 0); err == nil {
		t.Error("nil chainId accepted")
	}
	if _, err := BlobFetchDigest(testDomain, big.NewInt(-1), [32]byte{}, KindPayload, 0); err == nil {
		t.Error("negative jobId accepted")
	}
}

func TestSignRecover(t *testing.T) {
	key, _ := crypto.GenerateKey()
	s := NewKeySigner(key)
	sig, err := SignBlobFetch(context.Background(), s, testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 55)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RecoverBlobFetchSigner(testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 55, sig)
	if err != nil || got != s.Address() {
		t.Fatalf("recover: %v %s", err, got.Hex())
	}
	// v as 0/1 is accepted too.
	raw, _ := hex.DecodeString(sig[2:])
	raw[64] -= 27
	if got, err := RecoverBlobFetchSigner(testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 55, hex.EncodeToString(raw)); err != nil || got != s.Address() {
		t.Fatalf("v 0/1: %v", err)
	}
	// Different message → different signer.
	if got, _ := RecoverBlobFetchSigner(testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 56, sig); got == s.Address() {
		t.Fatal("ts not bound")
	}
	// High-s twin of a valid signature is rejected (malleability).
	raw[64] += 27
	sv := new(big.Int).SetBytes(raw[32:64])
	sv.Sub(crypto.S256().Params().N, sv)
	hi := append(append(append([]byte(nil), raw[:32]...), common.LeftPadBytes(sv.Bytes(), 32)...), raw[64]^1)
	if _, err := RecoverBlobFetchSigner(testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 55, hex.EncodeToString(hi)); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("high-s accepted: %v", err)
	}
	for _, bad := range []string{"", "0x00", "zz", "0x" + hex.EncodeToString(make([]byte, 65))} {
		if _, err := RecoverBlobFetchSigner(testDomain, big.NewInt(9), [32]byte{3}, KindPayload, 55, bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestBlobIDFormat(t *testing.T) {
	id := [32]byte{0xab, 0xcd}
	s := FormatBlobID(id)
	if len(s) != 64 {
		t.Fatal(s)
	}
	if got, ok := ParseBlobID(s); !ok || got != id {
		t.Fatal("round trip")
	}
	for _, bad := range []string{"0x" + s[2:], s[:63], s + "0", "AB" + s[2:], "zz" + s[2:]} {
		if _, ok := ParseBlobID(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}
