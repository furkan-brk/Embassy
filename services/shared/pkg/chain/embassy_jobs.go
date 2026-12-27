// Client for the EmbassyJobs contract: links and jobs.

package chain

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// embassyJobsABIJSON covers links, jobs, the views and the eleven events.
// Must stay in sync with contracts/contracts/EmbassyJobs.sol (owner-only
// pause/ownership functions deliberately omitted). Custom errors are decoded
// by selector in embassy_errors.go.
const embassyJobsABIJSON = `[
  {"type":"function","name":"proposeLink","stateMutability":"nonpayable","inputs":[{"type":"address","name":"to"},{"type":"bytes32","name":"scopeHash"}],"outputs":[]},
  {"type":"function","name":"acceptLink","stateMutability":"nonpayable","inputs":[{"type":"address","name":"from"},{"type":"bytes32","name":"expectedScopeHash"}],"outputs":[]},
  {"type":"function","name":"counterLink","stateMutability":"nonpayable","inputs":[{"type":"address","name":"from"},{"type":"bytes32","name":"scopeHash"}],"outputs":[]},
  {"type":"function","name":"acceptCounter","stateMutability":"nonpayable","inputs":[{"type":"address","name":"to"},{"type":"bytes32","name":"expectedScopeHash"}],"outputs":[]},
  {"type":"function","name":"rejectLink","stateMutability":"nonpayable","inputs":[{"type":"address","name":"from"},{"type":"address","name":"to"}],"outputs":[]},
  {"type":"function","name":"revokeLink","stateMutability":"nonpayable","inputs":[{"type":"address","name":"from"},{"type":"address","name":"to"}],"outputs":[]},
  {"type":"function","name":"setGrant","stateMutability":"nonpayable","inputs":[{"type":"address","name":"from"},{"type":"bytes32","name":"grantScopeHash"}],"outputs":[]},
  {"type":"function","name":"createJob","stateMutability":"nonpayable","inputs":[{"type":"address","name":"to"},{"type":"uint32","name":"toKeyVersion"},{"type":"bytes32","name":"payloadHash"},{"type":"bytes32","name":"payloadBlobId"},{"type":"uint32","name":"payloadSize"}],"outputs":[{"type":"uint256","name":"jobId"}]},
  {"type":"function","name":"acceptJob","stateMutability":"nonpayable","inputs":[{"type":"uint256","name":"jobId"}],"outputs":[]},
  {"type":"function","name":"rejectJob","stateMutability":"nonpayable","inputs":[{"type":"uint256","name":"jobId"},{"type":"uint8","name":"reasonCode"}],"outputs":[]},
  {"type":"function","name":"cancelJob","stateMutability":"nonpayable","inputs":[{"type":"uint256","name":"jobId"}],"outputs":[]},
  {"type":"function","name":"completeJob","stateMutability":"nonpayable","inputs":[{"type":"uint256","name":"jobId"},{"type":"bytes32","name":"resultHash"},{"type":"bytes32","name":"resultBlobId"},{"type":"uint32","name":"resultSize"},{"type":"bool","name":"ok"}],"outputs":[]},
  {"type":"function","name":"links","stateMutability":"view","inputs":[{"type":"address","name":""},{"type":"address","name":""}],"outputs":[{"type":"uint8","name":"state"},{"type":"uint8","name":"pending"},{"type":"uint32","name":"version"},{"type":"bytes32","name":"pendingScopeHash"},{"type":"bytes32","name":"agreedScopeHash"},{"type":"bytes32","name":"grantScopeHash"}]},
  {"type":"function","name":"jobs","stateMutability":"view","inputs":[{"type":"uint256","name":""}],"outputs":[{"type":"address","name":"from"},{"type":"uint8","name":"state"},{"type":"uint32","name":"linkVersion"},{"type":"uint32","name":"toKeyVersion"},{"type":"address","name":"to"},{"type":"bytes32","name":"payloadHash"},{"type":"bytes32","name":"resultHash"}]},
  {"type":"function","name":"revokedAtVersion","stateMutability":"view","inputs":[{"type":"address","name":""},{"type":"address","name":""}],"outputs":[{"type":"uint32","name":""}]},
  {"type":"function","name":"senderNonce","stateMutability":"view","inputs":[{"type":"address","name":""}],"outputs":[{"type":"uint64","name":""}]},
  {"type":"event","name":"LinkProposed","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"bytes32","name":"scopeHash","indexed":false}]},
  {"type":"event","name":"LinkCountered","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"bytes32","name":"scopeHash","indexed":false}]},
  {"type":"event","name":"LinkActivated","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"bytes32","name":"agreedScopeHash","indexed":false},{"type":"uint32","name":"version","indexed":false}]},
  {"type":"event","name":"LinkRejected","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"address","name":"by","indexed":false}]},
  {"type":"event","name":"LinkGrantSet","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"bytes32","name":"grantScopeHash","indexed":false},{"type":"uint32","name":"version","indexed":false}]},
  {"type":"event","name":"LinkRevoked","anonymous":false,"inputs":[{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"address","name":"by","indexed":false},{"type":"uint32","name":"version","indexed":false}]},
  {"type":"event","name":"JobCreated","anonymous":false,"inputs":[{"type":"uint256","name":"jobId","indexed":true},{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"uint32","name":"linkVersion","indexed":false},{"type":"uint32","name":"toKeyVersion","indexed":false},{"type":"bytes32","name":"payloadHash","indexed":false},{"type":"bytes32","name":"payloadBlobId","indexed":false},{"type":"uint32","name":"payloadSize","indexed":false}]},
  {"type":"event","name":"JobAccepted","anonymous":false,"inputs":[{"type":"uint256","name":"jobId","indexed":true},{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true}]},
  {"type":"event","name":"JobRejected","anonymous":false,"inputs":[{"type":"uint256","name":"jobId","indexed":true},{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"uint8","name":"reasonCode","indexed":false}]},
  {"type":"event","name":"JobCancelled","anonymous":false,"inputs":[{"type":"uint256","name":"jobId","indexed":true},{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true}]},
  {"type":"event","name":"JobCompleted","anonymous":false,"inputs":[{"type":"uint256","name":"jobId","indexed":true},{"type":"address","name":"from","indexed":true},{"type":"address","name":"to","indexed":true},{"type":"bytes32","name":"resultHash","indexed":false},{"type":"bytes32","name":"resultBlobId","indexed":false},{"type":"uint32","name":"resultSize","indexed":false},{"type":"bool","name":"ok","indexed":false}]}
]`

