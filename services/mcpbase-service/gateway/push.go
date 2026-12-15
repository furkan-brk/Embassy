package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/agenttale/shared/pkg/notify"
)

// ApprovalPushNotifier coordinates node-side zero-data push notifications to
// registered Officer devices (Plan §8 F-GW-10, FR-H4, F-MOB-01, F-DLV-01).
// It delegates transport to shared/pkg/notify.FCMSender (with B-plan Web Push
// fallback) and records STATUS_MESSAGE_SENT audit events.
type ApprovalPushNotifier struct {
	sender   *notify.FCMSender
	audit    AuditSink
	disabled atomic.Bool
}

// NewApprovalPushNotifier constructs a node-side approval push notifier. When
// sender is nil, it loads FCMSenderConfig from the node environment
// (EMBASSY_FCM_CREDENTIALS_FILE / EMBASSY_FCM_SERVER_KEY).
func NewApprovalPushNotifier(sender *notify.FCMSender, audit AuditSink) *ApprovalPushNotifier {
	if sender == nil {
		sender = notify.NewFCMSender(notify.LoadFCMSenderConfigFromEnv())
	}
	return &ApprovalPushNotifier{
		sender: sender,
		audit:  audit,
	}
}

// SetEnabled controls outbound delivery without discarding device registrations.
func (n *ApprovalPushNotifier) SetEnabled(enabled bool) { n.disabled.Store(!enabled) }

// Sender returns the underlying notify.FCMSender.
func (n *ApprovalPushNotifier) Sender() *notify.FCMSender {
	return n.sender
}

// RegisterDevice binds a device_id (F-MOB-01) for an Officer wallet.
func (n *ApprovalPushNotifier) RegisterDevice(reg notify.DeviceRegistration) error {
	return n.sender.RegisterDevice(reg)
}

// UnregisterDevice removes a device_id registration.
func (n *ApprovalPushNotifier) UnregisterDevice(deviceID string) bool {
	return n.sender.UnregisterDevice(deviceID)
}

// ListDevices lists registered Officer devices (optionally filtered by wallet).
func (n *ApprovalPushNotifier) ListDevices(wallet string) []notify.DeviceRegistration {
	return n.sender.ListDevices(wallet)
}

// NotifyApprovalPending sends the zero-data {type:"approval_pending", count}
// push to registered Officer devices and writes a STATUS_MESSAGE_SENT audit
// entry containing only the signal type and count.
func (n *ApprovalPushNotifier) NotifyApprovalPending(ctx context.Context, wallet string, pendingCount int) (int, error) {
	if n.disabled.Load() {
		return 0, nil
	}
	delivered, err := n.sender.SendApprovalPending(ctx, wallet, pendingCount)
	if err != nil {
		return delivered, err
	}
	if delivered > 0 && n.audit != nil {
		n.audit.RecordAudit(ctx, AuditEvent{
			EventType: AuditEventStatusMessageSent,
			Actor:     "push-notifier",
			PayloadRefs: map[string]string{
				"channel":   "fcm",
				"type":      notify.PushTypeApprovalPending,
				"count":     strconv.Itoa(pendingCount),
				"delivered": strconv.Itoa(delivered),
			},
		})
	}
	return delivered, nil
}

// NotifyHealthAlarm sends the zero-data {type:"health_alarm", count} push
// (F-GW-10): count is the number of open alarms; which component is read
// from the node.
func (n *ApprovalPushNotifier) NotifyHealthAlarm(ctx context.Context, openAlarms int) (int, error) {
	if n.disabled.Load() {
		return 0, nil
	}
	delivered, err := n.sender.SendHealthAlarm(ctx, openAlarms)
	if err != nil {
		return delivered, err
	}
	if delivered > 0 && n.audit != nil {
		n.audit.RecordAudit(ctx, AuditEvent{
			EventType: AuditEventStatusMessageSent,
			Actor:     "push-notifier",
			PayloadRefs: map[string]string{
				"channel":   "fcm",
				"type":      notify.PushTypeHealthAlarm,
				"count":     strconv.Itoa(openAlarms),
				"delivered": strconv.Itoa(delivered),
			},
		})
	}
	return delivered, nil
}

