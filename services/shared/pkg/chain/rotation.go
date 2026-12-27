// Keeps the signed key-rotation transaction so a retry sends the same
// bytes.

package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/core/types"
)

type rotationJournal struct{}

// JournalRotation records the exact signed bytes under the shared nonce lock
// before the first broadcast. A retry must never sign a second nonce.
func (c *EmbassyRegistryClient) JournalRotation(ctx context.Context, pub [32]byte, emergency bool, persist func(*types.Transaction) error) error {
	_, err := c.RotateKey(context.WithValue(ctx, rotationJournal{}, persist), pub, emergency)
	return err
}

// ReplayRotation sends a key rotation that was signed earlier, unchanged.
func (c *EmbassyRegistryClient) ReplayRotation(ctx context.Context, tx *types.Transaction) error {
	signer := types.LatestSignerForChainID(c.signer.chainID)
	sender, err := types.Sender(signer, tx)
	if err != nil || sender != c.From() || tx.To() == nil || *tx.To() != c.addr {
		return errors.New("rotation signer or registry mismatch")
	}
	if _, err := c.ec.TransactionReceipt(ctx, tx.Hash()); err == nil {
		return nil
	}
	if _, _, err := c.ec.TransactionByHash(ctx, tx.Hash()); err == nil {
		return nil
	}
	return c.ec.SendTransaction(ctx, tx)
}
