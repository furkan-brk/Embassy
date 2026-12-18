package gateway

import (
	"context"
	"log"
	"sync"
	"time"
)

// Audit event type constants from Plan §16.2.
const (
	AuditEventNodeRegistered           = "NODE_REGISTERED"
	AuditEventNodeUpdated              = "NODE_UPDATED"
	AuditEventNodeSettingsUpdated      = "NODE_SETTINGS_UPDATED"
	AuditEventNodeShutdown             = "NODE_SHUTDOWN"
	AuditEventOfficerChangeProposed    = "OFFICER_CHANGE_PROPOSED"
	AuditEventOfficerChangeSubmitted   = "OFFICER_CHANGE_SUBMITTED"
	AuditEventOfficerProposalCancelled = "OFFICER_PROPOSAL_CANCELLED"
	AuditEventOfficerSet               = "OFFICER_SET"
	AuditEventNodeFreezeSubmitted      = "NODE_FREEZE_SUBMITTED"
	AuditEventNodeFrozen               = "NODE_FROZEN"
	AuditEventVaultUnlocked            = "VAULT_UNLOCKED"
	AuditEventLogin                    = "LOGIN"
	AuditEventLoginFailed              = "LOGIN_FAILED"
	AuditEventLoginDenied              = "LOGIN_DENIED"
	AuditEventAccessDenied             = "ACCESS_DENIED"
	AuditEventHealthAlert              = "HEALTH_ALERT"
	AuditEventAuditViewed              = "AUDIT_VIEWED" // Legacy event type kept for historical entries; GET /api/v1/audit is read-only.
	AuditEventExportCreated            = "EXPORT_CREATED"

	// Execution & report lifecycle events (§16.2 -> §6.2 SSE)
	AuditEventRunStarted            = "RUN_STARTED"
	AuditEventRunTurn               = "RUN_TURN"
	AuditEventRunSkipped            = "RUN_SKIPPED"
	AuditEventRunFinished           = "RUN_FINISHED"
	AuditEventRunFailed             = "RUN_FAILED"
	AuditEventReportValidated       = "REPORT_VALIDATED"
	AuditEventValidationFailed      = "VALIDATION_FAILED"
	AuditEventReportPending         = "REPORT_PENDING"
	AuditEventReportApproved        = "REPORT_APPROVED"
	AuditEventReportRejected        = "REPORT_REJECTED"
	AuditEventReportVoided          = "REPORT_VOIDED"
	AuditEventReportAnchored        = "REPORT_ANCHORED"
	AuditEventDeliveryAttempt       = "DELIVERY_ATTEMPT"
	AuditEventReportDelivered       = "REPORT_DELIVERED"
	AuditEventDeliveryBlocked       = "DELIVERY_BLOCKED"
	AuditEventDeliveryDead          = "DELIVERY_DEAD"
	AuditEventReportVerified        = "REPORT_VERIFIED"
	AuditEventReportDisputed        = "REPORT_DISPUTED"
	AuditEventReportSchemaViolation = "REPORT_SCHEMA_VIOLATION"
	AuditEventAgreementProposed     = "AGREEMENT_PROPOSED"
	AuditEventAgreementAccepted     = "AGREEMENT_ACCEPTED"
	AuditEventAgreementRejected     = "AGREEMENT_REJECTED"
	AuditEventAgreementCancelled    = "AGREEMENT_CANCELLED"
	AuditEventAgreementExpired      = "AGREEMENT_EXPIRED"
	AuditEventAgreementActivated    = "AGREEMENT_ACTIVATED"
	AuditEventAgreementStateChanged = "AGREEMENT_STATE_CHANGED"
	AuditEventAgreementSuspended    = "AGREEMENT_SUSPENDED"
	AuditEventAgreementMismatch     = "AGREEMENT_TERMS_MISMATCH"
	AuditEventAgreementChangeReq    = "AGREEMENT_CHANGE_REQUESTED"
	AuditEventPeerPairExpired       = "PEER_PAIR_EXPIRED"
	AuditEventPeerPaired            = "PEER_PAIRED"
	AuditEventPeerRejected          = "PEER_REJECTED"
	AuditEventPeerRevoked           = "PEER_REVOKED"
	AuditEventLinkProposed          = "LINK_PROPOSED"
	AuditEventLinkActivated         = "LINK_ACTIVATED"
	AuditEventLinkGrantSet          = "LINK_GRANT_SET"
	AuditEventLinkRevoked           = "LINK_REVOKED"
	AuditEventJobCreated            = "JOB_CREATED"
	AuditEventJobAccepted           = "JOB_ACCEPTED"
	AuditEventJobRejected           = "JOB_REJECTED"
	AuditEventJobCompleted          = "JOB_COMPLETED"
	AuditEventIntegrityVerified     = "INTEGRITY_VERIFIED"
	AuditEventIntegrityFailure      = "INTEGRITY_FAILURE"
	AuditEventStatusMessageSent     = "STATUS_MESSAGE_SENT"

	// Paired mobile approver device lifecycle events (EPIC 9, F-MOB-01).
	AuditEventDevicePairCodeCreated = "DEVICE_PAIR_CODE_CREATED"
	AuditEventDevicePaired          = "DEVICE_PAIRED"
	AuditEventDeviceRegistered      = "DEVICE_REGISTERED"
	AuditEventDeviceRevoked         = "DEVICE_REVOKED"
)

