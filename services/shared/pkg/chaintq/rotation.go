// Sends a key rotation, or resends one that was interrupted.

package chaintq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/core/types"
)

// RotationWriter sends a key rotation, or resends a signed one.
type RotationWriter interface {
	JournalRotation(context.Context, [32]byte, bool, func(*types.Transaction) error) error
	ReplayRotation(context.Context, *types.Transaction) error
}

const rotationKind = "registry:rotateKey"

type rotationInput struct {
	Public    [32]byte
	Emergency bool
	Signed    []byte
}

// SubmitRotation queues a key rotation and returns the task id.
func (p *AnchorPort) SubmitRotation(ctx context.Context, version uint32, pub [32]byte, emergency bool) (string, error) {
	if version == 0 || pub == [32]byte{} || p.cfg.Rotation == nil {
		return "", errors.New("invalid registry rotation")
	}
	return p.enqueue(ctx, rotationKind, fmt.Sprintf("%d-%x", version, pub), rotationInput{Public: pub, Emergency: emergency})
}
func (p *AnchorPort) sendRotation(ctx context.Context, t embassyports.ChainTask, raw []byte) bool {
	if p.cfg.Rotation == nil {
		return false
	}
	client, err := p.cfg.Rotation()
	if err != nil {
		return false
	}
	var in rotationInput
	if json.Unmarshal(raw, &in) != nil || in.Public == [32]byte{} {
		return false
	}
	saved := false
	_ = client.JournalRotation(ctx, in.Public, in.Emergency, func(tx *types.Transaction) error {
		if saved {
			return errors.New("rotation already journaled")
		}
		var err error
		in.Signed, err = tx.MarshalBinary()
		if err != nil {
			return err
		}
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		hash := tx.Hash().Hex()
		_, err = p.store.Transition(ctx, t.TaskID, t.Version, embassydb.ChainTaskUpdate{Status: "sent", TxHash: &hash, Payload: data})
		saved = err == nil
		return err
	})
	return saved
}

// Recover a crash between durable signing and broadcast using the original
// signed transaction only. Receipt finality is handled by RecoverPending.
func (p *AnchorPort) replayRotation(ctx context.Context, t embassyports.ChainTask, data []byte) {
	var in rotationInput
	var tx types.Transaction
	if p.cfg.Rotation == nil || json.Unmarshal(data, &in) != nil || tx.UnmarshalBinary(in.Signed) != nil || tx.Hash().Hex() != t.TxHash {
		return
	}
	if client, err := p.cfg.Rotation(); err == nil {
		_ = client.ReplayRotation(ctx, &tx)
	}
}
