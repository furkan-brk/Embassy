package gateway

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/notify"
)

func generateTestCertPEM(t *testing.T) ([]byte, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: "embassy-test.local"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	sum := sha256.Sum256(der)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return pemBytes, hex.EncodeToString(sum[:])
}

func TestCertSHA256FromFileAndNormalize(t *testing.T) {
	pemBytes, wantPin := generateTestCertPEM(t)
	certPath := filepath.Join(t.TempDir(), "node.crt")
	if err := os.WriteFile(certPath, pemBytes, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}

	got, err := CertSHA256FromFile(certPath)
	if err != nil {
		t.Fatalf("CertSHA256FromFile: %v", err)
	}
	if got != wantPin {
		t.Fatalf("cert pin = %q, want %q", got, wantPin)
	}

	// Colon-separated uppercase with sha256: prefix normalizes to the same lowercase 64-hex pin.
	var colonParts []string
	for i := 0; i < len(wantPin); i += 2 {
		colonParts = append(colonParts, strings.ToUpper(wantPin[i:i+2]))
	}
	formatted := "SHA256:" + strings.Join(colonParts, ":")
	if norm := NormalizeCertSHA256(formatted); norm != wantPin {
		t.Fatalf("NormalizeCertSHA256(%q) = %q, want %q", formatted, norm, wantPin)
	}
	if norm := NormalizeCertSHA256("not-a-valid-pin"); norm != "" {
		t.Fatalf("expected invalid pin to normalize empty, got %q", norm)
	}
}

