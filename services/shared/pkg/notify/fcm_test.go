package notify

import (
	"context"
	"encoding/json"
	"golang.org/x/oauth2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestFCM_DeliversToTestDeviceAndWebPushFallback verifies
// F-GW-10 Step 1:
//   - Device registration with device_id (F-MOB-01)
//   - FCM push delivery to the test device
//   - B-plan Web Push fallback when FCM is not configured or fails
//   - F-DLV-01 reminder cadence (MaybeSendReminder)
func TestFCM_DeliversToTestDeviceAndWebPushFallback(t *testing.T) {
	var (
		mu          sync.Mutex
		received    []string
		deviceIDs   []string
		authHeaders []string
	)
	fcmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, string(raw))
		deviceIDs = append(deviceIDs, r.Header.Get("X-Embassy-Device-Id"))
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":1}`))
	}))
	defer fcmSrv.Close()

	// Load credentials from a temporary file via EMBASSY_FCM_CREDENTIALS_FILE (§16.3).
	credFile := filepath.Join(t.TempDir(), "fcm-creds.json")
	if err := os.WriteFile(credFile, []byte(`{"server_key":"test-fcm-secret-key"}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv(EnvEmbassyFCMCredentialsFile, credFile)
	t.Setenv(EnvEmbassyFCMEndpoint, fcmSrv.URL)

	now := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	cfg := LoadFCMSenderConfigFromEnv()
	cfg.HTTPClient = fcmSrv.Client()
	cfg.ReminderInterval = 15 * time.Minute
	cfg.NowFunc = func() time.Time { return now }

	sender := NewFCMSender(cfg)

	const officerWallet = "0x3333333333333333333333333333333333333333"
	if err := sender.RegisterDevice(DeviceRegistration{
		DeviceID: "mob-device-001",
		Wallet:   officerWallet,
		FCMToken: "fcm-tok-abc",
	}); err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}

	n, err := sender.SendApprovalPending(context.Background(), officerWallet, 3)
	if err != nil || n != 1 {
		t.Fatalf("SendApprovalPending: n=%d err=%v", n, err)
	}

	mu.Lock()
	if len(received) != 1 {
		t.Fatalf("expected 1 push received, got %d", len(received))
	}
	gotBody := received[0]
	gotDevice := deviceIDs[0]
	gotAuth := authHeaders[0]
	mu.Unlock()

	if gotDevice != "mob-device-001" {
		t.Fatalf("X-Embassy-Device-Id = %q, want mob-device-001", gotDevice)
	}
	if gotAuth != "key=test-fcm-secret-key" {
		t.Fatalf("Authorization = %q, want key=test-fcm-secret-key", gotAuth)
	}
	if gotBody != `{"type":"approval_pending","count":3}` {
		t.Fatalf("push body = %s, want exact {\"type\":\"approval_pending\",\"count\":3}", gotBody)
	}

	// Verify F-DLV-01 reminder cadence: immediate call with same count is not due.
	sent, _, err := sender.MaybeSendReminder(context.Background(), 3)
	if err != nil || sent {
		t.Fatalf("expected reminder not due before 15m, sent=%v err=%v", sent, err)
	}
	// Advance clock by 16 minutes -> reminder fires.
	now = now.Add(16 * time.Minute)
	sent, n, err = sender.MaybeSendReminder(context.Background(), 3)
	if err != nil || !sent || n != 1 {
		t.Fatalf("expected reminder to fire after 16m, sent=%v n=%d err=%v", sent, n, err)
	}

	// Verify B-plan Web Push fallback when FCM server key is absent (§6 Risk mitigation).
	var webPushBodies []string
	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		webPushBodies = append(webPushBodies, string(raw))
		w.WriteHeader(http.StatusCreated)
	}))
	defer webPushSrv.Close()

	fallbackSender := NewFCMSender(FCMSenderConfig{
		ServerKey:          "", // No Google/FCM account
		WebPushFallbackURL: webPushSrv.URL,
		HTTPClient:         webPushSrv.Client(),
	})
	if err := fallbackSender.RegisterDevice(DeviceRegistration{
		DeviceID: "web-device-002",
		Wallet:   officerWallet,
	}); err != nil {
		t.Fatalf("RegisterDevice fallback: %v", err)
	}
	if n, err := fallbackSender.SendApprovalPending(context.Background(), officerWallet, 1); err != nil || n != 1 {
		t.Fatalf("WebPush B-plan fallback failed: n=%d err=%v", n, err)
	}
	if len(webPushBodies) != 1 || webPushBodies[0] != `{"type":"approval_pending","count":1}` {
		t.Fatalf("unexpected B-plan Web Push payload: %v", webPushBodies)
	}
}

// TestFCM_ZeroContentPayloadInvariant verifies F-GW-10 Step 2:
//   - The payload sent over the wire contains ONLY {"type":"approval_pending","count":N}
//   - ValidateZeroDataBody rejects any JSON containing report_id, summary,
//     content, tool_calls, agreement_id, sentinel strings, or extra keys.
func TestFCM_ZeroContentPayloadInvariant(t *testing.T) {
	var wirePayloads [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		wirePayloads = append(wirePayloads, raw)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sender := NewFCMSender(FCMSenderConfig{
		Endpoint:   srv.URL,
		ServerKey:  "node-env-only-key",
		HTTPClient: srv.Client(),
	})
	_ = sender.RegisterDevice(DeviceRegistration{
		DeviceID: "officer-phone-1",
		Wallet:   "0x3333333333333333333333333333333333333333",
		FCMToken: "tok-1",
	})

	if _, err := sender.SendApprovalPending(context.Background(), "", 5); err != nil {
		t.Fatalf("SendApprovalPending: %v", err)
	}
	if len(wirePayloads) != 1 {
		t.Fatalf("expected 1 wire payload, got %d", len(wirePayloads))
	}

	raw := wirePayloads[0]
	if err := ValidateZeroDataBody(raw); err != nil {
		t.Fatalf("ValidateZeroDataBody failed on wire payload %s: %v", string(raw), err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(decoded) != 2 || decoded["type"] != "approval_pending" || decoded["count"] != float64(5) {
		t.Fatalf("wire payload violated zero-data contract: %v", decoded)
	}

	// Negative tests: any extra report data, sentinel string, or wrong type must fail ValidateZeroDataBody.
	forbiddenPayloads := []string{
		`{"type":"approval_pending","count":1,"report_id":"rep-001"}`,
		`{"type":"approval_pending","count":1,"summary":"SENTINEL-PII-TCKN-12345678901"}`,
		`{"type":"approval_pending","count":1,"agreement_id":"ag-0007"}`,
		`{"type":"approval_pending","count":1,"content":{"stock":42}}`,
		`{"type":"report_ready","count":1}`,
		`{"type":"approval_pending","count":0}`,
	}
	for _, bad := range forbiddenPayloads {
		if err := ValidateZeroDataBody([]byte(bad)); err == nil {
			t.Fatalf("expected ValidateZeroDataBody to reject forbidden payload: %s", bad)
		}
		if strings.Contains(string(raw), "SENTINEL") || strings.Contains(string(raw), "report_id") {
			t.Fatalf("wire payload leaked report data: %s", string(raw))
		}
	}
}

func TestFCMV1SendsOnlyTypeAndCountWithOAuth(t *testing.T) {
	requests := make(chan map[string]any, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" ||
			r.URL.Path != "/v1/projects/test-project/messages:send" {
			http.Error(w, "bad OAuth request", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		requests <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sender := NewFCMSender(FCMSenderConfig{
		Endpoint:    server.URL + "/v1/projects/test-project/messages:send",
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	})
	if err := sender.RegisterDevice(DeviceRegistration{DeviceID: "test", Wallet: "0xabcdef", FCMToken: "device-token"}); err != nil {
		t.Fatal(err)
	}
	sent, err := sender.SendApprovalPending(context.Background(), "0xabcdef", 3)
	if err != nil || sent != 1 {
		t.Fatalf("send returned %d, %v", sent, err)
	}
	want := `{"message":{"data":{"count":"3","type":"approval_pending"},"token":"device-token"}}`
	got, err := json.Marshal(<-requests)
	if err != nil || string(got) != want {
		t.Fatalf("unexpected FCM v1 payload %s, %v", got, err)
	}
}

func TestFCM_SendTestApprovalPendingZeroDataAndErrors(t *testing.T) {
	requests := make(chan map[string]any, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	sender := NewFCMSender(FCMSenderConfig{
		Endpoint:    server.URL + "/v1/projects/test-project/messages:send",
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	})
	if err := sender.SendTestApprovalPending(context.Background(), "unknown-dev"); err != ErrInvalidDeviceID {
		t.Fatalf("unknown device err = %v, want ErrInvalidDeviceID", err)
	}
	if err := sender.RegisterDevice(DeviceRegistration{
		DeviceID: "pixel-test-01",
		Wallet:   "0xabcdef",
		FCMToken: "fcm-tok-test",
	}); err != nil {
		t.Fatal(err)
	}
	if err := sender.SendTestApprovalPending(context.Background(), "pixel-test-01"); err != nil {
		t.Fatalf("SendTestApprovalPending: %v", err)
	}
	want := `{"message":{"data":{"count":"1","type":"approval_pending"},"token":"fcm-tok-test"}}`
	got, err := json.Marshal(<-requests)
	if err != nil || string(got) != want {
		t.Fatalf("unexpected test push payload %s, %v", got, err)
	}

	unconfigured := NewFCMSender(FCMSenderConfig{})
	_ = unconfigured.RegisterDevice(DeviceRegistration{
		DeviceID: "pixel-no-fcm",
		Wallet:   "0xabcdef",
		FCMToken: "fcm-tok-2",
	})
	if err := unconfigured.SendTestApprovalPending(context.Background(), "pixel-no-fcm"); err != ErrFCMNotConfigured {
		t.Fatalf("unconfigured err = %v, want ErrFCMNotConfigured", err)
	}
}
