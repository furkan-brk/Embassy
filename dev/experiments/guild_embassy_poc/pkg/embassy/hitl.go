// Requests that wait for a person's approval.

package embassy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

var (
	// ErrTicketNotFound indicates the requested approval ticket does not exist.
	ErrTicketNotFound = errors.New("approval ticket not found")

	// ErrTicketNotPending indicates the ticket is not in an awaiting_approval state.
	ErrTicketNotPending = errors.New("approval ticket is not awaiting approval")

	// ErrInvalidOperatorID indicates an operator ID was missing.
	ErrInvalidOperatorID = errors.New("operator ID cannot be empty")
)

// HITLManager coordinates Human-in-the-Loop approval workflows for sensitive cross-border requests.
// It suspends executing goroutines using synchronized channels until human administrative intervention.
type HITLManager struct {
	tickets map[string]*models.ApprovalTicket
	mu      sync.RWMutex
}

// NewHITLManager creates a thread-safe HITLManager.
func NewHITLManager() *HITLManager {
	return &HITLManager{
		tickets: make(map[string]*models.ApprovalTicket),
	}
}

// CreateTicket creates and stores an ApprovalTicket in awaiting_approval status with a dedicated resume channel.
func (h *HITLManager) CreateTicket(req *models.BorderRequest, sanitizedData map[string]any) (*models.ApprovalTicket, error) {
	if req == nil {
		return nil, errors.New("cannot create approval ticket from nil request")
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	idBytes := make([]byte, 8)
	_, _ = rand.Read(idBytes)
	ticketID := fmt.Sprintf("ticket-%s-%d", hex.EncodeToString(idBytes), time.Now().UnixNano())

	now := time.Now()
	ticket := &models.ApprovalTicket{
		ID:            ticketID,
		OriginCompany: req.OriginCompany,
		TargetCompany: req.TargetCompany,
		CallerAgentID: req.CallerAgentID,
		TargetTool:    req.TargetTool,
		Payload:       clonePayload(req.Payload),
		SanitizedData: clonePayload(sanitizedData),
		Status:        models.ApprovalStatusAwaiting,
		CreatedAt:     now,
		ResumeChan:    make(chan bool, 1),
	}

	h.tickets[ticketID] = ticket
	return ticket, nil
}

// WaitForApproval blocks the calling goroutine until an operator approves/rejects the ticket or ctx cancels.
func (h *HITLManager) WaitForApproval(ctx context.Context, ticket *models.ApprovalTicket) error {
	if ticket == nil || ticket.ResumeChan == nil {
		return errors.New("invalid approval ticket or uninitialized resume channel")
	}

	select {
	case approved, ok := <-ticket.ResumeChan:
		if !ok || !approved {
			return models.ErrHITLRejected
		}
		return nil

	case <-ctx.Done():
		h.mu.Lock()
		if ticket.Status == models.ApprovalStatusAwaiting {
			ticket.Status = models.ApprovalStatusRejected
			ticket.DecisionReason = fmt.Sprintf("timed out / cancelled: %v", ctx.Err())
			now := time.Now()
			ticket.DecidedAt = &now
		}
		h.mu.Unlock()

		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return models.ErrHITLTimeout
		}
		return ctx.Err()
	}
}

// ListPendingTickets returns all tickets currently awaiting human approval.
func (h *HITLManager) ListPendingTickets() []*models.ApprovalTicket {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var pending []*models.ApprovalTicket
	for _, t := range h.tickets {
		if t.Status == models.ApprovalStatusAwaiting {
			pending = append(pending, t)
		}
	}
	return pending
}

// GetTicket retrieves an ApprovalTicket by ID.
func (h *HITLManager) GetTicket(ticketID string) (*models.ApprovalTicket, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	ticket, exists := h.tickets[ticketID]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrTicketNotFound, ticketID)
	}
	return ticket, nil
}

// Approve authorizes a pending ticket, notifying the suspended goroutine to proceed.
func (h *HITLManager) Approve(ticketID string, operatorID string) error {
	if operatorID == "" {
		return ErrInvalidOperatorID
	}

	h.mu.Lock()
	ticket, exists := h.tickets[ticketID]
	if !exists {
		h.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrTicketNotFound, ticketID)
	}

	if ticket.Status != models.ApprovalStatusAwaiting {
		currStatus := ticket.Status
		h.mu.Unlock()
		return fmt.Errorf("%w: ticket %s is in status %s", ErrTicketNotPending, ticketID, currStatus)
	}

	now := time.Now()
	ticket.Status = models.ApprovalStatusApproved
	ticket.OperatorID = operatorID
	ticket.DecidedAt = &now
	resumeChan := ticket.ResumeChan
	h.mu.Unlock()

	// Notify waiting goroutine
	select {
	case resumeChan <- true:
	default:
	}

	return nil
}

// Reject denies a pending ticket with an operator explanation, unblocking the caller with ErrHITLRejected.
func (h *HITLManager) Reject(ticketID string, operatorID string, reason string) error {
	if operatorID == "" {
		return ErrInvalidOperatorID
	}

	h.mu.Lock()
	ticket, exists := h.tickets[ticketID]
	if !exists {
		h.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrTicketNotFound, ticketID)
	}

	if ticket.Status != models.ApprovalStatusAwaiting {
		currStatus := ticket.Status
		h.mu.Unlock()
		return fmt.Errorf("%w: ticket %s is in status %s", ErrTicketNotPending, ticketID, currStatus)
	}

	now := time.Now()
	ticket.Status = models.ApprovalStatusRejected
	ticket.OperatorID = operatorID
	ticket.DecisionReason = reason
	ticket.DecidedAt = &now
	resumeChan := ticket.ResumeChan
	h.mu.Unlock()

	// Notify waiting goroutine
	select {
	case resumeChan <- false:
	default:
	}

	return nil
}

// clonePayload makes a shallow copy of payload map for ticket records.
func clonePayload(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
