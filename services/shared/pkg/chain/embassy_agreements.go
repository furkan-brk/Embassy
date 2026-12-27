// Client for the EmbassyAgreements contract: agreements, anchors, receipts
// and disputes.

package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
)

// EmbassyAgreements v1 client (ADR-K02 §2.2, F-CHN-03/09). Every write is sent
// by this node (operator) wallet; decisions and report approvals carry an
// officer's EIP-712 signature that the contract verifies against
// EmbassyRegistry.isOfficer. Revert reasons decode into the typed errors in
// embassy_errors.go (ErrWrongParty, *ErrNotOfficer, ErrAgreementNotActive, …).

// embassyAgreementsABIJSON is the subset of contracts/contracts/EmbassyAgreements.sol
// the node uses (contract-owner pause/ownership functions omitted). Topics are
// checked against the signatures and this ABI in embassy_agreements_test.go.
const embassyAgreementsABIJSON = `[
  {"type":"function","name":"manuallyDisputeReport","stateMutability":"nonpayable","inputs":[{"type":"bytes32"},{"type":"bytes32"},{"type":"bytes32"},{"type":"uint256"},{"type":"bytes"}],"outputs":[]},
  {"type":"event","name":"ReportManuallyDisputed","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"address","name":"officer","indexed":false},{"type":"bytes32","name":"reasonHash","indexed":false}]},
  {"type":"event","name":"AgreementAccepted","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"address","name":"officer","indexed":false}]},
  {"type":"event","name":"AgreementCancelled","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"by","indexed":true},{"type":"address","name":"officer","indexed":false}]},
  {"type":"event","name":"AgreementFulfilled","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"uint32","name":"confirmed","indexed":false}]},
  {"type":"event","name":"AgreementProposed","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"bytes32","name":"templateHash","indexed":false},{"type":"bytes32","name":"termsHash","indexed":false},{"type":"uint64","name":"validUntil","indexed":false},{"type":"uint32","name":"maxRuns","indexed":false},{"type":"address","name":"officer","indexed":false}]},
  {"type":"event","name":"AgreementRejected","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"address","name":"officer","indexed":false},{"type":"bytes32","name":"reasonHash","indexed":false}]},
  {"type":"event","name":"AuditHeadAnchored","anonymous":false,"inputs":[{"type":"address","name":"node","indexed":true},{"type":"uint64","name":"index","indexed":false},{"type":"bytes32","name":"headHash","indexed":false}]},
  {"type":"event","name":"CancellationRequested","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"address","name":"by","indexed":true},{"type":"address","name":"officer","indexed":false}]},
  {"type":"event","name":"ReceiptConfirmed","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"uint32","name":"confirmed","indexed":false}]},
  {"type":"event","name":"ReportAnchored","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"provider","indexed":true},{"type":"bytes32","name":"contentHash","indexed":false},{"type":"address","name":"officer","indexed":false}]},
  {"type":"event","name":"ReportDisputed","anonymous":false,"inputs":[{"type":"bytes32","name":"agreementId","indexed":true},{"type":"bytes32","name":"reportId","indexed":true},{"type":"address","name":"requester","indexed":true},{"type":"bytes32","name":"computedHash","indexed":false}]},
  {"type":"function","name":"acceptAgreement","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"officerSig"}],"outputs":[]},
  {"type":"function","name":"agreements","stateMutability":"view","inputs":[{"type":"bytes32","name":""}],"outputs":[{"type":"address","name":"requester"},{"type":"uint64","name":"validUntil"},{"type":"uint32","name":"maxRuns"},{"type":"address","name":"provider"},{"type":"uint32","name":"confirmed"},{"type":"uint8","name":"status"},{"type":"bytes32","name":"templateHash"},{"type":"bytes32","name":"termsHash"},{"type":"uint64","name":"cancelRequestedByRequester"},{"type":"uint64","name":"cancelRequestedByProvider"}]},
  {"type":"function","name":"anchorAuditHead","stateMutability":"nonpayable","inputs":[{"type":"uint64","name":"index"},{"type":"bytes32","name":"headHash"}],"outputs":[]},
  {"type":"function","name":"anchorReport","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"bytes32","name":"reportId"},{"type":"bytes32","name":"contentHash"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"approvalSig"}],"outputs":[]},
  {"type":"function","name":"anchors","stateMutability":"view","inputs":[{"type":"bytes32","name":""},{"type":"bytes32","name":""}],"outputs":[{"type":"bytes32","name":"contentHash"},{"type":"address","name":"officer"},{"type":"uint64","name":"anchoredAt"},{"type":"uint8","name":"state"}]},
  {"type":"function","name":"cancelAgreement","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"officerSig"}],"outputs":[]},
  {"type":"function","name":"confirmReceipt","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"bytes32","name":"reportId"}],"outputs":[]},
  {"type":"function","name":"disputeReport","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"bytes32","name":"reportId"},{"type":"bytes32","name":"computedHash"}],"outputs":[]},
  {"type":"function","name":"isActive","stateMutability":"view","inputs":[{"type":"bytes32","name":"agreementId"}],"outputs":[{"type":"bool","name":""}]},
  {"type":"function","name":"lastAuditHead","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"bytes32","name":""}]},
  {"type":"function","name":"lastAuditIndex","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"uint64","name":""}]},
  {"type":"function","name":"proposeAgreement","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"address","name":"provider"},{"type":"bytes32","name":"templateHash"},{"type":"bytes32","name":"termsHash"},{"type":"uint64","name":"validUntil"},{"type":"uint32","name":"maxRuns"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"officerSig"}],"outputs":[]},
  {"type":"function","name":"registry","stateMutability":"view","inputs":[],"outputs":[{"type":"address","name":""}]},
  {"type":"function","name":"rejectAgreement","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"bytes32","name":"reasonHash"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"officerSig"}],"outputs":[]},
  {"type":"function","name":"requestCancellation","stateMutability":"nonpayable","inputs":[{"type":"bytes32","name":"agreementId"},{"type":"uint256","name":"deadline"},{"type":"bytes","name":"officerSig"}],"outputs":[]}
]`

