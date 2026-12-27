// Decodes EmbassyAgreements and Registry v2 events.

package chain

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Topics of EmbassyAgreements v1 and the EmbassyRegistry v2 additions; the
// test recomputes each from its signature and from the embedded ABI.
var (
	TopicAgreementProposed      = common.HexToHash("0x46b8627042592066096ef728ce91447bbf5375326ac5310b5a936ff2035e5fe3") // AgreementProposed(bytes32,address,address,bytes32,bytes32,uint64,uint32,address)
	TopicAgreementAccepted      = common.HexToHash("0x0b7c521f6818b6fc62b15f245e2c1e50b37fe1e3dce46f06f6bbfcb4f39d96c6") // AgreementAccepted(bytes32,address,address)
	TopicAgreementRejected      = common.HexToHash("0x4d964851864829e2495ad3d1afc84b4c5772a2b24ca87524531f4fb1db0c4020") // AgreementRejected(bytes32,address,address,bytes32)
	TopicAgreementCancelled     = common.HexToHash("0x23419e99cf872bfcb1cbe18095e875d7d88d0f1065e7111230a192993ddd72e7") // AgreementCancelled(bytes32,address,address)
	TopicCancellationRequested  = common.HexToHash("0x3af3d776d845af24d5a4ef802738e5b8cc5524cd64b292aeb6cfe426e76d593a") // CancellationRequested(bytes32,address,address)
	TopicAgreementFulfilled     = common.HexToHash("0x65c9370b81c970064bfe4ecc8d9a68b4445c8e925460a189de7816ff57e4bbb0") // AgreementFulfilled(bytes32,uint32)
	TopicReportAnchored         = common.HexToHash("0x5a8ec39df20129c3eea2e13dad4dea40e5b5ae56d3766cda099b739789956091") // ReportAnchored(bytes32,bytes32,address,bytes32,address)
	TopicReceiptConfirmed       = common.HexToHash("0x42dd5cb67a512aeb00741dcad52f9cd5f6b23fd36216abba48a0b0cd7a5a5a14") // ReceiptConfirmed(bytes32,bytes32,address,uint32)
	TopicReportDisputed         = common.HexToHash("0xf4c1620b93e27866ca7fdc722bd30ce608cd299f42c4862dc0c66f9c5dcaa147") // ReportDisputed(bytes32,bytes32,address,bytes32)
	TopicReportManuallyDisputed = embassyAgreementsABI.Events["ReportManuallyDisputed"].ID
	TopicAuditHeadAnchored      = common.HexToHash("0xb12400b8af0ef990a734191a36ee3e1f30fbbbd3f9260663b6d8f9810d20e1e7") // AuditHeadAnchored(address,uint64,bytes32)

	TopicNodeOwnerBound = common.HexToHash("0x22e60bbfcaf6b2e7b3663bf0ecc9d71795ba2ea705cba14b777a65098dd50953") // NodeOwnerBound(address,address)
	TopicOfficerSet     = common.HexToHash("0xee5975930a1a809576f1388b9ff5e4922f955364ba3062de9a8532bf4b08e95e") // OfficerSet(address,address,bool,uint256)
	TopicNodeFrozen     = common.HexToHash("0xea152f9aadcc16b83475dd9f6eea8c8d7da4874250eaeea41e6134686211287d") // NodeFrozen(address,address)
)

// AgreementTopics are every EmbassyAgreements event the listener subscribes to.
func AgreementTopics() []common.Hash {
	return []common.Hash{
		TopicAgreementProposed, TopicAgreementAccepted, TopicAgreementRejected, TopicAgreementCancelled,
		TopicCancellationRequested, TopicAgreementFulfilled, TopicReportAnchored, TopicReceiptConfirmed,
		TopicReportDisputed, TopicReportManuallyDisputed, TopicAuditHeadAnchored,
	}
}

// RegistryTopics are every EmbassyRegistry v2 event.
func RegistryTopics() []common.Hash {
	return []common.Hash{
		TopicNodeRegistered, TopicNodeKeyRotated, TopicNodeUpdated, TopicNodeDeregistered,
		TopicNodeOwnerBound, TopicOfficerSet, TopicNodeFrozen,
	}
}

