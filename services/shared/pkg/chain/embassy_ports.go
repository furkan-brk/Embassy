package chain

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

// RegistryPort adapts the finalized registry reader to
// embassyports.IChainRegistry (F-FND-02, F-CHN-05). Owner, officer and
// frozen state come from the FINALIZED block (ADR-K10); the node record
// (key, endpoint, name) is the reader's own Node call.
type RegistryPort struct{ R *EmbassyNodeReader }

var _ embassyports.IChainRegistry = RegistryPort{}

func parseNodeAddr(s string) (common.Address, error) {
	if !common.IsHexAddress(strings.TrimSpace(s)) {
		return common.Address{}, errors.New("chain: invalid node address")
	}
	return common.HexToAddress(strings.TrimSpace(s)), nil
}

// OwnerOf returns the finalized owner, lowercase; "" + ErrNotFound when none.
func (p RegistryPort) OwnerOf(ctx context.Context, node string) (string, error) {
	n, err := parseNodeAddr(node)
	if err != nil {
		return "", err
	}
	o, err := p.R.OwnerOfFinalized(ctx, n)
	if err != nil {
		return "", err
	}
	if o == (common.Address{}) {
		return "", embassyports.ErrNotFound
	}
	return strings.ToLower(o.Hex()), nil
}

// IsOfficer reports the finalized officer flag of wallet on node.
func (p RegistryPort) IsOfficer(ctx context.Context, node, wallet string) (bool, error) {
	n, err := parseNodeAddr(node)
	if err != nil {
		return false, err
	}
	w, err := parseNodeAddr(wallet)
	if err != nil {
		return false, err
	}
	return p.R.IsOfficerFinalized(ctx, n, w)
}

// Node returns the registry record; a never-registered node is ErrNotFound.
func (p RegistryPort) Node(ctx context.Context, node string) (embassyports.NodeRecord, error) {
	n, err := parseNodeAddr(node)
	if err != nil {
		return embassyports.NodeRecord{}, err
	}
	rec, err := p.R.Node(ctx, n)
	if err != nil {
		return embassyports.NodeRecord{}, err
	}
	if rec.KeyVersion == 0 {
		return embassyports.NodeRecord{}, embassyports.ErrNotFound
	}
	owner, err := p.OwnerOf(ctx, node)
	if err != nil && !errors.Is(err, embassyports.ErrNotFound) {
		return embassyports.NodeRecord{}, err
	}
	frozen, err := p.R.FrozenFinalized(ctx, n)
	if err != nil {
		return embassyports.NodeRecord{}, err
	}
	return embassyports.NodeRecord{
		Node: strings.ToLower(n.Hex()), Owner: owner, EncPubKey: hex.EncodeToString(rec.EncPubKey[:]),
		BlobEndpoint: rec.BlobEndpoint, DisplayName: rec.DisplayName, Frozen: frozen,
	}, nil
}
