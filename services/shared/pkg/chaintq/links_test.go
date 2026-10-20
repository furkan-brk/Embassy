package chaintq

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/temporal"
)

type fakeLinks struct {
	err  error
	last string
}

func (f *fakeLinks) rec(op string, args ...any) (string, error) {
	f.last = op + fmt.Sprint(args...)
	return "0xhash", f.err
}
func (f *fakeLinks) ProposeLink(_ context.Context, to common.Address, h [32]byte) (string, error) {
	return f.rec("propose", to, h[0])
}
func (f *fakeLinks) AcceptLink(_ context.Context, from common.Address, h [32]byte) (string, error) {
	return f.rec("accept", from, h[0])
}
func (f *fakeLinks) CounterLink(_ context.Context, from common.Address, h [32]byte) (string, error) {
	return f.rec("counter", from, h[0])
}
func (f *fakeLinks) AcceptCounter(_ context.Context, to common.Address, h [32]byte) (string, error) {
	return f.rec("acceptCounter", to, h[0])
}
func (f *fakeLinks) RejectLink(_ context.Context, from, to common.Address) (string, error) {
	return f.rec("reject", from, to)
}
func (f *fakeLinks) RevokeLink(_ context.Context, from, to common.Address) (string, error) {
	return f.rec("revoke", from, to)
}
func (f *fakeLinks) SetGrant(_ context.Context, from common.Address, h [32]byte) (string, error) {
	return f.rec("grant", from, h[0])
}

func TestLinkActivities_TypedOutcomes(t *testing.T) {
	ctx := context.Background()
	if _, err := (&Activities{}).ProposeLink(ctx, LinkWriteInput{}); linkErrType(err) != ErrTypeNotConfigured {
		t.Fatalf("nil writer: %v", err)
	}
	f := &fakeLinks{}
	a := &Activities{EmbassyLinks: f}
	peer := "0x00000000000000000000000000000000000000b2"
	h := strings.Repeat("ab", 32)
	res, err := a.AcceptLink(ctx, LinkWriteInput{Peer: peer, ScopeHash: h})
	if err != nil || res.TxHash != "0xhash" || !strings.HasPrefix(f.last, "accept") {
		t.Fatalf("accept: %+v %v %s", res, err, f.last)
	}
	if _, err := a.ProposeLink(ctx, LinkWriteInput{Peer: peer}); linkErrType(err) != ErrTypeTxFailed {
		t.Fatalf("propose without hash must be bad input: %v", err)
	}
	if _, err := a.SetGrant(ctx, LinkWriteInput{Peer: peer}); err != nil {
		t.Fatalf("grant with empty hash clears: %v", err)
	}
	if _, err := a.RevokeLink(ctx, LinkWriteInput{From: "x", To: peer}); linkErrType(err) != ErrTypeTxFailed {
		t.Fatalf("revoke bad from: %v", err)
	}
	for _, c := range []struct {
		err  error
		want string
	}{
		{&chain.ErrScopeMismatch{}, ErrTypeEmbassyScopeMismatch},
		{chain.ErrNotProposed, ErrTypeEmbassyLinkState},
		{chain.ErrNothingToRevoke, ErrTypeEmbassyLinkState},
		{chain.ErrNotAuthorized, ErrTypeEmbassyNotAuthorized},
		{chain.ErrZeroScopeHash, ErrTypeEmbassyBadScope},
		{chain.ErrLinkNotActive, ErrTypeEmbassyLinkNotActive},
		{chain.ErrPaused, ErrTypeEmbassyPaused},
		{&chain.ErrNodeInactive{}, ErrTypeEmbassyNodeInactive},
	} {
		f.err = fmt.Errorf("wrapped: %w", c.err)
		_, err := a.CounterLink(ctx, LinkWriteInput{Peer: peer, ScopeHash: h})
		if got := linkErrType(err); got != c.want {
			t.Errorf("%v → %q, want %q", c.err, got, c.want)
		}
	}
}

func linkErrType(err error) string {
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		return app.Type()
	}
	return ""
}