func TestDevicePairing_FullLifecycleAndImmediateRevocation(t *testing.T) {
	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	auth.SetClock(func() time.Time { return now })

	_, certPin := generateTestCertPEM(t)
	stateFile := filepath.Join(t.TempDir(), "node", "paired_devices.json")
	push := NewApprovalPushNotifier(nil, auditRec)
	mgr, err := NewDevicePairingManager(DevicePairingConfig{
		Auth:       auth,
		Resolver:   resolver,
		Push:       push,
		Audit:      auditRec,
		NodeAddr:   testNodeOperatorWallet,
		NodeURL:    "https://node.embassy.local:8443",
		CertSHA256: certPin,
		StateFile:  stateFile,
		NowFunc:    func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewDevicePairingManager: %v", err)
	}
	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         auditRec,
		PushNotifier:  push,
		DevicePairing: mgr,
	})

	officerJWT, err := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("mintJWT: %v", err)
	}

	// 1. Officer generates a 5-minute single-use QR pairing code.
	codeReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/code", strings.NewReader(`{"label":"Pixel 9 Pro"}`))
	codeReq.Header.Set("Authorization", "Bearer "+officerJWT)
	codeRec := httptest.NewRecorder()
	router.ServeHTTP(codeRec, codeReq)
	if codeRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/devices/pair/code status = %d, body = %s", codeRec.Code, codeRec.Body.String())
	}
	var codeResp struct {
		Code       string `json:"code"`
		ExpiresAt  int64  `json:"expires_at"`
		TTLSeconds int    `json:"ttl_seconds"`
		NodeURL    string `json:"node_url"`
		CertSHA256 string `json:"cert_sha256"`
		NodeAddr   string `json:"node_addr"`
		QRURI      string `json:"qr_uri"`
	}
	if err := json.NewDecoder(codeRec.Body).Decode(&codeResp); err != nil {
		t.Fatalf("decode pair code response: %v", err)
	}
	if len(codeResp.Code) != 32 || codeResp.TTLSeconds != 300 {
		t.Fatalf("unexpected code/ttl: %+v", codeResp)
	}
	if codeResp.CertSHA256 != certPin || codeResp.NodeURL != "https://node.embassy.local:8443" {
		t.Fatalf("unexpected url/pin: %+v", codeResp)
	}
	parsedURI, err := url.Parse(codeResp.QRURI)
	if err != nil || parsedURI.Scheme != "embassy" || parsedURI.Host != "pair" {
		t.Fatalf("invalid qr_uri: %q (%v)", codeResp.QRURI, err)
	}
	q := parsedURI.Query()
	if q.Get("url") != codeResp.NodeURL || q.Get("code") != codeResp.Code || q.Get("pin") != certPin {
		t.Fatalf("qr_uri query mismatch: %s", codeResp.QRURI)
	}

	// 2. Unauthenticated mobile client redeems the single-use code.
	redeemBody := `{"code":"` + codeResp.Code + `","device_id":"android-pixel-9","device_name":"Pixel 9 Pro","platform":"android"}`
	redeemReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem", strings.NewReader(redeemBody))
	redeemRec := httptest.NewRecorder()
	router.ServeHTTP(redeemRec, redeemReq)
	if redeemRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/devices/pair/redeem status = %d, body = %s", redeemRec.Code, redeemRec.Body.String())
	}
	var redeemResp struct {
		DeviceID string `json:"device_id"`
		Wallet   string `json:"wallet"`
		Role     string `json:"role"`
		Token    string `json:"token"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(redeemRec.Body).Decode(&redeemResp); err != nil {
		t.Fatalf("decode redeem response: %v", err)
	}
	if redeemResp.DeviceID != "android-pixel-9" || redeemResp.Status != "paired" || redeemResp.Token == "" {
		t.Fatalf("unexpected redeem resp: %+v", redeemResp)
	}

	// 3. Replaying the same single-use pairing code MUST fail with 401 PAIR_CODE_INVALID.
	replayReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem", strings.NewReader(redeemBody))
	replayRec := httptest.NewRecorder()
	router.ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusUnauthorized {
		t.Fatalf("replay status = %d, want 401; body=%s", replayRec.Code, replayRec.Body.String())
	}
	var errBody ErrorBody
	_ = json.NewDecoder(replayRec.Body).Decode(&errBody)
	if errBody.Code != ErrCodePairCodeInvalid {
		t.Fatalf("replay error code = %q, want %s", errBody.Code, ErrCodePairCodeInvalid)
	}

	// 4. Device JWT accesses Officer approvals and lists itself in GET /api/v1/devices.
	appReq := httptest.NewRequest(http.MethodGet, "/api/v1/approvals", nil)
	appReq.Header.Set("Authorization", "Bearer "+redeemResp.Token)
	appRec := httptest.NewRecorder()
	router.ServeHTTP(appRec, appReq)
	if appRec.Code != http.StatusOK {
		t.Fatalf("device GET /api/v1/approvals status = %d, body = %s", appRec.Code, appRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil)
	listReq.Header.Set("Authorization", "Bearer "+officerJWT)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/devices status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Devices      []PairedDeviceRecord `json:"devices"`
		ActiveCount  int                  `json:"active_count"`
		RevokedCount int                  `json:"revoked_count"`
	}
	_ = json.NewDecoder(listRec.Body).Decode(&listResp)
	if listResp.ActiveCount != 1 || len(listResp.Devices) != 1 || listResp.Devices[0].DeviceID != "android-pixel-9" {
		t.Fatalf("unexpected device list: %+v", listResp)
	}
	if len(push.ListDevices(testOfficerWallet)) != 1 {
		t.Fatalf("expected device registered in push notifier")
	}

	// 5. Officer revokes device_id -> immediately invalidates JWT & removes push registration.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/android-pixel-9", nil)
	delReq.Header.Set("Authorization", "Bearer "+officerJWT)
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/v1/devices/android-pixel-9 status = %d, body = %s", delRec.Code, delRec.Body.String())
	}
	if len(push.ListDevices(testOfficerWallet)) != 0 {
		t.Fatalf("expected device removed from push notifier after revoke")
	}

	// 6. Revoked device's existing JWT is rejected IMMEDIATELY with 401 DEVICE_REVOKED.
	revokedAppReq := httptest.NewRequest(http.MethodGet, "/api/v1/approvals", nil)
	revokedAppReq.Header.Set("Authorization", "Bearer "+redeemResp.Token)
	revokedAppRec := httptest.NewRecorder()
	router.ServeHTTP(revokedAppRec, revokedAppReq)
	if revokedAppRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked device GET /api/v1/approvals status = %d, want 401; body=%s", revokedAppRec.Code, revokedAppRec.Body.String())
	}
	var revokedErr ErrorBody
	_ = json.NewDecoder(revokedAppRec.Body).Decode(&revokedErr)
	if revokedErr.Code != ErrCodeDeviceRevoked {
		t.Fatalf("revoked error code = %q, want %s", revokedErr.Code, ErrCodeDeviceRevoked)
	}

	// Refresh with revoked device JWT must also return 401 DEVICE_REVOKED.
	refReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	refReq.Header.Set("Authorization", "Bearer "+redeemResp.Token)
	refRec := httptest.NewRecorder()
	router.ServeHTTP(refRec, refReq)
	if refRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked device refresh status = %d, want 401", refRec.Code)
	}

	// 7. Persistence across restart preserves revocation state.
	reloaded, err := NewDevicePairingManager(DevicePairingConfig{
		StateFile: stateFile,
		NowFunc:   func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("reload DevicePairingManager: %v", err)
	}
	if !reloaded.IsDeviceRevoked("android-pixel-9") {
		t.Fatal("expected revoked device to remain revoked after restart reload")
	}

	// 8. Audit trail contains DEVICE_PAIR_CODE_CREATED, DEVICE_PAIRED, DEVICE_REVOKED and NEVER the raw code.
	var sawCreated, sawPaired, sawRevoked bool
	for _, ev := range auditRec.Events() {
		for _, v := range ev.PayloadRefs {
			if v == codeResp.Code {
				t.Fatalf("audit event %s leaked raw pairing code!", ev.EventType)
			}
		}
		switch ev.EventType {
		case AuditEventDevicePairCodeCreated:
			sawCreated = true
		case AuditEventDevicePaired:
			sawPaired = true
		case AuditEventDeviceRevoked:
			sawRevoked = true
		}
	}
	if !sawCreated || !sawPaired || !sawRevoked {
		t.Fatalf("missing audit events: created=%v paired=%v revoked=%v", sawCreated, sawPaired, sawRevoked)
	}
}

func TestDevicePairing_CodeExpiresAfterFiveMinutes(t *testing.T) {
	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	now := time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC)
	auth.SetClock(func() time.Time { return now })

	mgr, err := NewDevicePairingManager(DevicePairingConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    auditRec,
		NowFunc:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewDevicePairingManager: %v", err)
	}
	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         auditRec,
		DevicePairing: mgr,
	})
	officerJWT, _ := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/code", nil)
	req.Header.Set("Authorization", "Bearer "+officerJWT)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var codeResp struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&codeResp)

	// Advance clock past the 5-minute TTL.
	now = now.Add(DefaultPairCodeTTL + time.Second)
	redeemReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem",
		bytes.NewBufferString(`{"code":"`+codeResp.Code+`","device_id":"late-phone"}`))
	redeemRec := httptest.NewRecorder()
	router.ServeHTTP(redeemRec, redeemReq)
	if redeemRec.Code != http.StatusUnauthorized {
		t.Fatalf("expired code status = %d, want 401; body=%s", redeemRec.Code, redeemRec.Body.String())
	}
	var errBody ErrorBody
	_ = json.NewDecoder(redeemRec.Body).Decode(&errBody)
	if errBody.Code != ErrCodePairCodeInvalid {
		t.Fatalf("expired error code = %q, want %s", errBody.Code, ErrCodePairCodeInvalid)
	}
}

func TestDevicePairing_OfficerScopingAndAdminOversight(t *testing.T) {
	proj, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	secondOfficer := "0x9999999999999999999999999999999999999999"
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, secondOfficer, true); err != nil {
		t.Fatalf("SetFinalizedOfficer: %v", err)
	}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	auth.SetClock(func() time.Time { return now })

	mgr, _ := NewDevicePairingManager(DevicePairingConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    auditRec,
		NowFunc:  func() time.Time { return now },
	})
	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         auditRec,
		DevicePairing: mgr,
	})
	officer1JWT, _ := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))
	officer2JWT, _ := auth.mintJWT(secondOfficer, string(RoleOfficer), now, now, now.Add(30*time.Minute))
	adminJWT, _ := auth.mintJWT(testAdminWallet, string(RoleOperator), now, now, now.Add(30*time.Minute))

	// Officer 1 creates code & pairs a device.
	cReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/code", nil)
	cReq.Header.Set("Authorization", "Bearer "+officer1JWT)
	cRec := httptest.NewRecorder()
	router.ServeHTTP(cRec, cReq)
	var cResp struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(cRec.Body).Decode(&cResp)

	rReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem",
		strings.NewReader(`{"code":"`+cResp.Code+`","device_id":"officer1-phone"}`))
	rRec := httptest.NewRecorder()
	router.ServeHTTP(rRec, rReq)
	if rRec.Code != http.StatusOK {
		t.Fatalf("redeem status = %d", rRec.Code)
	}

	// Officer 2 sees 0 devices and cannot revoke Officer 1's device (403 FORBIDDEN).
	l2Req := httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil)
	l2Req.Header.Set("Authorization", "Bearer "+officer2JWT)
	l2Rec := httptest.NewRecorder()
	router.ServeHTTP(l2Rec, l2Req)
	var l2Resp struct {
		Devices []PairedDeviceRecord `json:"devices"`
	}
	_ = json.NewDecoder(l2Rec.Body).Decode(&l2Resp)
	if len(l2Resp.Devices) != 0 {
		t.Fatalf("officer 2 should not see officer 1 devices, got %+v", l2Resp.Devices)
	}

	d2Req := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/officer1-phone", nil)
	d2Req.Header.Set("Authorization", "Bearer "+officer2JWT)
	d2Rec := httptest.NewRecorder()
	router.ServeHTTP(d2Rec, d2Req)
	if d2Rec.Code != http.StatusForbidden {
		t.Fatalf("officer 2 revoke officer 1 device status = %d, want 403", d2Rec.Code)
	}

	// Operator/Admin sees Officer 1's device and CAN revoke it for incident response.
	laReq := httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil)
	laReq.Header.Set("Authorization", "Bearer "+adminJWT)
	laRec := httptest.NewRecorder()
	router.ServeHTTP(laRec, laReq)
	var laResp struct {
		Devices []PairedDeviceRecord `json:"devices"`
	}
	_ = json.NewDecoder(laRec.Body).Decode(&laResp)
	if len(laResp.Devices) != 1 || laResp.Devices[0].DeviceID != "officer1-phone" {
		t.Fatalf("admin should see all node devices, got %+v", laResp.Devices)
	}

	daReq := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/officer1-phone", nil)
	daReq.Header.Set("Authorization", "Bearer "+adminJWT)
	daRec := httptest.NewRecorder()
	router.ServeHTTP(daRec, daReq)
	if daRec.Code != http.StatusOK {
		t.Fatalf("admin revoke status = %d, want 200; body=%s", daRec.Code, daRec.Body.String())
	}

	// Revoking an unknown device returns 404 NOT_FOUND.
	nfReq := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/no-such-device", nil)
	nfReq.Header.Set("Authorization", "Bearer "+adminJWT)
	nfRec := httptest.NewRecorder()
	router.ServeHTTP(nfRec, nfReq)
	if nfRec.Code != http.StatusNotFound {
		t.Fatalf("unknown device revoke status = %d, want 404", nfRec.Code)
	}
}

func TestDevicePairing_TestPushAndRevokedRegisterGuard(t *testing.T) {
	var deliveredBodies []string
	fcmMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(r.Body)
		deliveredBodies = append(deliveredBodies, raw.String())
		w.WriteHeader(http.StatusOK)
	}))
	defer fcmMock.Close()

	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	now := time.Date(2026, 12, 15, 13, 0, 0, 0, time.UTC)
	auth.SetClock(func() time.Time { return now })

	sender := notify.NewFCMSender(notify.FCMSenderConfig{
		Endpoint:   fcmMock.URL,
		ServerKey:  "test-fcm-server-key",
		HTTPClient: fcmMock.Client(),
	})
	push := NewApprovalPushNotifier(sender, auditRec)
	mgr, err := NewDevicePairingManager(DevicePairingConfig{
		Auth:     auth,
		Resolver: resolver,
		Push:     push,
		Audit:    auditRec,
		NowFunc:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewDevicePairingManager: %v", err)
	}
	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Audit:         auditRec,
		PushNotifier:  push,
		DevicePairing: mgr,
	})
	officerJWT, _ := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))

	// 1. Pair device and register FCM token.
	cReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/code", nil)
	cReq.Header.Set("Authorization", "Bearer "+officerJWT)
	cRec := httptest.NewRecorder()
	router.ServeHTTP(cRec, cReq)
	var cResp struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(cRec.Body).Decode(&cResp)

	rReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem",
		strings.NewReader(`{"code":"`+cResp.Code+`","device_id":"pixel-fcm-01","fcm_token":"fcm-tok-live"}`))
	rRec := httptest.NewRecorder()
	router.ServeHTTP(rRec, rReq)
	if rRec.Code != http.StatusOK {
		t.Fatalf("redeem status = %d, body = %s", rRec.Code, rRec.Body.String())
	}

	// 2. Officer sends a zero-data test push to the paired device.
	tpReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pixel-fcm-01/test-push", nil)
	tpReq.Header.Set("Authorization", "Bearer "+officerJWT)
	tpRec := httptest.NewRecorder()
	router.ServeHTTP(tpRec, tpReq)
	if tpRec.Code != http.StatusOK {
		t.Fatalf("test-push status = %d, body = %s", tpRec.Code, tpRec.Body.String())
	}
	if len(deliveredBodies) != 1 || deliveredBodies[0] != `{"type":"approval_pending","count":1}` {
		t.Fatalf("unexpected test-push wire body: %v", deliveredBodies)
	}

	// Verify content-free STATUS_MESSAGE_SENT audit event with test=true.
	var sawTestAudit bool
	for _, ev := range auditRec.Events() {
		if ev.EventType == AuditEventStatusMessageSent && ev.PayloadRefs["test"] == "true" && ev.PayloadRefs["device_id"] == "pixel-fcm-01" {
			sawTestAudit = true
		}
	}
	if !sawTestAudit {
		t.Fatal("expected STATUS_MESSAGE_SENT audit entry for test push")
	}

	// 3. When push is disabled, test-push returns 503 PUSH_NOT_CONFIGURED.
	push.SetEnabled(false)
	tpOffReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pixel-fcm-01/test-push", nil)
	tpOffReq.Header.Set("Authorization", "Bearer "+officerJWT)
	tpOffRec := httptest.NewRecorder()
	router.ServeHTTP(tpOffRec, tpOffReq)
	if tpOffRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled test-push status = %d, want 503", tpOffRec.Code)
	}
	var offErr ErrorBody
	_ = json.NewDecoder(tpOffRec.Body).Decode(&offErr)
	if offErr.Code != ErrCodePushNotConfigured {
		t.Fatalf("disabled test-push code = %q, want %s", offErr.Code, ErrCodePushNotConfigured)
	}
	push.SetEnabled(true)

	// 4. Revoking the device blocks BOTH subsequent test-push AND POST /devices/register with 401 DEVICE_REVOKED.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/devices/pixel-fcm-01", nil)
	delReq.Header.Set("Authorization", "Bearer "+officerJWT)
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("revoke status = %d", delRec.Code)
	}

	tpRevReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pixel-fcm-01/test-push", nil)
	tpRevReq.Header.Set("Authorization", "Bearer "+officerJWT)
	tpRevRec := httptest.NewRecorder()
	router.ServeHTTP(tpRevRec, tpRevReq)
	if tpRevRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked test-push status = %d, want 401", tpRevRec.Code)
	}

	regRevReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/register",
		strings.NewReader(`{"device_id":"pixel-fcm-01","fcm_token":"new-tok"}`))
	regRevReq.Header.Set("Authorization", "Bearer "+officerJWT)
	regRevRec := httptest.NewRecorder()
	router.ServeHTTP(regRevRec, regRevReq)
	if regRevRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked device register status = %d, want 401; body=%s", regRevRec.Code, regRevRec.Body.String())
	}
	var revErr ErrorBody
	_ = json.NewDecoder(regRevRec.Body).Decode(&revErr)
	if revErr.Code != ErrCodeDeviceRevoked {
		t.Fatalf("revoked device register code = %q, want %s", revErr.Code, ErrCodeDeviceRevoked)
	}
}

type rawContentApprovalPort struct {
	ApprovalPort
}

func (p rawContentApprovalPort) GetApproval(_ context.Context, reportID string) (map[string]any, error) {
	return map[string]any{
		"reportId":     reportID,
		"agreementId":  "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"templateHash": "0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"contentHash":  "0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		"state":        "pending_approval",
		"format":       "json",
		"summary":      "TOP_SECRET_RAW_REPORT_SUMMARY_MUST_NEVER_REACH_MOBILE",
		"outputJson":   `{"secret":"TOP_SECRET_RAW_REPORT_JSON_MUST_NEVER_REACH_MOBILE"}`,
	}, nil
}

func (p rawContentApprovalPort) SubmitApprovalDecision(_ context.Context, actor, reportID string, req map[string]any) (map[string]any, error) {
	return map[string]any{
		"reportId": reportID,
		"officer":  actor,
		"decision": req["decision"],
		"device":   req["device_id"],
	}, nil
}

func TestMobileApproval_StripsRawContentAndAuditsDeviceID(t *testing.T) {
	_, resolver, auth, auditRec := buildTestRoleFixture(t, false)
	now := time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC)
	auth.SetClock(func() time.Time { return now })

	mgr, err := NewDevicePairingManager(DevicePairingConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    auditRec,
		NowFunc:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewDevicePairingManager: %v", err)
	}
	mock := NewMockPorts(auditRec)
	mock.Approval = rawContentApprovalPort{ApprovalPort: mock.Approval}
	router := NewDashboardRouter(RouterConfig{
		Auth:          auth,
		Resolver:      resolver,
		Ports:         mock,
		Audit:         auditRec,
		DevicePairing: mgr,
	})

	webOfficerJWT, _ := auth.mintJWT(testOfficerWallet, string(RoleOfficer), now, now, now.Add(30*time.Minute))

	// Pair a mobile device to obtain a device-bound Officer JWT.
	cReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/code", nil)
	cReq.Header.Set("Authorization", "Bearer "+webOfficerJWT)
	cRec := httptest.NewRecorder()
	router.ServeHTTP(cRec, cReq)
	var cResp struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(cRec.Body).Decode(&cResp)

	rReq := httptest.NewRequest(http.MethodPost, "/api/v1/devices/pair/redeem",
		strings.NewReader(`{"code":"`+cResp.Code+`","device_id":"pixel-sign-01"}`))
	rRec := httptest.NewRecorder()
	router.ServeHTTP(rRec, rReq)
	var rResp struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(rRec.Body).Decode(&rResp)

	// 1. Web Officer gets full raw content on GET /api/v1/approvals/rep-secret.
	webGet := httptest.NewRequest(http.MethodGet, "/api/v1/approvals/rep-secret", nil)
	webGet.Header.Set("Authorization", "Bearer "+webOfficerJWT)
	webRec := httptest.NewRecorder()
	router.ServeHTTP(webRec, webGet)
	if webRec.Code != http.StatusOK || !strings.Contains(webRec.Body.String(), "TOP_SECRET_RAW_REPORT_JSON") {
		t.Fatalf("expected web Officer to receive raw content, got %d %s", webRec.Code, webRec.Body.String())
	}

	// 2. Mobile Officer JWT MUST NEVER receive summary or outputJson over the wire!
	mobGet := httptest.NewRequest(http.MethodGet, "/api/v1/approvals/rep-secret", nil)
	mobGet.Header.Set("Authorization", "Bearer "+rResp.Token)
	mobRec := httptest.NewRecorder()
	router.ServeHTTP(mobRec, mobGet)
	if mobRec.Code != http.StatusOK {
		t.Fatalf("mobile GET /api/v1/approvals/rep-secret status = %d, body=%s", mobRec.Code, mobRec.Body.String())
	}
	mobRaw := mobRec.Body.String()
	if strings.Contains(mobRaw, "TOP_SECRET") || strings.Contains(mobRaw, "outputJson") || strings.Contains(mobRaw, `"summary"`) {
		t.Fatalf("SECURITY VIOLATION: mobile response leaked raw report content: %s", mobRaw)
	}
	var mobBody map[string]any
	_ = json.Unmarshal([]byte(mobRaw), &mobBody)
	if mobBody["contentOmitted"] != true || mobBody["view"] != "mobile_summary" || mobBody["contentHash"] == "" {
		t.Fatalf("unexpected mobile summary response: %+v", mobBody)
	}

	// 3. Submitting decision with mismatched device_id -> 403 DEVICE_MISMATCH.
	badDevReq := httptest.NewRequest(http.MethodPost, "/api/v1/approvals/rep-secret/decision",
		strings.NewReader(`{"decision":"approve","signature":"0x1234","deadline":9999999999,"device_id":"spoofed-dev"}`))
	badDevReq.Header.Set("Authorization", "Bearer "+rResp.Token)
	badDevRec := httptest.NewRecorder()
	router.ServeHTTP(badDevRec, badDevReq)
	if badDevRec.Code != http.StatusForbidden {
		t.Fatalf("mismatched device_id status = %d, want 403; body=%s", badDevRec.Code, badDevRec.Body.String())
	}
	var mismatchErr ErrorBody
	_ = json.NewDecoder(badDevRec.Body).Decode(&mismatchErr)
	if mismatchErr.Code != ErrCodeDeviceMismatch {
		t.Fatalf("mismatched device_id code = %q, want %s", mismatchErr.Code, ErrCodeDeviceMismatch)
	}

	// 4. Submitting signed decision with matching device_id succeeds and writes REPORT_APPROVED audit with device_id.
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/approvals/rep-secret/decision",
		strings.NewReader(`{"decision":"approve","signature":"0xdeadbeef","deadline":9999999999,"device_id":"pixel-sign-01"}`))
	okReq.Header.Set("Authorization", "Bearer "+rResp.Token)
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("mobile signed decision status = %d, body=%s", okRec.Code, okRec.Body.String())
	}
	var okBody map[string]any
	_ = json.NewDecoder(okRec.Body).Decode(&okBody)
	if okBody["device_id"] != "pixel-sign-01" {
		t.Fatalf("expected device_id echoed in decision response, got %+v", okBody)
	}
	var sawAudit bool
	for _, ev := range auditRec.Events() {
		if ev.EventType == AuditEventReportApproved && ev.PayloadRefs["device_id"] == "pixel-sign-01" && ev.PayloadRefs["channel"] == "mobile" {
			sawAudit = true
		}
	}
	if !sawAudit {
		t.Fatal("expected REPORT_APPROVED audit entry with device_id=pixel-sign-01 and channel=mobile")
	}
}
