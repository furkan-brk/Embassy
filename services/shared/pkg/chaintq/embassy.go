// Job writes: create, accept, reject, complete and expire.

package chaintq

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/agenttale/shared/pkg/nodeupgrade"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// EmbassyJobs writes and reads on chain-tq (E9 #17, ADR §3.3/§3.5). Same rules
// as the money writes: one attempt, no Temporal retry (a resent acceptJob or
// completeJob is harmless on-chain but a resent createJob opens a SECOND job),
// typed outcomes the jobs workflows branch on. Reads retry (readCtx).

// EmbassyJobsWriter is the slice of *chain.EmbassyJobsClient the job
// activities need.
type EmbassyJobsWriter interface {
	CreateJob(ctx context.Context, to common.Address, toKeyVersion uint32, payloadHash, payloadBlobID [32]byte, payloadSize uint32) (*big.Int, string, error)
	AcceptJob(ctx context.Context, id *big.Int) (string, error)
	RejectJob(ctx context.Context, id *big.Int, reason chain.ReasonCode) (string, error)
	CancelJob(ctx context.Context, id *big.Int) (string, error)
	CompleteJob(ctx context.Context, id *big.Int, resultHash, resultBlobID [32]byte, resultSize uint32, ok bool) (string, error)
	Link(ctx context.Context, from, to common.Address) (chain.EmbassyLink, error)
	RevokedAtVersion(ctx context.Context, from, to common.Address) (uint32, error)
}

// EmbassyRegistryReader is the slice of *chain.EmbassyRegistryClient the jobs
// workflows read.
type EmbassyRegistryReader interface {
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
}

// Typed EmbassyJobs outcomes (temporal.ApplicationError.Type). A workflow
// branches on these; anything else is ErrTypeTxFailed / ErrTypeSendAmbiguous /
// ErrTypeNotConfigured.
const (
	ErrTypeEmbassyLinkNotActive  = "EmbassyLinkNotActive"   // no Active link / revoked since the job's linkVersion
	ErrTypeEmbassyStaleKey       = "EmbassyStaleKeyVersion" // createJob: toKeyVersion ≠ registry's current
	ErrTypeEmbassyNodeInactive   = "EmbassyNodeInactive"    // a party is not active in the registry
	ErrTypeEmbassyJobNotOpen     = "EmbassyJobNotOpen"      // accept/reject/cancel lost the race (§5.3)
	ErrTypeEmbassyJobNotAccepted = "EmbassyJobNotAccepted"  // completeJob on a job that is not Accepted
	ErrTypeEmbassyNotJobParty    = "EmbassyNotJobParty"     // NotJobSender / NotJobRecipient (also: unknown id)
	ErrTypeEmbassyPaused         = "EmbassyPaused"          // contract paused (new commitments only)
)

// EmbassyErrorType classifies a chain client error into one of the types above
// ("" when it is no contract revert we name).
func EmbassyErrorType(err error) string {
	var stale *chain.ErrStaleKeyVersion
	var inactive *chain.ErrNodeInactive
	switch {
	case err == nil:
		return ""
	case errors.Is(err, chain.ErrLinkNotActive):
		return ErrTypeEmbassyLinkNotActive
	case errors.As(err, &stale):
		return ErrTypeEmbassyStaleKey
	case errors.As(err, &inactive), errors.Is(err, chain.ErrNodeNotActive):
		return ErrTypeEmbassyNodeInactive
	case errors.Is(err, chain.ErrJobNotOpen):
		return ErrTypeEmbassyJobNotOpen
	case errors.Is(err, chain.ErrJobNotAccepted):
		return ErrTypeEmbassyJobNotAccepted
	case errors.Is(err, chain.ErrNotJobSender), errors.Is(err, chain.ErrNotJobRecipient):
		return ErrTypeEmbassyNotJobParty
	case errors.Is(err, chain.ErrPaused):
		return ErrTypeEmbassyPaused
	}
	return ""
}