// NodeOwnerBoundEvent is emitted when a node gets its Owner.
type NodeOwnerBoundEvent struct {
	Node, Owner common.Address
	Raw         types.Log
}

// OfficerSetEvent is emitted when an Officer is added or removed.
type OfficerSetEvent struct {
	Node, Officer common.Address
	Active        bool
	Nonce         *big.Int
	Raw           types.Log
}

// NodeFrozenEvent is emitted when the Owner stops a node.
type NodeFrozenEvent struct {
	Node, Owner common.Address
	Raw         types.Log
}

// AgreementProposedEvent is emitted when a requester proposes an agreement.
type AgreementProposedEvent struct {
	AgreementID         [32]byte
	Requester, Provider common.Address
	TemplateHash        [32]byte
	TermsHash           [32]byte
	ValidUntil          uint64
	MaxRuns             uint32
	Officer             common.Address
	Raw                 types.Log
}

// AgreementDecisionEvent covers AgreementAccepted, AgreementRejected (with
// ReasonHash), AgreementCancelled and CancellationRequested.
type AgreementDecisionEvent struct {
	Name        string
	AgreementID [32]byte
	By          common.Address // provider for accept/reject, the caller otherwise
	Officer     common.Address
	ReasonHash  [32]byte
	Raw         types.Log
}

// AgreementFulfilledEvent is emitted when the agreed number of reports is
// confirmed.
type AgreementFulfilledEvent struct {
	AgreementID [32]byte
	Confirmed   uint32
	Raw         types.Log
}

// ReportAnchoredEvent is emitted when a provider writes a report's hash on-
// chain.
type ReportAnchoredEvent struct {
	AgreementID, ReportID [32]byte
	Provider              common.Address
	ContentHash           [32]byte
	Officer               common.Address
	Raw                   types.Log
}

// ReceiptConfirmedEvent is emitted when the requester confirms a report.
type ReceiptConfirmedEvent struct {
	AgreementID, ReportID [32]byte
	Requester             common.Address
	Confirmed             uint32
	Raw                   types.Log
}

// ReportManuallyDisputedEvent is emitted when a requester's Officer disputes
// a report.
type ReportManuallyDisputedEvent struct {
	AgreementID, ReportID common.Hash
	Requester, Officer    common.Address
	ReasonHash            common.Hash
}

// ReportDisputedEvent is emitted when the received content does not match
// the anchored hash.
type ReportDisputedEvent struct {
	AgreementID, ReportID [32]byte
	Requester             common.Address
	ComputedHash          [32]byte
	Raw                   types.Log
}

// AuditHeadAnchoredEvent is emitted when a node writes the head of its audit
// log on-chain.
type AuditHeadAnchoredEvent struct {
	Node     common.Address
	Index    uint64
	HeadHash [32]byte
	Raw      types.Log
}

func ParseNodeOwnerBound(l types.Log) (*NodeOwnerBoundEvent, error) {
	if err := checkTopics(l, "NodeOwnerBound", TopicNodeOwnerBound, 2, 1); err != nil {
		return nil, err
	}
	return &NodeOwnerBoundEvent{Node: topicAddress(l.Topics[1]), Owner: topicAddress(l.Topics[2]), Raw: l}, nil
}

func ParseOfficerSet(l types.Log) (*OfficerSetEvent, error) {
	var out struct {
		Active bool
		Nonce  *big.Int
	}
	if err := unpackEvent(embassyRegistryABI, "OfficerSet", TopicOfficerSet, 2, 1, l, &out); err != nil {
		return nil, err
	}
	return &OfficerSetEvent{Node: topicAddress(l.Topics[1]), Officer: topicAddress(l.Topics[2]),
		Active: out.Active, Nonce: out.Nonce, Raw: l}, nil
}

func ParseNodeFrozen(l types.Log) (*NodeFrozenEvent, error) {
	if err := checkTopics(l, "NodeFrozen", TopicNodeFrozen, 2, 1); err != nil {
		return nil, err
	}
	return &NodeFrozenEvent{Node: topicAddress(l.Topics[1]), Owner: topicAddress(l.Topics[2]), Raw: l}, nil
}