// MaybeSendReminder checks the F-DLV-01 reminder cadence and sends a zero-data
// {type:"approval_pending", count} push if due.
func (n *ApprovalPushNotifier) MaybeSendReminder(ctx context.Context, pendingCount int) (bool, int, error) {
	if n.disabled.Load() {
		return false, 0, nil
	}
	sent, delivered, err := n.sender.MaybeSendReminder(ctx, pendingCount)
	if err != nil {
		return false, delivered, err
	}
	if sent && delivered > 0 && n.audit != nil {
		n.audit.RecordAudit(ctx, AuditEvent{
			EventType: AuditEventStatusMessageSent,
			Actor:     "push-notifier",
			PayloadRefs: map[string]string{
				"channel":   "fcm",
				"type":      notify.PushTypeApprovalPending,
				"reminder":  "true",
				"count":     strconv.Itoa(pendingCount),
				"delivered": strconv.Itoa(delivered),
			},
		})
	}
	return sent, delivered, nil
}

// SendTestPush sends a single zero-data {type:"approval_pending", count:1} test
// notification to one registered device_id (EPIC 9 F-MOB-02 Step 1) and records
// a content-free STATUS_MESSAGE_SENT audit entry.
func (n *ApprovalPushNotifier) SendTestPush(ctx context.Context, actor, deviceID string) error {
	if n.disabled.Load() {
		return ErrPushNotConfigured
	}
	if err := n.sender.SendTestApprovalPending(ctx, deviceID); err != nil {
		if errors.Is(err, notify.ErrFCMNotConfigured) {
			return ErrPushNotConfigured
		}
		if errors.Is(err, notify.ErrInvalidDeviceID) {
			return ErrNotFound
		}
		return err
	}
	if n.audit != nil {
		if actor == "" {
			actor = "push-notifier"
		}
		n.audit.RecordAudit(ctx, AuditEvent{
			EventType: AuditEventStatusMessageSent,
			Actor:     actor,
			PayloadRefs: map[string]string{
				"channel":   "fcm",
				"type":      notify.PushTypeApprovalPending,
				"count":     "1",
				"device_id": strings.TrimSpace(deviceID),
				"test":      "true",
			},
		})
	}
	return nil
}

// HandleRegisterDevice handles POST /api/v1/devices/register for Officer mobile
// or web push pairing (F-MOB-01, F-GW-10).
func (n *ApprovalPushNotifier) HandleRegisterDevice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	var req struct {
		DeviceID        string `json:"device_id"`
		Wallet          string `json:"wallet"`
		FCMToken        string `json:"fcm_token"`
		WebPushEndpoint string `json:"webpush_endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	wallet := strings.TrimSpace(req.Wallet)
	if claims := AuthClaimsFromContext(r.Context()); claims != nil && claims.Wallet != "" {
		wallet = claims.Wallet
	}
	reg := notify.DeviceRegistration{
		DeviceID:        strings.TrimSpace(req.DeviceID),
		Wallet:          wallet,
		FCMToken:        strings.TrimSpace(req.FCMToken),
		WebPushEndpoint: strings.TrimSpace(req.WebPushEndpoint),
	}
	if err := n.RegisterDevice(reg); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	if n.audit != nil {
		n.audit.RecordAudit(r.Context(), AuditEvent{
			EventType: AuditEventDeviceRegistered,
			Actor:     wallet,
			PayloadRefs: map[string]string{
				"device_id":     reg.DeviceID,
				"wallet":        reg.Wallet,
				"has_fcm_token": strconv.FormatBool(reg.FCMToken != "" || reg.WebPushEndpoint != ""),
			},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device_id": reg.DeviceID,
		"wallet":    reg.Wallet,
		"status":    "registered",
	})
}
