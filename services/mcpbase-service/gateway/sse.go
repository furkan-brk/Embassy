package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Canonical SSE event type names from Plan §6.2.
const (
	SSEEventRunStarted      = "run.started"
	SSEEventRunTurn         = "run.turn"
	SSEEventRunFinished     = "run.finished"
	SSEEventRunFailed       = "run.failed"
	SSEEventReportValidated = "report.validated"
	SSEEventReportPending   = "report.pending"
	SSEEventReportDecided   = "report.decided"
	SSEEventReportAnchored  = "report.anchored"
	SSEEventDeliveryAttempt = "delivery.attempt"
	SSEEventDeliveryAcked   = "delivery.acked"
	SSEEventDeliveryDead    = "delivery.dead"
	SSEEventInboundVerified = "inbound.verified"
	SSEEventInboundDisputed = "inbound.disputed"
	SSEEventAgreementStatus = "agreement.status"
	SSEEventPeerStatus      = "peer.status"
	SSEEventLinkStatus      = "link.status"
	SSEEventJobStatus       = "job.status"
	SSEEventHealthAlert     = "health.alert"
	SSEEventNodeGovernance  = "node.governance"
	SSEEventAuditIntegrity  = "audit.integrity"
)

// Default SSE broker limits (following shared/pkg/ssevents & core/sse.go patterns).
const (
	DefaultSSEMaxClients        = 64
	DefaultSSEClientBuffer      = 32
	DefaultSSEHeartbeatInterval = 20 * time.Second
)

// SSEEventRoleMatrix defines which roles are permitted to receive each Plan §6.2
// SSE event type (F-GW-05 Step 3: "kullanıcı yalnız görmeye yetkili olduğu
// olayları alır"), aligned 1-to-1 with DefaultRouteMatrix (F-GW-03).
var SSEEventRoleMatrix = map[string][]Role{
	SSEEventRunStarted:      {RoleOperator, RoleOfficer, RoleAuditor},
	SSEEventRunTurn:         {RoleOperator, RoleOfficer, RoleAuditor},
	SSEEventRunFinished:     {RoleOperator, RoleOfficer, RoleAuditor},
	SSEEventRunFailed:       {RoleOperator, RoleOfficer, RoleAuditor},
	SSEEventReportValidated: {RoleOperator, RoleOfficer, RoleAuditor},

	// Approval queue events: Officer-only (matching GET /api/v1/approvals).
	SSEEventReportPending: {RoleOfficer},
	SSEEventReportDecided: {RoleOfficer},

	// Outbox & anchor delivery events: Operator + Officer (matching GET /api/v1/outbox).
	SSEEventReportAnchored:  {RoleOperator, RoleOfficer},
	SSEEventDeliveryAttempt: {RoleOperator, RoleOfficer},
	SSEEventDeliveryAcked:   {RoleOperator, RoleOfficer},
	SSEEventDeliveryDead:    {RoleOperator, RoleOfficer},

	// Inbound report events: Operator + Officer (matching GET /api/v1/inbound).
	SSEEventInboundVerified: {RoleOperator, RoleOfficer},
	SSEEventInboundDisputed: {RoleOperator, RoleOfficer},

	// Agreement status: visible to all node roles (matching GET /api/v1/agreements).
	SSEEventAgreementStatus: {RoleOwner, RoleOperator, RoleOfficer, RoleAuditor},

	// Federation peer, link, and job status: Operator + Officer (matching GET /peers, /links, /jobs).
	SSEEventPeerStatus: {RoleOperator, RoleOfficer},
	SSEEventLinkStatus: {RoleOperator, RoleOfficer},
	SSEEventJobStatus:  {RoleOperator, RoleOfficer},

	// Node health alert & governance (Owner/Officer/Freeze): visible to all node roles.
	SSEEventHealthAlert:    {RoleOwner, RoleOperator, RoleOfficer, RoleAuditor},
	SSEEventNodeGovernance: {RoleOwner, RoleOperator, RoleOfficer, RoleAuditor},

	// Audit integrity verification/failure: Owner, Operator, Auditor (matching POST /api/v1/audit/verify).
	SSEEventAuditIntegrity: {RoleOwner, RoleOperator, RoleAuditor},
}

