// Panel notifications, derived from the audit log, with a read state per
// wallet.

package gateway

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

// Node notifications are a per-wallet view of the audit log: nothing is
// copied, only the read state is stored. They carry ids and states, never
// report content, and use the SSE role matrix, so the bell and the live
// stream always agree on what a role may see.

// NotificationReadStore is the per-wallet read state (embassydb.NotificationReads).
type NotificationReadStore interface {
	// ReadState returns the cursor (every index up to it is read) and the
	// indexes read one by one above it.
	ReadState(ctx context.Context, wallet string) (int64, map[int64]bool, error)
	MarkRead(ctx context.Context, wallet string, idx int64) error
	MarkAllRead(ctx context.Context, wallet string, through int64) error
}

const (
	notificationWindow   = 30 * 24 * time.Hour
	notificationPageMax  = 100
	notificationPageSize = 30
	// notificationCountMax caps the unread count; the bell shows "99+".
	notificationCountMax = 100
	notificationBatch    = 500
)

// notificationKinds maps the audit events worth interrupting someone for to
// the kind the client words and links. Everything else stays in Audit.
var notificationKinds = map[string]string{
	AuditEventReportPending:      "report_pending",
	AuditEventApprovalReminder:   "report_pending",
	AuditEventRunFailed:          "run_failed",
	AuditEventDeliveryDead:       "delivery_failed",
	AuditEventDeliveryBlocked:    "delivery_failed",
	"REPORT_RECEIVED":            "inbound_received",
	"JOB_STATUS_CHANGED":         "job",
	"AGREEMENT_RECEIVED":         "agreement",
	AuditEventAgreementRejected:  "agreement",
	AuditEventAgreementActivated: "agreement",
	AuditEventAgreementCancelled: "agreement",
	AuditEventAgreementExpired:   "agreement",
	AuditEventAgreementSuspended: "agreement",
	AuditEventAgreementResumed:   "agreement",
	AuditEventAgreementMismatch:  "agreement",
	AuditEventAgreementChangeReq: "agreement",
	"AGREEMENT_WITHDRAWN":        "agreement",
	"AGREEMENT_CANCEL_REQUESTED": "agreement",
	"PEER_PAIR_REQUESTED":        "peer",
	AuditEventPeerPaired:         "peer",
	AuditEventPeerRejected:       "peer",
	AuditEventPeerRevoked:        "peer",
	AuditEventPeerPairExpired:    "peer",
	AuditEventLinkProposed:       "link",
	"LINK_COUNTERED":             "link",
	AuditEventLinkActivated:      "link",
	"LINK_REJECTED":              "link",
	AuditEventLinkRevoked:        "link",
	AuditEventHealthAlert:        "health",
}

var notificationEvents = func() []string {
	out := make([]string, 0, len(notificationKinds))
	for event := range notificationKinds {
		out = append(out, event)
	}
	return out
}()

// NodeNotification is one row of GET /api/v1/notifications.
type NodeNotification struct {
	ID        int64             `json:"id"`
	Kind      string            `json:"kind"`
	Event     string            `json:"event"`
	CreatedAt int64             `json:"created_at"` // UTC unix ms
	Refs      map[string]string `json:"refs,omitempty"`
	Read      bool              `json:"read"`
}

// notificationFor returns the notification ev is for this caller, if any.
func notificationFor(ev AuditEvent, wallet string, roles []Role) (NodeNotification, bool) {
	kind, ok := notificationKinds[ev.EventType]
	if !ok || !CanRolesReceiveSSE(roles, ResolveSSEEventType(ev.EventType)) {
		return NodeNotification{}, false
	}
	// Nobody needs to be told what they just did themselves.
	if wallet != "" && strings.EqualFold(ev.Actor, wallet) {
		return NodeNotification{}, false
	}
	refs := ev.PayloadRefs
	switch ev.EventType {
	case AuditEventHealthAlert:
		if refs["alarm_state"] == "resolved" {
			return NodeNotification{}, false
		}
	case "PEER_PAIR_REQUESTED":
		if refs["direction"] != "inbound" {
			return NodeNotification{}, false
		}
	case "JOB_STATUS_CHANGED":
		// Inbound: only the approval someone has to give. Outbound: the end.
		switch refs["direction"] + ":" + refs["status"] {
		case "in:waiting_approval", "in:failed",
			"out:completed", "out:rejected", "out:failed", "out:expired":
		default:
			return NodeNotification{}, false
		}
	}
	return NodeNotification{ID: ev.Idx, Kind: kind, Event: ev.EventType, CreatedAt: ev.Timestamp, Refs: SanitizeSSERefs(refs)}, true
}

