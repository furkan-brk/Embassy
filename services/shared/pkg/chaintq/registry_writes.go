// Registry writes: register, update, rotate and deregister.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// EmbassyRegistry writes on chain-tq (E9 #20, ADR §3.1/§6.3): this node's own
// registry record — register, rotateKey, updateEndpoint, updateDisplayName,
// deregister. Same rules as the job writes: one attempt, no Temporal retry,
// typed outcomes, the tx hash in Details when the send is ambiguous. Every
// value here is public (the X25519 PUBLIC key, endpoint, name); the private
// key never leaves the jobs worker.

// RegistryWriter is the slice of *chain.EmbassyRegistryClient the registry
// activities need (From = the address the chain worker signs as).
type RegistryWriter interface {
	Register(ctx context.Context, encPubKey [32]byte, blobEndpoint, displayName string, auth chain.OwnerAuth) (string, error)
	SetOfficer(ctx context.Context, officer common.Address, active bool, auth chain.OwnerAuth) (string, error)
	FreezeNode(ctx context.Context, node common.Address, auth chain.OwnerAuth) (string, error)
	RotateKey(ctx context.Context, newKey [32]byte, compromised bool) (string, error)
	UpdateEndpoint(ctx context.Context, blobEndpoint string) (string, error)
	UpdateDisplayName(ctx context.Context, displayName string) (string, error)
	Deregister(ctx context.Context) (string, error)
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
	From() common.Address
}

// Registry operations (RegistryWriteInput.Op).
const (
	RegistryOpRegister          = "register"
	RegistryOpRotateKey         = "rotateKey"
	RegistryOpUpdateEndpoint    = "updateEndpoint"
	RegistryOpUpdateDisplayName = "updateDisplayName"
	RegistryOpDeregister        = "deregister"
	// Registry v2 (ADR-K01/K02): owner-signed; the chain worker only relays.
	RegistryOpSetOfficer = "setOfficer"
	RegistryOpFreezeNode = "freezeNode"
)

// Typed registry outcomes, on top of the EmbassyErrorType set
// (EmbassyNodeInactive = NodeNotActive, EmbassyPaused).
const (
	ErrTypeInsufficientFunds        = "ChainInsufficientFunds"   // the node wallet cannot pay gas × price (nothing was sent)
	ErrTypeEmbassyNodeAlreadyActive = "EmbassyNodeAlreadyActive" // register on an active node
	ErrTypeEmbassyRegistryBadInput  = "EmbassyRegistryBadInput"  // endpoint / display name / zero key rejected (client-side or on-chain)
	ErrTypeEmbassySignerMismatch    = "EmbassySignerMismatch"    // the chain worker signs as a different address than the caller expects
	ErrTypeEmbassyOwnerSignature    = "EmbassyOwnerSignature"    // owner signature missing, expired, malformed or not by the bound owner
	ErrTypeEmbassyNodeFrozen        = "EmbassyNodeFrozen"        // the node's owner froze it (permanent)
)

// RegistryErrorType classifies a registry write error ("" = no typed reason).
func RegistryErrorType(err error) string {
	switch {
	case err == nil:
		return ""
	case chain.IsInsufficientFunds(err):
		return ErrTypeInsufficientFunds
	case errors.Is(err, chain.ErrNodeAlreadyActive):
		return ErrTypeEmbassyNodeAlreadyActive
	case errors.Is(err, chain.ErrInvalidEndpoint), errors.Is(err, chain.ErrInvalidDisplayName), errors.Is(err, chain.ErrZeroEncKey),
		errors.Is(err, chain.ErrInvalidOfficer), errors.Is(err, chain.ErrUnknownNode):
		return ErrTypeEmbassyRegistryBadInput
	case errors.Is(err, chain.ErrInvalidSignature), errors.Is(err, chain.ErrSignatureExpired), errors.Is(err, chain.ErrZeroOwner),
		errors.Is(err, chain.ErrOwnerIsOperator), errors.Is(err, chain.ErrOwnerMismatch):
		return ErrTypeEmbassyOwnerSignature
	case errors.Is(err, chain.ErrNodeIsFrozen):
		return ErrTypeEmbassyNodeFrozen
	}
	return EmbassyErrorType(err)
}

