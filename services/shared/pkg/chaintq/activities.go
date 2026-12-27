// Credit and case agreement writes run by the chain worker.

package chaintq

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/temporal"
	"gorm.io/gorm"
)

// CreditsWriter is the slice of *chain.CreditsClient the spend activity needs.
type CreditsWriter interface {
	SpendCredits(ctx context.Context, wallet string, amount int64, reason string) (string, error)
}

// AgreementWriter is the slice of *chain.CaseBridgeClient the attest activity needs.
type AgreementWriter interface {
	RegisterAgreement(ctx context.Context, bridgeID uint, hash [32]byte, partyA, partyB common.Address) (string, error)
}

// Activities is registered ONLY on the worker that owns the wallet key (the
// `chain` role of aipipelineworker). A nil writer means that contract was not
// configured there.
type Activities struct {
	Credits    CreditsWriter
	CaseBridge AgreementWriter
	// Chain and DB serve the reconciliation activities (CheckTx reads receipts,
	// ApplyReconcile repairs rows). Nil = reconciliation not configured here.
	Chain TxChecker
	DB    *gorm.DB
	// EmbassyJobs / EmbassyRegistry back the E9 #17 job writes and the reads
	// the jobs worker needs (the chain clients require the wallet key, so
	// even reads run here). BlobSigner signs ONLY BlobFetch digests it builds
	// itself (BlobDomain) — never a caller-supplied digest. Nil = not configured.
	EmbassyJobs     EmbassyJobsWriter
	EmbassyRegistry EmbassyRegistryReader
	BlobSigner      embassyblob.Signer
	BlobDomain      embassyblob.Domain
	// EmbassyLinks backs the E9 #18 link writes (links.go). Nil = not configured.
	EmbassyLinks LinkWriter
	// Registry backs this node's own EmbassyRegistry writes (E9 #20,
	// registry_writes.go). Nil = registry not configured.
	Registry RegistryWriter
	// Agreements backs the EmbassyAgreements writes (F-CHN-09, agreement_writes.go).
	// Nil = agreements contract not configured.
	Agreements AgreementsWriter
}

// SpendCredits sends one spendCredits tx. Not retried by Temporal (see the
// package doc); the verdict is mapped into either a TxResult or a typed,
// non-retryable ApplicationError.
func (a *Activities) SpendCredits(ctx context.Context, in SpendInput) (TxResult, error) {
	if a.Credits == nil {
		return TxResult{}, notConfigured("credits contract")
	}
	hash, err := a.Credits.SpendCredits(ctx, in.Wallet, in.Amount, in.Reason)
	return mapOutcome(hash, err)
}

// RegisterAgreement sends one registerAgreement tx (case-run attestation).
func (a *Activities) RegisterAgreement(ctx context.Context, in AttestInput) (TxResult, error) {
	if a.CaseBridge == nil {
		return TxResult{}, notConfigured("casebridge contract")
	}
	raw, err := hex.DecodeString(strings.TrimPrefix(in.HashHex, "0x"))
	if err != nil || len(raw) != 32 {
		return TxResult{}, temporal.NewNonRetryableApplicationError("attest: hash must be 32 bytes of hex", ErrTypeTxFailed, err)
	}
	if !common.IsHexAddress(in.PartyA) || !common.IsHexAddress(in.PartyB) {
		return TxResult{}, temporal.NewNonRetryableApplicationError("attest: invalid party address", ErrTypeTxFailed, nil)
	}
	var h [32]byte
	copy(h[:], raw)
	hash, err := a.CaseBridge.RegisterAgreement(ctx, in.ID, h, common.HexToAddress(in.PartyA), common.HexToAddress(in.PartyB))
	return mapOutcome(hash, err)
}

func notConfigured(what string) error {
	return temporal.NewNonRetryableApplicationError("chain worker has no "+what+" client", ErrTypeNotConfigured, nil)
}

// mapOutcome turns a chain client's (hash, err) into the activity result.
//
//	nil                    → {hash}
//	ErrReceiptTimeout      → {hash, Pending}   (sent; receipt not seen in time)
//	*ErrSendAmbiguous      → error, message carries the tx hash (outcome unknown)
//	anything else          → error (reverted / definitive rejection / ctx)
func mapOutcome(hash string, err error) (TxResult, error) {
	if err == nil {
		return TxResult{TxHash: hash}, nil
	}
	if errors.Is(err, chain.ErrReceiptTimeout) && hash != "" {
		return TxResult{TxHash: hash, Pending: true}, nil
	}
	var amb *chain.ErrSendAmbiguous
	if errors.As(err, &amb) {
		// The hash rides in Details so the caller can reconcile it.
		return TxResult{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("send outcome unknown, tx %s may still mine: %v", amb.TxHash.Hex(), amb.Err), ErrTypeSendAmbiguous, nil, amb.TxHash.Hex())
	}
	return TxResult{}, temporal.NewNonRetryableApplicationError(err.Error(), ErrTypeTxFailed, nil)
}
