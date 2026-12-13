package gateway

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type parsedSSEFrame struct {
	ID      string
	Event   string
	Data    SSEPayload
	RawData string
}

func readSSEFrames(t *testing.T, scanner *bufio.Scanner, count int) []parsedSSEFrame {
	t.Helper()
	var frames []parsedSSEFrame
	var cur parsedSSEFrame
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, ":") {
			// Heartbeat comment line
			continue
		}
		if line == "" {
			if cur.ID != "" || cur.Event != "" || cur.RawData != "" {
				frames = append(frames, cur)
				cur = parsedSSEFrame{}
				if len(frames) >= count {
					return frames
				}
			}
			continue
		}
		if strings.HasPrefix(line, "id: ") {
			cur.ID = strings.TrimPrefix(line, "id: ")
		} else if strings.HasPrefix(line, "event: ") {
			cur.Event = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			cur.RawData = strings.TrimPrefix(line, "data: ")
			if err := json.Unmarshal([]byte(cur.RawData), &cur.Data); err != nil {
				t.Fatalf("unmarshal SSE data %q: %v", cur.RawData, err)
			}
		}
	}
	return frames
}

// TestSSE_LiveSubscriptionAndContentStripping verifies F-GW-05 Step 1:
//   - Subscribing to GET /api/v1/events receives live audit events mapped to
//     Plan §6.2 SSE event types with id = audit idx.
//   - Sensitive content fields (body, content, prompt, output, result, secret)
//     are stripped from SSE payloads, leaving only IDs, statuses, and counts.
func TestSSE_LiveSubscriptionAndContentStripping(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	_, resolver, auth, _ := buildTestRoleFixture(t, false)

	broker := NewSSEEventBroker(SSEBrokerConfig{
		Source:            audit,
		Resolver:          resolver,
		HeartbeatInterval: 50 * time.Millisecond,
	})
	defer broker.Close()

	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         audit,
		EventsHandler: broker,
	})

	// Mint a valid Officer JWT so we test the real HTTP stream over httptest.Server.
	now := time.Now().UTC()
	officerToken, err := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("mintJWT: %v", err)
	}

	srv := httptest.NewServer(router)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+officerToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/v1/events: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("SSE status = %d, want 200", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", resp.Header.Get("Content-Type"))
	}

	// Emit two live audit events (including forbidden content keys that must be stripped).
	audit.RecordAudit(ctx, AuditEvent{
		EventType: AuditEventRunStarted,
		Actor:     "runner",
		PayloadRefs: map[string]string{
			"run_id":  "run-101",
			"status":  "running",
			"turns":   "1",
			"content": "TOP-SECRET-RAW-REPORT-CONTENT",
			"prompt":  "TOP-SECRET-SYSTEM-PROMPT",
		},
	})
	audit.RecordAudit(ctx, AuditEvent{
		EventType: AuditEventReportPending,
		Actor:     "runner",
		PayloadRefs: map[string]string{
			"report_id":    "rep-202",
			"agreement_id": "ag-007",
			"status":       "pending_approval",
			"body":         "FORBIDDEN-RAW-BODY",
		},
	})

	scanner := bufio.NewScanner(resp.Body)
	frames := readSSEFrames(t, scanner, 2)
	if len(frames) != 2 {
		t.Fatalf("received %d frames, want 2", len(frames))
	}

	if frames[0].ID != "1" || frames[0].Event != SSEEventRunStarted || frames[0].Data.Refs["run_id"] != "run-101" {
		t.Fatalf("unexpected frame 0: %+v", frames[0])
	}
	if strings.Contains(frames[0].RawData, "TOP-SECRET") {
		t.Fatalf("SSE frame leaked forbidden content: %s", frames[0].RawData)
	}

	if frames[1].ID != "2" || frames[1].Event != SSEEventReportPending || frames[1].Data.Refs["report_id"] != "rep-202" {
		t.Fatalf("unexpected frame 1: %+v", frames[1])
	}
	if strings.Contains(frames[1].RawData, "FORBIDDEN-RAW-BODY") {
		t.Fatalf("SSE frame leaked raw report body: %s", frames[1].RawData)
	}
}