// NotificationSettings controls which supported in-panel notification
// categories are displayed in the dashboard bell (FR-W5). External channels
// (email, Slack, webhook, mobile push) are out of scope in this release.
type NotificationSettings struct {
	PanelEnabled      bool `json:"panelEnabled"`
	Approvals         bool `json:"approvals"`
	ApprovalReminders bool `json:"approvalReminders"`
	Deliveries        bool `json:"deliveries"`
	Agreements        bool `json:"agreements"`
	Health            bool `json:"health"`
}

// DefaultNotificationSettings enables all supported in-panel categories.
func DefaultNotificationSettings() NotificationSettings {
	return NotificationSettings{
		PanelEnabled:      true,
		Approvals:         true,
		ApprovalReminders: true,
		Deliveries:        true,
		Agreements:        true,
		Health:            true,
	}
}

func (s NotificationSettings) allows(n NodeNotification) bool {
	if !s.PanelEnabled {
		return false
	}
	if n.Event == AuditEventApprovalReminder && !s.ApprovalReminders {
		return false
	}
	switch n.Kind {
	case "report_pending":
		return s.Approvals
	case "job":
		if n.Refs["status"] == "waiting_approval" {
			return s.Approvals
		}
		return s.Agreements
	case "run_failed", "delivery_failed", "inbound_received":
		return s.Deliveries
	case "agreement":
		if n.Event == "AGREEMENT_RECEIVED" {
			return s.Approvals || s.Agreements
		}
		return s.Agreements
	case "peer":
		if n.Event == "PEER_PAIR_REQUESTED" {
			return s.Approvals || s.Agreements
		}
		return s.Agreements
	case "link":
		if n.Event == AuditEventLinkProposed || n.Event == "LINK_COUNTERED" {
			return s.Approvals || s.Agreements
		}
		return s.Agreements
	case "health":
		return s.Health
	default:
		return true
	}
}

type notificationFeed struct {
	audit    *MemoryAuditRecorder
	reads    NotificationReadStore
	settings func() NotificationSettings
	now      func() time.Time
}

func newNotificationFeed(audit *MemoryAuditRecorder, reads NotificationReadStore, settings func() NotificationSettings) *notificationFeed {
	if reads == nil {
		reads = &memoryNotificationReads{through: map[string]int64{}, read: map[string]map[int64]bool{}}
	}
	return &notificationFeed{audit: audit, reads: reads, settings: settings, now: time.Now}
}

func (f *notificationFeed) activeSettings() NotificationSettings {
	if f.settings != nil {
		return f.settings()
	}
	return DefaultNotificationSettings()
}

// events returns up to notificationBatch notifiable events older than before
// (0 = newest), newest first.
func (f *notificationFeed) events(ctx context.Context, before int64) ([]AuditEvent, error) {
	from := f.now().Add(-notificationWindow)
	if b := f.audit.Backend(); b != nil {
		entries, err := b.Query(ctx, embassyports.AuditFilter{EventTypes: notificationEvents, From: from,
			AfterIdx: before, Descending: true, Limit: notificationBatch})
		if err != nil {
			return nil, err
		}
		out := make([]AuditEvent, 0, len(entries))
		for _, e := range entries {
			out = append(out, toEvent(e))
		}
		return out, nil
	}
	all := f.audit.Events()
	out := []AuditEvent{}
	for i := len(all) - 1; i >= 0 && len(out) < notificationBatch; i-- {
		ev := all[i]
		if (before > 0 && ev.Idx >= before) || ev.Timestamp < from.UnixMilli() || notificationKinds[ev.EventType] == "" {
			continue
		}
		out = append(out, ev)
	}
	return out, nil
}

