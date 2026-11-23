package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/notify"
)

// TestFGW10_GatewayApprovalPushNotifierZeroDataAndJWTFetchFlow tests the full
// F-GW-10 node flow:
//  1. Officer registers device_id (F-MOB-01).
//  2. ApprovalPushNotifier triggers an approval_pending notification (and
//     F-DLV-01 reminder).
//  3. The FCM endpoint receives ONLY {"type":"approval_pending","count":N} —
//     zero report content, summary, or sentinel strings.
//  4. STATUS_MESSAGE_SENT is recorded in the node's audit trail.
//  5. The Officer device fetches the actual pending approvals from the node's
//     /api/v1/approvals endpoint using its short-lived JWT.
func TestFGW10_GatewayApprovalPushNotifierZeroDataAndJWTFetchFlow(t *testing.T) {
	var wireBodies []string
	fcmMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		wireBodies = append(wireBodies, string(raw))
		w.WriteHeader(http.StatusOK)
	}))
	defer fcmMock.Close()

	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	sender := notify.NewFCMSender(notify.FCMSenderConfig{
		Endpoint:         fcmMock.URL,
		ServerKey:        "fcm-env-secret-key",
		ReminderInterval: 10 * time.Minute,
		HTTPClient:       fcmMock.Client(),
		NowFunc:          func() time.Time { return now },
	})

	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	notifier := NewApprovalPushNotifier(sender, auditRec)

	// Step 1: Officer registers device_id via HandleRegisterDevice.
	regBody := `{"device_id":"android-officer-dev-01","fcm_token":"fcm-device-tok-99"}`
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/register", bytes.NewBufferString(regBody))
	regReq = regReq.WithContext(WithAuthClaims(regReq.Context(), &AuthClaims{
		Wallet:   testOfficerWallet,
		Role:     string(RoleOfficer),
		NodeAddr: testNodeOperatorWallet,
	}))
	regRec := httptest.NewRecorder()
	notifier.HandleRegisterDevice(regRec, regReq)
	if regRec.Code != http.StatusOK {
		t.Fatalf("HandleRegisterDevice status = %d, body = %s", regRec.Code, regRec.Body.String())
	}

	// Step 2: Trigger push notification for 2 pending reports.
	delivered, err := notifier.NotifyApprovalPending(context.Background(), testOfficerWallet, 2)
	if err != nil || delivered != 1 {
		t.Fatalf("NotifyApprovalPending: delivered=%d err=%v", delivered, err)
	}
	if len(wireBodies) != 1 {
		t.Fatalf("expected 1 push delivered, got %d", len(wireBodies))
	}

	// Verify strict zero-content payload on the wire.
	if err := notify.ValidateZeroDataBody([]byte(wireBodies[0])); err != nil {
		t.Fatalf("ValidateZeroDataBody failed on %s: %v", wireBodies[0], err)
	}
	if wireBodies[0] != `{"type":"approval_pending","count":2}` {
		t.Fatalf("unexpected push payload: %s", wireBodies[0])
	}

	// Step 3: Advance clock by 11 minutes and verify F-DLV-01 reminder push.
	now = now.Add(11 * time.Minute)
	remSent, remDelivered, err := notifier.MaybeSendReminder(context.Background(), 2)
	if err != nil || !remSent || remDelivered != 1 {
		t.Fatalf("MaybeSendReminder failed: sent=%v delivered=%d err=%v", remSent, remDelivered, err)
	}
	if len(wireBodies) != 2 || wireBodies[1] != `{"type":"approval_pending","count":2}` {
		t.Fatalf("unexpected reminder payload: %v", wireBodies)
	}

	// Step 4: Verify STATUS_MESSAGE_SENT audit events were recorded without secrets.
	events := auditRec.Events()
	statusEvents := 0
	for _, ev := range events {
		if ev.EventType == AuditEventStatusMessageSent {
			statusEvents++
			if ev.PayloadRefs["type"] != notify.PushTypeApprovalPending {
				t.Fatalf("unexpected audit payload refs: %+v", ev.PayloadRefs)
			}
		}
	}
	if statusEvents != 2 {
		t.Fatalf("expected 2 STATUS_MESSAGE_SENT audit events, got %d", statusEvents)
	}

	// Step 5: Officer device uses its JWT to fetch the actual pending reports
	// from the node's /api/v1/approvals endpoint.
	router := NewDashboardRouter(RouterConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    auditRec,
	})
	officerJWT, err := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(15*time.Minute))
	if err != nil {
		t.Fatalf("mintJWT: %v", err)
	}
	fetchReq := httptest.NewRequest(http.MethodGet, "/api/v1/approvals", nil)
	fetchReq.Header.Set("Authorization", "Bearer "+officerJWT)
	fetchRec := httptest.NewRecorder()
	router.ServeHTTP(fetchRec, fetchReq)
	if fetchRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/approvals with Officer JWT status = %d, body = %s", fetchRec.Code, fetchRec.Body.String())
	}
	var approvalsResp map[string]any
	if err := json.Unmarshal(fetchRec.Body.Bytes(), &approvalsResp); err != nil {
		t.Fatalf("decode /api/v1/approvals: %v", err)
	}
	if _, ok := approvalsResp["items"]; !ok && !strings.Contains(fetchRec.Body.String(), "items") {
		t.Fatalf("expected items in /api/v1/approvals response, got %s", fetchRec.Body.String())
	}
}
