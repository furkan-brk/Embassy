package gateway

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/agenttale/shared/pkg/notify"
	"github.com/agenttale/shared/pkg/walletauth"
)

// Plan §8 EPIC 9 F-MOB-01 mobile pairing defaults.
const (
	DefaultPairCodeTTL = 5 * time.Minute
	pairCodeEntropy    = 16 // 128-bit CSPRNG code -> 32 lowercase hex chars
	maxDeviceIDLen     = 128
	maxDeviceNameLen   = 80
)

// PairedDeviceRecord tracks one mobile approver device bound to an Officer
// wallet on this Embassy node (F-MOB-01). Push tokens are intentionally never
// stored in this record or persisted to paired_devices.json.
type PairedDeviceRecord struct {
	DeviceID    string `json:"device_id"`
	Wallet      string `json:"wallet"`
	Name        string `json:"name,omitempty"`
	Platform    string `json:"platform,omitempty"`
	PairedAt    int64  `json:"paired_at"`              // UTC unix ms
	LastSeenAt  int64  `json:"last_seen_at,omitempty"` // UTC unix ms
	Revoked     bool   `json:"revoked"`
	RevokedAt   int64  `json:"revoked_at,omitempty"` // UTC unix ms
	RevokedBy   string `json:"revoked_by,omitempty"`
	HasFCMToken bool   `json:"has_fcm_token"`
	CertSHA256  string `json:"cert_sha256,omitempty"`
}

type pairCodeRecord struct {
	Code       string
	Wallet     string
	NodeURL    string
	CertSHA256 string
	Label      string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	Used       bool
}

// DevicePairingConfig configures DevicePairingManager (EPIC 9, F-MOB-01).
type DevicePairingConfig struct {
	Auth       *WalletAuthGuard
	Resolver   *NodeRoleResolver
	Push       *ApprovalPushNotifier
	Audit      AuditSink
	NodeAddr   string
	NodeURL    string
	CertSHA256 string
	StateFile  string
	CodeTTL    time.Duration
	NowFunc    func() time.Time
}

// DevicePairingManager manages single-use 5-minute QR pairing codes, node TLS
// certificate pinning metadata, paired mobile Officer devices, and immediate
// device revocation (EPIC 9, F-MOB-01).
type DevicePairingManager struct {
	mu sync.Mutex

	auth       *WalletAuthGuard
	resolver   *NodeRoleResolver
	push       *ApprovalPushNotifier
	audit      AuditSink
	nodeAddr   string
	nodeURL    string
	certSHA256 string
	stateFile  string
	codeTTL    time.Duration
	nowFunc    func() time.Time

	codes   map[string]*pairCodeRecord
	devices map[string]*PairedDeviceRecord
}