var embassyJobsABI = mustParseABI(embassyJobsABIJSON)

// Gas limits per method = ceil(measured × 1.25). Measured values come from
// contracts/test/vectors/embassy-gas.json (Hardhat, max(estimateGas, gasUsed));
// TestEmbassyGasLimits_MatchHardhatMeasurements fails on drift. They are
// only the fallback when the RPC cannot estimate (gasLimitFor). Monad testnet
// needs more than some of them: proposeLink estimated 106_878 on 2026-12-19.
const (
	embassyGasProposeLink   = 99_399  // 79_519
	embassyGasAcceptLink    = 85_343  // 68_274
	embassyGasCounterLink   = 56_685  // 45_348
	embassyGasAcceptCounter = 85_302  // 68_241
	embassyGasRejectLink    = 43_214  // 34_571
	embassyGasRevokeLink    = 78_728  // 62_982
	embassyGasSetGrant      = 65_233  // 52_186
	embassyGasCreateJob     = 166_427 // 133_141
	embassyGasAcceptJob     = 58_658  // 46_926
	embassyGasRejectJob     = 39_780  // 31_824
	embassyGasCancelJob     = 39_122  // 31_297
	embassyGasCompleteJob   = 70_073  // 56_058
)

// LinkState is EmbassyJobs.LinkState — the agreement in force.
type LinkState uint8

const (
	LinkStateNone LinkState = iota
	LinkStateActive
	LinkStateRevoked
)

func (s LinkState) String() string {
	switch s {
	case LinkStateNone:
		return "none"
	case LinkStateActive:
		return "active"
	case LinkStateRevoked:
		return "revoked"
	}
	return fmt.Sprintf("LinkState(%d)", uint8(s))
}

// Pending is EmbassyJobs.Pending — the negotiation axis of a link (may
// coexist with LinkStateActive during re-negotiation).
type Pending uint8

const (
	PendingNone Pending = iota
	PendingProposed
	PendingCountered
)

func (p Pending) String() string {
	switch p {
	case PendingNone:
		return "none"
	case PendingProposed:
		return "proposed"
	case PendingCountered:
		return "countered"
	}
	return fmt.Sprintf("Pending(%d)", uint8(p))
}

