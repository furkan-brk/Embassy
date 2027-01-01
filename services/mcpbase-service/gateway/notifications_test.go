package gateway

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

type notifPage struct {
	Notifications []NodeNotification `json:"notifications"`
	Next          int64              `json:"next"`
	Unread        int                `json:"unread"`
}

func notifCall(t *testing.T, dr *DashboardRouter, role Role, wallet, method, path string, want int) notifPage {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(""))
	req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: wallet, Role: string(role)}))
	rec := httptest.NewRecorder()
	dr.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, want)
	}
	var out notifPage
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func kinds(p notifPage) string {
	out := []string{}
	for _, n := range p.Notifications {
		out = append(out, n.Kind)
	}
	return strings.Join(out, " ")
}

func TestNotifications(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	dr := NewDashboardRouter(RouterConfig{Audit: audit})
	add := func(event, actor string, refs map[string]string) {
		audit.RecordAudit(context.Background(), AuditEvent{EventType: event, Actor: actor, PayloadRefs: refs})
	}
	add(AuditEventLogin, "0xop", nil)                                                                       // 1: never
	add(AuditEventReportPending, "system", map[string]string{"report_uid": "r1"})                           // 2: officer only
	add(AuditEventDeliveryDead, "outbox", map[string]string{"report_uid": "r2", "body": "x"})               // 3
	add("JOB_STATUS_CHANGED", "", map[string]string{"row_id": "7", "direction": "in", "status": "running"}) // 4: noise
	add("JOB_STATUS_CHANGED", "", map[string]string{"row_id": "7", "direction": "in", "status": "waiting_approval"})
	add(AuditEventHealthAlert, "health_monitor", map[string]string{"component": "llm", "alarm_state": "resolved"})
	add(AuditEventHealthAlert, "health_monitor", map[string]string{"component": "llm", "alarm_state": "firing"})
	add(AuditEventPeerRevoked, "0xOP", map[string]string{"peer": "0x1"})                              // 8: the operator's own action
	add(AuditEventApprovalReminder, "", map[string]string{"report_uid": "r1", "waiting_hours": "24"}) // 9: officer only

	op := notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications", 200)
	if kinds(op) != "health job delivery_failed" || op.Unread != 3 || op.Next != 0 {
		t.Fatalf("operator page = %+v", op)
	}
	if _, leaked := op.Notifications[2].Refs["body"]; leaked {
		t.Fatal("content key leaked")
	}
	if off := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications", 200); kinds(off) != "report_pending peer health job delivery_failed report_pending" {
		t.Fatalf("officer page = %s", kinds(off))
	}
	if aud := notifCall(t, dr, RoleAuditor, "0xaud", "GET", "/api/v1/notifications", 200); kinds(aud) != "health" {
		t.Fatalf("auditor page = %s", kinds(aud))
	}

	// Paging and read state, per wallet.
	first := notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications?limit=2", 200)
	if len(first.Notifications) != 2 || first.Next != 5 {
		t.Fatalf("first page = %+v", first)
	}
	if rest := notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications?limit=2&before=5", 200); kinds(rest) != "delivery_failed" || rest.Next != 0 {
		t.Fatalf("second page = %+v", rest)
	}
	notifCall(t, dr, RoleOperator, "0xop", "POST", "/api/v1/notifications/5/read", 200)
	if c := notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications/unread-count", 200); c.Unread != 2 {
		t.Fatalf("unread = %d", c.Unread)
	}
	// A row the caller cannot see cannot be marked.
	notifCall(t, dr, RoleOperator, "0xop", "POST", "/api/v1/notifications/2/read", 404)
	notifCall(t, dr, RoleOperator, "0xop", "POST", "/api/v1/notifications/x/read", 400)
	notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications?limit=0", 400)
	notifCall(t, dr, RoleOperator, "0xop", "POST", "/api/v1/notifications/read-all", 200)
	if c := notifCall(t, dr, RoleOperator, "0xop", "GET", "/api/v1/notifications/unread-count", 200); c.Unread != 0 {
		t.Fatalf("unread after read-all = %d", c.Unread)
	}
	if c := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications/unread-count", 200); c.Unread != 6 {
		t.Fatalf("officer unread = %d", c.Unread)
	}
}