// mapEmbassyOutcome is mapOutcome plus the typed revert reasons.
func mapEmbassyOutcome(hash string, err error) (TxResult, error) {
	if t := EmbassyErrorType(err); t != "" {
		return TxResult{}, temporal.NewNonRetryableApplicationError(err.Error(), t, nil, hash)
	}
	return mapOutcome(hash, err)
}

// CreateJobInput is one createJob. Hex fields are 32 bytes, no 0x.
type CreateJobInput struct {
	To            string
	ToKeyVersion  uint32
	PayloadHash   string
	PayloadBlobID string
	PayloadSize   uint32
	ChainQueue    string
}

// CreateJobResult carries the on-chain id (decimal) read from the receipt.
// Pending: receipt not seen in time — JobID is empty, TxHash is set; the
// caller resolves the id from its JobCreated event (the node's event index).
type CreateJobResult struct {
	JobID   string
	TxHash  string
	Pending bool
}

// JobInput names one existing job.
type JobInput struct {
	JobID      string // decimal uint256
	ChainQueue string
}

// RejectJobInput rejects with an ADR §3.3 reason.
type RejectJobInput struct {
	JobID      string
	Reason     uint8
	ChainQueue string
}

// CompleteJobInput publishes a result reference.
type CompleteJobInput struct {
	JobID        string
	ResultHash   string
	ResultBlobID string
	ResultSize   uint32
	OK           bool
	ChainQueue   string
}

// CreateJob sends createJob. Not retried.
func (a *Activities) CreateJob(ctx context.Context, in CreateJobInput) (CreateJobResult, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return CreateJobResult{}, err
	}
	if a.EmbassyJobs == nil {
		return CreateJobResult{}, notConfigured("embassy jobs contract")
	}
	if !common.IsHexAddress(in.To) {
		return CreateJobResult{}, badInput("createJob: invalid recipient address")
	}
	ph, err1 := hex32(in.PayloadHash)
	bid, err2 := hex32(in.PayloadBlobID)
	if err1 != nil || err2 != nil {
		return CreateJobResult{}, badInput("createJob: payload hash and blob id must be 32 bytes of hex")
	}
	key := fmt.Sprintf("embassy/chain/create/%s/%x", strings.ToLower(in.To), bid)
	return dispatchJob(key, func() (CreateJobResult, error) {
		id, hash, err := a.EmbassyJobs.CreateJob(ctx, common.HexToAddress(in.To), in.ToKeyVersion, ph, bid, in.PayloadSize)
		res, err := mapEmbassyOutcome(hash, err)
		if err != nil {
			return CreateJobResult{}, err
		}
		out := CreateJobResult{TxHash: res.TxHash, Pending: res.Pending}
		if id != nil {
			out.JobID = id.String()
		} else {
			out.Pending = true // mined state unknown to us: resolve from the event index
		}
		return out, nil
	})
}

// AcceptJob (recipient) commits to running an Open job.
func (a *Activities) AcceptJob(ctx context.Context, in JobInput) (TxResult, error) {
	return a.jobWrite("accept", in.JobID, func(id *big.Int) (string, error) { return a.EmbassyJobs.AcceptJob(ctx, id) })
}

// RejectJob (recipient) rejects an Open job with a reason code.
func (a *Activities) RejectJob(ctx context.Context, in RejectJobInput) (TxResult, error) {
	return a.jobWrite("reject", in.JobID, func(id *big.Int) (string, error) {
		return a.EmbassyJobs.RejectJob(ctx, id, chain.ReasonCode(in.Reason))
	})
}

// CancelJob (sender) cancels an Open job.
func (a *Activities) CancelJob(ctx context.Context, in JobInput) (TxResult, error) {
	return a.jobWrite("cancel", in.JobID, func(id *big.Int) (string, error) { return a.EmbassyJobs.CancelJob(ctx, id) })
}

