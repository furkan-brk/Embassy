// Turns contract reverts into Go errors.

package chain

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// Embassy writes are simulate-then-send: every write is first run as an
// eth_call from the signer's address, and a revert is decoded into one of the
// typed errors below WITHOUT spending gas. That lets callers (#17) tell the
// accept↔cancel race (ErrJobNotOpen) apart from a stale key
// (*ErrStaleKeyVersion) or a front-run scope (*ErrScopeMismatch) up front.
//
// Every decoded revert matches errors.Is(err, ErrContractRevert); argument-free
// ones are sentinels (errors.Is), ones with arguments are pointer types
// (errors.As). Selectors must stay in sync with the custom errors in
// contracts/contracts/{EmbassyRegistry,EmbassyJobs,EmbassyAgreements}.sol (+ OpenZeppelin
// Pausable/Ownable).

// ErrContractRevert is matched by every error that means "the contract rejects
// this call" — a decoded custom error, an unknown revert, or a client-side
// validation that mirrors a contract rule.
var ErrContractRevert = errors.New("chain: contract reverted")

// ErrTxReverted is returned (with the tx hash) when simulation passed but the
// mined transaction reverted — state changed between simulation and inclusion.
// When replaying the call at the receipt's block recovers a reason, that
// decoded error is joined too, so errors.Is(err, ErrJobNotOpen) still works.
var ErrTxReverted = errors.New("chain: transaction reverted on-chain")

// ErrOutOfGas is joined with ErrTxReverted when the mined tx used its whole
// gas limit — the per-method gas constant is too low for current state.
var ErrOutOfGas = errors.New("chain: transaction ran out of gas")

type revertSentinel struct{ name string }

func (e *revertSentinel) Error() string        { return "chain: contract revert " + e.name + "()" }
func (e *revertSentinel) Is(target error) bool { return target == ErrContractRevert }

func newRevertSentinel(name string) error { return &revertSentinel{name: name} }

// EmbassyRegistry custom errors.
var (
	ErrNodeAlreadyActive  = newRevertSentinel("NodeAlreadyActive")
	ErrNodeNotActive      = newRevertSentinel("NodeNotActive")
	ErrZeroEncKey         = newRevertSentinel("ZeroEncKey")
	ErrInvalidEndpoint    = newRevertSentinel("InvalidEndpoint")
	ErrInvalidDisplayName = newRevertSentinel("InvalidDisplayName")
)

// EmbassyRegistry v2 custom errors (ADR-K01/K02). InvalidSignature and
// SignatureExpired are shared with EmbassyAgreements (same selector, same meaning).
var (
	ErrZeroOwner        = newRevertSentinel("ZeroOwner")
	ErrOwnerIsOperator  = newRevertSentinel("OwnerIsOperator")
	ErrOwnerMismatch    = newRevertSentinel("OwnerMismatch")
	ErrSignatureExpired = newRevertSentinel("SignatureExpired")
	// ErrInvalidSignature: malformed / high-s signature, or (Registry) a signer
	// other than the node's owner.
	ErrInvalidSignature = newRevertSentinel("InvalidSignature")
	ErrNodeIsFrozen     = newRevertSentinel("NodeIsFrozen")
	ErrInvalidOfficer   = newRevertSentinel("InvalidOfficer")
	ErrUnknownNode      = newRevertSentinel("UnknownNode")
)

// EmbassyAgreements custom errors (ADR-K02 §2.2). NodeInactive(address) and
// NotAContract(address) are shared with EmbassyJobs; NotOfficer(address) is typed.
var (
	ErrZeroAgreementID     = newRevertSentinel("ZeroAgreementId")
	ErrAgreementExists     = newRevertSentinel("AgreementExists")
	ErrSelfAgreement       = newRevertSentinel("SelfAgreement")
	ErrZeroHash            = newRevertSentinel("ZeroHash")
	ErrInvalidValidity     = newRevertSentinel("InvalidValidity")
	ErrZeroMaxRuns         = newRevertSentinel("ZeroMaxRuns")
	ErrWrongParty          = newRevertSentinel("WrongParty")
	ErrInvalidState        = newRevertSentinel("InvalidState")
	ErrAgreementNotActive  = newRevertSentinel("AgreementNotActive")
	ErrReportExists        = newRevertSentinel("ReportExists")
	ErrReportNotAnchored   = newRevertSentinel("ReportNotAnchored")
	ErrHashMatches         = newRevertSentinel("HashMatches")
	ErrCancellationPending = newRevertSentinel("CancellationPending")
	ErrInvalidAuditIndex   = newRevertSentinel("InvalidAuditIndex")
)

