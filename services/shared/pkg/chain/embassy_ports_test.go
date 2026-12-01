package chain

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// F-FND-02: RegistryPort maps the finalized reader onto IChainRegistry. The
// role reads must ask for the "finalized" block (ADR-K10).
func TestRegistryPort_FinalizedReads(t *testing.T) {
	node := common.HexToAddress("0x00000000000000000000000000000000000000a1")
	owner := common.HexToAddress("0x00000000000000000000000000000000000000b2")
	officer := common.HexToAddress("0x00000000000000000000000000000000000000c3")
	unknown := common.HexToAddress("0x00000000000000000000000000000000000000d4")
	pack := func(name string, vals ...interface{}) []byte {
		out, err := embassyRegistryABI.Methods[name].Outputs.Pack(vals...)
		require.NoError(t, err)
		return out
	}
	is := func(input []byte, name string) bool {
		return bytes.HasPrefix(input, embassyRegistryABI.Methods[name].ID)
	}
	arg := func(input []byte, i int) common.Address {
		return common.BytesToAddress(input[4+32*i : 4+32*(i+1)])
	}
	var blocks []string
	f := &embassyFakeRPC{onCall: func(_ common.Address, in []byte, block string) ([]byte, []byte) {
		switch {
		case is(in, "ownerOf"):
			blocks = append(blocks, block)
			if arg(in, 0) == node {
				return pack("ownerOf", owner), nil
			}
			return pack("ownerOf", common.Address{}), nil
		case is(in, "isOfficer"):
			blocks = append(blocks, block)
			return pack("isOfficer", arg(in, 1) == officer), nil
		case is(in, "frozen"):
			blocks = append(blocks, block)
			return pack("frozen", true), nil
		case is(in, "nodes"):
			var key [32]byte
			key[0] = 7
			kv := uint32(0)
			if arg(in, 0) == node {
				kv = 1
			}
			return pack("nodes", key, kv, kv == 1, false, uint64(1), "https://a.invalid/blobs", "Node A"), nil
		}
		return nil, nil
	}}
	r, err := NewEmbassyNodeReader(startEmbassyFake(t, f), testRegistryAddr.Hex())
	require.NoError(t, err)
	p := RegistryPort{R: r}
	ctx := t.Context()

	o, err := p.OwnerOf(ctx, node.Hex())
	require.NoError(t, err)
	require.Equal(t, strings.ToLower(owner.Hex()), o)
	_, err = p.OwnerOf(ctx, unknown.Hex())
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	ok, err := p.IsOfficer(ctx, node.Hex(), officer.Hex())
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = p.IsOfficer(ctx, node.Hex(), unknown.Hex())
	require.NoError(t, err)
	require.False(t, ok)

	rec, err := p.GetNode(ctx, node.Hex())
	require.NoError(t, err)
	require.Equal(t, embassyports.NodeRecord{Node: strings.ToLower(node.Hex()), Owner: strings.ToLower(owner.Hex()),
		EncPubKey: "07" + strings.Repeat("0", 62), BlobEndpoint: "https://a.invalid/blobs", DisplayName: "Node A", Frozen: true}, rec)
	_, err = p.GetNode(ctx, unknown.Hex())
	require.ErrorIs(t, err, embassyports.ErrNotFound)

	for _, bad := range []func() error{
		func() error { _, e := p.OwnerOf(ctx, "nope"); return e },
		func() error { _, e := p.IsOfficer(ctx, "nope", officer.Hex()); return e },
		func() error { _, e := p.IsOfficer(ctx, node.Hex(), "nope"); return e },
		func() error { _, e := p.GetNode(ctx, "nope"); return e },
	} {
		require.Error(t, bad())
	}
	for _, b := range blocks {
		require.Equal(t, "finalized", b)
	}
}

// The transaction methods are declared (SDD Table 29) but not wired to the
// chain_tasks queue yet; GetAgreement needs the agreements client.
func TestRegistryPort_UnwiredMethods(t *testing.T) {
	ctx := context.Background()
	p := RegistryPort{}
	if _, err := p.GetAgreement(ctx, "0x"+strings.Repeat("11", 32)); !errors.Is(err, embassyports.ErrRPCUnavailable) {
		t.Fatalf("GetAgreement without client: %v", err)
	}
	calls := map[string]func() error{
		"RegisterNode":       func() error { _, e := p.RegisterNode(ctx, embassyports.NodeRegistration{}); return e },
		"UpdateNode":         func() error { _, e := p.UpdateNode(ctx, embassyports.NodeRegistration{}); return e },
		"SubmitProposal":     func() error { _, e := p.SubmitProposal(ctx, embassyports.ProposalTx{}); return e },
		"SubmitDecision":     func() error { _, e := p.SubmitDecision(ctx, "x", embassyports.DecisionAccept, nil); return e },
		"SubmitCancellation": func() error { _, e := p.SubmitCancellation(ctx, "x", embassyports.CancelWithdraw); return e },
		"SubmitLinkOrJob":    func() error { _, e := p.SubmitLinkOrJob(ctx, embassyports.LinkOrJobOp{}); return e },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, embassyports.ErrNotImplemented) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
