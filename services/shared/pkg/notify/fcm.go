package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Constants for the on-prem Embassy node FCM push sender (Plan §8 F-GW-10,
// §16.3, FR-H4, F-MOB-01, F-DLV-01).
const (
	PushTypeApprovalPending = "approval_pending"
	// PushTypeHealthAlarm: {type:"health_alarm", count:<open alarms>} — a
	// component is down or a report was stopped as tampered (F-GW-10,
	// F-DLV-05). Which one is read from the node over TLS, like reports.
	PushTypeHealthAlarm = "health_alarm"

	EnvEmbassyFCMCredentialsFile = "EMBASSY_FCM_CREDENTIALS_FILE"
	EnvEmbassyFCMServerKey       = "EMBASSY_FCM_SERVER_KEY"
	EnvEmbassyFCMEndpoint        = "EMBASSY_FCM_ENDPOINT"

	fcmV1BaseURL            = "https://fcm.googleapis.com/v1/projects/"
	fcmScope                = "https://www.googleapis.com/auth/firebase.messaging"
	DefaultReminderInterval = 15 * time.Minute
)

var (
	ErrFCMNotConfigured    = errors.New("notify: FCM credentials not configured in node environment")
	ErrInvalidDeviceID     = errors.New("notify: device_id is required")
	ErrInvalidPendingCount = errors.New("notify: pending approval count must be >= 1")
	ErrPayloadContainsData = errors.New("notify: push payload violation: unexpected field or report data present")
)

// ApprovalPendingPushPayload is the strict zero-data push body (Plan §8 F-GW-10,
// FR-H4). It carries ONLY the signal type ("approval_pending") and the count of
// pending reports. Actual report content is fetched by the Officer's device
// directly from the Embassy node over TLS (:8443) using a valid JWT.
type ApprovalPendingPushPayload struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// NewApprovalPendingPayload constructs the canonical zero-data payload.
func NewApprovalPendingPayload(count int) (ApprovalPendingPushPayload, error) {
	if count < 1 {
		return ApprovalPendingPushPayload{}, ErrInvalidPendingCount
	}
	return ApprovalPendingPushPayload{
		Type:  PushTypeApprovalPending,
		Count: count,
	}, nil
}

// pushTypes are the only signals a push may carry.
var pushTypes = map[string]bool{PushTypeApprovalPending: true, PushTypeHealthAlarm: true}

// NewSignalPayload is the zero-data payload of any allowed signal type.
func NewSignalPayload(typ string, count int) (ApprovalPendingPushPayload, error) {
	if !pushTypes[typ] {
		return ApprovalPendingPushPayload{}, ErrPayloadContainsData
	}
	if count < 1 {
		return ApprovalPendingPushPayload{}, ErrInvalidPendingCount
	}
	return ApprovalPendingPushPayload{Type: typ, Count: count}, nil
}

// MarshalZeroDataBody serializes the strict {type, count} JSON body and
// verifies no extra keys exist.
func (p ApprovalPendingPushPayload) MarshalZeroDataBody() ([]byte, error) {
	if !pushTypes[p.Type] {
		return nil, ErrPayloadContainsData
	}
	if p.Count < 1 {
		return nil, ErrInvalidPendingCount
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	if err := ValidateZeroDataBody(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// ValidateZeroDataBody enforces the F-GW-10 Step 2 invariant: the push payload
// body must contain ONLY {"type":"approval_pending","count":N} with zero extra
// keys or report fields.
func ValidateZeroDataBody(raw []byte) error {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("%w: invalid JSON: %v", ErrPayloadContainsData, err)
	}
	if len(m) != 2 {
		return fmt.Errorf("%w: expected exactly 2 keys (type, count), got %d", ErrPayloadContainsData, len(m))
	}
	t, ok := m["type"].(string)
	if !ok || !pushTypes[t] {
		return fmt.Errorf("%w: invalid type %v", ErrPayloadContainsData, m["type"])
	}
	c, ok := m["count"].(float64)
	if !ok || c < 1 || c != float64(int(c)) {
		return fmt.Errorf("%w: invalid count %v", ErrPayloadContainsData, m["count"])
	}
	return nil
}

// DeviceRegistration stores an Officer mobile/web push registration bound to
// device_id (Plan §8 F-GW-10, F-MOB-01).
type DeviceRegistration struct {
	DeviceID        string    `json:"device_id"`
	Wallet          string    `json:"wallet"`
	FCMToken        string    `json:"fcm_token,omitempty"`
	WebPushEndpoint string    `json:"webpush_endpoint,omitempty"`
	RegisteredAt    time.Time `json:"registered_at"`
}

// FCMEnvelope is the wire JSON body sent to the FCM endpoint (or Web Push
// B-plan fallback endpoint). Its Body field is strictly ApprovalPendingPushPayload.
type FCMEnvelope struct {
	DeviceID string                     `json:"device_id"`
	To       string                     `json:"to,omitempty"`
	Body     ApprovalPendingPushPayload `json:"body"`
	Data     map[string]string          `json:"data"`
}

// FCMSenderConfig configures the node-side FCM push sender (with Web Push
// B-plan fallback per Plan §8 F-GW-10 §6).
type FCMSenderConfig struct {
	// Endpoint optionally addresses a compatible push relay or overrides the v1 transport.
	Endpoint    string
	ProjectID   string
	TokenSource oauth2.TokenSource
	// ServerKey is read from EMBASSY_FCM_CREDENTIALS_FILE or EMBASSY_FCM_SERVER_KEY.
	// It stays exclusively in node memory/env and is never persisted to DB or logs.
	ServerKey string
	// WebPushFallbackURL is the B-plan Web Push relay endpoint used when FCM is
	// not configured or unreachable (Plan §8 F-GW-10 §6).
	WebPushFallbackURL string
	// ReminderInterval controls how often F-DLV-01 reminder notifications fire
	// while reports remain in pending_approval. Defaults to 15m.
	ReminderInterval time.Duration
	HTTPClient       *http.Client
	NowFunc          func() time.Time
}

// LoadFCMSenderConfigFromEnv loads FCM credentials exclusively from the node's
// environment variables (EMBASSY_FCM_CREDENTIALS_FILE / EMBASSY_FCM_SERVER_KEY).
func LoadFCMSenderConfigFromEnv() FCMSenderConfig {
	cfg := FCMSenderConfig{
		Endpoint:         strings.TrimSpace(os.Getenv(EnvEmbassyFCMEndpoint)),
		ServerKey:        strings.TrimSpace(os.Getenv(EnvEmbassyFCMServerKey)),
		ReminderInterval: DefaultReminderInterval,
		HTTPClient:       &http.Client{Timeout: 10 * time.Second},
		NowFunc:          time.Now,
	}
	if path := strings.TrimSpace(os.Getenv(EnvEmbassyFCMCredentialsFile)); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			var credentials struct {
				ProjectID string `json:"project_id"`
				Type      string `json:"type"`
				ServerKey string `json:"server_key"`
			}
			if json.Unmarshal(raw, &credentials) == nil && credentials.Type == "service_account" {
				if jwt, err := google.JWTConfigFromJSON(raw, fcmScope); err == nil {
					jwt.TokenURL = google.Endpoint.TokenURL
					cfg.ProjectID = credentials.ProjectID
					cfg.TokenSource = jwt.TokenSource(context.WithValue(context.Background(), oauth2.HTTPClient, cfg.HTTPClient))
				}
			} else if cfg.Endpoint != "" {
				if credentials.ServerKey != "" {
					cfg.ServerKey = credentials.ServerKey
				} else if !json.Valid(raw) {
					cfg.ServerKey = strings.TrimSpace(string(raw))
				}
			}
		}
	}
	return cfg
}

var firebaseProjectID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// FCMSender manages Officer device registrations (device_id), zero-data FCM
// delivery, B-plan Web Push fallback, and F-DLV-01 periodic reminders.
type FCMSender struct {
	mu               sync.Mutex
	endpoint         string
	serverKey        string
	tokenSource      oauth2.TokenSource
	webPushFallback  string
	reminderInterval time.Duration
	client           *http.Client
	nowFunc          func() time.Time

	devices      map[string]DeviceRegistration // device_id -> registration
	lastReminder time.Time
	lastCount    int
}

// NewFCMSender creates a configured FCMSender.
func NewFCMSender(cfg FCMSenderConfig) *FCMSender {
	ep := strings.TrimSpace(cfg.Endpoint)
	if cfg.TokenSource != nil && ep == "" && firebaseProjectID.MatchString(cfg.ProjectID) {
		ep = fcmV1BaseURL + cfg.ProjectID + "/messages:send"
	}
	rem := cfg.ReminderInterval
	if rem <= 0 {
		rem = DefaultReminderInterval
	}
	cli := cfg.HTTPClient
	if cli == nil {
		cli = &http.Client{Timeout: 10 * time.Second}
	}
	nowFn := cfg.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	return &FCMSender{
		endpoint:         ep,
		serverKey:        strings.TrimSpace(cfg.ServerKey),
		tokenSource:      cfg.TokenSource,
		webPushFallback:  strings.TrimSpace(cfg.WebPushFallbackURL),
		reminderInterval: rem,
		client:           cli,
		nowFunc:          nowFn,
		devices:          make(map[string]DeviceRegistration),
	}
}

// RegisterDevice binds a device_id (F-MOB-01) for an Officer wallet.
func (s *FCMSender) RegisterDevice(reg DeviceRegistration) error {
	deviceID := strings.TrimSpace(reg.DeviceID)
	if deviceID == "" {
		return ErrInvalidDeviceID
	}
	wallet := normWallet(reg.Wallet)
	if wallet == "" {
		return ErrWalletRequired
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	reg.DeviceID = deviceID
	reg.Wallet = wallet
	if reg.RegisteredAt.IsZero() {
		reg.RegisteredAt = s.nowFunc().UTC()
	}
	s.devices[deviceID] = reg
	return nil
}

// UnregisterDevice removes a device_id registration.
func (s *FCMSender) UnregisterDevice(deviceID string) bool {
	deviceID = strings.TrimSpace(deviceID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.devices[deviceID]; !ok {
		return false
	}
	delete(s.devices, deviceID)
	return true
}

// ListDevices returns registered devices (optionally filtered by wallet).
func (s *FCMSender) ListDevices(wallet string) []DeviceRegistration {
	want := normWallet(wallet)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]DeviceRegistration, 0, len(s.devices))
	for _, d := range s.devices {
		if want == "" || d.Wallet == want {
			out = append(out, d)
		}
	}
	return out
}

// SendApprovalPending sends the strict zero-data {type:"approval_pending", count}
// notification to all registered Officer devices (or those matching wallet if
// non-empty). No report content parameter exists on this signature, and the
// serialized body is verified with ValidateZeroDataBody before transmission.
func (s *FCMSender) SendApprovalPending(ctx context.Context, wallet string, pendingCount int) (int, error) {
	payload, err := NewApprovalPendingPayload(pendingCount)
	if err != nil {
		return 0, err
	}
	n, err := s.send(ctx, wallet, payload)
	if err == nil || n > 0 {
		s.mu.Lock()
		s.lastReminder = s.nowFunc().UTC()
		s.lastCount = pendingCount
		s.mu.Unlock()
	}
	return n, err
}

// SendHealthAlarm sends {type:"health_alarm", count} to every Officer
// device (F-GW-10); count is the number of open alarms.
func (s *FCMSender) SendHealthAlarm(ctx context.Context, openAlarms int) (int, error) {
	payload, err := NewSignalPayload(PushTypeHealthAlarm, openAlarms)
	if err != nil {
		return 0, err
	}
	return s.send(ctx, "", payload)
}

// SendTestApprovalPending delivers a single zero-data {type:"approval_pending", count:1}
// test push to one registered device_id (EPIC 9 F-MOB-02 Step 1). No report
// metadata ever leaves the node.
func (s *FCMSender) SendTestApprovalPending(ctx context.Context, deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return ErrInvalidDeviceID
	}
	payload, err := NewApprovalPendingPayload(1)
	if err != nil {
		return err
	}
	if _, err := payload.MarshalZeroDataBody(); err != nil {
		return err
	}
	s.mu.Lock()
	dev, ok := s.devices[deviceID]
	s.mu.Unlock()
	if !ok {
		return ErrInvalidDeviceID
	}
	return s.deliverToDevice(ctx, dev, payload)
}