// NewDevicePairingManager creates a DevicePairingManager and loads any
// previously paired/revoked device records from cfg.StateFile when configured.
func NewDevicePairingManager(cfg DevicePairingConfig) (*DevicePairingManager, error) {
	ttl := cfg.CodeTTL
	if ttl <= 0 {
		ttl = DefaultPairCodeTTL
	}
	nowFn := cfg.NowFunc
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	nodeAddr := walletauth.NormalizeWallet(cfg.NodeAddr)
	if nodeAddr == "" && cfg.Auth != nil {
		nodeAddr = cfg.Auth.NodeAddr()
	}
	certPin := NormalizeCertSHA256(cfg.CertSHA256)
	m := &DevicePairingManager{
		auth:       cfg.Auth,
		resolver:   cfg.Resolver,
		push:       cfg.Push,
		audit:      cfg.Audit,
		nodeAddr:   nodeAddr,
		nodeURL:    strings.TrimRight(strings.TrimSpace(cfg.NodeURL), "/"),
		certSHA256: certPin,
		stateFile:  strings.TrimSpace(cfg.StateFile),
		codeTTL:    ttl,
		nowFunc:    nowFn,
		codes:      make(map[string]*pairCodeRecord),
		devices:    make(map[string]*PairedDeviceRecord),
	}
	if m.stateFile != "" {
		if err := m.loadLocked(); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// SetNodeAddr updates the node operator wallet address embedded in pairing QR
// codes and responses when SetupWizard creates the node key after startup.
func (m *DevicePairingManager) SetNodeAddr(addr string) {
	norm := walletauth.NormalizeWallet(addr)
	if !walletauth.IsValidWalletAddress(norm) {
		return
	}
	m.mu.Lock()
	m.nodeAddr = norm
	m.mu.Unlock()
}

// SetClock overrides the time source for deterministic unit testing.
func (m *DevicePairingManager) SetClock(now func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if now != nil {
		m.nowFunc = now
	}
}

// SetCertSHA256 updates the pinned leaf TLS certificate SHA-256 fingerprint
// embedded into generated QR pairing URIs.
func (m *DevicePairingManager) SetCertSHA256(pin string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.certSHA256 = NormalizeCertSHA256(pin)
}

// CertSHA256 returns the normalized 64-char lowercase hex SHA-256 fingerprint
// of this node's TLS leaf certificate (empty when TLS is not configured).
func (m *DevicePairingManager) CertSHA256() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.certSHA256
}

// IsDeviceRevoked reports whether a device_id bound inside a mobile JWT must
// be rejected. Unknown or revoked device IDs fail closed (true).
func (m *DevicePairingManager) IsDeviceRevoked(deviceID string) bool {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.devices[deviceID]
	if !ok {
		return true
	}
	return rec.Revoked
}

// IsDeviceExplicitlyRevoked returns true ONLY when deviceID is known in the
// paired device store and has been explicitly revoked. Used by
// POST /api/v1/devices/register to block token refreshes for revoked devices
// while keeping direct registration of brand-new devices compatible.
func (m *DevicePairingManager) IsDeviceExplicitlyRevoked(deviceID string) bool {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.devices[deviceID]
	return ok && rec.Revoked
}

// TouchLastSeen updates LastSeenAt for an active paired mobile device when it
// submits a signed Officer decision (EPIC 9, F-MOB-03).
func (m *DevicePairingManager) TouchLastSeen(deviceID string) {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return
	}
	m.mu.Lock()
	if rec, ok := m.devices[deviceID]; ok && !rec.Revoked {
		rec.LastSeenAt = m.nowFunc().UTC().UnixMilli()
		_ = m.saveLocked()
	}
	m.mu.Unlock()
}

// HandleTestPush serves POST /api/v1/devices/{id}/test-push (EPIC 9 F-MOB-02).
// Delivers a single zero-data {type:"approval_pending", count:1} push to an
// active paired device so the Officer can confirm FCM delivery on a test device.
func (m *DevicePairingManager) HandleTestPush(w http.ResponseWriter, r *http.Request, deviceID string) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeMethodNotAllowed)
		return
	}
	claims := AuthClaimsFromContext(r.Context())
	if claims == nil || claims.Wallet == "" {
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	canAccessAny := m.callerIsNodeAdmin(r.Context(), claims)
	callerWallet := walletauth.NormalizeWallet(claims.Wallet)

	m.mu.Lock()
	rec, ok := m.devices[deviceID]
	if !ok {
		m.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeNotFound)
		return
	}
	if !canAccessAny && !strings.EqualFold(rec.Wallet, callerWallet) {
		m.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeForbidden)
		return
	}
	revoked := rec.Revoked
	m.mu.Unlock()

	if revoked {
		WriteCatalogError(w, r, ErrCodeDeviceRevoked)
		return
	}
	if m.push == nil {
		WriteCatalogError(w, r, ErrCodePushNotConfigured)
		return
	}
	if err := m.push.SendTestPush(r.Context(), callerWallet, deviceID); err != nil {
		WriteError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device_id": deviceID,
		"status":    "sent",
		"payload": map[string]any{
			"type":  notify.PushTypeApprovalPending,
			"count": 1,
		},
	})
}

