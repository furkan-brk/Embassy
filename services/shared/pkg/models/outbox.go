// Events written with a business row and delivered later.

package models

import "time"

// Outbox event states. An event starts pending, and the relay moves it to
// delivered once its handler succeeds, or to dead once it fails permanently
// or runs out of attempts. A dead event stays in the table until an operator
// requeues it; nothing is ever dropped silently.
const (
	OutboxStatePending   = "pending"
	OutboxStateDelivered = "delivered"
	OutboxStateDead      = "dead"
)

// TopicAgentCreated is emitted by agent-service CreateAgent in the same
// transaction as the agents insert. The relay turns it into the
// AgentCreationWorkflow run agent-create-<id> (aipipeline sigilwf).
const TopicAgentCreated = "agent.created"

// AgentCreatedPayload is the body of an agent.created event. The emitter
// (agent-service) and the consumer (sigilwf) share this type so the JSON
// contract cannot drift between the two.
type AgentCreatedPayload struct {
	AgentID uint `json:"agent_id"`
	// AnalysisFellBack is set when create-time analysis used the random
	// fallback classification, so the workflow re-runs it.
	AnalysisFellBack bool `json:"analysis_fell_back"`
	// SkipSigil leaves out the paid Sigil image (SIGIL_AUTO_GENERATE=false).
	SkipSigil bool `json:"skip_sigil,omitempty"`
}

// OutboxEvent is a unit of follow-up work recorded in the same transaction as
// the business row that caused it (shared/pkg/outbox). Committing the
// transaction commits both; rolling it back drops both, so a saved record can
// never be left without its job, and a job can never point at a record that
// was not saved.
type OutboxEvent struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`
	// Topic routes the event to a relay handler (e.g. "agent.created").
	Topic string `gorm:"size:64;not null;index:idx_outbox_due,priority:2" json:"topic"`
	// AggregateID names the record the event is about (e.g. an agent ID).
	AggregateID string `gorm:"size:128;not null;index" json:"aggregate_id"`
	// Payload is the JSON the handler receives.
	Payload string `gorm:"type:text" json:"payload"`

	State string `gorm:"size:16;not null;default:'pending';index:idx_outbox_due,priority:1" json:"state"`
	// Attempts counts claims, not failures: it is bumped when a relay takes
	// the event, so a handler that crashes the process still uses up attempts
	// instead of looping forever.
	Attempts int `gorm:"not null;default:0" json:"attempts"`
	// NextAttemptAt is when the event is next due. A claimed event has it
	// pushed out by the claim lease, which is what keeps a second relay from
	// picking the same event up mid-delivery. Always written in UTC so sqlite's
	// text comparison orders it correctly.
	NextAttemptAt time.Time  `gorm:"not null;index:idx_outbox_due,priority:3" json:"next_attempt_at"`
	LastError     string     `gorm:"type:text" json:"last_error,omitempty"`
	DeliveredAt   *time.Time `json:"delivered_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
