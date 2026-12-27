// Every typed message of the Embassy contracts: registration, Officers,
// proposals and decisions.

package eip712

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Domains (ADR-K02 §2.3, plan §7). The contract address is part of every
// domain, so signatures die with a redeploy.
const (
	RegistryName    = "EmbassyRegistry"
	RegistryVersion = "2"

	AgreementsName    = "EmbassyAgreements"
	AgreementsVersion = "1"

	// BlobName / BlobVersion: the blob-fetch domain of embassyblob (verifying
	// contract = EmbassyJobs).
	BlobName    = "AgentTaleEmbassy"
	BlobVersion = "1"
)

// RegistryDomain is the EmbassyRegistry v2 domain.
func RegistryDomain(chainID *big.Int, registry common.Address) Domain {
	return Domain{Name: RegistryName, Version: RegistryVersion, ChainID: chainID, VerifyingContract: registry}
}

// AgreementsDomain is the EmbassyAgreements v1 domain.
func AgreementsDomain(chainID *big.Int, agreements common.Address) Domain {
	return Domain{Name: AgreementsName, Version: AgreementsVersion, ChainID: chainID, VerifyingContract: agreements}
}

// BlobDomain is the BlobFetch domain (verifyingContract = EmbassyJobs).
func BlobDomain(chainID *big.Int, jobs common.Address) Domain {
	return Domain{Name: BlobName, Version: BlobVersion, ChainID: chainID, VerifyingContract: jobs}
}

// Message types. Field order is part of the hash and must match the
// contracts' *_TYPEHASH constants (checked by the vector test).
var (
	RegisterNodeType = Type{Name: "RegisterNode", Fields: []Field{
		{"node", "address"}, {"owner", "address"}, {"encPubKey", "bytes32"}, {"nonce", "uint256"}, {"deadline", "uint256"},
	}}
	SetOfficerType = Type{Name: "SetOfficer", Fields: []Field{
		{"node", "address"}, {"officer", "address"}, {"active", "bool"}, {"nonce", "uint256"}, {"deadline", "uint256"},
	}}
	FreezeNodeType = Type{Name: "FreezeNode", Fields: []Field{
		{"node", "address"}, {"nonce", "uint256"}, {"deadline", "uint256"},
	}}
	ProposeAgreementType = Type{Name: "ProposeAgreement", Fields: []Field{
		{"agreementId", "bytes32"}, {"requester", "address"}, {"provider", "address"}, {"templateHash", "bytes32"},
		{"termsHash", "bytes32"}, {"validUntil", "uint64"}, {"maxRuns", "uint32"}, {"deadline", "uint256"},
	}}
	AgreementDecisionType = Type{Name: "AgreementDecision", Fields: []Field{
		{"agreementId", "bytes32"}, {"termsHash", "bytes32"}, {"decision", "uint8"}, {"deadline", "uint256"},
	}}
	ReportApprovalType = Type{Name: "ReportApproval", Fields: []Field{
		{"agreementId", "bytes32"}, {"reportId", "bytes32"}, {"contentHash", "bytes32"}, {"deadline", "uint256"},
	}}
	// ReportDecisionType is off-chain (F-DLV-02): the node verifies the
	// Officer's reject / reject_rerun; approve uses ReportApprovalType,
	// which the contract checks.
	ReportDecisionType = Type{Name: "ReportDecision", Fields: []Field{
		{"agreementId", "bytes32"}, {"reportId", "bytes32"}, {"contentHash", "bytes32"}, {"decision", "uint8"},
		{"reasonHash", "bytes32"}, {"deadline", "uint256"},
	}}
	BlobFetchType = Type{Name: "BlobFetch", Fields: []Field{
		{"jobId", "uint256"}, {"blobId", "bytes32"}, {"kind", "uint8"}, {"ts", "uint64"},
	}}
	// ManualDisputeType is the requester Officer's manual dispute
	// (EmbassyAgreements.manuallyDisputeReport, agreements domain).
	ManualDisputeType = Type{Name: "ManualDispute", Fields: []Field{
		{"agreementId", "bytes32"}, {"reportId", "bytes32"}, {"reasonHash", "bytes32"}, {"deadline", "uint256"},
	}}
	// JobDecisionType is off-chain: the recipient Officer's approve/reject of
	// an inbound job (F-GW-03b), in the jobs (BlobDomain) domain.
	JobDecisionType = Type{Name: "JobDecision", Fields: []Field{
		{"recipient", "address"}, {"jobId", "uint256"}, {"approve", "bool"},
		{"reasonCode", "uint8"}, {"reasonHash", "bytes32"}, {"deadline", "uint256"},
	}}
)