// RecordPushRegistration synchronizes an Officer device registered via
// POST /api/v1/devices/register so it also appears in GET /api/v1/devices and
// can be revoked via DELETE /api/v1/devices/{id}.
func (m *DevicePairingManager) RecordPushRegistration(deviceID, wallet string, hasPushToken bool) {
	deviceID = strings.TrimSpace(deviceID)
	wallet = walletauth.NormalizeWallet(wallet)
	if deviceID == "" || wallet == "" {
		return
	}
	m.mu.Lock()
	now := m.nowFunc().UTC().UnixMilli()
	rec, ok := m.devices[deviceID]
	if !ok {
		rec = &PairedDeviceRecord{
			DeviceID:   deviceID,
			Wallet:     wallet,
			Platform:   "android",
			PairedAt:   now,
			LastSeenAt: now,
			CertSHA256: m.certSHA256,
		}
		m.devices[deviceID] = rec
	} else {
		rec.LastSeenAt = now
	}
	if hasPushToken {
		rec.HasFCMToken = true
	}
	_ = m.saveLocked()
	m.mu.Unlock()
}

// HandleCreatePairCode serves POST /api/v1/devices/pair/code (Officer only).
// It mints a 5-minute single-use pairing code and encodes node URL, code, and
// node TLS certificate SHA-256 fingerprint into an embassy://pair QR URI.
func (m *DevicePairingManager) HandleCreatePairCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeMethodNotAllowed)
		return
	}
	claims := AuthClaimsFromContext(r.Context())
	if claims == nil || claims.Wallet == "" {
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}

	var req struct {
		NodeURL string `json:"node_url"`
		Label   string `json:"label"`
	}
	if r.Body != nil && r.Body != http.NoBody {
		if body, ok := decodeJSONMap(w, r); !ok {
			return
		} else {
			if rawURL, _ := body["node_url"].(string); rawURL != "" {
				req.NodeURL = rawURL
			}
			if rawLabel, _ := body["label"].(string); rawLabel != "" {
				req.Label = rawLabel
			}
		}
	}

	code, err := generatePairCode()
	if err != nil {
		WriteCatalogError(w, r, ErrCodeInternal)
		return
	}

	m.mu.Lock()
	now := m.nowFunc().UTC()
	m.purgeExpiredCodesLocked(now)

	nodeURL := m.resolveNodeURL(r, req.NodeURL)
	certPin := m.certSHA256
	nodeAddr := m.nodeAddr
	if nodeAddr == "" {
		nodeAddr = claims.NodeAddr
	}
	expiresAt := now.Add(m.codeTTL)
	m.codes[code] = &pairCodeRecord{
		Code:       code,
		Wallet:     walletauth.NormalizeWallet(claims.Wallet),
		NodeURL:    nodeURL,
		CertSHA256: certPin,
		Label:      truncateClean(req.Label, maxDeviceNameLen),
		IssuedAt:   now,
		ExpiresAt:  expiresAt,
	}
	m.mu.Unlock()

	qrURI := BuildPairingQRURI(nodeURL, code, certPin, nodeAddr, expiresAt.UnixMilli())

	m.emitAudit(r, claims.Wallet, AuditEventDevicePairCodeCreated, map[string]string{
		"wallet":       claims.Wallet,
		"expires_at":   strconv.FormatInt(expiresAt.UnixMilli(), 10),
		"has_cert_pin": strconv.FormatBool(certPin != ""),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"code":           code,
		"expires_at":     expiresAt.UnixMilli(),
		"expires_at_iso": expiresAt.Format(time.RFC3339),
		"ttl_seconds":    int(m.codeTTL.Seconds()),
		"node_url":       nodeURL,
		"cert_sha256":    certPin,
		"node_addr":      nodeAddr,
		"wallet":         claims.Wallet,
		"qr_uri":         qrURI,
	})
}

