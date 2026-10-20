package embassyblob

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

// ADR K3: nothing payload-related — not even ciphertext — goes on-chain. The
// only things a node writes about a blob are the OnChainRef fields, passed as
// createJob/completeJob arguments.

const createJobABI = `[{"type":"function","name":"createJob","stateMutability":"nonpayable",
 "inputs":[{"name":"to","type":"address"},{"name":"toKeyVersion","type":"uint32"},
  {"name":"payloadHash","type":"bytes32"},{"name":"payloadBlobId","type":"bytes32"},
  {"name":"payloadSize","type":"uint32"}],"outputs":[{"name":"jobId","type":"uint256"}]}]`

func TestInvariant_OnChainRefHoldsNoPayloadBytes(t *testing.T) {
	typ := reflect.TypeOf(OnChainRef{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		switch f.Type.Kind() {
		case reflect.Array, reflect.Uint32:
		default:
			t.Fatalf("OnChainRef.%s is %s — only fixed-size fields may go on-chain", f.Name, f.Type)
		}
	}
	if typ.NumField() != 3 {
		t.Fatalf("OnChainRef grew to %d fields; re-check ADR K3 before adding any", typ.NumField())
	}
}

func TestInvariant_CreateJobCalldataCarriesNoPayload(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(createJobABI))
	if err != nil {
		t.Fatal(err)
	}
	a, b := newNode(t), newNode(t)
	ctx := context.Background()
	marker := []byte("TC=12345678901;email=kisi@example.com;")

	var lengths []int
	for _, size := range []int{1, 4 << 10, 1 << 20} {
		plaintext := bytes.Repeat(marker, size/len(marker)+1)[:size]
		ref, err := a.store.SealPayload(ctx, PayloadParams{ChainID: testChainID, Jobs: testJobs, From: a.addr, To: b.addr,
			RecipientPub: b.encPub, ToKeyVersion: 1}, plaintext)
		if err != nil {
			t.Fatal(err)
		}
		calldata, err := parsed.Pack("createJob", b.addr, uint32(1), ref.Hash, ref.BlobID, ref.Size)
		if err != nil {
			t.Fatal(err)
		}
		lengths = append(lengths, len(calldata))

		if bytes.Contains(calldata, marker[:8]) {
			t.Fatalf("size %d: plaintext appears in calldata", size)
		}
		env, _, err := a.store.Get(ctx, ref.BlobID)
		if err != nil {
			t.Fatal(err)
		}
		if size <= 4<<10 { // every 16-byte window of the ciphertext is absent
			for i := 0; i+16 <= len(env); i++ {
				if bytes.Contains(calldata, env[i:i+16]) {
					t.Fatalf("size %d: envelope bytes [%d:%d] appear in calldata", size, i, i+16)
				}
			}
		}
		if uint32(len(env)) != ref.Size {
			t.Fatal("payloadSize must be the padded envelope length")
		}
	}
	// 4-byte selector + 5 static words, regardless of the payload.
	for _, l := range lengths {
		if l != 4+5*32 {
			t.Fatalf("calldata length %v depends on payload size", lengths)
		}
	}
}

func TestInvariant_BlobIDIsNotDerivedFromContent(t *testing.T) {
	a, b := newNode(t), newNode(t)
	p := PayloadParams{ChainID: testChainID, Jobs: testJobs, From: a.addr, To: b.addr, RecipientPub: b.encPub, ToKeyVersion: 1}
	r1, err := a.store.SealPayload(context.Background(), p, []byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	r2, err := a.store.SealPayload(context.Background(), p, []byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if r1.BlobID == r2.BlobID || r1.Hash == r2.Hash {
		t.Fatal("identical plaintexts must not produce linkable on-chain values")
	}
	if r1.Size != r2.Size {
		t.Fatal("size bucket must depend only on length")
	}
}
