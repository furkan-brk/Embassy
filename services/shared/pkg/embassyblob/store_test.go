package embassyblob

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/objstore"
)

func sealedEnvelope(t *testing.T, n int) ([]byte, [32]byte) {
	t.Helper()
	_, pub := keyPair(t)
	id, _ := embassycrypto.NewBlobID(nil)
	aad := embassycrypto.PayloadAAD{ChainID: testChainID, Jobs: testJobs, BlobID: id, ToKeyVersion: 1}
	env, err := embassycrypto.Seal(nil, pub, aad, make([]byte, n))
	if err != nil {
		t.Fatal(err)
	}
	return env, id
}

func keyPair(t *testing.T) (embassycrypto.PrivateKey, embassycrypto.PublicKey) {
	t.Helper()
	k, _ := embassycrypto.GenerateKey(nil)
	p, _ := k.Public()
	return k, p
}

func newStore(t *testing.T, opt Options) (*Store, *MemObjectStore, *MemCatalog) {
	t.Helper()
	obj, cat := NewMemObjectStore(), NewMemCatalog()
	s, err := New(obj, cat, opt)
	if err != nil {
		t.Fatal(err)
	}
	return s, obj, cat
}

func TestStore_PutGetDelete(t *testing.T) {
	s, obj, _ := newStore(t, Options{})
	ctx := context.Background()
	env, id := sealedEnvelope(t, 10)
	rec, err := s.Put(ctx, id, KindPayload, env)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Hash != embassycrypto.PayloadHash(env) || rec.Size != uint32(len(env)) {
		t.Fatal("record hash/size")
	}
	got, r2, err := s.Get(ctx, id)
	if err != nil || !bytes.Equal(got, env) || r2.Kind != KindPayload {
		t.Fatalf("get: %v", err)
	}
	if _, err := s.Put(ctx, id, KindPayload, env); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate id: %v", err)
	}
	if err := s.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Get(ctx, id); !errors.Is(err, ErrNotFound) || !errors.Is(err, objstore.ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
	if obj.Len() != 0 {
		t.Fatal("object left behind")
	}
	if err := s.Delete(ctx, id); err != nil {
		t.Fatalf("deleting an absent blob: %v", err)
	}
}

func TestStore_RefusesPlaintextAndOversize(t *testing.T) {
	s, obj, _ := newStore(t, Options{MaxBlobBytes: 2048})
	ctx := context.Background()
	for name, data := range map[string][]byte{
		"plaintext json": []byte(`{"tool":"x","args":{"tc":"12345678901"}}`),
		"1 KiB of zeros": make([]byte, 1024), // right size, wrong version byte
		"odd size":       append([]byte{embassycrypto.Version}, make([]byte, 1500)...),
	} {
		if _, err := s.Put(ctx, [32]byte{1}, KindPayload, data); !errors.Is(err, ErrNotEnvelope) {
			t.Errorf("%s: %v", name, err)
		}
	}
	env, id := sealedEnvelope(t, 3000) // 4 KiB bucket > 2 KiB limit
	if _, err := s.Put(ctx, id, KindPayload, env); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("oversize: %v", err)
	}
	_, pub := keyPair(t)
	if _, err := s.SealPayload(ctx, PayloadParams{ChainID: testChainID, Jobs: testJobs, RecipientPub: pub, ToKeyVersion: 1},
		make([]byte, 3000)); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("seal oversize: %v", err)
	}
	if _, err := s.Put(ctx, id, Kind(0), env); err == nil {
		t.Fatal("kind 0 accepted")
	}
	if obj.Len() != 0 {
		t.Fatal("refused data was stored")
	}
}