// JobState is EmbassyJobs.JobState.
type JobState uint8

const (
	JobStateNone JobState = iota
	JobStateOpen
	JobStateAccepted
	JobStateRejected
	JobStateCancelled
	JobStateCompleted
)

func (s JobState) String() string {
	switch s {
	case JobStateNone:
		return "none"
	case JobStateOpen:
		return "open"
	case JobStateAccepted:
		return "accepted"
	case JobStateRejected:
		return "rejected"
	case JobStateCancelled:
		return "cancelled"
	case JobStateCompleted:
		return "completed"
	}
	return fmt.Sprintf("JobState(%d)", uint8(s))
}

// ReasonCode is the rejectJob reason (ADR §3.3). The contract accepts any
// uint8; these are the agreed meanings.
type ReasonCode uint8

const (
	ReasonUnspecified   ReasonCode = 0 // belirtilmedi
	ReasonPolicyScope   ReasonCode = 1 // politika / kapsam
	ReasonQuota         ReasonCode = 2 // kota / rate limit
	ReasonSize          ReasonCode = 3 // boyut
	ReasonLink          ReasonCode = 4 // link
	ReasonOperator      ReasonCode = 5 // operatör reddi
	ReasonKeyRevoked    ReasonCode = 6 // anahtar iptal edildi (acil rotasyon)
	ReasonBlobFetch     ReasonCode = 7 // blob alınamadı / hash uyuşmadı
	ReasonDuplicateBlob ReasonCode = 8 // yinelenen blob
)

// EmbassyLink is EmbassyJobs.links(from, to).
type EmbassyLink struct {
	State            LinkState
	Pending          Pending
	Version          uint32
	PendingScopeHash [32]byte
	AgreedScopeHash  [32]byte
	GrantScopeHash   [32]byte // zero = no grant
}

// EmbassyJob is EmbassyJobs.jobs(id). An unknown id returns the zero value
// (State JobStateNone).
type EmbassyJob struct {
	From         common.Address
	State        JobState
	LinkVersion  uint32
	ToKeyVersion uint32
	To           common.Address
	PayloadHash  [32]byte
	ResultHash   [32]byte
}

// ErrJobCreatedLogMissing is returned (with the tx hash) when createJob mined
// successfully but its receipt carries no JobCreated log from this contract.
var ErrJobCreatedLogMissing = errors.New("chain: createJob receipt has no JobCreated log")

// ErrJobCreatedLogMismatch is returned (with the tx hash) when the receipt's
// JobCreated log names a different sender or recipient than the call.
var ErrJobCreatedLogMismatch = errors.New("chain: createJob log does not match the call")

// ErrInvalidScopeTool is returned by ScopeHashStrict for a tool name that is
// not valid UTF-8.
var ErrInvalidScopeTool = errors.New("chain: scope tool name is not valid UTF-8")

// EmbassyJobsClient reads and writes EmbassyJobs as one node wallet (the
// registrar key). Writes are simulate-then-send (embassy_errors.go).
type EmbassyJobsClient struct {
	embassyContract
}

// NewEmbassyJobsClient dials the RPC and prepares the shared signer. The
// private key is parsed immediately and never stored as text or echoed.
func NewEmbassyJobsClient(rpcURL, contractAddr, privKeyHex string, chainID int64) (*EmbassyJobsClient, error) {
	base, err := newEmbassyContract(rpcURL, contractAddr, privKeyHex, chainID, embassyJobsABI, "embassy jobs")
	if err != nil {
		return nil, err
	}
	return &EmbassyJobsClient{embassyContract: base}, nil
}

// NewEmbassyJobsClientWithSigner is NewEmbassyJobsClient for a node whose
// wallet lives in the keyring vault (from + Vault.SignTransaction).
func NewEmbassyJobsClientWithSigner(rpcURL, contractAddr string, from common.Address, sign SignHashFunc, chainID int64) (*EmbassyJobsClient, error) {
	base, err := newEmbassyContractWithSigner(rpcURL, contractAddr, from, sign, chainID, embassyJobsABI, "embassy jobs")
	if err != nil {
		return nil, err
	}
	return &EmbassyJobsClient{embassyContract: base}, nil
}

// ── Reads ───────────────────────────────────────────────────────────────────