// EmbassyJobs custom errors.
var (
	ErrZeroAddress       = newRevertSentinel("ZeroAddress")
	ErrSelfLink          = newRevertSentinel("SelfLink")
	ErrZeroScopeHash     = newRevertSentinel("ZeroScopeHash")
	ErrNotProposed       = newRevertSentinel("NotProposed")
	ErrNotCountered      = newRevertSentinel("NotCountered")
	ErrNotAuthorized     = newRevertSentinel("NotAuthorized")
	ErrNoPendingProposal = newRevertSentinel("NoPendingProposal")
	ErrNothingToRevoke   = newRevertSentinel("NothingToRevoke")
	ErrLinkNotActive     = newRevertSentinel("LinkNotActive")
	ErrSelfJob           = newRevertSentinel("SelfJob")
	ErrZeroPayloadHash   = newRevertSentinel("ZeroPayloadHash")
	ErrZeroPayloadSize   = newRevertSentinel("ZeroPayloadSize")
	ErrZeroResultHash    = newRevertSentinel("ZeroResultHash")
	// ErrNotJobSender / ErrNotJobRecipient are also what an UNKNOWN jobId
	// yields: a missing job has from == to == address(0), which never equals
	// msg.sender. Check with Job() before concluding "wrong caller".
	ErrNotJobSender    = newRevertSentinel("NotJobSender")
	ErrNotJobRecipient = newRevertSentinel("NotJobRecipient")
	ErrJobNotOpen      = newRevertSentinel("JobNotOpen")
	ErrJobNotAccepted  = newRevertSentinel("JobNotAccepted")
)

// OpenZeppelin Pausable errors (both contracts).
var (
	// ErrPaused is EnforcedPause(): the contract is paused and the call creates
	// a new commitment. Closing paths stay open while paused.
	ErrPaused    = newRevertSentinel("EnforcedPause")
	ErrNotPaused = newRevertSentinel("ExpectedPause")
	// ErrRenounceDisabled is RenounceDisabled(): both Embassy contracts revert
	// renounceOwnership() so the emergency stop (K8) can never be abandoned.
	ErrRenounceDisabled = newRevertSentinel("RenounceDisabled")
)

// ErrScopeMismatch is ScopeMismatch(expected, actual): acceptLink /
// acceptCounter was sent with a scope hash other than the pending one (the
// counterparty re-proposed in between).
type ErrScopeMismatch struct{ Expected, Actual [32]byte }

func (e *ErrScopeMismatch) Error() string {
	return fmt.Sprintf("chain: contract revert ScopeMismatch(expected=%s, actual=%s)",
		HashToHex(e.Expected), HashToHex(e.Actual))
}
func (e *ErrScopeMismatch) Is(target error) bool { return target == ErrContractRevert }

// ErrStaleKeyVersion is StaleKeyVersion(provided, current): createJob was
// encrypted to a recipient key version that has since been rotated.
type ErrStaleKeyVersion struct{ Provided, Current uint32 }

func (e *ErrStaleKeyVersion) Error() string {
	return fmt.Sprintf("chain: contract revert StaleKeyVersion(provided=%d, current=%d)", e.Provided, e.Current)
}
func (e *ErrStaleKeyVersion) Is(target error) bool { return target == ErrContractRevert }

// ErrNodeInactive is NodeInactive(node): one side of a link/job is not an
// active node in EmbassyRegistry.
type ErrNodeInactive struct{ Node common.Address }

func (e *ErrNodeInactive) Error() string {
	return "chain: contract revert NodeInactive(" + e.Node.Hex() + ")"
}
func (e *ErrNodeInactive) Is(target error) bool { return target == ErrContractRevert }