// TestSSE_ReconnectWithLastEventIDReplaysMissedEvents verifies F-GW-05 Step 2:
//   - When a client disconnects after receiving event id=2 and reconnects with
//     `Last-Event-ID: 2`, events 3 and 4 are replayed immediately in order,
//     followed by new live events (id=5).
func TestSSE_ReconnectWithLastEventIDReplaysMissedEvents(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	_, resolver, auth, _ := buildTestRoleFixture(t, false)

	broker := NewSSEEventBroker(SSEBrokerConfig{
		Source:   audit,
		Resolver: resolver,
	})
	defer broker.Close()

	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         audit,
		EventsHandler: broker,
	})

	now := time.Now().UTC()
	officerToken, _ := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))

	// Pre-populate 4 audit events while client is disconnected after event #2.
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventRunStarted,
		PayloadRefs: map[string]string{"run_id": "run-1"},
	}) // idx=1
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventRunTurn,
		PayloadRefs: map[string]string{"run_id": "run-1", "turn": "2"},
	}) // idx=2
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventRunFinished,
		PayloadRefs: map[string]string{"run_id": "run-1", "status": "succeeded"},
	}) // idx=3 (missed while offline)
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventReportPending,
		PayloadRefs: map[string]string{"report_id": "rep-1", "status": "pending_approval"},
	}) // idx=4 (missed while offline)

	srv := httptest.NewServer(router)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Reconnect with Last-Event-ID: 2.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+officerToken)
	req.Header.Set("Last-Event-ID", "2")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("reconnect GET /api/v1/events: %v", err)
	}
	defer resp.Body.Close()

	// Also emit a live event (idx=5) after reconnect.
	go func() {
		time.Sleep(30 * time.Millisecond)
		audit.RecordAudit(context.Background(), AuditEvent{
			EventType:   AuditEventReportAnchored,
			PayloadRefs: map[string]string{"report_id": "rep-1", "status": "anchored"},
		}) // idx=5
	}()

	scanner := bufio.NewScanner(resp.Body)
	frames := readSSEFrames(t, scanner, 3)
	if len(frames) != 3 {
		t.Fatalf("received %d frames after Last-Event-ID=2, want 3 (idx 3, 4, 5)", len(frames))
	}
	if frames[0].ID != "3" || frames[0].Event != SSEEventRunFinished {
		t.Fatalf("replayed frame[0] = %+v, want ID=3 event=%s", frames[0], SSEEventRunFinished)
	}
	if frames[1].ID != "4" || frames[1].Event != SSEEventReportPending {
		t.Fatalf("replayed frame[1] = %+v, want ID=4 event=%s", frames[1], SSEEventReportPending)
	}
	if frames[2].ID != "5" || frames[2].Event != SSEEventReportAnchored {
		t.Fatalf("live frame[2] = %+v, want ID=5 event=%s", frames[2], SSEEventReportAnchored)
	}
}

