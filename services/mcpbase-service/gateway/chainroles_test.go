package gateway

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type fakeRoleSource struct {
	owner    common.Address
	officers map[common.Address]bool
	err      error
	calls    atomic.Int32
}

func (f *fakeRoleSource) OwnerOfFinalized(context.Context, common.Address) (common.Address, error) {
	f.calls.Add(1)
	return f.owner, f.err
}

func (f *fakeRoleSource) IsOfficerFinalized(_ context.Context, _, a common.Address) (bool, error) {
	f.calls.Add(1)
	return f.officers[a], f.err
}

const (
	tNode    = "0x1111111111111111111111111111111111111111"
	tOwner   = "0x2222222222222222222222222222222222222222"
	tOfficer = "0x3333333333333333333333333333333333333333"
)

func TestRegistryChainRoles_ReadsAndCaches(t *testing.T) {
	src := &fakeRoleSource{owner: common.HexToAddress(tOwner), officers: map[common.Address]bool{common.HexToAddress(tOfficer): true}}
	r := NewRegistryChainRoles(src, time.Minute)
	now := time.Unix(1000, 0)
	r.now = func() time.Time { return now }
	ctx := context.Background()

	owner, err := r.OwnerOf(ctx, tNode)
	if err != nil || owner != tOwner {
		t.Fatalf("owner = %q, %v", owner, err)
	}
	ok, err := r.IsOfficer(ctx, tNode, tOfficer)
	if err != nil || !ok {
		t.Fatalf("officer = %v, %v", ok, err)
	}
	if ok, _ := r.IsOfficer(ctx, tNode, tOwner); ok {
		t.Fatal("owner reported as officer")
	}
	if ok, _ := r.IsOfficer(ctx, tNode, tNode); ok {
		t.Fatal("operator reported as officer")
	}
	before := src.calls.Load()
	_, _ = r.OwnerOf(ctx, tNode)
	_, _ = r.IsOfficer(ctx, tNode, tOfficer)
	if src.calls.Load() != before {
		t.Fatal("cached answers re-read the chain")
	}

	// Revocation becomes visible after the TTL (or Invalidate).
	src.officers[common.HexToAddress(tOfficer)] = false
	now = now.Add(time.Minute)
	if ok, _ := r.IsOfficer(ctx, tNode, tOfficer); ok {
		t.Fatal("revoked officer still served after TTL")
	}
	src.officers[common.HexToAddress(tOfficer)] = true
	r.Invalidate()
	if ok, _ := r.IsOfficer(ctx, tNode, tOfficer); !ok {
		t.Fatal("Invalidate did not drop the cache")
	}
}

func TestRegistryChainRoles_FailsClosedAndPending(t *testing.T) {
	src := &fakeRoleSource{err: errors.New("rpc down")}
	r := NewRegistryChainRoles(src, time.Minute)
	ctx := context.Background()
	if ok, err := r.IsOfficer(ctx, tNode, tOfficer); err == nil || ok {
		t.Fatalf("rpc error must fail closed: %v %v", ok, err)
	}
	src.err = nil // errors are not cached
	src.officers = map[common.Address]bool{}
	if _, err := r.IsOfficer(ctx, tNode, tOfficer); err != nil {
		t.Fatal(err)
	}
	if _, err := r.OwnerOf(ctx, "nope"); err == nil {
		t.Fatal("bad address accepted")
	}

	// Pending until the chain says yes.
	if err := r.Pending.SetPendingOfficer(tNode, tOfficer, true); err != nil {
		t.Fatal(err)
	}
	if p, _ := r.IsPendingOfficer(ctx, tNode, tOfficer); !p {
		t.Fatal("pending not reported")
	}
	src.officers[common.HexToAddress(tOfficer)] = true
	r.Invalidate()
	if ok, _ := r.IsOfficer(ctx, tNode, tOfficer); !ok {
		t.Fatal("officer not read")
	}
	if p, _ := r.IsPendingOfficer(ctx, tNode, tOfficer); p {
		t.Fatal("pending flag survived a finalized officer")
	}
	if owner, _ := r.OwnerOf(ctx, tNode); owner != "" {
		t.Fatalf("zero owner should read as empty, got %q", owner)
	}
}