// ErrNotOfficer is NotOfficer(signer): the recovered signer is not an officer
// of the calling node (wrong wallet, revoked officer, or a signature over
// different values — which recovers to an unrelated address).
type ErrNotOfficer struct{ Signer common.Address }

func (e *ErrNotOfficer) Error() string {
	return "chain: contract revert NotOfficer(" + e.Signer.Hex() + ")"
}
func (e *ErrNotOfficer) Is(target error) bool { return target == ErrContractRevert }

// ErrOwnableUnauthorized is OpenZeppelin OwnableUnauthorizedAccount(account).
type ErrOwnableUnauthorized struct{ Account common.Address }

func (e *ErrOwnableUnauthorized) Error() string {
	return "chain: contract revert OwnableUnauthorizedAccount(" + e.Account.Hex() + ")"
}
func (e *ErrOwnableUnauthorized) Is(target error) bool { return target == ErrContractRevert }

// ErrNotAContract is NotAContract(account): EmbassyJobs' constructor was given
// a registry address with no code. Only seen when simulating a deployment.
type ErrNotAContract struct{ Account common.Address }

func (e *ErrNotAContract) Error() string {
	return "chain: contract revert NotAContract(" + e.Account.Hex() + ")"
}
func (e *ErrNotAContract) Is(target error) bool { return target == ErrContractRevert }

// ErrUnknownRevert is a revert whose selector is not in the table (or that
// carried no custom error at all — Selector is then zero and Data short).
type ErrUnknownRevert struct {
	Selector [4]byte
	Data     []byte
}

func (e *ErrUnknownRevert) Error() string {
	if len(e.Data) < 4 {
		return "chain: contract reverted without a custom error"
	}
	return "chain: contract revert with unknown selector " + hexutil.Encode(e.Selector[:])
}
func (e *ErrUnknownRevert) Is(target error) bool { return target == ErrContractRevert }

func selectorOf(signature string) [4]byte {
	var s [4]byte
	copy(s[:], crypto.Keccak256([]byte(signature)))
	return s
}

var (
	selScopeMismatch          = selectorOf("ScopeMismatch(bytes32,bytes32)")
	selStaleKeyVersion        = selectorOf("StaleKeyVersion(uint32,uint32)")
	selNodeInactive           = selectorOf("NodeInactive(address)")
	selOwnableUnauthorizedAcc = selectorOf("OwnableUnauthorizedAccount(address)")
	selNotAContract           = selectorOf("NotAContract(address)")
	selNotOfficer             = selectorOf("NotOfficer(address)")
)

// sentinelBySelector maps argument-free custom errors to their sentinel.
var sentinelBySelector = func() map[[4]byte]error {
	m := map[[4]byte]error{}
	for _, e := range []error{
		ErrNodeAlreadyActive, ErrNodeNotActive, ErrZeroEncKey, ErrInvalidEndpoint, ErrInvalidDisplayName,
		ErrZeroAddress, ErrSelfLink, ErrZeroScopeHash, ErrNotProposed, ErrNotCountered, ErrNotAuthorized,
		ErrNoPendingProposal, ErrNothingToRevoke, ErrLinkNotActive, ErrSelfJob, ErrZeroPayloadHash,
		ErrZeroPayloadSize, ErrZeroResultHash, ErrNotJobSender, ErrNotJobRecipient, ErrJobNotOpen,
		ErrJobNotAccepted, ErrPaused, ErrNotPaused, ErrRenounceDisabled,
		ErrZeroOwner, ErrOwnerIsOperator, ErrOwnerMismatch, ErrSignatureExpired, ErrInvalidSignature,
		ErrNodeIsFrozen, ErrInvalidOfficer, ErrUnknownNode,
		ErrZeroAgreementID, ErrAgreementExists, ErrSelfAgreement, ErrZeroHash, ErrInvalidValidity,
		ErrZeroMaxRuns, ErrWrongParty, ErrInvalidState, ErrAgreementNotActive, ErrReportExists,
		ErrReportNotAnchored, ErrHashMatches, ErrCancellationPending, ErrInvalidAuditIndex,
	} {
		m[selectorOf(e.(*revertSentinel).name+"()")] = e
	}
	return m
}()