// Decision is AgreementDecision.decision.
type Decision uint8

const (
	DecisionAccept              Decision = 1
	DecisionReject              Decision = 2
	DecisionCancel              Decision = 3
	DecisionRequestCancellation Decision = 4
)

// RegisterNodeDigest — owner authorises `node` to register with encPubKey.
func RegisterNodeDigest(d Domain, node, owner common.Address, encPubKey [32]byte, nonce, deadline *big.Int) (common.Hash, error) {
	return Digest(d, RegisterNodeType, node, owner, encPubKey, nonce, deadline)
}

// SetOfficerDigest — owner adds (active) or removes an officer of `node`.
func SetOfficerDigest(d Domain, node, officer common.Address, active bool, nonce, deadline *big.Int) (common.Hash, error) {
	return Digest(d, SetOfficerType, node, officer, active, nonce, deadline)
}

// FreezeNodeDigest — owner freezes `node`.
func FreezeNodeDigest(d Domain, node common.Address, nonce, deadline *big.Int) (common.Hash, error) {
	return Digest(d, FreezeNodeType, node, nonce, deadline)
}

// Proposal is the ProposeAgreement message.
type Proposal struct {
	AgreementID  [32]byte
	Requester    common.Address
	Provider     common.Address
	TemplateHash [32]byte
	TermsHash    [32]byte
	ValidUntil   uint64
	MaxRuns      uint32
	Deadline     *big.Int
}

// ProposeAgreementDigest — requester officer proposes.
func ProposeAgreementDigest(d Domain, p Proposal) (common.Hash, error) {
	return Digest(d, ProposeAgreementType, p.AgreementID, p.Requester, p.Provider, p.TemplateHash, p.TermsHash,
		p.ValidUntil, p.MaxRuns, p.Deadline)
}

// AgreementDecisionDigest — officer decision 1..4 on an agreement.
func AgreementDecisionDigest(d Domain, agreementID, termsHash [32]byte, decision Decision, deadline *big.Int) (common.Hash, error) {
	return Digest(d, AgreementDecisionType, agreementID, termsHash, uint8(decision), deadline)
}

// ReportApprovalDigest — provider officer approves a report for anchoring (K-11: reportId is signed).
func ReportApprovalDigest(d Domain, agreementID, reportID, contentHash [32]byte, deadline *big.Int) (common.Hash, error) {
	return Digest(d, ReportApprovalType, agreementID, reportID, contentHash, deadline)
}

// ReportDecision values (ReportDecisionType.decision).
const (
	ReportDecisionReject      uint8 = 2
	ReportDecisionRejectRerun uint8 = 3
)

// ReportDecisionDigest — provider officer rejects a report (reasonHash =
// keccak256 of the reason text).
func ReportDecisionDigest(d Domain, agreementID, reportID, contentHash [32]byte, decision uint8, reasonHash [32]byte, deadline *big.Int) (common.Hash, error) {
	return Digest(d, ReportDecisionType, agreementID, reportID, contentHash, decision, reasonHash, deadline)
}

// BlobFetchDigest — a node asks a peer for a job blob.
func BlobFetchDigest(d Domain, jobID *big.Int, blobID [32]byte, kind uint8, ts uint64) (common.Hash, error) {
	return Digest(d, BlobFetchType, jobID, blobID, kind, ts)
}