// auditToSSEType maps Plan §16.2 audit event types (or direct §6.2 names) to
// their Plan §6.2 SSE event type. Audit events that are not part of §6.2
// (such as LOGIN or AUDIT_VIEWED) return "" and are not broadcast over SSE.
var auditToSSEType = map[string]string{
	AuditEventRunStarted:               SSEEventRunStarted,
	AuditEventRunTurn:                  SSEEventRunTurn,
	AuditEventRunFinished:              SSEEventRunFinished,
	"RUN_COMPLETED":                    SSEEventRunFinished, // replay of pre-v3.273 audit rows
	"LINK_COUNTERED":                   SSEEventLinkStatus,
	"LINK_REJECTED":                    SSEEventLinkStatus,
	AuditEventRunFailed:                SSEEventRunFailed,
	AuditEventRunSkipped:               SSEEventRunFailed,
	AuditEventReportValidated:          SSEEventReportValidated,
	AuditEventValidationFailed:         SSEEventRunFailed,
	AuditEventReportPending:            SSEEventReportPending,
	AuditEventReportApproved:           SSEEventReportDecided,
	AuditEventReportRejected:           SSEEventReportDecided,
	AuditEventReportVoided:             SSEEventReportDecided,
	AuditEventReportAnchored:           SSEEventReportAnchored,
	AuditEventDeliveryAttempt:          SSEEventDeliveryAttempt,
	"DELIVERY_RETRY_SCHEDULED":         SSEEventDeliveryAttempt,
	"OUTBOX_RETRIED":                   SSEEventDeliveryAttempt,
	AuditEventReportDelivered:          SSEEventDeliveryAcked,
	"PEER_MESSAGE_DELIVERED":           SSEEventDeliveryAcked,
	AuditEventDeliveryBlocked:          SSEEventDeliveryDead,
	AuditEventDeliveryDead:             SSEEventDeliveryDead,
	AuditEventReportVerified:           SSEEventInboundVerified,
	"REPORT_RECEIVED":                  SSEEventInboundVerified, // what the node writes for every inbound outcome
	"PEER_PAIR_REQUESTED":              SSEEventPeerStatus,
	"AGREEMENT_RECEIVED":               SSEEventAgreementStatus,
	"AGREEMENT_WITHDRAWN":              SSEEventAgreementStatus,
	"AGREEMENT_CANCEL_REQUESTED":       SSEEventAgreementStatus,
	AuditEventReportDisputed:           SSEEventInboundDisputed,
	AuditEventReportSchemaViolation:    SSEEventInboundDisputed,
	AuditEventAgreementProposed:        SSEEventAgreementStatus,
	AuditEventAgreementAccepted:        SSEEventAgreementStatus,
	AuditEventAgreementRejected:        SSEEventAgreementStatus,
	AuditEventAgreementCancelled:       SSEEventAgreementStatus,
	AuditEventAgreementExpired:         SSEEventAgreementStatus,
	AuditEventAgreementActivated:       SSEEventAgreementStatus,
	AuditEventAgreementStateChanged:    SSEEventAgreementStatus,
	AuditEventAgreementSuspended:       SSEEventAgreementStatus,
	AuditEventAgreementMismatch:        SSEEventAgreementStatus,
	AuditEventAgreementChangeReq:       SSEEventAgreementStatus,
	AuditEventPeerPairExpired:          SSEEventPeerStatus,
	AuditEventPeerPaired:               SSEEventPeerStatus,
	AuditEventPeerRejected:             SSEEventPeerStatus,
	AuditEventPeerRevoked:              SSEEventPeerStatus,
	"NODE_ROTATION_SUBMITTED":          SSEEventNodeGovernance,
	"NODE_DEREGISTER_SUBMITTED":        SSEEventNodeGovernance,
	"JOB_CANCEL_REQUESTED":             SSEEventJobStatus,
	"LINK_SCOPE_ATTACHED":              SSEEventLinkStatus,
	"POLICY_UPDATED":                   SSEEventLinkStatus,
	"POLICY_DELETED":                   SSEEventLinkStatus,
	"JOB_STATUS_CHANGED":               SSEEventJobStatus,
	"NODE_UPDATE_SUBMITTED":            SSEEventNodeGovernance,
	"NODE_ROTATION_CONFIRMED":          SSEEventNodeGovernance,
	AuditEventLinkProposed:             SSEEventLinkStatus,
	AuditEventLinkActivated:            SSEEventLinkStatus,
	AuditEventLinkGrantSet:             SSEEventLinkStatus,
	AuditEventLinkRevoked:              SSEEventLinkStatus,
	AuditEventJobCreated:               SSEEventJobStatus,
	AuditEventJobAccepted:              SSEEventJobStatus,
	AuditEventJobRejected:              SSEEventJobStatus,
	AuditEventJobCompleted:             SSEEventJobStatus,
	AuditEventHealthAlert:              SSEEventHealthAlert,
	AuditEventOfficerChangeProposed:    SSEEventNodeGovernance,
	AuditEventOfficerChangeSubmitted:   SSEEventNodeGovernance,
	AuditEventOfficerProposalCancelled: SSEEventNodeGovernance,
	AuditEventOfficerSet:               SSEEventNodeGovernance,
	AuditEventNodeFreezeSubmitted:      SSEEventNodeGovernance,
	AuditEventNodeFrozen:               SSEEventNodeGovernance,
	AuditEventDevicePairCodeCreated:    SSEEventNodeGovernance,
	AuditEventDevicePaired:             SSEEventNodeGovernance,
	AuditEventDeviceRegistered:         SSEEventNodeGovernance,
	AuditEventDeviceRevoked:            SSEEventNodeGovernance,
	AuditEventIntegrityVerified:        SSEEventAuditIntegrity,
	AuditEventIntegrityFailure:         SSEEventAuditIntegrity,
}