// DecodeRevert turns raw revert data (selector + ABI-encoded args) into the
// typed errors above. Unknown or empty data yields *ErrUnknownRevert.
func DecodeRevert(data []byte) error {
	if len(data) < 4 {
		return &ErrUnknownRevert{Data: data}
	}
	var sel [4]byte
	copy(sel[:], data[:4])
	args := data[4:]
	if e, ok := sentinelBySelector[sel]; ok {
		return e
	}
	switch sel {
	case selScopeMismatch:
		if len(args) >= 64 {
			e := &ErrScopeMismatch{}
			copy(e.Expected[:], args[0:32])
			copy(e.Actual[:], args[32:64])
			return e
		}
	case selStaleKeyVersion:
		if len(args) >= 64 {
			return &ErrStaleKeyVersion{
				Provided: binary.BigEndian.Uint32(args[28:32]),
				Current:  binary.BigEndian.Uint32(args[60:64]),
			}
		}
	case selNodeInactive:
		if len(args) >= 32 {
			return &ErrNodeInactive{Node: common.BytesToAddress(args[12:32])}
		}
	case selOwnableUnauthorizedAcc:
		if len(args) >= 32 {
			return &ErrOwnableUnauthorized{Account: common.BytesToAddress(args[12:32])}
		}
	case selNotAContract:
		if len(args) >= 32 {
			return &ErrNotAContract{Account: common.BytesToAddress(args[12:32])}
		}
	case selNotOfficer:
		if len(args) >= 32 {
			return &ErrNotOfficer{Signer: common.BytesToAddress(args[12:32])}
		}
	}
	return &ErrUnknownRevert{Selector: sel, Data: data}
}

// revertFromRPC extracts revert data from an eth_call error. ok is false when
// err is not a revert (transport failure, RPC error without data, …).
func revertFromRPC(err error) (decoded error, ok bool) {
	var de rpc.DataError
	if !errors.As(err, &de) {
		return nil, false
	}
	// Geth/Monad put the revert bytes in error.data as a hex string; Hardhat and
	// some providers wrap them in an object {"message": …, "data": "0x…"}.
	var s string
	switch v := de.ErrorData().(type) {
	case string:
		s = v
	case map[string]interface{}:
		inner, isStr := v["data"].(string)
		if !isStr {
			return nil, false
		}
		s = inner
	default:
		return nil, false
	}
	data, decErr := hexutil.Decode(s)
	if decErr != nil {
		return nil, false
	}
	return DecodeRevert(data), true
}

// ── simulate-then-send base shared by both Embassy clients ─────────────────

// Receipt wait window for Embassy writes; vars so tests can shorten them.
var (
	embassyReceiptTimeout = 30 * time.Second
	embassyPollInterval   = 2 * time.Second
)

// Gas and send policy of the single-signer queue (F-CHN-02, NFR-R4).
const (
	// The gas limit is ceil(eth_estimateGas × 6/5) = estimate + 20 %. The
	// per-method constants (measured worst case × 1.25) are used only when the
	// RPC cannot estimate.
	gasMarginNum = 6
	gasMarginDen = 5
	// SendRetries is how many times a send that DEFINITELY did not leave this
	// process (or that the node rejected) is retried with a fresh nonce/price.
	// Ambiguous sends are never retried: the tx may still mine.
	SendRetries = 3
)

// sendRetryBackoff is the base pause between send attempts (× attempt); a var for tests.
var sendRetryBackoff = 500 * time.Millisecond

// gasLimitFor estimates msg and adds the margin; fallback when estimation fails.
func (c *embassyContract) gasLimitFor(ctx context.Context, msg ethereum.CallMsg, fallback uint64) uint64 {
	msg.Gas = 0
	est, err := c.ec.EstimateGas(ctx, msg)
	if err != nil || est == 0 {
		return fallback
	}
	return (est*gasMarginNum + gasMarginDen - 1) / gasMarginDen
}

