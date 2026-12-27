// Decodes Registry and EmbassyJobs events.

package chain

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Event topic0 values = keccak256(event signature). Must stay in sync with
// contracts/contracts/{EmbassyRegistry,EmbassyJobs}.sol; a test recomputes
// each from its signature and from the embedded ABI. These are the types the
// #9 log listener filters on — the FilterLogs loop itself lives there.
//
// Anyone can emit a log with these topics from their own contract. The
// package-level Parse* funcs only check the shape; the #9 listener MUST set
// FilterQuery.Addresses to the deployed contracts AND use the client methods
// (EmbassyJobsClient.ParseJobCreated, …), which also reject logs from any
// other address and logs marked Removed.
var (
	// EmbassyRegistry
	TopicNodeRegistered   = common.HexToHash("0x56057e7c50998803c2771b0d6308b17e1f671266058068020bc2ff28d849b130") // NodeRegistered(address,bytes32,uint32,string,string)
	TopicNodeKeyRotated   = common.HexToHash("0xbc4ef60f935e3472cdbe17be0cd79d97faddd33f61dc322bb9a7bcc61452898a") // NodeKeyRotated(address,bytes32,uint32,bool)
	TopicNodeUpdated      = common.HexToHash("0x8dd72b3e159c2446f32a80f24459ad76e9f8fbb74165952a01c27adb16aba725") // NodeUpdated(address,string,string)
	TopicNodeDeregistered = common.HexToHash("0xf80f07c03e488ef2bd8323b9f1b196af964916a2fca042b50c4f1a5180d09508") // NodeDeregistered(address)

	// EmbassyJobs — links
	TopicLinkProposed  = common.HexToHash("0xcb43ecb8d83b51daf279825dc47dbf12a797ca12e0e5125dcfede216d13ffd17") // LinkProposed(address,address,bytes32)
	TopicLinkCountered = common.HexToHash("0x636a9d7592abdea85b793cb0853a51ae9d3cb1278cc2ebd0cd720143350834da") // LinkCountered(address,address,bytes32)
	TopicLinkActivated = common.HexToHash("0xa97e6083f9dbb22f321c1924a946829a3e0ad71fe7e9039b54e50ba994d959ba") // LinkActivated(address,address,bytes32,uint32)
	TopicLinkRejected  = common.HexToHash("0xa8234b31b9e5d8701bea505004fdca975f0f9cdfd0e834f97fcaa0d6d7615b72") // LinkRejected(address,address,address)
	TopicLinkGrantSet  = common.HexToHash("0x57ac569d870492c79ab5491aa4bfd5ae2213c358091fec5b837c89db1cb0529e") // LinkGrantSet(address,address,bytes32,uint32)
	TopicLinkRevoked   = common.HexToHash("0xe1a4185786f0c84cd71715edcfb0bd366e35c1fd7fbe0ffeb1c11a9464addc85") // LinkRevoked(address,address,address,uint32)

	// EmbassyJobs — jobs
	TopicJobCreated   = common.HexToHash("0xcbd0df03c8a443307c350585834bf46ba10347ce7910a56eadc6dc9ace20e608") // JobCreated(uint256,address,address,uint32,uint32,bytes32,bytes32,uint32)
	TopicJobAccepted  = common.HexToHash("0x8ae465414c00fb9483fd14ea2bc6532d5a0eaec16f65ba0dd1d4325b67d9aa2e") // JobAccepted(uint256,address,address)
	TopicJobRejected  = common.HexToHash("0x7cbca316de4dcac488d159923bcf09298e22770b84adaeaf3c3ca2666d2a7553") // JobRejected(uint256,address,address,uint8)
	TopicJobCancelled = common.HexToHash("0x5cb8d2cb1626bd6d3e07f58916ac1ccbc184f387c1a130c485bb996b1d590da1") // JobCancelled(uint256,address,address)
	TopicJobCompleted = common.HexToHash("0x660417e8ff365a79622f1f21f351fb5a9616570ce164aeb4252dfe108d2f782a") // JobCompleted(uint256,address,address,bytes32,bytes32,uint32,bool)
)

// ErrUnexpectedLog is returned by the Parse* functions when the log's topic0,
// topic count or indexed-address encoding does not match the requested event.
var ErrUnexpectedLog = errors.New("chain: log does not match event")

