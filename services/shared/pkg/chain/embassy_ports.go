// Registry and agreement contracts behind the embassyports interfaces.

package chain

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

// RegistryPort adapts the chain readers to embassyports.IChainRegistry (SDD
// Table 29, F-FND-02, F-CHN-05). Owner, officer and frozen state come from
// the FINALIZED block (ADR-K10); the node record (key, endpoint, name) is
// the reader's own Node call. A is optional: without it GetAgreement is
// ErrRPCUnavailable.
//
// The transaction methods (RegisterNode … SubmitLinkOrJob) must persist a
// chain_tasks row for the single signer (SDD §4.6, ADR-K16) and are not
// wired to that queue yet: they return embassyports.ErrNotImplemented.
type RegistryPort struct {
	R *EmbassyNodeReader
	A *EmbassyAgreementsClient
}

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

// GetNode returns the registry record; a never-registered node is
// ErrNotFound.
func (p RegistryPort) GetNode(ctx context.Context, node string) (embassyports.NodeRecord, error) {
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

// GetAgreement is the read-only EmbassyAgreements view; a never-proposed id
// is ErrNotFound.
func (p RegistryPort) GetAgreement(ctx context.Context, agreementID string) (embassyports.AgreementOnChain, error) {
	if p.A == nil {
		return embassyports.AgreementOnChain{}, embassyports.ErrRPCUnavailable
	}
	id, err := parseBytes32(agreementID)
	if err != nil {
		return embassyports.AgreementOnChain{}, err
	}
	a, err := p.A.Agreement(ctx, id)
	if err != nil {
		return embassyports.AgreementOnChain{}, err
	}
	if a.Status == AgreementNone {
		return embassyports.AgreementOnChain{}, embassyports.ErrNotFound
	}
	return embassyports.AgreementOnChain{AgreementID: "0x" + hex.EncodeToString(id[:]),
		Requester: strings.ToLower(a.Requester.Hex()), Provider: strings.ToLower(a.Provider.Hex()),
		TemplateHash: "0x" + hex.EncodeToString(a.TemplateHash[:]), TermsHash: "0x" + hex.EncodeToString(a.TermsHash[:]),
		ValidUntil: int64(a.ValidUntil), MaxRuns: int(a.MaxRuns), Status: embassyports.AgreementStatus(a.Status.String())}, nil
}

func parseBytes32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(s), "0x"))
	if err != nil || len(b) != 32 {
		return out, errors.New("chain: id must be 32 bytes of hex")
	}
	copy(out[:], b)
	return out, nil
}

// RegisterNode implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) RegisterNode(context.Context, embassyports.NodeRegistration) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}

// UpdateNode implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) UpdateNode(context.Context, embassyports.NodeRegistration) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}

// SubmitProposal implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) SubmitProposal(context.Context, embassyports.ProposalTx) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}

// SubmitDecision implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) SubmitDecision(context.Context, string, embassyports.DecisionKind, []byte) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}

// SubmitCancellation implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) SubmitCancellation(context.Context, string, embassyports.CancellationKind) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}

// SubmitLinkOrJob implements IChainRegistry; not wired to chain_tasks yet.
func (RegistryPort) SubmitLinkOrJob(context.Context, embassyports.LinkOrJobOp) (embassyports.TxTicket, error) {
	return embassyports.TxTicket{}, embassyports.ErrNotImplemented
}