// AuditEvent represents a single security or operational event emitted to the
// audit subsystem (IAuditLog). Idx is the monotonically increasing 1-based
// audit entry index used as the SSE event ID (Plan §4, §6.2, §8 F-GW-05).
type AuditEvent struct {
	Idx         int64             `json:"idx"`
	Timestamp   int64             `json:"ts"` // UTC unix milliseconds (Plan §4)
	EventType   string            `json:"event_type"`
	Actor       string            `json:"actor"`
	PayloadRefs map[string]string `json:"payload_refs,omitempty"`
}

// AuditSink is the narrow write interface the gateway requires from EPIC 1's
// HashChainAuditLogger (IAuditLog.AppendAuditEntry).
type AuditSink interface {
	RecordAudit(ctx context.Context, ev AuditEvent)
}

// AuditStreamSource is the subscription and replay interface required by
// SSEEventBroker (IAuditLog.Subscribe + replay from Last-Event-ID; F-GW-05).
type AuditStreamSource interface {
	Subscribe(ctx context.Context) (<-chan AuditEvent, func())
	EntriesAfter(afterIdx int64) []AuditEvent
}

// AuditSinkFunc adapts a function to AuditSink.
type AuditSinkFunc func(ctx context.Context, ev AuditEvent)

// RecordAudit calls f(ctx, ev).
func (f AuditSinkFunc) RecordAudit(ctx context.Context, ev AuditEvent) {
	f(ctx, ev)
}

// MemoryAuditRecorder is a thread-safe in-memory implementation of both
// AuditSink and AuditStreamSource (IAuditLog.AppendAuditEntry + Subscribe).
type MemoryAuditRecorder struct {
	mu      sync.Mutex
	nextIdx int64
	events  []AuditEvent
	subs    map[chan AuditEvent]struct{}
	// backend, when set, is the persistent hash-chained log (audit_backend.go).
	backend AuditBackend
}

// NewMemoryAuditRecorder returns an empty in-memory audit recorder and pub/sub
// source.
func NewMemoryAuditRecorder() *MemoryAuditRecorder {
	return &MemoryAuditRecorder{
		nextIdx: 1,
		subs:    make(map[chan AuditEvent]struct{}),
	}
}

// RecordAudit assigns a sequential 1-based Idx (if not already set), stamps a
// UTC unix-ms timestamp, appends the event, and fans it out non-blockingly to
// all active Subscribers.
func (m *MemoryAuditRecorder) RecordAudit(ctx context.Context, ev AuditEvent) {
	if b := m.Backend(); b != nil {
		m.recordPersistent(ctx, b, ev)
		return
	}
	if ev.Timestamp == 0 {
		ev.Timestamp = time.Now().UTC().UnixMilli()
	}
	m.mu.Lock()
	if ev.Idx <= 0 {
		ev.Idx = m.nextIdx
		m.nextIdx++
	} else if ev.Idx >= m.nextIdx {
		m.nextIdx = ev.Idx + 1
	}
	// Clone PayloadRefs so concurrent callers cannot mutate stored history.
	if len(ev.PayloadRefs) > 0 {
		cp := make(map[string]string, len(ev.PayloadRefs))
		for k, v := range ev.PayloadRefs {
			cp[k] = v
		}
		ev.PayloadRefs = cp
	}
	m.events = append(m.events, ev)
	for ch := range m.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	m.mu.Unlock()
}

// Events returns a snapshot copy of all recorded audit events.
func (m *MemoryAuditRecorder) Events() []AuditEvent {
	if b := m.Backend(); b != nil {
		return m.EntriesAfter(0)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]AuditEvent, len(m.events))
	copy(out, m.events)
	return out
}

// EntriesAfter returns all recorded audit events with Idx > afterIdx in
// ascending order (for Last-Event-ID replay).
func (m *MemoryAuditRecorder) EntriesAfter(afterIdx int64) []AuditEvent {
	if b := m.Backend(); b != nil {
		entries, err := b.After(context.Background(), afterIdx, replayLimit)
		if err != nil {
			log.Printf("[audit] replay after %d failed: %v", afterIdx, err)
			return nil
		}
		out := make([]AuditEvent, 0, len(entries))
		for _, e := range entries {
			out = append(out, toEvent(e))
		}
		return out
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []AuditEvent
	for _, ev := range m.events {
		if ev.Idx > afterIdx {
			out = append(out, ev)
		}
	}
	return out
}

// Subscribe registers a live listener channel for newly appended audit events.
// Calling the returned unsubscribe function or cancelling ctx closes and
// removes the subscription.
func (m *MemoryAuditRecorder) Subscribe(ctx context.Context) (<-chan AuditEvent, func()) {
	ch := make(chan AuditEvent, 64)
	m.mu.Lock()
	m.subs[ch] = struct{}{}
	m.mu.Unlock()

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			m.mu.Lock()
			if _, ok := m.subs[ch]; ok {
				delete(m.subs, ch)
				close(ch)
			}
			m.mu.Unlock()
		})
	}
	if ctx != nil {
		go func() {
			<-ctx.Done()
			unsub()
		}()
	}
	return ch, unsub
}