// ErrLogWrongContract / ErrLogRemoved are returned by the client Parse*
// methods (the checked variants).
var (
	ErrLogWrongContract = errors.New("chain: log was not emitted by this contract")
	ErrLogRemoved       = errors.New("chain: log was removed by a reorg")
)

// Event structs. Indexed fields come from topics, the rest from data; Raw is
// the source log (block number, tx hash, log index for idempotent indexing).

// NodeRegisteredEvent is emitted when a node registers.
type NodeRegisteredEvent struct {
	Node         common.Address
	EncPubKey    [32]byte
	KeyVersion   uint32
	BlobEndpoint string
	DisplayName  string
	Raw          types.Log
}

// NodeKeyRotatedEvent is emitted when a node replaces its encryption key.
type NodeKeyRotatedEvent struct {
	Node        common.Address
	EncPubKey   [32]byte
	KeyVersion  uint32
	Compromised bool
	Raw         types.Log
}

// NodeUpdatedEvent is emitted when a node changes its name or address.
type NodeUpdatedEvent struct {
	Node         common.Address
	BlobEndpoint string
	DisplayName  string
	Raw          types.Log
}

// NodeDeregisteredEvent is emitted when a node leaves the Registry.
type NodeDeregisteredEvent struct {
	Node common.Address
	Raw  types.Log
}

// LinkProposedEvent is emitted when a node asks for a tool link.
type LinkProposedEvent struct {
	From, To  common.Address
	ScopeHash [32]byte
	Raw       types.Log
}

// LinkCounteredEvent is emitted when the other node answers with different
// terms.
type LinkCounteredEvent struct {
	From, To  common.Address
	ScopeHash [32]byte
	Raw       types.Log
}

// LinkActivatedEvent is emitted when both nodes agree on a link.
type LinkActivatedEvent struct {
	From, To        common.Address
	AgreedScopeHash [32]byte
	Version         uint32
	Raw             types.Log
}

// LinkRejectedEvent is emitted when a link is refused.
type LinkRejectedEvent struct {
	From, To common.Address
	By       common.Address
	Raw      types.Log
}

// LinkGrantSetEvent is emitted when the granted tools change.
type LinkGrantSetEvent struct {
	From, To       common.Address
	GrantScopeHash [32]byte
	Version        uint32
	Raw            types.Log
}

// LinkRevokedEvent is emitted when a link ends.
type LinkRevokedEvent struct {
	From, To common.Address
	By       common.Address
	Version  uint32
	Raw      types.Log
}

// JobCreatedEvent is emitted when a node sends a job.
type JobCreatedEvent struct {
	JobID         *big.Int
	From, To      common.Address
	LinkVersion   uint32
	ToKeyVersion  uint32
	PayloadHash   [32]byte
	PayloadBlobID [32]byte `abi:"payloadBlobId"`
	PayloadSize   uint32
	Raw           types.Log
}

// JobAcceptedEvent is emitted when the receiver accepts a job.
type JobAcceptedEvent struct {
	JobID    *big.Int
	From, To common.Address
	Raw      types.Log
}

// JobRejectedEvent is emitted when the receiver refuses a job.
type JobRejectedEvent struct {
	JobID    *big.Int
	From, To common.Address
	// ReasonCode is the raw uint8 from the log; see Reason().
	ReasonCode uint8
	Raw        types.Log
}

// Reason returns the typed ADR §3.3 reason code.
func (e *JobRejectedEvent) Reason() ReasonCode { return ReasonCode(e.ReasonCode) }

// JobCancelledEvent is emitted when the sender cancels a job.
type JobCancelledEvent struct {
	JobID    *big.Int
	From, To common.Address
	Raw      types.Log
}

// JobCompletedEvent is emitted when the receiver delivers a result.
type JobCompletedEvent struct {
	JobID        *big.Int
	From, To     common.Address
	ResultHash   [32]byte
	ResultBlobID [32]byte `abi:"resultBlobId"`
	ResultSize   uint32
	OK           bool `abi:"ok"`
	Raw          types.Log
}

// checkTopics validates topic0, the topic count and that every indexed
// address topic (indices addrFrom..indexed) is a left-padded 20-byte address
// — a non-zero top 12 bytes means the log is not what it claims to be.
func checkTopics(l types.Log, name string, topic common.Hash, indexed, addrFrom int) error {
	if len(l.Topics) != 1+indexed || l.Topics[0] != topic {
		return fmt.Errorf("chain: parse %s: %w", name, ErrUnexpectedLog)
	}
	for i := addrFrom; i <= indexed; i++ {
		if [12]byte(l.Topics[i][:12]) != ([12]byte{}) {
			return fmt.Errorf("chain: parse %s: topic %d is not an address: %w", name, i, ErrUnexpectedLog)
		}
	}
	return nil
}