var embassyAgreementsABI = mustParseABI(embassyAgreementsABIJSON)

// Fallback gas limits = ceil(measured × 1.25) of contracts/test/vectors/embassy-gas.json,
// used only when eth_estimateGas is unavailable (see gasLimitFor).
const (
	embassyGasProposeAgreement    = 172_217 // 137_773
	embassyGasAcceptAgreement     = 63_562  // 50_849
	embassyGasRejectAgreement     = 59_112  // 47_289
	embassyGasCancelAgreement     = 60_625  // 48_500
	embassyGasRequestCancellation = 85_363  // 68_290
	embassyGasAnchorReport        = 115_044 // 92_035
	embassyGasConfirmReceipt      = 57_423  // 45_938
	embassyGasDisputeReport       = 50_540  // 40_432
	embassyGasAnchorAuditHead     = 92_558  // 74_046
)

// AgreementStatus mirrors EmbassyAgreements.Status.
type AgreementStatus uint8

const (
	AgreementNone AgreementStatus = iota
	AgreementProposed
	AgreementActive
	AgreementRejected
	AgreementCancelled
	AgreementFulfilled
)

func (s AgreementStatus) String() string {
	switch s {
	case AgreementProposed:
		return "proposed"
	case AgreementActive:
		return "active"
	case AgreementRejected:
		return "rejected"
	case AgreementCancelled:
		return "cancelled"
	case AgreementFulfilled:
		return "fulfilled"
	}
	return "none"
}

// AnchorState mirrors EmbassyAgreements.AnchorState.
type AnchorState uint8

const (
	AnchorNone AnchorState = iota
	AnchorAnchored
	AnchorConfirmed
	AnchorDisputed
)

// OnchainAgreement is EmbassyAgreements.agreements(id).
type OnchainAgreement struct {
	Requester, Provider        common.Address
	ValidUntil                 uint64
	MaxRuns, Confirmed         uint32
	Status                     AgreementStatus
	TemplateHash, TermsHash    [32]byte
	CancelRequestedByRequester uint64
	CancelRequestedByProvider  uint64
}

