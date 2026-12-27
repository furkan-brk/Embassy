// Messages waiting to reach a partner, and a retry for them.

package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
)

// PeerDelivery exposes only routing and scheduling metadata, the message kind
// and the agreement it is about. The rest of the payload contains agreement
// terms and endpoints, and transport errors may contain URLs.
type PeerDelivery struct {
	ID            uint
	AggregateID   string
	State         string
	Attempts      int
	NextAttemptAt time.Time
	CreatedAt     time.Time
	DeliveredAt   *time.Time
	Kind          string
	AgreementID   string // 0x-prefixed; empty for messages without one
}

// PeerDeliveries lists the messages still on their way to partners.
func (s *Service) PeerDeliveries(ctx context.Context) ([]PeerDelivery, error) {
	var events []models.OutboxEvent
	err := s.cfg.DB.WithContext(ctx).
		Select("id, aggregate_id, payload, state, attempts, next_attempt_at, created_at, delivered_at").
		Where("topic = ?", TopicPeerSend).Order("id DESC").Find(&events).Error
	if err != nil {
		return nil, err
	}
	rows := make([]PeerDelivery, 0, len(events))
	for _, ev := range events {
		kind, agreement := peerSubject(ev.Payload)
		rows = append(rows, PeerDelivery{ID: ev.ID, AggregateID: ev.AggregateID, State: ev.State, Attempts: ev.Attempts,
			NextAttemptAt: ev.NextAttemptAt, CreatedAt: ev.CreatedAt, DeliveredAt: ev.DeliveredAt,
			Kind: kind, AgreementID: agreement})
	}
	return rows, nil
}

// peerSubject reads what a queued message is about; an unreadable payload has
// no subject.
func peerSubject(payload string) (kind, agreement string) {
	var p sendPayload
	if json.Unmarshal([]byte(payload), &p) != nil {
		return "", ""
	}
	var body struct {
		AgreementID string `json:"agreement_id"`
		Terms       struct {
			AgreementID string `json:"agreementId"`
		} `json:"terms"`
	}
	// A body of another shape still has a kind.
	_ = json.Unmarshal(p.Envelope.Body, &body)
	agreement = body.AgreementID
	if agreement == "" {
		agreement = body.Terms.AgreementID
	}
	// Anything but a 32-byte id stays private with the rest of the body.
	if _, err := h32(agreement); err != nil {
		agreement = ""
	}
	return p.Envelope.Kind, agreement
}

// RetryPeerDelivery sends a failed message again.
func (s *Service) RetryPeerDelivery(ctx context.Context, id uint) error {
	// Keep both constraints on the UPDATE. A concurrent retry must not
	// reset an active relay lease or requeue a different service's event.
	dead := s.cfg.DB.WithContext(ctx).Where("topic = ? AND state = ?", TopicPeerSend, models.OutboxStateDead)
	err := outbox.Requeue(dead, id)
	if errors.Is(err, outbox.ErrNotFound) {
		var count int64
		if err := s.cfg.DB.WithContext(ctx).Model(&models.OutboxEvent{}).
			Where("id = ? AND topic = ?", id, TopicPeerSend).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return embassyports.ErrNotFound
		}
		return embassyports.ErrInvalidState
	}
	if err == nil {
		s.notify()
	}
	return err
}