func TestClearNotifications(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	dr := NewDashboardRouter(RouterConfig{Audit: audit})
	dead := func() {
		audit.RecordAudit(context.Background(), AuditEvent{EventType: AuditEventDeliveryDead, Actor: "outbox"})
	}
	for range 3 {
		dead()
	}
	audit.RecordAudit(context.Background(), AuditEvent{EventType: AuditEventReportPending, Actor: "system"}) // 4: officer only
	const list = "/api/v1/notifications"

	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list+"/2", 200)
	if p := notifCall(t, dr, RoleOperator, "0xop", "GET", list, 200); len(p.Notifications) != 2 || p.Unread != 2 || p.Notifications[0].ID != 3 {
		t.Fatalf("after clearing one = %+v", p)
	}
	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list+"/2", 404) // already gone
	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list+"/4", 404) // not visible
	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list, 400)
	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list+"?through=0", 400)

	// Clearing what is on screen keeps what arrived since, even when the
	// caller names an index that does not exist yet.
	notifCall(t, dr, RoleOperator, "0xop", "DELETE", list+"?through=999", 200)
	dead()
	if p := notifCall(t, dr, RoleOperator, "0xop", "GET", list, 200); len(p.Notifications) != 1 || p.Notifications[0].ID != 5 || p.Unread != 1 {
		t.Fatalf("after clear all = %+v", p)
	}
	// Another wallet keeps its list, and the audit log keeps every event.
	if p := notifCall(t, dr, RoleOperator, "0xop2", "GET", list, 200); len(p.Notifications) != 4 {
		t.Fatalf("other wallet = %+v", p)
	}
	if n := len(audit.Events()); n != 5 {
		t.Fatalf("audit has %d events", n)
	}
}

// Every notifiable event must also be live, or the bell stays stale.
func TestNotificationEventsAreLive(t *testing.T) {
	for event := range notificationKinds {
		if ResolveSSEEventType(event) == "" {
			t.Errorf("%s has no live event", event)
		}
	}
}

// FR-W5: in-panel notification preferences filter the notification feed live.
func TestNotificationsRespectPanelSettings(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	prefs := DefaultNotificationSettings()
	dr := NewDashboardRouter(RouterConfig{
		Audit:                audit,
		NotificationSettings: func() NotificationSettings { return prefs },
	})
	add := func(event, actor string, refs map[string]string) {
		audit.RecordAudit(context.Background(), AuditEvent{EventType: event, Actor: actor, PayloadRefs: refs})
	}
	add(AuditEventReportPending, "system", map[string]string{"report_uid": "r1"})
	add(AuditEventApprovalReminder, "system", map[string]string{"report_uid": "r1", "waiting_hours": "24"})
	add(AuditEventDeliveryDead, "outbox", map[string]string{"report_uid": "r2"})
	add(AuditEventHealthAlert, "health_monitor", map[string]string{"component": "llm", "alarm_state": "firing"})

	// All enabled -> officer sees all 4.
	all := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications", 200)
	if len(all.Notifications) != 4 || all.Unread != 4 {
		t.Fatalf("all enabled = %+v", all)
	}
	// Disable approval reminders -> 3 left (REPORT_PENDING stays, APPROVAL_REMINDER hidden).
	prefs.ApprovalReminders = false
	noRem := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications", 200)
	if len(noRem.Notifications) != 3 {
		t.Fatalf("no reminders = %+v", noRem)
	}
	// Disable deliveries & health -> only REPORT_PENDING remains.
	prefs.Deliveries = false
	prefs.Health = false
	onlyApp := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications", 200)
	if len(onlyApp.Notifications) != 1 || onlyApp.Notifications[0].Event != AuditEventReportPending {
		t.Fatalf("only approvals = %+v", onlyApp)
	}
	// Master switch off -> empty feed and 0 unread.
	prefs.PanelEnabled = false
	off := notifCall(t, dr, RoleOfficer, "0xoff", "GET", "/api/v1/notifications", 200)
	if len(off.Notifications) != 0 || off.Unread != 0 {
		t.Fatalf("panel disabled = %+v", off)
	}
}