// forbiddenSSEPayloadKeys lists keys that must NEVER appear in an SSE payload
// (Plan §6.2: "Payload: id'ler + durum + sayılar. ASLA rapor içeriği değil.").
var forbiddenSSEPayloadKeys = map[string]bool{
	"body":           true,
	"body_canonical": true,
	"content":        true,
	"raw":            true,
	"result":         true,
	"output":         true,
	"output_json":    true,
	"prompt":         true,
	"prompt_text":    true,
	"secret":         true,
	"private_key":    true,
	"signature":      true,
	"args":           true,
}

// SSEPayload is the content-free JSON data line emitted for each SSE event
// (Plan §6.2).
type SSEPayload struct {
	Idx        int64             `json:"idx"`
	Type       string            `json:"type"`
	AuditEvent string            `json:"audit_event"`
	Timestamp  int64             `json:"ts"`
	Refs       map[string]string `json:"refs,omitempty"`
}

// SSEBrokerConfig configures SSEEventBroker (F-GW-05).
type SSEBrokerConfig struct {
	Source            AuditStreamSource
	Resolver          *NodeRoleResolver
	MaxClients        int
	ClientBuffer      int
	HeartbeatInterval time.Duration
}

type sseSubscriber struct {
	ch    chan AuditEvent
	roles []Role
}

// SSEEventBroker streams live, role-filtered, content-free events from
// IAuditLog.Subscribe over GET /api/v1/events with Last-Event-ID replay,
// connection cap, and periodic heartbeats (Plan §6.2, §8 F-GW-05).
type SSEEventBroker struct {
	mu                sync.Mutex
	source            AuditStreamSource
	resolver          *NodeRoleResolver
	maxClients        int
	clientBuffer      int
	heartbeatInterval time.Duration
	clients           map[*sseSubscriber]struct{}
	stopOnce          sync.Once
	stopCh            chan struct{}
}

// NewSSEEventBroker creates and starts an SSEEventBroker subscribed to cfg.Source.
func NewSSEEventBroker(cfg SSEBrokerConfig) *SSEEventBroker {
	maxClients := cfg.MaxClients
	if maxClients <= 0 {
		maxClients = DefaultSSEMaxClients
	}
	bufSize := cfg.ClientBuffer
	if bufSize <= 0 {
		bufSize = DefaultSSEClientBuffer
	}
	hb := cfg.HeartbeatInterval
	if hb <= 0 {
		hb = DefaultSSEHeartbeatInterval
	}

	b := &SSEEventBroker{
		source:            cfg.Source,
		resolver:          cfg.Resolver,
		maxClients:        maxClients,
		clientBuffer:      bufSize,
		heartbeatInterval: hb,
		clients:           make(map[*sseSubscriber]struct{}),
		stopCh:            make(chan struct{}),
	}
	if b.source != nil {
		go b.consumeLoop()
	}
	return b
}

// Close stops the background subscription loop and disconnects all clients.
func (b *SSEEventBroker) Close() {
	b.stopOnce.Do(func() {
		close(b.stopCh)
	})
}

func (b *SSEEventBroker) consumeLoop() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-b.stopCh
		cancel()
	}()

	ch, unsub := b.source.Subscribe(ctx)
	defer unsub()

	for {
		select {
		case <-b.stopCh:
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			b.broadcast(ev)
		}
	}
}

func (b *SSEEventBroker) broadcast(ev AuditEvent) {
	sseType := ResolveSSEEventType(ev.EventType)
	if sseType == "" {
		return
	}
	b.mu.Lock()
	for sub := range b.clients {
		if !CanRolesReceiveSSE(sub.roles, sseType) {
			continue
		}
		select {
		case sub.ch <- ev:
		default:
			// Slow consumer: drop rather than stall the broker. The client can
			// recover via Last-Event-ID on reconnect.
		}
	}
	b.mu.Unlock()
}

// ActiveClients returns the current number of connected SSE subscribers.
func (b *SSEEventBroker) ActiveClients() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.clients)
}