// OnchainAnchor is EmbassyAgreements.anchors(agreementId, reportId).
type OnchainAnchor struct {
	ContentHash [32]byte
	Officer     common.Address
	AnchoredAt  uint64
	State       AnchorState
}

// OfficerAuth is an officer's EIP-712 signature with its deadline.
type OfficerAuth struct {
	Deadline  *big.Int
	Signature []byte // 65 bytes r‖s‖v
}

func (a OfficerAuth) validate() error {
	if a.Deadline == nil || a.Deadline.Sign() < 0 {
		return fmt.Errorf("chain: officer signature deadline is required: %w", ErrSignatureExpired)
	}
	if len(a.Signature) != 65 {
		return fmt.Errorf("chain: officer signature must be 65 bytes: %w", ErrInvalidSignature)
	}
	return nil
}

// EmbassyAgreementsClient reads and writes EmbassyAgreements as one node wallet.
type EmbassyAgreementsClient struct {
	embassyContract
}

// NewEmbassyAgreementsClient dials the RPC and prepares the shared signer.
func NewEmbassyAgreementsClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*EmbassyAgreementsClient, error) {
	base, err := newEmbassyContract(rpcURL, contractAddr, privKeyHex, chainID, embassyAgreementsABI, "embassy agreements")
	if err != nil {
		return nil, err
	}
	return &EmbassyAgreementsClient{embassyContract: base}, nil
}

// NewEmbassyAgreementsReader dials rpcURL without a signer for key-less view calls
// (Agreement, Anchor, IsActive, LastAuditIndex, LastAuditHeadFinalized).
func NewEmbassyAgreementsReader(rpcURL, contractAddr string) (*EmbassyAgreementsClient, error) {
	if rpcURL == "" || contractAddr == "" {
		return nil, errors.New("chain: rpc url and contract address are required")
	}
	if !common.IsHexAddress(contractAddr) {
		return nil, errors.New("chain: invalid embassy agreements contract address")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return nil, err
	}
	return &EmbassyAgreementsClient{
		embassyContract: embassyContract{
			ec:   ec,
			abi:  embassyAgreementsABI,
			addr: common.HexToAddress(contractAddr),
		},
	}, nil
}

// Domain is this contract's EIP-712 domain ("EmbassyAgreements" / "1").
func (c *EmbassyAgreementsClient) Domain() eip712.Domain {
	if c.signer == nil {
		return eip712.Domain{}
	}
	return eip712.AgreementsDomain(new(big.Int).Set(c.signer.chainID), c.addr)
}

// ── reads ───────────────────────────────────────────────────────────────────

// Agreement reads agreements(id); an unknown id has Status AgreementNone.
func (c *EmbassyAgreementsClient) Agreement(ctx context.Context, id [32]byte) (OnchainAgreement, error) {
	vals, err := c.call(ctx, "agreements", id)
	if err != nil {
		return OnchainAgreement{}, err
	}
	if len(vals) != 10 {
		return OnchainAgreement{}, fmt.Errorf("chain: agreements: expected 10 outputs, got %d", len(vals))
	}
	var a OnchainAgreement
	var ok [10]bool
	var status uint8
	a.Requester, ok[0] = vals[0].(common.Address)
	a.ValidUntil, ok[1] = vals[1].(uint64)
	a.MaxRuns, ok[2] = vals[2].(uint32)
	a.Provider, ok[3] = vals[3].(common.Address)
	a.Confirmed, ok[4] = vals[4].(uint32)
	status, ok[5] = vals[5].(uint8)
	a.TemplateHash, ok[6] = vals[6].([32]byte)
	a.TermsHash, ok[7] = vals[7].([32]byte)
	a.CancelRequestedByRequester, ok[8] = vals[8].(uint64)
	a.CancelRequestedByProvider, ok[9] = vals[9].(uint64)
	for i, good := range ok {
		if !good {
			return OnchainAgreement{}, fmt.Errorf("chain: agreements: unexpected type for output %d", i)
		}
	}
	a.Status = AgreementStatus(status)
	return a, nil
}