// unpackEvent runs checkTopics, then decodes the non-indexed fields of name
// from l.Data into out.
func unpackEvent(parsed abi.ABI, name string, topic common.Hash, indexed, addrFrom int, l types.Log, out interface{}) error {
	if err := checkTopics(l, name, topic, indexed, addrFrom); err != nil {
		return err
	}
	if err := parsed.UnpackIntoInterface(out, name, l.Data); err != nil {
		return fmt.Errorf("chain: parse %s: %w", name, err)
	}
	return nil
}

func topicAddress(h common.Hash) common.Address { return common.BytesToAddress(h[12:]) }
func topicUint(h common.Hash) *big.Int          { return new(big.Int).SetBytes(h[:]) }

func ParseNodeRegistered(l types.Log) (*NodeRegisteredEvent, error) {
	ev := &NodeRegisteredEvent{Raw: l}
	if err := unpackEvent(embassyRegistryABI, "NodeRegistered", TopicNodeRegistered, 1, 1, l, ev); err != nil {
		return nil, err
	}
	ev.Node = topicAddress(l.Topics[1])
	return ev, nil
}

func ParseNodeKeyRotated(l types.Log) (*NodeKeyRotatedEvent, error) {
	ev := &NodeKeyRotatedEvent{Raw: l}
	if err := unpackEvent(embassyRegistryABI, "NodeKeyRotated", TopicNodeKeyRotated, 1, 1, l, ev); err != nil {
		return nil, err
	}
	ev.Node = topicAddress(l.Topics[1])
	return ev, nil
}

func ParseNodeUpdated(l types.Log) (*NodeUpdatedEvent, error) {
	ev := &NodeUpdatedEvent{Raw: l}
	if err := unpackEvent(embassyRegistryABI, "NodeUpdated", TopicNodeUpdated, 1, 1, l, ev); err != nil {
		return nil, err
	}
	ev.Node = topicAddress(l.Topics[1])
	return ev, nil
}

func ParseNodeDeregistered(l types.Log) (*NodeDeregisteredEvent, error) {
	if err := checkTopics(l, "NodeDeregistered", TopicNodeDeregistered, 1, 1); err != nil {
		return nil, err
	}
	return &NodeDeregisteredEvent{Node: topicAddress(l.Topics[1]), Raw: l}, nil
}

func ParseLinkProposed(l types.Log) (*LinkProposedEvent, error) {
	ev := &LinkProposedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkProposed", TopicLinkProposed, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseLinkCountered(l types.Log) (*LinkCounteredEvent, error) {
	ev := &LinkCounteredEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkCountered", TopicLinkCountered, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseLinkActivated(l types.Log) (*LinkActivatedEvent, error) {
	ev := &LinkActivatedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkActivated", TopicLinkActivated, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseLinkRejected(l types.Log) (*LinkRejectedEvent, error) {
	ev := &LinkRejectedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkRejected", TopicLinkRejected, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseLinkGrantSet(l types.Log) (*LinkGrantSetEvent, error) {
	ev := &LinkGrantSetEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkGrantSet", TopicLinkGrantSet, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseLinkRevoked(l types.Log) (*LinkRevokedEvent, error) {
	ev := &LinkRevokedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "LinkRevoked", TopicLinkRevoked, 2, 1, l, ev); err != nil {
		return nil, err
	}
	ev.From, ev.To = topicAddress(l.Topics[1]), topicAddress(l.Topics[2])
	return ev, nil
}

func ParseJobCreated(l types.Log) (*JobCreatedEvent, error) {
	ev := &JobCreatedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "JobCreated", TopicJobCreated, 3, 2, l, ev); err != nil {
		return nil, err
	}
	ev.JobID, ev.From, ev.To = topicUint(l.Topics[1]), topicAddress(l.Topics[2]), topicAddress(l.Topics[3])
	return ev, nil
}