// Link reads links[from][to].
func (c *EmbassyJobsClient) Link(ctx context.Context, from, to common.Address) (EmbassyLink, error) {
	vals, err := c.call(ctx, "links", from, to)
	if err != nil {
		return EmbassyLink{}, err
	}
	if len(vals) != 6 {
		return EmbassyLink{}, fmt.Errorf("chain: links: expected 6 outputs, got %d", len(vals))
	}
	state, ok0 := vals[0].(uint8)
	pending, ok1 := vals[1].(uint8)
	version, ok2 := vals[2].(uint32)
	pendingHash, ok3 := vals[3].([32]byte)
	agreedHash, ok4 := vals[4].([32]byte)
	grantHash, ok5 := vals[5].([32]byte)
	if !(ok0 && ok1 && ok2 && ok3 && ok4 && ok5) {
		return EmbassyLink{}, errors.New("chain: links: unexpected output types")
	}
	return EmbassyLink{
		State:            LinkState(state),
		Pending:          Pending(pending),
		Version:          version,
		PendingScopeHash: pendingHash,
		AgreedScopeHash:  agreedHash,
		GrantScopeHash:   grantHash,
	}, nil
}

// Job reads jobs[id].
func (c *EmbassyJobsClient) Job(ctx context.Context, id *big.Int) (EmbassyJob, error) {
	if id == nil {
		return EmbassyJob{}, errors.New("chain: job id is required")
	}
	vals, err := c.call(ctx, "jobs", id)
	if err != nil {
		return EmbassyJob{}, err
	}
	if len(vals) != 7 {
		return EmbassyJob{}, fmt.Errorf("chain: jobs: expected 7 outputs, got %d", len(vals))
	}
	from, ok0 := vals[0].(common.Address)
	state, ok1 := vals[1].(uint8)
	linkVersion, ok2 := vals[2].(uint32)
	toKeyVersion, ok3 := vals[3].(uint32)
	to, ok4 := vals[4].(common.Address)
	payloadHash, ok5 := vals[5].([32]byte)
	resultHash, ok6 := vals[6].([32]byte)
	if !(ok0 && ok1 && ok2 && ok3 && ok4 && ok5 && ok6) {
		return EmbassyJob{}, errors.New("chain: jobs: unexpected output types")
	}
	return EmbassyJob{
		From:         from,
		State:        JobState(state),
		LinkVersion:  linkVersion,
		ToKeyVersion: toKeyVersion,
		To:           to,
		PayloadHash:  payloadHash,
		ResultHash:   resultHash,
	}, nil
}

// RevokedAtVersion reads revokedAtVersion[from][to]: the link version recorded
// by the last revoke of an Active link (0 = never revoked). acceptJob rejects
// (LinkNotActive) any job whose LinkVersion is below it, even after the link
// is re-activated.
func (c *EmbassyJobsClient) RevokedAtVersion(ctx context.Context, from, to common.Address) (uint32, error) {
	vals, err := c.call(ctx, "revokedAtVersion", from, to)
	if err != nil {
		return 0, err
	}
	v, ok := vals[0].(uint32)
	if !ok {
		return 0, fmt.Errorf("chain: revokedAtVersion: unexpected output type %T", vals[0])
	}
	return v, nil
}

// SenderNonce reads senderNonce[sender] — the nonce the sender's NEXT
// createJob will use (see ComputeJobID).
func (c *EmbassyJobsClient) SenderNonce(ctx context.Context, sender common.Address) (uint64, error) {
	vals, err := c.call(ctx, "senderNonce", sender)
	if err != nil {
		return 0, err
	}
	v, ok := vals[0].(uint64)
	if !ok {
		return 0, fmt.Errorf("chain: senderNonce: unexpected output type %T", vals[0])
	}
	return v, nil
}

// ── Link writes (each returns the tx hash, "" if nothing was sent) ─────────

// ProposeLink (A side) proposes scopeHash for link this node → to.
func (c *EmbassyJobsClient) ProposeLink(ctx context.Context, to common.Address, scopeHash [32]byte) (string, error) {
	return c.write(ctx, "proposeLink", embassyGasProposeLink, to, scopeHash)
}

// AcceptLink (B side) accepts the proposal on link from → this node.
// expected must be the scope hash the operator actually reviewed; a
// re-proposal in between yields *ErrScopeMismatch.
func (c *EmbassyJobsClient) AcceptLink(ctx context.Context, from common.Address, expected [32]byte) (string, error) {
	return c.write(ctx, "acceptLink", embassyGasAcceptLink, from, expected)
}

