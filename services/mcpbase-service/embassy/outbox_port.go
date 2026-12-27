// Shows the report outbox behind embassyports.IOutboxService.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

// OutboxPort adapts the report outbox (approved reports the Deliverer pumps)
// to embassyports.IOutboxService (F-FND-02, F-DLV-06). The report UID is the
// envelope id and the idempotency key (the platform dedupes on it).
type OutboxPort struct{ Store Store }

var _ embassyports.IOutboxService = OutboxPort{}

const AuditOutboxRetried = "OUTBOX_RETRIED"

// envelopeStatus maps a report state to the outbox vocabulary; ok=false
// means the report is not in the outbox (pending approval, rejected).
func envelopeStatus(s ReportState) (string, bool) {
	switch s {
	case StateReportApproved:
		return "pending", true
	case StateReportDelivering:
		return "inflight", true
	case StateReportDelivered:
		return "acked", true
	case StateReportDead:
		return "dead", true
	}
	return "", false
}

func toEnvelope(r Report, status string) embassyports.Envelope {
	env := embassyports.Envelope{EnvelopeID: r.UID, ReportID: r.UID, IdempotencyKey: r.UID,
		Attempts: r.Attempts, LastError: r.LastError, Status: status}
	if !r.NextAttemptAt.IsZero() {
		env.NextAttemptAt = r.NextAttemptAt.UnixMilli()
	}
	return env
}

// ListReports returns the report metadata used by both delivery list views.
func (p OutboxPort) ListReports(status string) ([]Report, error) {
	return p.Store.ListReports(func(r Report) bool {
		st, ok := envelopeStatus(r.State)
		return ok && (status == "" || status == st)
	})
}

// ListEnvelopes returns outbox entries, oldest run first, filtered by status
// (SDD Table 27). Cursor is the last envelope id of the previous page; Next
// is set when the page is full.
func (p OutboxPort) ListEnvelopes(_ context.Context, f embassyports.EnvelopeFilter) (embassyports.Page[embassyports.EnvelopeStatus], error) {
	reports, err := p.ListReports(f.Status)
	if err != nil {
		return embassyports.Page[embassyports.EnvelopeStatus]{}, err
	}
	out := make([]embassyports.Envelope, 0, len(reports))
	skipping := f.Cursor != ""
	for _, r := range reports {
		if skipping {
			skipping = r.UID != f.Cursor
			continue
		}
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
		st, _ := envelopeStatus(r.State)
		out = append(out, toEnvelope(r, st))
	}
	page := embassyports.Page[embassyports.EnvelopeStatus]{Items: out}
	if n := len(out); f.Limit > 0 && n == f.Limit {
		page.Next = out[n-1].EnvelopeID
	}
	return page, nil
}

// RetryEnvelope puts a dead envelope back in the queue with a fresh attempt
// budget. Only dead envelopes can be retried (ErrInvalidState otherwise).
func (p OutboxPort) RetryEnvelope(_ context.Context, id string) error {
	err := p.Store.UpdateReport(id, func(r *Report) error {
		if r.State != StateReportDead {
			return fmt.Errorf("%w: envelope %s is %s, not dead", embassyports.ErrInvalidState, id, r.State)
		}
		r.State = StateReportApproved
		r.Attempts = 0
		r.NextAttemptAt = time.Time{} // due on the next sweep
		r.LastError = ""
		return nil
	})
	if errors.Is(err, ErrReportNotFound) {
		return embassyports.ErrNotFound
	}
	return err
}