// CompleteJob (recipient) publishes the result of an Accepted job.
func (a *Activities) CompleteJob(ctx context.Context, in CompleteJobInput) (TxResult, error) {
	rh, err1 := hex32(in.ResultHash)
	rb, err2 := hex32(in.ResultBlobID)
	if err1 != nil || err2 != nil {
		return TxResult{}, badInput("completeJob: result hash and blob id must be 32 bytes of hex")
	}
	return a.jobWrite("complete", in.JobID, func(id *big.Int) (string, error) {
		return a.EmbassyJobs.CompleteJob(ctx, id, rh, rb, in.ResultSize, in.OK)
	})
}

func (a *Activities) jobWrite(op, jobID string, send func(*big.Int) (string, error)) (TxResult, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return TxResult{}, err
	}
	if a.EmbassyJobs == nil {
		return TxResult{}, notConfigured("embassy jobs contract")
	}
	id, ok := parseJobID(jobID)
	if !ok {
		return TxResult{}, badInput("embassy job: id must be a decimal uint256")
	}
	return dispatchJob("embassy/chain/"+op+"/"+id.String(), func() (TxResult, error) {
		hash, err := send(id)
		return mapEmbassyOutcome(hash, err)
	})
}

func dispatchJob[T any](key string, send func() (T, error)) (T, error) {
	var result T
	state := nodeupgrade.FromEnv()
	if state.Dir == "" {
		return send()
	}
	receipt, err := state.Dispatch(key, func() (nodeupgrade.Receipt, error) {
		value, err := send()
		if err != nil {
			return nodeupgrade.Receipt{}, err
		}
		data, err := json.Marshal(value)
		return nodeupgrade.Receipt{Reference: string(data), At: time.Now().UTC()}, err
	})
	if err != nil {
		return result, err
	}
	err = json.Unmarshal([]byte(receipt.Reference), &result)
	return result, err
}

// NodeInput / NodeInfo: one EmbassyRegistry record (public data).
type NodeInput struct {
	Node       string
	ChainQueue string
}

// NodeInfo is a Registry node in a form Temporal can store.
type NodeInfo struct {
	EncPubKey      string // 0x hex
	KeyVersion     uint32
	Active         bool
	KeyCompromised bool
	BlobEndpoint   string
}

// EmbassyNode reads EmbassyRegistry.nodes(node). Always fresh (one eth_call):
// a cached key that a rotation made stale would only cost a StaleKeyVersion
// revert, but a fresh read costs less than that round-trip.
func (a *Activities) EmbassyNode(ctx context.Context, in NodeInput) (NodeInfo, error) {
	if a.EmbassyRegistry == nil {
		return NodeInfo{}, notConfigured("embassy registry contract")
	}
	if !common.IsHexAddress(in.Node) {
		return NodeInfo{}, badInput("embassy node: invalid address")
	}
	n, err := a.EmbassyRegistry.Node(ctx, common.HexToAddress(in.Node))
	if err != nil {
		return NodeInfo{}, err // transient: retried
	}
	return NodeInfo{EncPubKey: "0x" + hex.EncodeToString(n.EncPubKey[:]), KeyVersion: n.KeyVersion,
		Active: n.Active, KeyCompromised: n.KeyCompromised, BlobEndpoint: n.BlobEndpoint}, nil
}

// LinkInput / LinkInfo: links[from][to] + revokedAtVersion[from][to].
type LinkInput struct {
	From, To   string
	ChainQueue string
}

// LinkInfo is a link in a form Temporal can store.
type LinkInfo struct {
	State            string // chain.LinkState.String()
	Version          uint32
	AgreedScopeHash  string // hex, no 0x
	GrantScopeHash   string
	RevokedAtVersion uint32
}