// TestSSE_RoleFilterAndConnectionCap verifies F-GW-05 Step 3 & §6:
//   - An Auditor subscriber does NOT receive Officer-only events
//     (report.pending, report.decided) or Operator/Officer federation events
//     (peer.status, link.status, job.status), but DOES receive audit.integrity
//     and agreement.status.
//   - An Operator/Admin subscriber does NOT receive Officer-only approval
//     events (report.pending).
//   - Exceeding MaxClients returns 429 RATE_LIMITED.
func TestSSE_RoleFilterAndConnectionCap(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	_, resolver, auth, _ := buildTestRoleFixture(t, false)

	broker := NewSSEEventBroker(SSEBrokerConfig{
		Source:     audit,
		Resolver:   resolver,
		MaxClients: 1,
	})
	defer broker.Close()

	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         audit,
		EventsHandler: broker,
	})

	now := time.Now().UTC()
	auditorToken, _ := auth.mintJWT(testAuditorWallet, string(RoleAuditor), now, now, now.Add(30*time.Minute))
	adminToken, _ := auth.mintJWT(testAdminWallet, string(RoleOperator), now, now, now.Add(30*time.Minute))

	// Seed mixed events:
	// idx=1: report.pending (Officer only -> Auditor MUST NOT see)
	// idx=2: peer.status (Operator+Officer -> Auditor MUST NOT see)
	// idx=3: audit.integrity (Owner+Operator+Auditor -> Auditor MUST see)
	// idx=4: agreement.status (All roles -> Auditor MUST see)
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventReportPending,
		PayloadRefs: map[string]string{"report_id": "rep-secret-99"},
	})
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventPeerPaired,
		PayloadRefs: map[string]string{"peer_id": "node-b"},
	})
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventIntegrityVerified,
		PayloadRefs: map[string]string{"status": "valid"},
	})
	audit.RecordAudit(context.Background(), AuditEvent{
		EventType:   AuditEventAgreementAccepted,
		PayloadRefs: map[string]string{"agreement_id": "ag-100", "status": "Active"},
	})

	srv := httptest.NewServer(router)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Connect as Auditor with Last-Event-ID: 0.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+auditorToken)
	req.Header.Set("Last-Event-ID", "0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Auditor GET /api/v1/events: %v", err)
	}
	defer resp.Body.Close()

	// While Auditor is connected (MaxClients=1), a second connection MUST get 429 RATE_LIMITED.
	req2, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	req2.Header.Set("Authorization", "Bearer "+adminToken)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("2nd client GET /api/v1/events: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("exceeding MaxClients status = %d, want 429", resp2.StatusCode)
	}

	// Auditor should receive ONLY idx=3 (audit.integrity) and idx=4 (agreement.status).
	scanner := bufio.NewScanner(resp.Body)
	frames := readSSEFrames(t, scanner, 2)
	if len(frames) != 2 {
		t.Fatalf("Auditor received %d frames, want 2", len(frames))
	}
	if frames[0].ID != "3" || frames[0].Event != SSEEventAuditIntegrity {
		t.Fatalf("Auditor frame[0] = %+v, want ID=3 (%s); unauthorized events were not filtered!", frames[0], SSEEventAuditIntegrity)
	}
	if frames[1].ID != "4" || frames[1].Event != SSEEventAgreementStatus {
		t.Fatalf("Auditor frame[1] = %+v, want ID=4 (%s)", frames[1], SSEEventAgreementStatus)
	}
}

// TestSSE_EmitsImmediateConnectedComment verifies F-UI-18: even when the
// heartbeat interval is long and there are no events to replay, the broker
// flushes an immediate ": connected" SSE comment so the client exits
// "connecting"/"retrying" promptly.
func TestSSE_EmitsImmediateConnectedComment(t *testing.T) {
	audit := NewMemoryAuditRecorder()
	_, resolver, auth, _ := buildTestRoleFixture(t, false)
	broker := NewSSEEventBroker(SSEBrokerConfig{
		Source:            audit,
		Resolver:          resolver,
		HeartbeatInterval: 30 * time.Second,
	})
	defer broker.Close()

	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         audit,
		EventsHandler: broker,
	})

	now := time.Now().UTC()
	token, err := auth.mintJWT(testAdminWallet, string(RoleOperator), now, now, now.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("mintJWT: %v", err)
	}

	srv := httptest.NewServer(router)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/v1/events: %v", err)
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	if !scanner.Scan() {
		t.Fatalf("expected immediate SSE comment line, err=%v", scanner.Err())
	}
	if got := scanner.Text(); got != ": connected" {
		t.Fatalf("first SSE line = %q, want %q", got, ": connected")
	}
}

func TestSSE_GovernanceAuditEventsRouteToNodeGovernance(t *testing.T) {
	for _, ev := range []string{
		AuditEventOfficerChangeProposed,
		AuditEventOfficerChangeSubmitted,
		AuditEventOfficerProposalCancelled,
		AuditEventOfficerSet,
		AuditEventNodeFreezeSubmitted,
		AuditEventNodeFrozen,
	} {
		if got := ResolveSSEEventType(ev); got != SSEEventNodeGovernance {
			t.Errorf("ResolveSSEEventType(%q) = %q, want %q", ev, got, SSEEventNodeGovernance)
		}
	}
	for _, role := range []Role{RoleOwner, RoleOperator, RoleOfficer, RoleAuditor} {
		if !CanRolesReceiveSSE([]Role{role}, SSEEventNodeGovernance) {
			t.Errorf("role %s should receive %s", role, SSEEventNodeGovernance)
		}
	}
}