// Anchor reads anchors(agreementId, reportId).
func (c *EmbassyAgreementsClient) Anchor(ctx context.Context, agreementID, reportID [32]byte) (OnchainAnchor, error) {
	vals, err := c.call(ctx, "anchors", agreementID, reportID)
	if err != nil {
		return OnchainAnchor{}, err
	}
	if len(vals) != 4 {
		return OnchainAnchor{}, fmt.Errorf("chain: anchors: expected 4 outputs, got %d", len(vals))
	}
	var an OnchainAnchor
	var ok [4]bool
	var state uint8
	an.ContentHash, ok[0] = vals[0].([32]byte)
	an.Officer, ok[1] = vals[1].(common.Address)
	an.AnchoredAt, ok[2] = vals[2].(uint64)
	state, ok[3] = vals[3].(uint8)
	for i, good := range ok {
		if !good {
			return OnchainAnchor{}, fmt.Errorf("chain: anchors: unexpected type for output %d", i)
		}
	}
	an.State = AnchorState(state)
	return an, nil
}

// IsActive is Active and block.timestamp < validUntil.
func (c *EmbassyAgreementsClient) IsActive(ctx context.Context, id [32]byte) (bool, error) {
	return callBool(ctx, &c.embassyContract, "isActive", id)
}

// LastAuditIndex is the highest audit index node has anchored (0 = none).
func (c *EmbassyAgreementsClient) LastAuditIndex(ctx context.Context, node common.Address) (uint64, error) {
	vals, err := c.call(ctx, "lastAuditIndex", node)
	if err != nil {
		return 0, err
	}
	v, ok := vals[0].(uint64)
	if !ok {
		return 0, fmt.Errorf("chain: lastAuditIndex: unexpected output type %T", vals[0])
	}
	return v, nil
}

// ── writes ──────────────────────────────────────────────────────────────────

// Propose sends proposeAgreement; p.Requester must be this node and auth a
// requester officer's signature over p (eip712.ProposeAgreementDigest).
func (c *EmbassyAgreementsClient) Propose(ctx context.Context, p eip712.Proposal, auth OfficerAuth) (string, error) {
	if c.signer == nil {
		return "", ErrNoSigner
	}
	switch {
	case p.Requester != c.From():
		return "", fmt.Errorf("chain: proposal requester %s is not this node %s: %w", p.Requester.Hex(), c.From().Hex(), ErrWrongParty)
	case p.AgreementID == [32]byte{}:
		return "", ErrZeroAgreementID
	case p.Provider == c.From():
		return "", ErrSelfAgreement
	case p.TemplateHash == [32]byte{} || p.TermsHash == [32]byte{}:
		return "", ErrZeroHash
	case p.MaxRuns == 0:
		return "", ErrZeroMaxRuns
	}
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "proposeAgreement", embassyGasProposeAgreement,
		p.AgreementID, p.Provider, p.TemplateHash, p.TermsHash, p.ValidUntil, p.MaxRuns, auth.Deadline, auth.Signature)
}

// Accept sends acceptAgreement (provider; decision 1).
func (c *EmbassyAgreementsClient) Accept(ctx context.Context, id [32]byte, auth OfficerAuth) (string, error) {
	return c.decide(ctx, "acceptAgreement", embassyGasAcceptAgreement, id, auth)
}

// Reject sends rejectAgreement (provider; decision 2). reasonHash is not signed.
func (c *EmbassyAgreementsClient) Reject(ctx context.Context, id, reasonHash [32]byte, auth OfficerAuth) (string, error) {
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "rejectAgreement", embassyGasRejectAgreement, id, reasonHash, auth.Deadline, auth.Signature)
}

// Cancel sends cancelAgreement (requester withdraws a Proposed agreement; decision 3).
func (c *EmbassyAgreementsClient) Cancel(ctx context.Context, id [32]byte, auth OfficerAuth) (string, error) {
	return c.decide(ctx, "cancelAgreement", embassyGasCancelAgreement, id, auth)
}

// RequestCancellation sends requestCancellation (either party; decision 4).
func (c *EmbassyAgreementsClient) RequestCancellation(ctx context.Context, id [32]byte, auth OfficerAuth) (string, error) {
	return c.decide(ctx, "requestCancellation", embassyGasRequestCancellation, id, auth)
}