func (s *FCMSender) send(ctx context.Context, wallet string, payload ApprovalPendingPushPayload) (int, error) {
	// Pre-validate the strict zero-data JSON body.
	if _, err := payload.MarshalZeroDataBody(); err != nil {
		return 0, err
	}

	targets := s.ListDevices(wallet)
	if len(targets) == 0 {
		return 0, nil
	}

	delivered := 0
	var lastErr error
	for _, dev := range targets {
		if err := s.deliverToDevice(ctx, dev, payload); err != nil {
			lastErr = err
			continue
		}
		delivered++
	}
	if delivered == 0 && lastErr != nil {
		return 0, lastErr
	}
	return delivered, nil
}

// MaybeSendReminder implements the F-DLV-01 reminder rule: if pendingCount > 0
// and at least ReminderInterval has elapsed since the last notification (or if
// pendingCount increased), it sends a reminder push.
func (s *FCMSender) MaybeSendReminder(ctx context.Context, pendingCount int) (bool, int, error) {
	if pendingCount < 1 {
		s.mu.Lock()
		s.lastCount = 0
		s.mu.Unlock()
		return false, 0, nil
	}
	s.mu.Lock()
	now := s.nowFunc().UTC()
	due := s.lastReminder.IsZero() ||
		now.Sub(s.lastReminder) >= s.reminderInterval ||
		pendingCount > s.lastCount
	s.mu.Unlock()
	if !due {
		return false, 0, nil
	}
	n, err := s.SendApprovalPending(ctx, "", pendingCount)
	return n > 0, n, err
}