// CounterLink (B side) counters the proposal on link from → this node.
func (c *EmbassyJobsClient) CounterLink(ctx context.Context, from common.Address, scopeHash [32]byte) (string, error) {
	return c.write(ctx, "counterLink", embassyGasCounterLink, from, scopeHash)
}

// AcceptCounter (A side) accepts B's counter on link this node → to.
func (c *EmbassyJobsClient) AcceptCounter(ctx context.Context, to common.Address, expected [32]byte) (string, error) {
	return c.write(ctx, "acceptCounter", embassyGasAcceptCounter, to, expected)
}

// RejectLink clears the pending offer on link from → to. Either party may
// call: the receiving side rejects the offer, the offering side withdraws its
// own. The agreed state (if Active) is unchanged.
func (c *EmbassyJobsClient) RejectLink(ctx context.Context, from, to common.Address) (string, error) {
	return c.write(ctx, "rejectLink", embassyGasRejectLink, from, to)
}

// RevokeLink closes link from → to; either party may call.
func (c *EmbassyJobsClient) RevokeLink(ctx context.Context, from, to common.Address) (string, error) {
	return c.write(ctx, "revokeLink", embassyGasRevokeLink, from, to)
}

// SetGrant (B side) sets — or clears with a zero hash — the unilateral extra
// grant on the Active link from → this node.
func (c *EmbassyJobsClient) SetGrant(ctx context.Context, from common.Address, grantScopeHash [32]byte) (string, error) {
	return c.write(ctx, "setGrant", embassyGasSetGrant, from, grantScopeHash)
}

// ── Job writes ─────────────────────────────────────────────────────────────

// CreateJob creates a job on link this node → to and returns the jobId read
// from the receipt's JobCreated log, plus the tx hash. On ErrReceiptTimeout
// jobID is nil but txHash is set: persist it and resolve later (the id can be
// matched from JobCreated logs filtered by from).
func (c *EmbassyJobsClient) CreateJob(
	ctx context.Context,
	to common.Address,
	toKeyVersion uint32,
	payloadHash, payloadBlobID [32]byte,
	payloadSize uint32,
) (jobID *big.Int, txHash string, err error) {
	receipt, h, err := c.transact(ctx, "createJob", embassyGasCreateJob,
		to, toKeyVersion, payloadHash, payloadBlobID, payloadSize)
	if h != (common.Hash{}) {
		txHash = h.Hex()
	}
	if err != nil {
		return nil, txHash, err
	}
	for _, l := range receipt.Logs {
		if l == nil || l.Address != c.addr || len(l.Topics) == 0 || l.Topics[0] != TopicJobCreated {
			continue
		}
		ev, perr := c.ParseJobCreated(*l)
		if perr != nil {
			return nil, txHash, perr
		}
		if ev.From != c.From() || ev.To != to {
			return nil, txHash, fmt.Errorf("%w: from %s to %s", ErrJobCreatedLogMismatch, ev.From.Hex(), ev.To.Hex())
		}
		return ev.JobID, txHash, nil
	}
	return nil, txHash, ErrJobCreatedLogMissing
}

// AcceptJob (recipient) commits to running an Open job. Loses to a cancel
// that lands first → ErrJobNotOpen. ErrLinkNotActive also covers a job created
// under an agreement that was revoked since (see RevokedAtVersion).
func (c *EmbassyJobsClient) AcceptJob(ctx context.Context, id *big.Int) (string, error) {
	return c.write(ctx, "acceptJob", embassyGasAcceptJob, id)
}

// RejectJob (recipient) rejects an Open job with an ADR §3.3 reason.
func (c *EmbassyJobsClient) RejectJob(ctx context.Context, id *big.Int, reason ReasonCode) (string, error) {
	return c.write(ctx, "rejectJob", embassyGasRejectJob, id, uint8(reason))
}

// CancelJob (sender) cancels an Open job, e.g. on its own timeout.
func (c *EmbassyJobsClient) CancelJob(ctx context.Context, id *big.Int) (string, error) {
	return c.write(ctx, "cancelJob", embassyGasCancelJob, id)
}

