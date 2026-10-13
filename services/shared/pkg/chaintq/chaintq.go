// Package chaintq moves every on-chain WRITE that used to be signed inside
// request-serving processes onto one Temporal task queue (chain-tq) whose single
// worker owns the node wallet's private key (E9 #8).
//
// Why: shared/pkg/chain serialises nonces per (chainID, key) only inside one
// process. With the same key held by the aipipeline worker, mcpbridge and
// mcpbase, they raced each other, and the key sat in every container. Here the
// callers hold no key; they start a tiny workflow and wait for its result, and
// the chain worker (concurrency 1, one replica) is the only signer.
//
// Shape, following the repo's bridge pattern: services depend on small
// interfaces (mcpbridge.SpendGate, mcpbase.OnchainAttester); Client below
// satisfies them by starting a workflow, so service code stays Temporal-free.
//
// Money writes are NEVER retried by Temporal (MaximumAttempts 1): a repeated
// spendCredits would charge twice. A write that did not reach a verdict is
// reported as an error that carries the tx hash for reconciliation.
package chaintq

import (
	"time"

	"github.com/agenttale/shared/pkg/temporalclient"
)

// Workflow / activity timeouts. ScheduleToStart is deliberately short: if the
// chain worker is down the request fails fast, and — more importantly — a stale
// spend is DROPPED rather than executed minutes later, after the caller already
// recorded "spend-failed" for the tool call.
const (
	scheduleToStartTimeout = 20 * time.Second
	startToCloseTimeout    = 60 * time.Second

	// DefaultWait is how long a caller waits for the workflow's answer. It
	// covers ScheduleToStart plus a normal receipt wait (the chain client waits
	// up to 30s for a receipt).
	DefaultWait = 40 * time.Second
)

// Error types carried on temporal.ApplicationError so callers can tell them apart.
const (
	ErrTypeTxFailed      = "ChainTxFailed"      // reverted / definitive RPC rejection
	ErrTypeSendAmbiguous = "ChainSendAmbiguous" // tx may or may not mine; message carries the hash
	ErrTypeNotConfigured = "ChainNotConfigured" // chain worker started without the needed client
)

// SpendInput is one credits charge.
type SpendInput struct {
	Wallet     string
	Amount     int64
	Reason     string
	ChainQueue string // activity queue; empty = chain-tq
}

// AttestInput anchors a hash through CaseBridgeConsensus.registerAgreement.
// Hex strings, not [32]byte / common.Address, so history payloads stay readable.
type AttestInput struct {
	ID         uint
	HashHex    string // 32 bytes, hex, no 0x
	PartyA     string
	PartyB     string
	ChainQueue string
}

// TxResult is what a write activity returns.
type TxResult struct {
	TxHash string
	// Pending: the tx was sent but its receipt was not seen in time. It may
	// still mine. The caller decides what that means (spend: success; attest:
	// error — matching what each did before the move).
	Pending bool
}

func chainQueueOrDefault(q string) string {
	if q == "" {
		return temporalclient.QueueChain
	}
	return q
}