func ParseAgreementProposed(l types.Log) (*AgreementProposedEvent, error) {
	var out struct {
		TemplateHash [32]byte
		TermsHash    [32]byte
		ValidUntil   uint64
		MaxRuns      uint32
		Officer      common.Address
	}
	if err := unpackEvent(embassyAgreementsABI, "AgreementProposed", TopicAgreementProposed, 3, 2, l, &out); err != nil {
		return nil, err
	}
	return &AgreementProposedEvent{AgreementID: l.Topics[1], Requester: topicAddress(l.Topics[2]),
		Provider: topicAddress(l.Topics[3]), TemplateHash: out.TemplateHash, TermsHash: out.TermsHash,
		ValidUntil: out.ValidUntil, MaxRuns: out.MaxRuns, Officer: out.Officer, Raw: l}, nil
}

func parseDecision(l types.Log, name string, topic common.Hash) (*AgreementDecisionEvent, error) {
	ev := &AgreementDecisionEvent{Name: name, Raw: l}
	if name == "AgreementRejected" {
		var out struct {
			Officer    common.Address
			ReasonHash [32]byte
		}
		if err := unpackEvent(embassyAgreementsABI, name, topic, 2, 2, l, &out); err != nil {
			return nil, err
		}
		ev.Officer, ev.ReasonHash = out.Officer, out.ReasonHash
	} else {
		var out struct{ Officer common.Address }
		if err := unpackEvent(embassyAgreementsABI, name, topic, 2, 2, l, &out); err != nil {
			return nil, err
		}
		ev.Officer = out.Officer
	}
	ev.AgreementID, ev.By = l.Topics[1], topicAddress(l.Topics[2])
	return ev, nil
}

func ParseAgreementAccepted(l types.Log) (*AgreementDecisionEvent, error) {
	return parseDecision(l, "AgreementAccepted", TopicAgreementAccepted)
}

func ParseAgreementRejected(l types.Log) (*AgreementDecisionEvent, error) {
	return parseDecision(l, "AgreementRejected", TopicAgreementRejected)
}

func ParseAgreementCancelled(l types.Log) (*AgreementDecisionEvent, error) {
	return parseDecision(l, "AgreementCancelled", TopicAgreementCancelled)
}

func ParseCancellationRequested(l types.Log) (*AgreementDecisionEvent, error) {
	return parseDecision(l, "CancellationRequested", TopicCancellationRequested)
}

func ParseAgreementFulfilled(l types.Log) (*AgreementFulfilledEvent, error) {
	var out struct{ Confirmed uint32 }
	if err := unpackEvent(embassyAgreementsABI, "AgreementFulfilled", TopicAgreementFulfilled, 1, 2, l, &out); err != nil {
		return nil, err
	}
	return &AgreementFulfilledEvent{AgreementID: l.Topics[1], Confirmed: out.Confirmed, Raw: l}, nil
}

func ParseReportAnchored(l types.Log) (*ReportAnchoredEvent, error) {
	var out struct {
		ContentHash [32]byte
		Officer     common.Address
	}
	if err := unpackEvent(embassyAgreementsABI, "ReportAnchored", TopicReportAnchored, 3, 3, l, &out); err != nil {
		return nil, err
	}
	return &ReportAnchoredEvent{AgreementID: l.Topics[1], ReportID: l.Topics[2], Provider: topicAddress(l.Topics[3]),
		ContentHash: out.ContentHash, Officer: out.Officer, Raw: l}, nil
}

func ParseReceiptConfirmed(l types.Log) (*ReceiptConfirmedEvent, error) {
	var out struct{ Confirmed uint32 }
	if err := unpackEvent(embassyAgreementsABI, "ReceiptConfirmed", TopicReceiptConfirmed, 3, 3, l, &out); err != nil {
		return nil, err
	}
	return &ReceiptConfirmedEvent{AgreementID: l.Topics[1], ReportID: l.Topics[2], Requester: topicAddress(l.Topics[3]),
		Confirmed: out.Confirmed, Raw: l}, nil
}