// CompleteJob (recipient) publishes the result of an Accepted job.
func (c *EmbassyJobsClient) CompleteJob(ctx context.Context, id *big.Int, resultHash, resultBlobID [32]byte, resultSize uint32, ok bool) (string, error) {
	return c.write(ctx, "completeJob", embassyGasCompleteJob, id, resultHash, resultBlobID, resultSize, ok)
}

// ── Pure helpers ───────────────────────────────────────────────────────────

// ComputeJobID reproduces EmbassyJobs.createJob's id byte-for-byte:
//
//	uint256(keccak256(abi.encode(uint256 chainId, address jobs, address from, uint64 nonce)))
//
// i.e. keccak256 over four 32-byte left-padded words. nonce is
// senderNonce[from] BEFORE the createJob (the first job uses 0).
//
// It PANICS if chainID is nil, negative or wider than 256 bits; use
// ComputeJobIDChecked when chainID is not a known-good constant.
func ComputeJobID(chainID *big.Int, contract, from common.Address, nonce uint64) *big.Int {
	buf := make([]byte, 128)
	chainID.FillBytes(buf[0:32])
	copy(buf[44:64], contract.Bytes())
	copy(buf[76:96], from.Bytes())
	binary.BigEndian.PutUint64(buf[120:128], nonce)
	return new(big.Int).SetBytes(crypto.Keccak256(buf))
}

// ComputeJobIDChecked is ComputeJobID with an error instead of a panic for a
// nil, negative or wider-than-256-bit chainID.
func ComputeJobIDChecked(chainID *big.Int, contract, from common.Address, nonce uint64) (*big.Int, error) {
	if chainID == nil || chainID.Sign() < 0 || chainID.BitLen() > 256 {
		return nil, errors.New("chain: chain id must be a non-negative 256-bit integer")
	}
	return ComputeJobID(chainID, contract, from, nonce), nil
}

// ScopeCanonicalJSON is the RFC 8785 (JCS) form of the ADR §4 scope object
// {"tools":[…],"v":1}: tools deduplicated and sorted by UTF-16 code units
// (JavaScript's default sort, which the Hardhat vectors use), keys in JCS
// order ("tools" < "v"), strings escaped exactly like JSON.stringify. An empty
// list is valid. Lossy: invalid UTF-8 is read as U+FFFD, so two different
// byte strings can share a hash — use ScopeHashStrict for untrusted input.
// No Unicode (NFC) normalisation is applied: visually equal names in
// different normal forms hash differently.
func ScopeCanonicalJSON(tools []string) []byte {
	uniq := make([]string, 0, len(tools))
	seen := make(map[string]struct{}, len(tools))
	for _, t := range tools {
		t = strings.ToValidUTF8(t, "�")
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		uniq = append(uniq, t)
	}
	sort.Slice(uniq, func(i, j int) bool { return lessUTF16(uniq[i], uniq[j]) })

	var b strings.Builder
	b.WriteString(`{"tools":[`)
	for i, t := range uniq {
		if i > 0 {
			b.WriteByte(',')
		}
		writeJCSString(&b, t)
	}
	b.WriteString(`],"v":1}`)
	return []byte(b.String())
}

// ScopeHash is keccak256(ScopeCanonicalJSON(tools)) — the bytes32 passed to
// proposeLink / counterLink / acceptLink / acceptCounter / setGrant. It
// inherits ScopeCanonicalJSON's lossy U+FFFD mapping of invalid UTF-8.
func ScopeHash(tools []string) [32]byte {
	return Keccak256Hash(ScopeCanonicalJSON(tools))
}

// ScopeHashStrict is ScopeHash but rejects any tool name that is not valid
// UTF-8 (ErrInvalidScopeTool) instead of mapping it to U+FFFD.
func ScopeHashStrict(tools []string) ([32]byte, error) {
	for _, t := range tools {
		if !utf8.ValidString(t) {
			return [32]byte{}, fmt.Errorf("%w: %q", ErrInvalidScopeTool, t)
		}
	}
	return ScopeHash(tools), nil
}

// lessUTF16 and writeJCSString are the shared canonical-form rules (F-FND-05):
// one implementation in shared/pkg/canon, so the on-chain scope bytes and
// every other Embassy hash agree on string escaping and ordering.
func lessUTF16(a, b string) bool { return canon.LessUTF16(a, b) }

func writeJCSString(b *strings.Builder, s string) { canon.WriteString(b, s) }