// parseJobTransition handles the three data-less job events.
func parseJobTransition(l types.Log, name string, topic common.Hash) (*big.Int, common.Address, common.Address, error) {
	if err := checkTopics(l, name, topic, 3, 2); err != nil {
		return nil, common.Address{}, common.Address{}, err
	}
	return topicUint(l.Topics[1]), topicAddress(l.Topics[2]), topicAddress(l.Topics[3]), nil
}

func ParseJobAccepted(l types.Log) (*JobAcceptedEvent, error) {
	id, from, to, err := parseJobTransition(l, "JobAccepted", TopicJobAccepted)
	if err != nil {
		return nil, err
	}
	return &JobAcceptedEvent{JobID: id, From: from, To: to, Raw: l}, nil
}

func ParseJobCancelled(l types.Log) (*JobCancelledEvent, error) {
	id, from, to, err := parseJobTransition(l, "JobCancelled", TopicJobCancelled)
	if err != nil {
		return nil, err
	}
	return &JobCancelledEvent{JobID: id, From: from, To: to, Raw: l}, nil
}

func ParseJobRejected(l types.Log) (*JobRejectedEvent, error) {
	ev := &JobRejectedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "JobRejected", TopicJobRejected, 3, 2, l, ev); err != nil {
		return nil, err
	}
	ev.JobID, ev.From, ev.To = topicUint(l.Topics[1]), topicAddress(l.Topics[2]), topicAddress(l.Topics[3])
	return ev, nil
}

func ParseJobCompleted(l types.Log) (*JobCompletedEvent, error) {
	ev := &JobCompletedEvent{Raw: l}
	if err := unpackEvent(embassyJobsABI, "JobCompleted", TopicJobCompleted, 3, 2, l, ev); err != nil {
		return nil, err
	}
	ev.JobID, ev.From, ev.To = topicUint(l.Topics[1]), topicAddress(l.Topics[2]), topicAddress(l.Topics[3])
	return ev, nil
}

// checkLog is the address/reorg gate behind the client Parse* methods.
func (c *embassyContract) checkLog(l types.Log) error {
	if l.Address != c.addr {
		return ErrLogWrongContract
	}
	if l.Removed {
		return ErrLogRemoved
	}
	return nil
}

// Checked parse methods: same as the package-level funcs, plus l.Address must
// be this client's contract and l.Removed must be false.

func (c *EmbassyRegistryClient) ParseNodeRegistered(l types.Log) (*NodeRegisteredEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseNodeRegistered(l)
}

func (c *EmbassyRegistryClient) ParseNodeKeyRotated(l types.Log) (*NodeKeyRotatedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseNodeKeyRotated(l)
}

func (c *EmbassyRegistryClient) ParseNodeUpdated(l types.Log) (*NodeUpdatedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseNodeUpdated(l)
}

func (c *EmbassyRegistryClient) ParseNodeDeregistered(l types.Log) (*NodeDeregisteredEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseNodeDeregistered(l)
}

func (c *EmbassyJobsClient) ParseLinkProposed(l types.Log) (*LinkProposedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkProposed(l)
}

func (c *EmbassyJobsClient) ParseLinkCountered(l types.Log) (*LinkCounteredEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkCountered(l)
}

func (c *EmbassyJobsClient) ParseLinkActivated(l types.Log) (*LinkActivatedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkActivated(l)
}

func (c *EmbassyJobsClient) ParseLinkRejected(l types.Log) (*LinkRejectedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkRejected(l)
}

func (c *EmbassyJobsClient) ParseLinkGrantSet(l types.Log) (*LinkGrantSetEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkGrantSet(l)
}

func (c *EmbassyJobsClient) ParseLinkRevoked(l types.Log) (*LinkRevokedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseLinkRevoked(l)
}

func (c *EmbassyJobsClient) ParseJobCreated(l types.Log) (*JobCreatedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseJobCreated(l)
}

func (c *EmbassyJobsClient) ParseJobAccepted(l types.Log) (*JobAcceptedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseJobAccepted(l)
}

func (c *EmbassyJobsClient) ParseJobRejected(l types.Log) (*JobRejectedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseJobRejected(l)
}

func (c *EmbassyJobsClient) ParseJobCancelled(l types.Log) (*JobCancelledEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseJobCancelled(l)
}

func (c *EmbassyJobsClient) ParseJobCompleted(l types.Log) (*JobCompletedEvent, error) {
	if err := c.checkLog(l); err != nil {
		return nil, err
	}
	return ParseJobCompleted(l)
}