func (c *EmbassyAgreementsClient) decide(ctx context.Context, method string, gas uint64, id [32]byte, auth OfficerAuth) (string, error) {
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, method, gas, id, auth.Deadline, auth.Signature)
}

// AnchorReport sends anchorReport with the provider officer's ReportApproval.
func (c *EmbassyAgreementsClient) AnchorReport(ctx context.Context, agreementID, reportID, contentHash [32]byte, auth OfficerAuth) (string, error) {
	if reportID == [32]byte{} || contentHash == [32]byte{} {
		return "", ErrZeroHash
	}
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "anchorReport", embassyGasAnchorReport, agreementID, reportID, contentHash, auth.Deadline, auth.Signature)
}

// ConfirmReceipt sends confirmReceipt (requester; no officer signature, K-05 run counter).
func (c *EmbassyAgreementsClient) ConfirmReceipt(ctx context.Context, agreementID, reportID [32]byte) (string, error) {
	return c.write(ctx, "confirmReceipt", embassyGasConfirmReceipt, agreementID, reportID)
}

// DisputeReport sends disputeReport with the hash the requester recomputed.
func (c *EmbassyAgreementsClient) DisputeReport(ctx context.Context, agreementID, reportID, computedHash [32]byte) (string, error) {
	return c.write(ctx, "disputeReport", embassyGasDisputeReport, agreementID, reportID, computedHash)
}

// ManuallyDisputeReport records an Officer's dispute of a report on-chain.
func (c *EmbassyAgreementsClient) ManuallyDisputeReport(ctx context.Context, agreementID, reportID, reasonHash [32]byte, auth OfficerAuth) (string, error) {
	if err := auth.validate(); err != nil {
		return "", err
	}
	return c.write(ctx, "manuallyDisputeReport", embassyGasAnchorReport, agreementID, reportID, reasonHash, auth.Deadline, auth.Signature)
}

// AnchorAuditHead sends anchorAuditHead(index, headHash); index must grow.
func (c *EmbassyAgreementsClient) AnchorAuditHead(ctx context.Context, index uint64, headHash [32]byte) (string, error) {
	if headHash == [32]byte{} {
		return "", ErrZeroHash
	}
	if index == 0 {
		return "", ErrInvalidAuditIndex
	}
	return c.write(ctx, "anchorAuditHead", embassyGasAnchorAuditHead, index, headHash)
}

// NewEmbassyAgreementsClientWithSigner is NewEmbassyAgreementsClient for a
// node whose wallet lives in the keyring vault (from + Vault.SignTransaction).
func NewEmbassyAgreementsClientWithSigner(rpcURL, contractAddr string, from common.Address, sign SignHashFunc, chainID int64) (*EmbassyAgreementsClient, error) {
	base, err := newEmbassyContractWithSigner(rpcURL, contractAddr, from, sign, chainID, embassyAgreementsABI, "embassy agreements")
	if err != nil {
		return nil, err
	}
	return &EmbassyAgreementsClient{embassyContract: base}, nil
}

// LastAuditHeadFinalized reads lastAuditHead(node) and lastAuditIndex(node)
// at the finalized block (F-STO-07 cross-check, ADR-K10).
func (c *EmbassyAgreementsClient) LastAuditHeadFinalized(ctx context.Context, node common.Address) ([32]byte, uint64, error) {
	var head [32]byte
	vals, err := c.callAt(ctx, finalizedTag, "lastAuditHead", node)
	if err != nil {
		return head, 0, err
	}
	h, ok := vals[0].([32]byte)
	if len(vals) != 1 || !ok {
		return head, 0, errors.New("chain: lastAuditHead: unexpected output")
	}
	vals, err = c.callAt(ctx, finalizedTag, "lastAuditIndex", node)
	if err != nil {
		return head, 0, err
	}
	idx, ok := vals[0].(uint64)
	if len(vals) != 1 || !ok {
		return head, 0, errors.New("chain: lastAuditIndex: unexpected output")
	}
	return h, idx, nil
}