func mapRegistryOutcome(hash string, err error) (TxResult, error) {
	if t := RegistryErrorType(err); t != "" {
		return TxResult{}, temporal.NewNonRetryableApplicationError(err.Error(), t, nil, hash)
	}
	return mapOutcome(hash, err)
}

// RegistryWriteInput is one registry write. EncPubKey is 0x-hex (32 bytes)
// and is used by register/rotateKey only. ExpectSigner, when set, must equal
// the chain worker's signing address or nothing is sent (a wrong
// EMBASSY_NODE_ADDRESS would otherwise register someone else's node).
//
// Registry v2: register, setOfficer and freezeNode carry the OWNER's EIP-712
// signature (OwnerSig, 0x-hex 65 bytes) and its OwnerDeadline (decimal unix
// seconds). Owner is the owner address (register only); Officer/Active are for
// setOfficer; Node is the node to freeze (any node — freezeNode is a relay).
type RegistryWriteInput struct {
	Op            string
	EncPubKey     string
	BlobEndpoint  string
	DisplayName   string
	Compromised   bool
	Owner         string
	OwnerDeadline string
	OwnerSig      string
	Officer       string
	Active        bool
	Node          string
	ExpectSigner  string
	ChainQueue    string
}

// ownerAuth parses the owner-signature fields; a parse error is a typed bad input.
func (in RegistryWriteInput) ownerAuth(needOwner bool) (chain.OwnerAuth, error) {
	var auth chain.OwnerAuth
	if needOwner {
		if !common.IsHexAddress(in.Owner) {
			return auth, fmt.Errorf("%s: owner must be an address: %w", in.Op, chain.ErrZeroOwner)
		}
		auth.Owner = common.HexToAddress(in.Owner)
	}
	d, ok := new(big.Int).SetString(strings.TrimSpace(in.OwnerDeadline), 10)
	if !ok || d.Sign() < 0 {
		return auth, fmt.Errorf("%s: owner deadline must be decimal unix seconds: %w", in.Op, chain.ErrSignatureExpired)
	}
	auth.Deadline = d
	sig, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(in.OwnerSig), "0x"))
	if err != nil || len(sig) != 65 {
		return auth, fmt.Errorf("%s: owner signature must be 65 bytes of hex: %w", in.Op, chain.ErrInvalidSignature)
	}
	auth.Signature = sig
	return auth, nil
}

// RegistryWriteResult is TxResult plus the address that signed.
type RegistryWriteResult struct {
	TxHash  string
	Pending bool
	Signer  string
}

// RegistrySelfInput / RegistrySelfInfo: the chain worker's signing address and
// its full registry record, read with the same client that writes.
type RegistrySelfInput struct {
	ChainQueue string
}

// RegistrySelfInfo is this node's own Registry record.
type RegistrySelfInfo struct {
	Signer         string
	EncPubKey      string // 0x hex
	KeyVersion     uint32
	Active         bool
	KeyCompromised bool
	UpdatedAt      uint64
	BlobEndpoint   string
	DisplayName    string
}

// RegistrySelf reads the signer's own record. Reads retry (readCtx).
func (a *Activities) RegistrySelf(ctx context.Context, _ RegistrySelfInput) (RegistrySelfInfo, error) {
	if a.Registry == nil {
		return RegistrySelfInfo{}, notConfigured("embassy registry contract")
	}
	from := a.Registry.From()
	n, err := a.Registry.Node(ctx, from)
	if err != nil {
		return RegistrySelfInfo{}, err // transient: retried
	}
	return RegistrySelfInfo{Signer: from.Hex(), EncPubKey: "0x" + hex.EncodeToString(n.EncPubKey[:]),
		KeyVersion: n.KeyVersion, Active: n.Active, KeyCompromised: n.KeyCompromised, UpdatedAt: n.UpdatedAt,
		BlobEndpoint: n.BlobEndpoint, DisplayName: n.DisplayName}, nil
}