// HandleRedeemPairCode serves POST /api/v1/devices/pair/redeem (public route).
// The mobile app submits the single-use code scanned from the Officer's QR
// code, registers its device_id on the node, and receives a device-bound
// Officer JWT that is immediately invalidated if the device is revoked.
func (m *DevicePairingManager) HandleRedeemPairCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeMethodNotAllowed)
		return
	}
	var req struct {
		Code            string `json:"code"`
		DeviceID        string `json:"device_id"`
		DeviceName      string `json:"device_name"`
		Platform        string `json:"platform"`
		FCMToken        string `json:"fcm_token"`
		WebPushEndpoint string `json:"webpush_endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}

	code := strings.TrimSpace(req.Code)
	if code == "" {
		m.emitAudit(r, ClientIPFromRequest(r), AuditEventLoginFailed, map[string]string{
			"reason": ErrCodePairCodeInvalid,
		})
		WriteCatalogError(w, r, ErrCodePairCodeInvalid)
		return
	}

	deviceID := strings.TrimSpace(req.DeviceID)
	if deviceID == "" {
		generated, err := generateDeviceID()
		if err != nil {
			WriteCatalogError(w, r, ErrCodeInternal)
			return
		}
		deviceID = generated
	} else if !isValidDeviceID(deviceID) {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}

	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if platform == "" {
		platform = "android"
	}
	if platform != "android" && platform != "ios" && platform != "web" {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}

	m.mu.Lock()
	now := m.nowFunc().UTC()
	m.purgeExpiredCodesLocked(now)
	codeRec, ok := m.codes[code]
	if !ok || codeRec.Used || !now.Before(codeRec.ExpiresAt) {
		delete(m.codes, code)
		m.mu.Unlock()
		m.emitAudit(r, ClientIPFromRequest(r), AuditEventLoginFailed, map[string]string{
			"reason": ErrCodePairCodeInvalid,
		})
		WriteCatalogError(w, r, ErrCodePairCodeInvalid)
		return
	}
	// Atomically consume the single-use pairing code before releasing the lock.
	codeRec.Used = true
	delete(m.codes, code)
	wallet := codeRec.Wallet
	label := codeRec.Label
	certPin := codeRec.CertSHA256
	nodeAddr := m.nodeAddr
	m.mu.Unlock()

	// Verify the wallet still holds finalized Officer authority on-chain.
	if m.resolver != nil {
		res, err := m.resolver.Resolve(r.Context(), wallet)
		if err != nil {
			WriteCatalogError(w, r, ErrCodeRPCUnreachable)
			return
		}
		if !res.HasRole(RoleOfficer) {
			errCode := ErrCodeRoleMissing
			if res.PendingOfficer {
				errCode = ErrCodeOfficerPendingChain
			}
			m.emitAudit(r, wallet, AuditEventLoginDenied, map[string]string{
				"reason":    errCode,
				"device_id": deviceID,
			})
			WriteCatalogError(w, r, errCode)
			return
		}
	}

	deviceName := truncateClean(req.DeviceName, maxDeviceNameLen)
	if deviceName == "" {
		deviceName = label
	}
	if deviceName == "" {
		deviceName = "Android Approver"
	}

	fcmToken := strings.TrimSpace(req.FCMToken)
	webPushEndpoint := strings.TrimSpace(req.WebPushEndpoint)
	hasPushToken := fcmToken != "" || webPushEndpoint != ""

	m.mu.Lock()
	rec := &PairedDeviceRecord{
		DeviceID:    deviceID,
		Wallet:      wallet,
		Name:        deviceName,
		Platform:    platform,
		PairedAt:    now.UnixMilli(),
		LastSeenAt:  now.UnixMilli(),
		Revoked:     false,
		HasFCMToken: hasPushToken,
		CertSHA256:  certPin,
	}
	m.devices[deviceID] = rec
	if err := m.saveLocked(); err != nil {
		m.mu.Unlock()
		WriteError(w, r, err)
		return
	}
	m.mu.Unlock()

	if m.push != nil {
		_ = m.push.RegisterDevice(notify.DeviceRegistration{
			DeviceID:        deviceID,
			Wallet:          wallet,
			FCMToken:        fcmToken,
			WebPushEndpoint: webPushEndpoint,
		})
	}

	var tokenStr string
	var expiresAt time.Time
	if m.auth != nil {
		var err error
		tokenStr, expiresAt, err = m.auth.MintDeviceJWT(wallet, string(RoleOfficer), deviceID)
		if err != nil {
			WriteError(w, r, err)
			return
		}
	} else {
		tokenStr = "mock-device-jwt"
		expiresAt = now.Add(DefaultAccessTTL)
	}

	m.emitAudit(r, wallet, AuditEventDevicePaired, map[string]string{
		"device_id": deviceID,
		"wallet":    wallet,
		"platform":  platform,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"device_id":   deviceID,
		"wallet":      wallet,
		"role":        string(RoleOfficer),
		"node_addr":   nodeAddr,
		"token":       tokenStr,
		"expires_at":  expiresAt.UnixMilli(),
		"cert_sha256": certPin,
		"status":      "paired",
	})
}

// HandleListDevices serves GET /api/v1/devices.
// Owner and Operator see all paired devices on this node; Officer sees only
// devices bound to their own Officer wallet.
func (m *DevicePairingManager) HandleListDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteCatalogError(w, r, ErrCodeMethodNotAllowed)
		return
	}
	claims := AuthClaimsFromContext(r.Context())
	if claims == nil || claims.Wallet == "" {
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}

	seeAll := m.callerIsNodeAdmin(r.Context(), claims)
	callerWallet := walletauth.NormalizeWallet(claims.Wallet)

	m.mu.Lock()
	list := make([]PairedDeviceRecord, 0, len(m.devices))
	activeCount := 0
	revokedCount := 0
	for _, rec := range m.devices {
		if !seeAll && !strings.EqualFold(rec.Wallet, callerWallet) {
			continue
		}
		list = append(list, *rec)
		if rec.Revoked {
			revokedCount++
		} else {
			activeCount++
		}
	}
	m.mu.Unlock()

	sort.Slice(list, func(i, j int) bool {
		if list[i].PairedAt != list[j].PairedAt {
			return list[i].PairedAt > list[j].PairedAt
		}
		return list[i].DeviceID < list[j].DeviceID
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"devices":       list,
		"active_count":  activeCount,
		"revoked_count": revokedCount,
	})
}

// HandleRevokeDevice serves DELETE /api/v1/devices/{id}.
// Officer can revoke their own devices; Owner and Operator can revoke any
// device on the node. Revocation immediately blocks the device's JWT and
// removes its push registration.
func (m *DevicePairingManager) HandleRevokeDevice(w http.ResponseWriter, r *http.Request, deviceID string) {
	if r.Method != http.MethodDelete {
		WriteCatalogError(w, r, ErrCodeMethodNotAllowed)
		return
	}
	claims := AuthClaimsFromContext(r.Context())
	if claims == nil || claims.Wallet == "" {
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}

	canRevokeAny := m.callerIsNodeAdmin(r.Context(), claims)
	callerWallet := walletauth.NormalizeWallet(claims.Wallet)

	m.mu.Lock()
	rec, ok := m.devices[deviceID]
	if !ok {
		m.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeNotFound)
		return
	}
	if !canRevokeAny && !strings.EqualFold(rec.Wallet, callerWallet) {
		m.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeForbidden)
		return
	}
	nowMs := m.nowFunc().UTC().UnixMilli()
	rec.Revoked = true
	rec.RevokedAt = nowMs
	rec.RevokedBy = callerWallet
	rec.HasFCMToken = false
	deviceWallet := rec.Wallet
	if err := m.saveLocked(); err != nil {
		m.mu.Unlock()
		WriteError(w, r, err)
		return
	}
	m.mu.Unlock()

	if m.push != nil {
		m.push.UnregisterDevice(deviceID)
	}

	m.emitAudit(r, callerWallet, AuditEventDeviceRevoked, map[string]string{
		"device_id":  deviceID,
		"wallet":     deviceWallet,
		"revoked_by": callerWallet,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"device_id":  deviceID,
		"wallet":     deviceWallet,
		"status":     "revoked",
		"revoked_at": nowMs,
	})
}

func (m *DevicePairingManager) callerIsNodeAdmin(ctx context.Context, claims *AuthClaims) bool {
	if claims == nil {
		return false
	}
	roles := ParseRoleList(claims.Role)
	if m.resolver != nil {
		if res, err := m.resolver.Resolve(ctx, claims.Wallet); err == nil {
			roles = res.Roles
		}
	}
	return hasAnyRole(roles, []Role{RoleOwner, RoleOperator})
}

func (m *DevicePairingManager) resolveNodeURL(r *http.Request, requested string) string {
	if m.nodeURL != "" {
		return m.nodeURL
	}
	if cleaned := sanitizeHTTPBaseURL(requested); cleaned != "" {
		return cleaned
	}
	if r != nil && strings.TrimSpace(r.Host) != "" {
		scheme := "https"
		if r.TLS == nil && !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
			scheme = "http"
		}
		return scheme + "://" + strings.TrimSpace(r.Host)
	}
	return "https://localhost:8443"
}

func (m *DevicePairingManager) purgeExpiredCodesLocked(now time.Time) {
	for code, rec := range m.codes {
		if rec.Used || !now.Before(rec.ExpiresAt) {
			delete(m.codes, code)
		}
	}
}

func (m *DevicePairingManager) emitAudit(r *http.Request, actor, eventType string, refs map[string]string) {
	if m.audit == nil {
		return
	}
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
		if reqID := RequestIDFromRequest(r); reqID != "" {
			if refs == nil {
				refs = make(map[string]string, 1)
			}
			refs["request_id"] = reqID
		}
	}
	m.audit.RecordAudit(ctx, AuditEvent{
		Timestamp:   m.nowFunc().UTC().UnixMilli(),
		EventType:   eventType,
		Actor:       actor,
		PayloadRefs: refs,
	})
}

type pairedDevicesSnapshot struct {
	Version int                  `json:"version"`
	Devices []PairedDeviceRecord `json:"devices"`
}

func (m *DevicePairingManager) loadLocked() error {
	raw, err := os.ReadFile(m.stateFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read paired devices state: %w", err)
	}
	var snap pairedDevicesSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return fmt.Errorf("parse paired devices state: %w", err)
	}
	for i := range snap.Devices {
		rec := snap.Devices[i]
		if rec.DeviceID == "" {
			continue
		}
		cp := rec
		m.devices[cp.DeviceID] = &cp
	}
	return nil
}

func (m *DevicePairingManager) saveLocked() error {
	if m.stateFile == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.stateFile), 0o700); err != nil {
		return fmt.Errorf("mkdir paired devices dir: %w", err)
	}
	snap := pairedDevicesSnapshot{
		Version: 1,
		Devices: make([]PairedDeviceRecord, 0, len(m.devices)),
	}
	for _, rec := range m.devices {
		snap.Devices = append(snap.Devices, *rec)
	}
	sort.Slice(snap.Devices, func(i, j int) bool {
		return snap.Devices[i].DeviceID < snap.Devices[j].DeviceID
	})
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.stateFile + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return fmt.Errorf("write paired devices tmp: %w", err)
	}
	if err := os.Rename(tmp, m.stateFile); err != nil {
		return fmt.Errorf("commit paired devices state: %w", err)
	}
	return nil
}

// BuildPairingQRURI encodes the mobile approver QR payload URI (F-MOB-01):
// embassy://pair?v=1&url=<node_url>&code=<code>&pin=<cert_sha256>&node=<node_addr>&exp=<unix_ms>
func BuildPairingQRURI(nodeURL, code, certSHA256, nodeAddr string, expiresAtMs int64) string {
	var b strings.Builder
	b.WriteString("embassy://pair?v=1")
	b.WriteString("&url=")
	b.WriteString(url.QueryEscape(strings.TrimRight(strings.TrimSpace(nodeURL), "/")))
	b.WriteString("&code=")
	b.WriteString(url.QueryEscape(strings.TrimSpace(code)))
	if pin := NormalizeCertSHA256(certSHA256); pin != "" {
		b.WriteString("&pin=")
		b.WriteString(pin)
	}
	if addr := walletauth.NormalizeWallet(nodeAddr); addr != "" {
		b.WriteString("&node=")
		b.WriteString(url.QueryEscape(addr))
	}
	if expiresAtMs > 0 {
		b.WriteString("&exp=")
		b.WriteString(strconv.FormatInt(expiresAtMs, 10))
	}
	return b.String()
}

// CertSHA256FromFile reads a PEM-encoded X.509 certificate file (EMBASSY_TLS_CERT)
// and returns the lowercase 64-character hex SHA-256 fingerprint of the leaf
// certificate's DER bytes for mobile TLS certificate pinning (F-MOB-01).
func CertSHA256FromFile(certFile string) (string, error) {
	certFile = strings.TrimSpace(certFile)
	if certFile == "" {
		return "", errors.New("certificate path is empty")
	}
	raw, err := os.ReadFile(certFile)
	if err != nil {
		return "", fmt.Errorf("read TLS certificate %s: %w", certFile, err)
	}
	return CertSHA256FromPEM(raw)
}

// CertSHA256FromPEM computes the lowercase 64-character hex SHA-256 fingerprint
// of the first CERTIFICATE block in pemBytes.
func CertSHA256FromPEM(pemBytes []byte) (string, error) {
	rest := pemBytes
	for len(rest) > 0 {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("parse X.509 certificate: %w", err)
		}
		sum := sha256.Sum256(cert.Raw)
		return hex.EncodeToString(sum[:]), nil
	}
	return "", errors.New("no CERTIFICATE block found in PEM")
}

// NormalizeCertSHA256 normalizes a SHA-256 certificate fingerprint (stripping
// optional "sha256:" prefix and ":" / whitespace separators) into a lowercase
// 64-char hex string, or returns "" if invalid.
func NormalizeCertSHA256(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	lower = strings.TrimPrefix(lower, "sha256:")
	lower = strings.TrimPrefix(lower, "sha-256:")
	var cleaned strings.Builder
	cleaned.Grow(64)
	for _, r := range lower {
		if r == ':' || r == '-' || unicode.IsSpace(r) {
			continue
		}
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			cleaned.WriteRune(r)
			continue
		}
		return ""
	}
	out := cleaned.String()
	if len(out) != 64 {
		return ""
	}
	return out
}

func generatePairCode() (string, error) {
	buf := make([]byte, pairCodeEntropy)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func generateDeviceID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "dev_" + hex.EncodeToString(buf), nil
}

func isValidDeviceID(id string) bool {
	if len(id) == 0 || len(id) > maxDeviceIDLen {
		return false
	}
	for _, r := range id {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '/' || r == '\\' {
			return false
		}
	}
	return true
}

func sanitizeHTTPBaseURL(raw string) string {
	s := strings.TrimRight(strings.TrimSpace(raw), "/")
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/")
}

func truncateClean(s string, maxLen int) string {
	cleaned := strings.TrimSpace(s)
	if len(cleaned) <= maxLen {
		return cleaned
	}
	return cleaned[:maxLen]
}
