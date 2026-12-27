// Task and event channel inside a guild.

package guild

import (
	"sync"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

const defaultChannelBufferSize = 64

// Channel manages thread-safe asynchronous task broadcasting and event streaming.
type Channel struct {
	mu sync.RWMutex

	nextSubID        int
	taskSubscribers  map[int]chan *models.Task
	eventSubscribers map[int]chan models.GuildEvent
	eventHistory     []models.GuildEvent
	closed           bool
}

// NewChannel creates an initialized Channel.
func NewChannel() *Channel {
	return &Channel{
		taskSubscribers:  make(map[int]chan *models.Task),
		eventSubscribers: make(map[int]chan models.GuildEvent),
		eventHistory:     make([]models.GuildEvent, 0),
	}
}

// PublishTask broadcasts a task pointer to all active task subscribers.
func (c *Channel) PublishTask(task *models.Task) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed || task == nil {
		return
	}

	for _, ch := range c.taskSubscribers {
		select {
		case ch <- task:
		default:
			// Buffer full or slow subscriber; drop or skip to avoid blocking publisher
		}
	}
}

// SubscribeTasks registers a new subscriber channel for incoming task broadcasts.
// Returns a read-only channel and an unsubscribe cleanup function.
func (c *Channel) SubscribeTasks() (<-chan *models.Task, func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch := make(chan *models.Task, defaultChannelBufferSize)
	if c.closed {
		close(ch)
		return ch, func() {}
	}

	subID := c.nextSubID
	c.nextSubID++
	c.taskSubscribers[subID] = ch

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if subChan, exists := c.taskSubscribers[subID]; exists {
				delete(c.taskSubscribers, subID)
				close(subChan)
			}
		})
	}

	return ch, unsubscribe
}

// EmitEvent appends an audit event to the in-memory log and broadcasts it to event subscribers.
func (c *Channel) EmitEvent(event models.GuildEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.eventHistory = append(c.eventHistory, event)

	for _, ch := range c.eventSubscribers {
		select {
		case ch <- event:
		default:
			// Skip slow subscriber
		}
	}
}

// SubscribeEvents registers a new subscriber channel for emitted guild events.
// Returns a read-only channel and an unsubscribe cleanup function.
func (c *Channel) SubscribeEvents() (<-chan models.GuildEvent, func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch := make(chan models.GuildEvent, defaultChannelBufferSize)
	if c.closed {
		close(ch)
		return ch, func() {}
	}

	subID := c.nextSubID
	c.nextSubID++
	c.eventSubscribers[subID] = ch

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if subChan, exists := c.eventSubscribers[subID]; exists {
				delete(c.eventSubscribers, subID)
				close(subChan)
			}
		})
	}

	return ch, unsubscribe
}

// GetEventHistory returns a snapshot copy of all recorded events in historical order.
func (c *Channel) GetEventHistory() []models.GuildEvent {
	c.mu.RLock()
	defer c.mu.RUnlock()

	historyCopy := make([]models.GuildEvent, len(c.eventHistory))
	copy(historyCopy, c.eventHistory)
	return historyCopy
}

// Close closes all subscriber channels and marks the channel closed.
func (c *Channel) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}
	c.closed = true

	for id, ch := range c.taskSubscribers {
		delete(c.taskSubscribers, id)
		close(ch)
	}
	for id, ch := range c.eventSubscribers {
		delete(c.eventSubscribers, id)
		close(ch)
	}
}