func (s *FCMSender) deliverToDevice(ctx context.Context, dev DeviceRegistration, payload ApprovalPendingPushPayload) error {
	var primaryErr error
	switch {
	case s.endpoint != "" && s.tokenSource != nil && dev.FCMToken != "":
		primaryErr = s.postFCMV1(ctx, dev.FCMToken, payload)
		if primaryErr == nil {
			return nil
		}
	case s.endpoint != "" && s.tokenSource == nil && s.serverKey != "" && (dev.FCMToken != "" || dev.WebPushEndpoint == ""):
		target := dev.FCMToken
		if target == "" {
			target = dev.DeviceID
		}
		primaryErr = s.postZeroDataEnvelope(ctx, s.endpoint, s.serverKey, dev.DeviceID, target, payload)
		if primaryErr == nil {
			return nil
		}
	}

	// B-plan fallback: Web Push endpoint (Plan §8 F-GW-10 §6).
	fallbackURL := dev.WebPushEndpoint
	if fallbackURL == "" {
		fallbackURL = s.webPushFallback
	}
	if fallbackURL != "" {
		return s.postZeroDataEnvelope(ctx, fallbackURL, "", dev.DeviceID, dev.DeviceID, payload)
	}
	if primaryErr != nil {
		return primaryErr
	}
	return ErrFCMNotConfigured
}

