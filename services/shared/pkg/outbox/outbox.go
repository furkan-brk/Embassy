// Package outbox closes the gap between saving a record and starting the work
// that record needs.
//
// Without it a service writes the row, commits, and then starts the job in a
// separate step; a crash between the two leaves a saved record whose job never
// runs. With it the service calls Emit inside the same transaction as the
// business write, so the "job to do" note commits or rolls back together with
// the record. A Relay then walks the pending notes and hands each to the
// handler registered for its topic, retrying with backoff until it succeeds.
//
// Delivery is at-least-once: a relay that dies after its handler succeeded
// but before it recorded that will hand the event out again once the claim
// lease runs out. Handlers must therefore be idempotent. StartWorkflow is the
// handler for the common case, and it is: a fixed workflow ID plus a reuse
// policy that refuses a second run turn a repeated start into a no-op.
//
// The pattern follows the embassy report pump
// (mcpbase-service/embassy/deliver.go): mark before the call, back off with
// jitter, give up into a "dead" state an operator can see and requeue.
package outbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Column limits from models.OutboxEvent; Emit checks them up front so an
// oversized value fails the caller's transaction with a clear message instead
// of a driver error (postgres) or a silently stored value (sqlite).
const (
	maxTopicLen       = 64
	maxAggregateIDLen = 128
)

// ErrNotFound is returned by Requeue when no undelivered event has the ID.
var ErrNotFound = errors.New("outbox: event not found")

// Event is what a handler receives for one claimed outbox row.
type Event struct {
	ID          uint
	Topic       string
	AggregateID string
	Payload     json.RawMessage
	// Attempt is 1 on the first delivery and counts up across retries.
	Attempt int
	// CreatedAt is when Emit recorded the event.
	CreatedAt time.Time
}

// Decode unmarshals the event payload into v.
func (e Event) Decode(v any) error {
	if err := json.Unmarshal(e.Payload, v); err != nil {
		return fmt.Errorf("outbox: decode %s event %d: %w", e.Topic, e.ID, err)
	}
	return nil
}

// Emit records an event for topic about aggregateID, with payload encoded as
// JSON. Pass the transaction that writes the business record: the event is
// only visible to a relay once that transaction commits, and it disappears
// with it on rollback. Calling Emit on a plain *gorm.DB works but gives up the
// atomicity this package exists for.
//
// After the transaction commits, a caller in the same process as the relay
// can call Relay.Notify to have the event picked up without waiting for the
// next poll.
func Emit(tx *gorm.DB, topic, aggregateID string, payload any) error {
	if tx == nil {
		return errors.New("outbox: emit needs a transaction")
	}
	if topic == "" || len(topic) > maxTopicLen {
		return fmt.Errorf("outbox: topic must be 1-%d bytes, got %d", maxTopicLen, len(topic))
	}
	if aggregateID == "" || len(aggregateID) > maxAggregateIDLen {
		return fmt.Errorf("outbox: aggregate ID must be 1-%d bytes, got %d", maxAggregateIDLen, len(aggregateID))
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("outbox: encode %s payload: %w", topic, err)
	}

	ev := models.OutboxEvent{
		Topic:         topic,
		AggregateID:   aggregateID,
		Payload:       string(body),
		State:         models.OutboxStatePending,
		NextAttemptAt: time.Now().UTC(),
	}
	if err := tx.Create(&ev).Error; err != nil {
		return fmt.Errorf("outbox: record %s event: %w", topic, err)
	}
	return nil
}

// Requeue puts an undelivered event back in line with a fresh attempt budget.
// It is the operator's way out of the dead state once whatever made the
// handler fail (Temporal down for hours, a bad deploy) has been fixed. A
// delivered event is never requeued; that returns ErrNotFound.
func Requeue(db *gorm.DB, id uint) error {
	res := db.Model(&models.OutboxEvent{}).
		Where("id = ? AND state <> ?", id, models.OutboxStateDelivered).
		Updates(map[string]any{
			"state":           models.OutboxStatePending,
			"attempts":        0,
			"next_attempt_at": time.Now().UTC(),
			"last_error":      "",
		})
	if res.Error != nil {
		return fmt.Errorf("outbox: requeue event %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// permanentError marks a handler failure that retrying cannot fix.
type permanentError struct{ err error }

func (p *permanentError) Error() string { return p.err.Error() }
func (p *permanentError) Unwrap() error { return p.err }

// Permanent wraps err so the relay marks the event dead at once instead of
// retrying it: a payload that does not decode, a reference to a record that
// no longer exists. A nil err stays nil.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &permanentError{err: err}
}

func isPermanent(err error) bool {
	var p *permanentError
	return errors.As(err, &p)
}