// RegistryRegister sends register(encPubKey, blobEndpoint, displayName, owner,
// deadline, ownerSig). Not retried.
func (a *Activities) RegistryRegister(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) {
		k, err := hex32(in.EncPubKey)
		if err != nil {
			return "", fmt.Errorf("register: encryption key must be 32 bytes of hex: %w", chain.ErrZeroEncKey)
		}
		auth, err := in.ownerAuth(true)
		if err != nil {
			return "", err
		}
		return w.Register(ctx, k, in.BlobEndpoint, in.DisplayName, auth)
	})
}

// RegistrySetOfficer sends setOfficer(officer, active, deadline, ownerSig). Not retried.
func (a *Activities) RegistrySetOfficer(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) {
		if !common.IsHexAddress(in.Officer) {
			return "", fmt.Errorf("setOfficer: officer must be an address: %w", chain.ErrInvalidOfficer)
		}
		auth, err := in.ownerAuth(false)
		if err != nil {
			return "", err
		}
		return w.SetOfficer(ctx, common.HexToAddress(in.Officer), in.Active, auth)
	})
}

// RegistryFreezeNode relays freezeNode(node, deadline, ownerSig). Not retried.
func (a *Activities) RegistryFreezeNode(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) {
		if !common.IsHexAddress(in.Node) {
			return "", fmt.Errorf("freezeNode: node must be an address: %w", chain.ErrUnknownNode)
		}
		auth, err := in.ownerAuth(false)
		if err != nil {
			return "", err
		}
		return w.FreezeNode(ctx, common.HexToAddress(in.Node), auth)
	})
}

// RegistryRotateKey sends rotateKey(newKey, compromised). Not retried.
func (a *Activities) RegistryRotateKey(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) {
		k, err := hex32(in.EncPubKey)
		if err != nil {
			return "", fmt.Errorf("rotateKey: encryption key must be 32 bytes of hex: %w", chain.ErrZeroEncKey)
		}
		return w.RotateKey(ctx, k, in.Compromised)
	})
}

// RegistryUpdateEndpoint sends updateEndpoint(blobEndpoint). Not retried.
func (a *Activities) RegistryUpdateEndpoint(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) { return w.UpdateEndpoint(ctx, in.BlobEndpoint) })
}

// RegistryUpdateDisplayName sends updateDisplayName(displayName). Not retried.
func (a *Activities) RegistryUpdateDisplayName(ctx context.Context, in RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) { return w.UpdateDisplayName(ctx, in.DisplayName) })
}

// RegistryDeregister sends deregister(). Not retried.
func (a *Activities) RegistryDeregister(ctx context.Context, _ RegistryWriteInput) (TxResult, error) {
	return a.registryWrite(func(w RegistryWriter) (string, error) { return w.Deregister(ctx) })
}

func (a *Activities) registryWrite(send func(RegistryWriter) (string, error)) (TxResult, error) {
	if a.Registry == nil {
		return TxResult{}, notConfigured("embassy registry contract")
	}
	hash, err := send(a.Registry)
	return mapRegistryOutcome(hash, err)
}

