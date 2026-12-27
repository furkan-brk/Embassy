// Deletes old received envelopes.

package embassyfed

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// Inbound TTL (F-STO-10, FR-F6, UC-23): a received envelope is the report in
// a form this node can always open again with its vault key, so it is kept
// on disk only for the retention window (EMBASSY_BLOB_TTL, 7 days). After
// that the file is deleted, blob_path is cleared and BLOB_EXPIRED is
// audited. The row itself stays: hashes, outcome and receipt/dispute tx are
// the evidence, and they hold no report content.

// DefaultInboundTTL is EMBASSY_BLOB_TTL's default.
const DefaultInboundTTL = 7 * 24 * time.Hour

// EvBlobExpired is audited once per deleted envelope (plan §16.2).
const EvBlobExpired = "BLOB_EXPIRED"

// inboxSweepBatch bounds one pass; the next tick takes the rest.
const inboxSweepBatch = 500

// SweepInbox deletes received envelopes older than ttl (0 = default) and
// returns how many it removed. A file that is already gone still clears its
// row; any other delete error leaves the row for the next pass.
func (s *Service) SweepInbox(ctx context.Context, now time.Time, ttl time.Duration) (int, error) {
	s.inboxMu.Lock()
	defer s.inboxMu.Unlock()
	if ttl <= 0 {
		ttl = DefaultInboundTTL
	}
	cutoff := now.UTC().Add(-ttl).UnixMilli()
	var due []InboundReport
	if err := s.cfg.DB.WithContext(ctx).Where("blob_path <> '' AND received_at < ?", cutoff).
		Order("received_at").Limit(inboxSweepBatch).Find(&due).Error; err != nil {
		return 0, err
	}
	removed := 0
	var errs []error
	for _, r := range due {
		if err := os.Remove(r.BlobPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, fmt.Errorf("embassyfed: expire inbound %s: %w", r.ReportID, err))
			continue
		}
		res := s.cfg.DB.WithContext(ctx).Model(&InboundReport{}).
			Where("report_id = ? AND blob_path = ?", r.ReportID, r.BlobPath).Update("blob_path", "")
		if res.Error != nil {
			errs = append(errs, res.Error)
			continue
		}
		if res.RowsAffected == 0 {
			continue // another sweeper got it
		}
		removed++
		s.audit(ctx, EvBlobExpired, "system", map[string]string{
			"report_id": r.ReportID, "agreement_id": r.AgreementID, "kind": "inbound",
			"received_at": fmt.Sprint(r.ReceivedAt), "ttl": ttl.String()})
	}
	return removed, errors.Join(errs...)
}