func TestStore_SweepDeletesExpiredOnly(t *testing.T) {
	ttl := 7 * 24 * time.Hour
	s, obj, cat := newStore(t, Options{TTL: ttl})
	ctx := context.Background()
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	put := func(createdAgo time.Duration, jobID *big.Int, terminalAgo time.Duration) [32]byte {
		env, id := sealedEnvelope(t, 1)
		if _, err := s.Put(ctx, id, KindPayload, env); err != nil {
			t.Fatal(err)
		}
		_ = cat.update(id, func(r *Record) { r.CreatedAt = now.Add(-createdAgo) })
		if jobID != nil {
			_ = s.BindJob(ctx, id, jobID)
		}
		if terminalAgo >= 0 {
			_ = s.MarkTerminal(ctx, id, now.Add(-terminalAgo))
		}
		return id
	}
	day := 24 * time.Hour
	expiredTerminal := put(10*day, big.NewInt(1), 8*day)
	exactlyAtTTL := put(10*day, big.NewInt(2), ttl)
	freshTerminal := put(10*day, big.NewInt(3), 6*day)
	openOldJob := put(30*day, big.NewInt(4), -1) // Accepted forever: never swept
	orphanOld := put(8*day, nil, -1)             // createJob never landed
	orphanNew := put(1*day, nil, -1)

	n, err := s.Sweep(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("deleted %d, want 3", n)
	}
	for _, id := range [][32]byte{expiredTerminal, exactlyAtTTL, orphanOld} {
		if _, _, err := s.Get(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("%x not swept", id[:4])
		}
		if _, err := obj.Get(ctx, ObjectKey(id)); !errors.Is(err, ErrNotFound) {
			t.Errorf("%x object left", id[:4])
		}
	}
	for _, id := range [][32]byte{freshTerminal, openOldJob, orphanNew} {
		if _, _, err := s.Get(ctx, id); err != nil {
			t.Errorf("%x swept too early: %v", id[:4], err)
		}
	}
	if n, _ := s.Sweep(ctx, now); n != 0 {
		t.Fatalf("second sweep deleted %d", n)
	}
}

type failingDelete struct{ *MemObjectStore }

func (failingDelete) Delete(context.Context, string) error { return errors.New("minio down") }

func TestStore_SweepKeepsRecordWhenObjectDeleteFails(t *testing.T) {
	cat := NewMemCatalog()
	s, err := New(failingDelete{NewMemObjectStore()}, cat, Options{SweepBatch: 1})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	env, id := sealedEnvelope(t, 1)
	if _, err := s.Put(ctx, id, KindPayload, env); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkTerminal(ctx, id, time.Now().Add(-30*24*time.Hour))
	n, err := s.Sweep(ctx, time.Now())
	if n != 0 || err == nil || !strings.Contains(err.Error(), "minio down") {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if _, err := cat.Get(ctx, id); err != nil {
		t.Fatal("record dropped although the object is still there")
	}
}

func TestNew_RejectsDisabledObjstore(t *testing.T) {
	var disabled *objstore.Store // objstore.New("") returns (nil, nil)
	if _, err := New(disabled, NewMemCatalog(), Options{}); err == nil {
		t.Fatal("nil *objstore.Store accepted")
	}
	if _, err := New(nil, NewMemCatalog(), Options{}); err == nil {
		t.Fatal("nil object store accepted")
	}
	var _ ObjectStore = (*objstore.Store)(nil) // *objstore.Store satisfies the interface
}

func TestDirStore(t *testing.T) {
	root := t.TempDir()
	d, err := NewDirStore(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := ObjectKey([32]byte{7})
	if err := d.Put(ctx, key, []byte("ct"), ""); err != nil {
		t.Fatal(err)
	}
	b, err := d.Get(ctx, key)
	if err != nil || string(b) != "ct" {
		t.Fatalf("get: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(key))); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Get(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
	for _, bad := range []string{"../escape", "/abs", `a\b`, "c:x", ""} {
		if err := d.Put(ctx, bad, nil, ""); err == nil {
			t.Errorf("key %q accepted", bad)
		}
	}
	// Works as a Store backend end to end.
	s, err := New(d, NewMemCatalog(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	env, id := sealedEnvelope(t, 5)
	if _, err := s.Put(ctx, id, KindResult, env); err != nil {
		t.Fatal(err)
	}
	if got, _, err := s.Get(ctx, id); err != nil || !bytes.Equal(got, env) {
		t.Fatalf("dir-backed store: %v", err)
	}
}