// retryableSend reports whether a failed send may be retried: it must be a
// definitive "not sent" (no *ErrSendAmbiguous), not caused by the caller's
// context, and not a lack of funds (retrying cannot fix that).
func retryableSend(ctx context.Context, err error) bool {
	var amb *ErrSendAmbiguous
	switch {
	case err == nil, errors.As(err, &amb), ctx.Err() != nil,
		errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded), IsInsufficientFunds(err):
		return false
	}
	return true
}

// sendWithRetry sends once plus up to SendRetries more times while the error is retryable.
func (c *embassyContract) sendWithRetry(ctx context.Context, gas uint64, data []byte) (*types.Transaction, error) {
	for attempt := 0; ; attempt++ {
		signed, err := c.signer.send(ctx, c.ec, c.addr, gas, data)
		if err == nil || attempt >= SendRetries || !retryableSend(ctx, err) {
			return signed, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(sendRetryBackoff * time.Duration(attempt+1)):
		}
	}
}

type embassyContract struct {
	ec   *ethclient.Client
	abi  abi.ABI
	addr common.Address
	// signer is the process-wide writer for this key (see send.go), shared
	// with the registry/credits/casebridge clients built from the same key.
	signer *txSigner
}

// newEmbassyContract mirrors NewRegistryClient's validation: the key is
// parsed immediately, never stored as text, and never echoed in errors.
func newEmbassyContract(rpcURL, contractAddr, privKeyHex string, chainID int64, parsed abi.ABI, label string) (embassyContract, error) {
	if rpcURL == "" || contractAddr == "" || privKeyHex == "" {
		return embassyContract{}, errors.New("chain: rpc url, contract address and registrar key are all required")
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(privKeyHex), "0x"))
	if err != nil {
		// Deliberately opaque — never include the input in the error.
		return embassyContract{}, errors.New("chain: invalid registrar private key")
	}
	if !common.IsHexAddress(contractAddr) {
		return embassyContract{}, fmt.Errorf("chain: invalid %s contract address", label)
	}
	if chainID <= 0 {
		return embassyContract{}, errors.New("chain: chain id must be positive")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return embassyContract{}, err
	}
	return embassyContract{
		ec:     ec,
		abi:    parsed,
		addr:   common.HexToAddress(contractAddr),
		signer: signerFor(key, big.NewInt(chainID)),
	}, nil
}

// newEmbassyContractWithSigner is newEmbassyContract for a key held outside
// this process' memory (the node keyring): from + sign instead of a hex key.
func newEmbassyContractWithSigner(rpcURL, contractAddr string, from common.Address, sign SignHashFunc, chainID int64, parsed abi.ABI, label string) (embassyContract, error) {
	switch {
	case rpcURL == "" || contractAddr == "" || sign == nil || from == (common.Address{}):
		return embassyContract{}, errors.New("chain: rpc url, contract address and a signer are all required")
	case !common.IsHexAddress(contractAddr):
		return embassyContract{}, fmt.Errorf("chain: invalid %s contract address", label)
	case chainID <= 0:
		return embassyContract{}, errors.New("chain: chain id must be positive")
	}
	ec, err := dialRPC(rpcURL)
	if err != nil {
		return embassyContract{}, err
	}
	return embassyContract{
		ec:     ec,
		abi:    parsed,
		addr:   common.HexToAddress(contractAddr),
		signer: signerForFunc(from, sign, big.NewInt(chainID)),
	}, nil
}

// From is the node address this client signs as (msg.sender on-chain).
func (c *embassyContract) From() common.Address {
	if c.signer == nil {
		return common.Address{}
	}
	return c.signer.from
}

// ContractAddress is the contract this client talks to.
func (c *embassyContract) ContractAddress() common.Address { return c.addr }

// call runs a view function and returns its unpacked outputs.
func (c *embassyContract) call(ctx context.Context, method string, args ...interface{}) ([]interface{}, error) {
	return c.callAt(ctx, nil, method, args...)
}