// EmbassyLink reads a link and its revoke marker.
func (a *Activities) EmbassyLink(ctx context.Context, in LinkInput) (LinkInfo, error) {
	if a.EmbassyJobs == nil {
		return LinkInfo{}, notConfigured("embassy jobs contract")
	}
	if !common.IsHexAddress(in.From) || !common.IsHexAddress(in.To) {
		return LinkInfo{}, badInput("embassy link: invalid address")
	}
	from, to := common.HexToAddress(in.From), common.HexToAddress(in.To)
	l, err := a.EmbassyJobs.Link(ctx, from, to)
	if err != nil {
		return LinkInfo{}, err
	}
	rv, err := a.EmbassyJobs.RevokedAtVersion(ctx, from, to)
	if err != nil {
		return LinkInfo{}, err
	}
	return LinkInfo{State: l.State.String(), Version: l.Version,
		AgreedScopeHash: hex.EncodeToString(l.AgreedScopeHash[:]), GrantScopeHash: hex.EncodeToString(l.GrantScopeHash[:]),
		RevokedAtVersion: rv}, nil
}

// SignBlobFetchInput names the BlobFetch to sign (ADR §6.2).
type SignBlobFetchInput struct {
	JobID      string
	BlobID     string // hex, no 0x
	Kind       uint8  // embassyblob.KindPayload / KindResult
	Ts         uint64 // unix seconds; the fetch must send the same value
	ChainQueue string
}

// SignBlobFetchResult is the X-Embassy-Sig header value and the signer.
type SignBlobFetchResult struct {
	Signature string
	Signer    string
}

// SignBlobFetch signs one EIP-712 BlobFetch with the node wallet. The digest is
// built HERE from the typed fields and this worker's own domain, so the
// activity cannot be turned into a general-purpose signing oracle. The
// signature is single-use (the serving node's replay guard) and dies with
// the ±300 s window, so it is safe to pass through history.
func (a *Activities) SignBlobFetch(ctx context.Context, in SignBlobFetchInput) (SignBlobFetchResult, error) {
	if a.BlobSigner == nil {
		return SignBlobFetchResult{}, notConfigured("blob fetch signer")
	}
	id, ok := parseJobID(in.JobID)
	blob, err := hex32(in.BlobID)
	kind := embassyblob.Kind(in.Kind)
	if !ok || err != nil || (kind != embassyblob.KindPayload && kind != embassyblob.KindResult) {
		return SignBlobFetchResult{}, badInput("sign blob fetch: invalid job id, blob id or kind")
	}
	sig, err := embassyblob.SignBlobFetch(ctx, a.BlobSigner, a.BlobDomain, id, blob, kind, in.Ts)
	if err != nil {
		return SignBlobFetchResult{}, temporal.NewNonRetryableApplicationError("sign blob fetch: "+err.Error(), ErrTypeTxFailed, nil)
	}
	return SignBlobFetchResult{Signature: sig, Signer: a.BlobSigner.Address().Hex()}, nil
}

// EmbassyWriteCtx / EmbassyReadCtx are the activity options the jobs
// workflows use for the chain-tq activities above.
func EmbassyWriteCtx(ctx workflow.Context, chainQueue string) workflow.Context {
	return writeCtx(ctx, chainQueue)
}

// EmbassyReadCtx sets the timeouts and retries for chain reads.
func EmbassyReadCtx(ctx workflow.Context, chainQueue string) workflow.Context {
	return readCtx(ctx, chainQueue)
}

func badInput(msg string) error {
	return temporal.NewNonRetryableApplicationError(msg, ErrTypeTxFailed, nil)
}

func hex32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil || len(b) != 32 {
		return out, fmt.Errorf("want 32 bytes of hex")
	}
	copy(out[:], b)
	return out, nil
}

func parseJobID(s string) (*big.Int, bool) {
	id, ok := new(big.Int).SetString(s, 10)
	if !ok || id.Sign() < 0 || id.BitLen() > 256 {
		return nil, false
	}
	return id, true
}