// RegistryWorkflow runs on the CALLER's queue (it holds no key; the jobs
// worker registers it on embassy-jobs-tq): one RegistrySelf read to check the
// signer, then exactly one write activity on chain-tq.
func RegistryWorkflow(ctx workflow.Context, in RegistryWriteInput) (RegistryWriteResult, error) {
	var a *Activities
	var self RegistrySelfInfo
	if err := workflow.ExecuteActivity(readCtx(ctx, in.ChainQueue), a.RegistrySelf, RegistrySelfInput{ChainQueue: in.ChainQueue}).Get(ctx, &self); err != nil {
		return RegistryWriteResult{}, err
	}
	if in.ExpectSigner != "" && !strings.EqualFold(in.ExpectSigner, self.Signer) {
		return RegistryWriteResult{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("chain worker signs as %s, but this node is configured as %s (EMBASSY_NODE_ADDRESS)", self.Signer, in.ExpectSigner),
			ErrTypeEmbassySignerMismatch, nil)
	}
	var act interface{}
	switch in.Op {
	case RegistryOpRegister:
		act = a.RegistryRegister
	case RegistryOpRotateKey:
		act = a.RegistryRotateKey
	case RegistryOpUpdateEndpoint:
		act = a.RegistryUpdateEndpoint
	case RegistryOpUpdateDisplayName:
		act = a.RegistryUpdateDisplayName
	case RegistryOpDeregister:
		act = a.RegistryDeregister
	case RegistryOpSetOfficer:
		act = a.RegistrySetOfficer
	case RegistryOpFreezeNode:
		act = a.RegistryFreezeNode
	default:
		return RegistryWriteResult{}, temporal.NewNonRetryableApplicationError("unknown registry op "+in.Op, ErrTypeEmbassyRegistryBadInput, nil)
	}
	var res TxResult
	if err := workflow.ExecuteActivity(writeCtx(ctx, in.ChainQueue), act, in).Get(ctx, &res); err != nil {
		return RegistryWriteResult{}, err
	}
	return RegistryWriteResult{TxHash: res.TxHash, Pending: res.Pending, Signer: self.Signer}, nil
}

// RegistryError is a failed registry write as seen by the caller: Type is one
// of the ErrType* constants ("" when the failure carried none, e.g. a wait
// timeout), TxHash is set for an ambiguous send / mined revert.
type RegistryError struct {
	Type   string
	Msg    string
	TxHash string
}

func (e *RegistryError) Error() string {
	if e.Type == "" {
		return e.Msg
	}
	return e.Type + ": " + e.Msg
}

// RegistryWrite starts RegistryWorkflow on c.PlatformQueue (for the jobs
// worker: embassy-jobs-tq) and waits for the verdict. Failures come back as
// *RegistryError. Workflow IDs are random: the callers serialise their own
// operations and re-read chain state before any retry (idempotency lives in
// the caller, not in a dedupe key).
func (c *Client) RegistryWrite(ctx context.Context, in RegistryWriteInput) (RegistryWriteResult, error) {
	if c == nil || c.Temporal == nil {
		return RegistryWriteResult{}, errNotConfigured
	}
	if in.ChainQueue == "" {
		in.ChainQueue = c.ChainQueue
	}
	wait := c.Wait
	if wait <= 0 {
		// One read (may wait for a restarting chain worker) + one write.
		wait = DefaultWait + 20*time.Second
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	run, err := c.Temporal.ExecuteWorkflow(waitCtx, client.StartWorkflowOptions{
		ID:        "embassy-registry-" + in.Op + "-" + uuid.NewString(),
		TaskQueue: c.PlatformQueue,
	}, RegistryWorkflow, in)
	if err != nil {
		return RegistryWriteResult{}, fmt.Errorf("chain: start registry %s: %w", in.Op, err)
	}
	var res RegistryWriteResult
	if err := run.Get(waitCtx, &res); err != nil {
		if waitCtx.Err() != nil {
			return RegistryWriteResult{}, &RegistryError{Msg: "no answer from chain-tq in time; the write may still land — re-read the node state before retrying"}
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) {
			re := &RegistryError{Type: app.Type(), Msg: app.Message()}
			var hash string
			if app.HasDetails() && app.Details(&hash) == nil {
				re.TxHash = hash
			}
			return RegistryWriteResult{}, re
		}
		return RegistryWriteResult{}, &RegistryError{Msg: err.Error()}
	}
	return res, nil
}