func (s *FCMSender) postFCMV1(ctx context.Context, target string, payload ApprovalPendingPushPayload) error {
	if _, err := payload.MarshalZeroDataBody(); err != nil {
		return err
	}
	// FCM v1 requires string values in message.data. No report, node or wallet metadata is sent.
	body, err := json.Marshal(map[string]any{"message": map[string]any{
		"token": target, "data": map[string]string{"type": payload.Type, "count": strconv.Itoa(payload.Count)},
	}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	token, err := s.tokenSource.Token()
	if err != nil || token == nil || !token.Valid() {
		return errors.New("notify: FCM OAuth token unavailable")
	}
	token.SetAuthHeader(req)
	req.Header.Set("Content-Type", "application/json")
	return s.sendPush(req)
}

func (s *FCMSender) postZeroDataEnvelope(ctx context.Context, url, authKey, deviceID, to string, payload ApprovalPendingPushPayload) error {
	// Validate strict zero-data payload prior to marshaling.
	rawBody, err := payload.MarshalZeroDataBody()
	if err != nil {
		return err
	}
	// If the receiver expects the exact {type:"approval_pending", count} body
	// directly, we send rawBody and put device routing in headers so the HTTP
	// body itself is 100% `{type:"approval_pending", count}`!
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rawBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Embassy-Device-Id", deviceID)
	if to != "" {
		req.Header.Set("X-FCM-Target", to)
	}
	if authKey != "" {
		req.Header.Set("Authorization", "key="+authKey)
	}
	req.Header.Set("X-Embassy-Pending-Count", strconv.Itoa(payload.Count))

	return s.sendPush(req)
}

func (s *FCMSender) sendPush(req *http.Request) error {
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("notify: push endpoint returned HTTP %d", resp.StatusCode)
	}
	return nil
}
