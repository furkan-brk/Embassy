package embassyfed

import (
	"context"
	"errors"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
)

// PeerDelivery exposes only routing and scheduling metadata. The payload
// contains agreement terms and endpoints, and transport errors may contain URLs.
type PeerDelivery struct {
	ID            uint
	AggregateID   string
	State         string
	Attempts      int
	NextAttemptAt time.Time
	CreatedAt     time.Time
	DeliveredAt   *time.Time
}

func (s *Service) PeerDeliveries(ctx context.Context) ([]PeerDelivery, error) {
	var rows []PeerDelivery
	err := s.cfg.DB.WithContext(ctx).Model(&models.OutboxEvent{}).
		Select("id, aggregate_id, state, attempts, next_attempt_at, created_at, delivered_at").
		Where("topic = ?", TopicPeerSend).Order("id DESC").Find(&rows).Error
	return rows, err
}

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