// scan calls visit for the caller's notifications, newest first, until visit
// returns false or the window ends.
func (f *notificationFeed) scan(ctx context.Context, wallet string, roles []Role, before int64, visit func(NodeNotification) bool) error {
	prefs := f.activeSettings()
	if !prefs.PanelEnabled {
		return nil
	}
	through, read, err := f.reads.ReadState(ctx, wallet)
	if err != nil {
		return err
	}
	for {
		batch, err := f.events(ctx, before)
		if err != nil {
			return err
		}
		for _, ev := range batch {
			before = ev.Idx
			n, ok := notificationFor(ev, wallet, roles)
			if !ok || !prefs.allows(n) {
				continue
			}
			n.Read = n.ID <= through || read[n.ID]
			if !visit(n) {
				return nil
			}
		}
		if len(batch) < notificationBatch {
			return nil
		}
	}
}

func (f *notificationFeed) unread(ctx context.Context, wallet string, roles []Role) (int, error) {
	count := 0
	err := f.scan(ctx, wallet, roles, 0, func(n NodeNotification) bool {
		if !n.Read {
			count++
		}
		return count < notificationCountMax
	})
	return count, err
}

func (dr *DashboardRouter) handleNotifications(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	wallet := actorFromRequest(r)
	roles, _ := ctx.Value(chatRolesKey{}).([]Role)
	f := dr.notifications

	switch {
	case path == "/api/v1/notifications" && r.Method == http.MethodGet:
		limit, before := notificationPageSize, int64(0)
		if raw := r.URL.Query().Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > notificationPageMax {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
			limit = n
		}
		if raw := r.URL.Query().Get("before"); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || n < 1 {
				WriteCatalogError(w, r, ErrCodeBadRequest)
				return
			}
			before = n
		}
		items, next := []NodeNotification{}, int64(0)
		err := f.scan(ctx, wallet, roles, before, func(n NodeNotification) bool {
			if len(items) == limit {
				next = items[limit-1].ID
				return false
			}
			items = append(items, n)
			return true
		})
		if err != nil {
			dr.respond(w, r, http.StatusOK, nil, err)
			return
		}
		unread, err := f.unread(ctx, wallet, roles)
		dr.respond(w, r, http.StatusOK, map[string]any{"notifications": items, "next": next, "unread": unread}, err)

	case path == "/api/v1/notifications/unread-count" && r.Method == http.MethodGet:
		unread, err := f.unread(ctx, wallet, roles)
		dr.respond(w, r, http.StatusOK, map[string]any{"unread": unread}, err)

	case path == "/api/v1/notifications/read-all" && r.Method == http.MethodPost:
		var newest int64
		err := f.scan(ctx, wallet, roles, 0, func(n NodeNotification) bool { newest = n.ID; return false })
		if err == nil && newest > 0 {
			err = f.reads.MarkAllRead(ctx, wallet, newest)
		}
		dr.respond(w, r, http.StatusOK, map[string]any{"unread": 0}, err)

	default:
		raw, ok := extractSingleParam("/api/v1/notifications/{id}/read", path)
		if !ok || r.Method != http.MethodPost {
			WriteCatalogError(w, r, ErrCodeNotFound)
			return
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		// Only a notification this wallet can see is stored, so the table
		// cannot be filled with arbitrary ids.
		found := false
		err = f.scan(ctx, wallet, roles, id+1, func(n NodeNotification) bool { found = n.ID == id; return false })
		if err == nil && !found {
			WriteCatalogError(w, r, ErrCodeNotFound)
			return
		}
		if err == nil {
			err = f.reads.MarkRead(ctx, wallet, id)
		}
		dr.respond(w, r, http.StatusOK, map[string]any{"id": id, "read": true}, err)
	}
}

// memoryNotificationReads backs a node without a database (dev only).
type memoryNotificationReads struct {
	mu      sync.Mutex
	through map[string]int64
	read    map[string]map[int64]bool
}

func (m *memoryNotificationReads) ReadState(_ context.Context, wallet string) (int64, map[int64]bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := strings.ToLower(wallet)
	read := make(map[int64]bool, len(m.read[w]))
	for idx := range m.read[w] {
		read[idx] = true
	}
	return m.through[w], read, nil
}

func (m *memoryNotificationReads) MarkRead(_ context.Context, wallet string, idx int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := strings.ToLower(wallet)
	if m.read[w] == nil {
		m.read[w] = map[int64]bool{}
	}
	m.read[w][idx] = true
	return nil
}

func (m *memoryNotificationReads) MarkAllRead(_ context.Context, wallet string, through int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := strings.ToLower(wallet)
	m.through[w] = max(m.through[w], through)
	delete(m.read, w)
	return nil
}