func ParseReportDisputed(l types.Log) (*ReportDisputedEvent, error) {
	var out struct{ ComputedHash [32]byte }
	if err := unpackEvent(embassyAgreementsABI, "ReportDisputed", TopicReportDisputed, 3, 3, l, &out); err != nil {
		return nil, err
	}
	return &ReportDisputedEvent{AgreementID: l.Topics[1], ReportID: l.Topics[2], Requester: topicAddress(l.Topics[3]),
		ComputedHash: out.ComputedHash, Raw: l}, nil
}

func ParseAuditHeadAnchored(l types.Log) (*AuditHeadAnchoredEvent, error) {
	var out struct {
		Index    uint64
		HeadHash [32]byte
	}
	if err := unpackEvent(embassyAgreementsABI, "AuditHeadAnchored", TopicAuditHeadAnchored, 1, 1, l, &out); err != nil {
		return nil, err
	}
	return &AuditHeadAnchoredEvent{Node: topicAddress(l.Topics[1]), Index: out.Index, HeadHash: out.HeadHash, Raw: l}, nil
}

// ParseLog decodes any EmbassyAgreements log after the address and reorg
// checks; the result is one of the *Event types above.
func (c *EmbassyAgreementsClient) ParseLog(l types.Log) (interface{}, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseAgreementsLog(l)
}

// ParseLog decodes any EmbassyRegistry log after the address and reorg checks.
func (c *EmbassyRegistryClient) ParseLog(l types.Log) (interface{}, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseRegistryLog(l)
}

// ParseAgreementsLog decodes an EmbassyAgreements log by topic0 (shape only).
func ParseAgreementsLog(l types.Log) (interface{}, error) {
	if len(l.Topics) == 0 {
		return nil, ErrUnexpectedLog
	}
	switch l.Topics[0] {
	case TopicAgreementProposed:
		return ParseAgreementProposed(l)
	case TopicAgreementAccepted:
		return ParseAgreementAccepted(l)
	case TopicAgreementRejected:
		return ParseAgreementRejected(l)
	case TopicAgreementCancelled:
		return ParseAgreementCancelled(l)
	case TopicCancellationRequested:
		return ParseCancellationRequested(l)
	case TopicAgreementFulfilled:
		return ParseAgreementFulfilled(l)
	case TopicReportAnchored:
		return ParseReportAnchored(l)
	case TopicReceiptConfirmed:
		return ParseReceiptConfirmed(l)
	case TopicReportDisputed:
		return ParseReportDisputed(l)
	case TopicReportManuallyDisputed:
		var out struct {
			Officer    common.Address
			ReasonHash [32]byte
		}
		if err := unpackEvent(embassyAgreementsABI, "ReportManuallyDisputed", TopicReportManuallyDisputed, 3, 3, l, &out); err != nil {
			return nil, err
		}
		return &ReportManuallyDisputedEvent{AgreementID: l.Topics[1], ReportID: l.Topics[2],
			Requester: topicAddress(l.Topics[3]), Officer: out.Officer, ReasonHash: out.ReasonHash}, nil
	case TopicAuditHeadAnchored:
		return ParseAuditHeadAnchored(l)
	}
	return nil, ErrUnexpectedLog
}

// ParseRegistryLog decodes an EmbassyRegistry v2 log by topic0 (shape only).
func ParseRegistryLog(l types.Log) (interface{}, error) {
	if len(l.Topics) == 0 {
		return nil, ErrUnexpectedLog
	}
	switch l.Topics[0] {
	case TopicNodeRegistered:
		return ParseNodeRegistered(l)
	case TopicNodeKeyRotated:
		return ParseNodeKeyRotated(l)
	case TopicNodeUpdated:
		return ParseNodeUpdated(l)
	case TopicNodeDeregistered:
		return ParseNodeDeregistered(l)
	case TopicNodeOwnerBound:
		return ParseNodeOwnerBound(l)
	case TopicOfficerSet:
		return ParseOfficerSet(l)
	case TopicNodeFrozen:
		return ParseNodeFrozen(l)
	}
	return nil, ErrUnexpectedLog
}
