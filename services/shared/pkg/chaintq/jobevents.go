// Stores job events so a restarted workflow can catch up.

package chaintq

import (
	"context"
	"fmt"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RecordJobEvents returns a Dispatcher.Record that writes each event into the
// node's job-event index (models.EmbassyJobEvent). Idempotent on
// (tx_hash, log_index): a replayed log is a no-op.
//
// Why the index exists (E9 #17): signals to a workflow that is not running yet
// are dropped (Dispatcher.signal). The outbound workflow only learns its
// on-chain job id once createJob's receipt is in, so an event that finalizes
// in that gap — or while the jobs worker is down — would otherwise be lost.
// Every job workflow first catches up from this table, then listens.
func RecordJobEvents(db *gorm.DB) func(ctx context.Context, e JobEvent) error {
	return func(ctx context.Context, e JobEvent) error {
		row := JobEventRow(e)
		err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
		if err != nil {
			return fmt.Errorf("embassy job event index: %w", err)
		}
		return nil
	}
}

// JobEventRow converts a signal payload into its index row.
func JobEventRow(e JobEvent) models.EmbassyJobEvent {
	return models.EmbassyJobEvent{
		Kind: e.Kind, JobID: e.JobID, From: e.From, To: e.To,
		LinkVersion: e.LinkVersion, ToKeyVersion: e.ToKeyVersion,
		PayloadHash: e.PayloadHash, PayloadBlob: e.PayloadBlobID, PayloadSize: e.PayloadSize,
		ReasonCode: e.ReasonCode, ResultHash: e.ResultHash, ResultBlob: e.ResultBlobID,
		ResultSize: e.ResultSize, OK: e.OK, TxHash: e.TxHash, LogIndex: e.LogIndex, Block: e.Block,
	}
}

// JobEventFromRow is the inverse of JobEventRow.
func JobEventFromRow(r models.EmbassyJobEvent) JobEvent {
	return JobEvent{
		Kind: r.Kind, JobID: r.JobID, From: r.From, To: r.To,
		LinkVersion: r.LinkVersion, ToKeyVersion: r.ToKeyVersion,
		PayloadHash: r.PayloadHash, PayloadBlobID: r.PayloadBlob, PayloadSize: r.PayloadSize,
		ReasonCode: r.ReasonCode, ResultHash: r.ResultHash, ResultBlobID: r.ResultBlob,
		ResultSize: r.ResultSize, OK: r.OK, TxHash: r.TxHash, LogIndex: r.LogIndex, Block: r.Block,
	}
}
