// Sends approved reports, with retries and a give-up time.

package embassy

import (
	"context"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/nodeupgrade"
	"log"
	"math/rand/v2"
	"time"
)

// Delivery tuning. The outbox is the report record itself, so these constants
// describe how long a single report may keep trying before an operator has to
// look at it: twelve attempts spans roughly two and a half hours of backoff.
const (
	DefaultDeliverInterval = 15 * time.Second
	MaxDeliveryAttempts    = 12
	baseBackoff            = 30 * time.Second
	maxBackoff             = 30 * time.Minute
	backoffJitterFraction  = 0.2
)

// ReportSubmitter is the slice of the platform client the pump needs. Keeping
// it to one method lets the pump be tested without HTTP and keeps this file
// independent of the concrete client's construction.
type ReportSubmitter interface {
	// SubmitReport posts r to the platform. deduped reports that the platform
	// already held this report_uid, which counts as a successful delivery.
	SubmitReport(ctx context.Context, r Report) (deduped bool, err error)
}

// httpStatuser lets a submitter other than *PlatformClient hand the pump a
// platform status code.
type httpStatuser interface{ HTTPStatus() int }

// statusOf extracts a platform status code from err, if it carries one. An
// error without a status is a transport failure and gets retried.
func statusOf(err error) (int, bool) {
	var se *SubmitError
	if errors.As(err, &se) {
		return se.StatusCode, true
	}
	var s httpStatuser
	if errors.As(err, &s) {
		return s.HTTPStatus(), true
	}
	return 0, false
}

// Deliverer is the outbox pump: it walks approved reports and hands them to the
// platform, marking each record's progress in the store so a crash mid-flight
// resumes rather than loses or double-delivers (the platform dedupes on
// report_uid, which is why a retry after an ambiguous failure is safe).
type Deliverer struct {
	store    Store
	client   ReportSubmitter
	interval time.Duration

	// Hold, when set and returning a reason, pauses delivery (e.g. the
	// audit chain failed verification, F-STO-07): nothing leaves the node
	// until the reason clears. Reports stay approved and are sent later.
	Hold func() string
	// Guard runs before every attempt (F-DLV-05). An error wrapping
	// ErrTamper stops the report for good (tampered + OnTamper); any other
	// error is retried with backoff.
	Guard    func(ctx context.Context, r Report) error
	OnTamper func(ctx context.Context, uid string, cause error)
	// OnState runs after a persisted transition, outside the store lock.
	OnState func(context.Context, string, ReportState)
}

// NewDeliverer wires the pump. A non-positive interval falls back to
// DefaultDeliverInterval.
func NewDeliverer(store Store, client ReportSubmitter, interval time.Duration) *Deliverer {
	if interval <= 0 {
		interval = DefaultDeliverInterval
	}
	return &Deliverer{store: store, client: client, interval: interval}
}

// Run pumps on a ticker until ctx is cancelled. Pump errors are logged and the
// loop continues: a failing store or platform must not silence the embassy.
func (d *Deliverer) Run(ctx context.Context) {
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := d.pumpOnce(ctx); err != nil {
				log.Printf("embassy: outbox pump: %v", err)
			}
		}
	}
}

// PumpOnce runs one delivery sweep now (tests, manual retry).
func (d *Deliverer) PumpOnce(ctx context.Context) error { return d.pumpOnce(ctx) }

// pumpOnce runs a single delivery sweep. It returns an error only when the
// sweep itself could not proceed; per-report failures are recorded on the
// report and do not abort the sweep.
func (d *Deliverer) pumpOnce(ctx context.Context) error {
	if d.Hold != nil {
		if reason := d.Hold(); reason != "" {
			log.Printf("embassy: delivery on hold: %s", reason)
			return nil
		}
	}
	now := time.Now()
	due, err := d.store.ListReports(func(r Report) bool {
		if r.NextAttemptAt.After(now) {
			return false
		}
		switch r.State {
		case StateReportApproved:
			return true
		case StateReportDelivering:
			// Left behind by a crash mid-attempt; pick it back up.
			return r.Attempts < MaxDeliveryAttempts
		default:
			return false
		}
	})
	if err != nil {
		return fmt.Errorf("embassy: list deliverable reports: %w", err)
	}

	for _, r := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := d.deliver(ctx, r); err != nil {
			log.Printf("embassy: deliver report %s: %v", r.UID, err)
		}
	}
	return nil
}