// ServeHTTP handles GET /api/v1/events (Plan §6.1, §6.2, §8 F-GW-05).
func (b *SSEEventBroker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		WriteCatalogError(w, r, ErrCodeInternal)
		return
	}

	roles, err := b.resolveCallerRoles(r)
	if err != nil || len(roles) == 0 {
		WriteCatalogError(w, r, ErrCodeRoleMissing)
		return
	}

	// Enforce maximum concurrent SSE connections (§6 Risk mitigation).
	sub := &sseSubscriber{
		ch:    make(chan AuditEvent, b.clientBuffer),
		roles: roles,
	}
	b.mu.Lock()
	if len(b.clients) >= b.maxClients {
		b.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeRateLimited)
		return
	}
	b.clients[sub] = struct{}{}
	b.mu.Unlock()

	defer func() {
		b.mu.Lock()
		delete(b.clients, sub)
		b.mu.Unlock()
	}()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	// Flush an immediate SSE comment so fetch/http stream clients transition
	// to "open" right away instead of waiting for the first 20s heartbeat (F-UI-18).
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	flusher.Flush()

	// Replay missed events if Last-Event-ID is provided (Step 2).
	var lastSentIdx int64
	if lastID, hasLast := parseLastEventID(r); hasLast && b.source != nil {
		lastSentIdx = lastID
		missed := b.source.EntriesAfter(lastID)
		for _, ev := range missed {
			sseType := ResolveSSEEventType(ev.EventType)
			if sseType == "" || !CanRolesReceiveSSE(roles, sseType) {
				continue
			}
			if err := writeSSEFrame(w, flusher, ev, sseType); err != nil {
				return
			}
			if ev.Idx > lastSentIdx {
				lastSentIdx = ev.Idx
			}
		}
	}

	ticker := time.NewTicker(b.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-b.stopCh:
			return
		case ev := <-sub.ch:
			if ev.Idx <= lastSentIdx {
				continue
			}
			sseType := ResolveSSEEventType(ev.EventType)
			if sseType == "" || !CanRolesReceiveSSE(roles, sseType) {
				continue
			}
			if err := writeSSEFrame(w, flusher, ev, sseType); err != nil {
				return
			}
			lastSentIdx = ev.Idx
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (b *SSEEventBroker) resolveCallerRoles(r *http.Request) ([]Role, error) {
	claims := AuthClaimsFromContext(r.Context())
	if claims == nil {
		return nil, nil
	}
	if b.resolver != nil && claims.Wallet != "" {
		res, err := b.resolver.Resolve(r.Context(), claims.Wallet)
		if err != nil {
			return nil, err
		}
		if len(res.Roles) > 0 {
			return res.Roles, nil
		}
	}
	return ParseRoleList(claims.Role), nil
}

func parseLastEventID(r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.Header.Get("Last-Event-ID"))
	if raw == "" {
		raw = strings.TrimSpace(r.URL.Query().Get("lastEventId"))
	}
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 0 {
		return 0, false
	}
	return id, true
}

// ResolveSSEEventType maps an audit event type (or a direct Plan §6.2 SSE event
// type) to its canonical §6.2 SSE event name, or "" if the event is not
// broadcast over SSE.
func ResolveSSEEventType(eventType string) string {
	trimmed := strings.TrimSpace(eventType)
	if _, ok := SSEEventRoleMatrix[trimmed]; ok {
		return trimmed
	}
	return auditToSSEType[strings.ToUpper(trimmed)]
}

// CanRolesReceiveSSE reports whether a caller holding callerRoles is authorized
// to receive sseType events (F-GW-05 Step 3).
func CanRolesReceiveSSE(callerRoles []Role, sseType string) bool {
	allowed, ok := SSEEventRoleMatrix[sseType]
	if !ok {
		return false
	}
	return hasAnyRole(callerRoles, allowed)
}

// SanitizeSSERefs removes any content/body/secret keys from refs so SSE frames
// carry ONLY identifiers, statuses, and counts (Plan §6.2).
func SanitizeSSERefs(refs map[string]string) map[string]string {
	if len(refs) == 0 {
		return nil
	}
	out := make(map[string]string, len(refs))
	for k, v := range refs {
		lower := strings.ToLower(strings.TrimSpace(k))
		if forbiddenSSEPayloadKeys[lower] {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func writeSSEFrame(w http.ResponseWriter, flusher http.Flusher, ev AuditEvent, sseType string) error {
	payload := SSEPayload{
		Idx:        ev.Idx,
		Type:       sseType,
		AuditEvent: ev.EventType,
		Timestamp:  ev.Timestamp,
		Refs:       SanitizeSSERefs(ev.PayloadRefs),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Idx, sseType, string(data)); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}