// callAt runs a view at block (nil = latest; finalizedTag for role and
// audit-head reads).
func (c *embassyContract) callAt(ctx context.Context, block *big.Int, method string, args ...interface{}) ([]interface{}, error) {
	data, err := c.abi.Pack(method, args...)
	if err != nil {
		return nil, fmt.Errorf("chain: pack %s: %w", method, err)
	}
	res, err := c.ec.CallContract(ctx, ethereum.CallMsg{To: &c.addr, Data: data}, block)
	if err != nil {
		if decoded, ok := revertFromRPC(err); ok {
			return nil, fmt.Errorf("chain: %s: %w", method, decoded)
		}
		return nil, fmt.Errorf("chain: %s call: %w", method, redactRPCError(err))
	}
	vals, err := c.abi.Unpack(method, res)
	if err != nil {
		return nil, fmt.Errorf("chain: unpack %s: %w", method, err)
	}
	return vals, nil
}

// transact simulates method from the signer's address, sends it only if the
// simulation passes, and waits for the receipt. The returned hash is zero iff
// nothing was sent. On ErrReceiptTimeout or *ErrSendAmbiguous the hash is set
// and the write should be treated as pending.
//
// The simulation runs against `latest` while the nonce comes from `pending`,
// so a tx of ours (or anyone's) still in the mempool is not reflected in the
// simulation. That window is covered after the fact: a mined revert is
// replayed at its inclusion block and decoded into the same typed errors.
func (c *embassyContract) transact(ctx context.Context, method string, gas uint64, args ...interface{}) (*types.Receipt, common.Hash, error) {
	if c.signer == nil {
		return nil, common.Hash{}, ErrNoSigner
	}
	data, err := c.abi.Pack(method, args...)
	if err != nil {
		return nil, common.Hash{}, fmt.Errorf("chain: pack %s: %w", method, err)
	}
	// No gas cap on the simulation: it checks the contract's rules, not the
	// fallback constant. Monad charges more per storage access than Hardhat, so
	// a cap measured there fails valid calls with "out of gas" before
	// gasLimitFor gets to estimate (proposeLink: 99_399 vs 106_878 on testnet).
	msg := ethereum.CallMsg{From: c.signer.from, To: &c.addr, Data: data}
	if _, err := c.ec.CallContract(ctx, msg, nil); err != nil {
		if decoded, ok := revertFromRPC(err); ok {
			return nil, common.Hash{}, fmt.Errorf("chain: %s simulation: %w", method, decoded)
		}
		return nil, common.Hash{}, fmt.Errorf("chain: %s simulation: %w", method, redactRPCError(err))
	}
	gas = c.gasLimitFor(ctx, msg, gas)
	msg.Gas = gas

	signed, err := c.sendWithRetry(ctx, gas, data)
	if err != nil {
		var amb *ErrSendAmbiguous
		if errors.As(err, &amb) {
			return nil, amb.TxHash, err
		}
		return nil, common.Hash{}, err
	}
	txHash := signed.Hash()
	receipt, err := waitForReceipt(ctx, c.ec, txHash, embassyReceiptTimeout, embassyPollInterval)
	if err != nil {
		return nil, txHash, err
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return receipt, txHash, nil
	}
	if receipt.GasUsed >= gas {
		return receipt, txHash, fmt.Errorf("chain: %s: %w: %w", method, ErrTxReverted, ErrOutOfGas)
	}
	// Best effort: replay at the inclusion block (post-block state) to name
	// the reason, e.g. JobNotOpen when a cancel landed first.
	if _, replayErr := c.ec.CallContract(ctx, msg, receipt.BlockNumber); replayErr != nil {
		if decoded, ok := revertFromRPC(replayErr); ok {
			return receipt, txHash, fmt.Errorf("chain: %s: %w: %w", method, ErrTxReverted, decoded)
		}
	}
	return receipt, txHash, fmt.Errorf("chain: %s: %w", method, ErrTxReverted)
}

// write is transact for callers that only need the tx hash ("" if not sent).
func (c *embassyContract) write(ctx context.Context, method string, gas uint64, args ...interface{}) (string, error) {
	_, txHash, err := c.transact(ctx, method, gas, args...)
	if txHash == (common.Hash{}) {
		return "", err
	}
	return txHash.Hex(), err
}

func mustParseABI(s string) abi.ABI {
	parsed, err := abi.JSON(strings.NewReader(s))
	if err != nil {
		panic("chain: invalid embedded abi: " + err.Error())
	}
	return parsed
}