// deliver attempts one report and records the outcome.
func (d *Deliverer) deliver(ctx context.Context, r Report) error {
	state := nodeupgrade.FromEnv()
	release, err := state.Enter()
	if err != nil {
		return err
	}
	defer release()
	key := "embassy/report/" + r.UID
	if receipt, found, err := state.Receipt(key); err != nil {
		return err
	} else if found {
		return d.markDeliveredAt(ctx, r.UID, receipt.At)
	}

	if d.Guard != nil {
		// The check reads the file itself, not the listing's cached copy.
		fresh, ok, lerr := d.store.LoadReport(r.UID)
		if lerr != nil {
			return lerr
		}
		if !ok {
			return nil
		}
		r = fresh
		if err := d.Guard(ctx, r); err != nil {
			if errors.Is(err, ErrTamper) {
				if uerr := d.updateExisting(ctx, r.UID, func(cur *Report) error {
					cur.State, cur.LastError = StateReportTampered, err.Error()
					return nil
				}); uerr != nil {
					return uerr
				}
				if d.OnTamper != nil {
					d.OnTamper(ctx, r.UID, err)
				}
				return err
			}
			return d.markRetry(ctx, r.UID, err)
		}
	}
	// Mark before the call, not after: if the process dies mid-request the
	// record reads "delivering" and the next sweep retries it.
	if err := d.store.UpdateReport(r.UID, func(cur *Report) error {
		cur.State = StateReportDelivering
		return nil
	}); err != nil {
		if errors.Is(err, ErrReportNotFound) {
			return nil
		}
		return err
	}

	if d.OnState != nil {
		d.OnState(ctx, r.UID, StateReportDelivering)
	}
	receipt, submitErr := state.Dispatch(key, func() (nodeupgrade.Receipt, error) {
		deduped, err := d.client.SubmitReport(ctx, r)
		status, _ := statusOf(err)
		if deduped || status == 409 {
			err = nil // the receiver already has this report UID
		}
		return nodeupgrade.Receipt{Reference: r.UID, At: time.Now().UTC()}, err
	})
	if submitErr == nil {
		return d.markDeliveredAt(ctx, r.UID, receipt.At)
	}
	if state.Dir != "" {
		return submitErr // retain ambiguous dispatches for reconciliation
	}
	status, hasStatus := statusOf(submitErr)
	if hasStatus && status >= 400 && status < 500 {
		return d.markDead(ctx, r.UID, submitErr)
	}
	return d.markRetry(ctx, r.UID, submitErr)
}

func (d *Deliverer) markDeliveredAt(ctx context.Context, uid string, at time.Time) error {
	return d.updateExisting(ctx, uid, func(cur *Report) error {
		cur.State = StateReportDelivered
		cur.DeliveredAt = &at
		cur.LastError = ""
		return nil
	})
}

func (d *Deliverer) markDead(ctx context.Context, uid string, cause error) error {
	return d.updateExisting(ctx, uid, func(cur *Report) error {
		cur.State = StateReportDead
		cur.LastError = cause.Error()
		return nil
	})
}

func (d *Deliverer) markRetry(ctx context.Context, uid string, cause error) error {
	return d.updateExisting(ctx, uid, func(cur *Report) error {
		cur.Attempts++
		cur.LastError = cause.Error()
		if cur.Attempts >= MaxDeliveryAttempts {
			cur.State = StateReportDead
			return nil
		}
		cur.State = StateReportApproved
		cur.NextAttemptAt = time.Now().Add(backoff(cur.Attempts))
		return nil
	})
}

// updateExisting swallows ErrReportNotFound: an operator deleting a report
// mid-sweep is a legitimate outcome, not a pump failure.
func (d *Deliverer) updateExisting(ctx context.Context, uid string, mutate func(*Report) error) error {
	var state ReportState
	err := d.store.UpdateReport(uid, func(cur *Report) error {
		if err := mutate(cur); err != nil {
			return err
		}
		state = cur.State
		return nil
	})
	if err == nil && d.OnState != nil {
		d.OnState(ctx, uid, state)
	}
	if errors.Is(err, ErrReportNotFound) {
		return nil
	}
	return err
}

// backoffBase is the deterministic delay before attempt n+1: 30s doubling per
// attempt, capped at 30m. Split out from backoff so the schedule can be
// asserted without fighting the jitter.
func backoffBase(attempts int) time.Duration {
	if attempts <= 0 {
		return baseBackoff
	}
	if attempts >= 63 {
		return maxBackoff
	}
	d := baseBackoff << uint(attempts-1)
	if d <= 0 || d > maxBackoff {
		return maxBackoff
	}
	return d
}

// backoff spreads the deterministic schedule by ±20% so a fleet of embassies
// coming back from the same platform outage does not retry in lockstep. The
// result never exceeds maxBackoff.
func backoff(attempts int) time.Duration {
	base := backoffBase(attempts)
	jitter := (rand.Float64()*2 - 1) * backoffJitterFraction
	d := time.Duration(float64(base) * (1 + jitter))
	if d > maxBackoff {
		return maxBackoff
	}
	if d <= 0 {
		return base
	}
	return d
}
