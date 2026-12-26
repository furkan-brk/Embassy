package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/golang-jwt/jwt/v5"
)

// Plan §3, §6.1, §7, §8 F-GW-02 authentication parameters.
const (
	DefaultNonceTTL            = 5 * time.Minute
	DefaultIssuedSkewTolerance = 2 * time.Minute
	DefaultAccessTTL           = 30 * time.Minute
	DefaultRefreshWindow       = 8 * time.Hour
	DefaultFailureWindow       = 10 * time.Minute
	DefaultMaxFailedAttempts   = 5
	DefaultBlockDuration       = 15 * time.Minute

	DefaultRoleOfficer = "officer"
)

// AuthClaims holds the verified JWT claims attached to an authenticated request
// context for downstream RBAC and handlers.
type AuthClaims struct {
	Wallet       string    `json:"wallet"`
	Role         string    `json:"role"`
	NodeAddr     string    `json:"node"`
	DeviceID     string    `json:"dev,omitempty"`
	IssuedAt     time.Time `json:"iat"`
	OrigIssuedAt time.Time `json:"orig_iat"`
	ExpiresAt    time.Time `json:"exp"`
}

type authClaimsKeyType struct{}

// WithAuthClaims returns a copy of ctx carrying the verified AuthClaims.
func WithAuthClaims(ctx context.Context, c *AuthClaims) context.Context {
	return context.WithValue(ctx, authClaimsKeyType{}, c)
}

// AuthClaimsFromContext extracts the verified AuthClaims from ctx, or nil if
// unauthenticated.
func AuthClaimsFromContext(ctx context.Context) *AuthClaims {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(authClaimsKeyType{}).(*AuthClaims)
	return c
}

// RoleResolver resolves a wallet's role on this node (e.g. "owner", "admin",
// "officer", "auditor"). Returning an empty role indicates the wallet has no
// role on this node (403 ROLE_MISSING).
type RoleResolver func(ctx context.Context, wallet string) (string, error)

// SecretProvider retrieves the HS256 HMAC signing key from the node's
// KeyringVault.
type SecretProvider func() ([]byte, error)

// WalletAuthConfig configures WalletAuthGuard (F-GW-02).
type WalletAuthConfig struct {
	// NodeAddr is this Embassy node's operator wallet address, bound into every
	// EIP-191 login message and JWT to prevent cross-node replay.
	NodeAddr string

	// JWTSecret is the static HS256 key when SecretProvider is not set.
	JWTSecret []byte

	// SecretProvider dynamically fetches the HS256 key from KeyringVault.
	SecretProvider SecretProvider

	// RoleResolver looks up the caller's role. If nil, every valid wallet
	// receives DefaultRoleOfficer ("officer") until F-GW-03 wires RBAC.
	RoleResolver RoleResolver

	// Audit receives LOGIN, LOGIN_FAILED, LOGIN_DENIED, and ACCESS_DENIED events.
	Audit AuditSink

	// DeviceRevoked optionally reports whether a paired mobile device_id has been
	// revoked (EPIC 9, F-MOB-01). When it returns true for a JWT's "dev" claim,
	// ValidateJWT fails closed with ErrDeviceRevoked (401 DEVICE_REVOKED).
	DeviceRevoked func(deviceID string) bool

	// Timing overrides (zero values use Plan §3 defaults).
	NonceTTL            time.Duration
	IssuedSkewTolerance time.Duration
	AccessTTL           time.Duration
	RefreshWindow       time.Duration
	FailureWindow       time.Duration
	MaxFailedAttempts   int
	BlockDuration       time.Duration
}

type nonceRecord struct {
	Nonce     string
	Wallet    string
	IssuedAt  time.Time
	IssuedISO string
	ExpiresAt time.Time
	Used      bool
}

type failureTracker struct {
	failures     []time.Time
	blockedUntil time.Time
}

// WalletAuthGuard implements Plan §8 F-GW-02:
//   - Single-use 5-minute nonces with node-bound EIP-191 login message (§7)
//   - ±2 minute clock-skew tolerance on the Issued timestamp (§6)
//   - HS256 JWT issuance (30m access TTL, <=8h total refresh ceiling)
//   - Brute-force lockout: 5 failed attempts within 10m -> 15m block on wallet+IP
type WalletAuthGuard struct {
	mu sync.Mutex

	nodeAddr       string
	jwtSecret      []byte
	secretProvider SecretProvider
	roleResolver   RoleResolver
	audit          AuditSink
	deviceRevoked  func(deviceID string) bool

	nonceTTL      time.Duration
	skewTolerance time.Duration
	accessTTL     time.Duration
	refreshWindow time.Duration
	failureWindow time.Duration
	maxFailures   int
	blockDuration time.Duration

	noncesByVal    map[string]*nonceRecord
	latestByWallet map[string]string
	failuresByKey  map[string]*failureTracker

	nowFunc func() time.Time
}

// NewWalletAuthGuard creates a WalletAuthGuard with Plan §3 / §7 / §8 defaults.
func NewWalletAuthGuard(cfg WalletAuthConfig) *WalletAuthGuard {
	nodeAddr := walletauth.NormalizeWallet(cfg.NodeAddr)
	if nodeAddr == "" {
		nodeAddr = "0x0000000000000000000000000000000000000000"
	}
	nonceTTL := cfg.NonceTTL
	if nonceTTL <= 0 {
		nonceTTL = DefaultNonceTTL
	}
	skew := cfg.IssuedSkewTolerance
	if skew <= 0 {
		skew = DefaultIssuedSkewTolerance
	}
	accessTTL := cfg.AccessTTL
	if accessTTL <= 0 {
		accessTTL = DefaultAccessTTL
	}
	refreshWin := cfg.RefreshWindow
	if refreshWin <= 0 {
		refreshWin = DefaultRefreshWindow
	}
	failWin := cfg.FailureWindow
	if failWin <= 0 {
		failWin = DefaultFailureWindow
	}
	maxFails := cfg.MaxFailedAttempts
	if maxFails <= 0 {
		maxFails = DefaultMaxFailedAttempts
	}
	blockDur := cfg.BlockDuration
	if blockDur <= 0 {
		blockDur = DefaultBlockDuration
	}

	return &WalletAuthGuard{
		nodeAddr:       nodeAddr,
		jwtSecret:      append([]byte(nil), cfg.JWTSecret...),
		secretProvider: cfg.SecretProvider,
		roleResolver:   cfg.RoleResolver,
		audit:          cfg.Audit,
		deviceRevoked:  cfg.DeviceRevoked,
		nonceTTL:       nonceTTL,
		skewTolerance:  skew,
		accessTTL:      accessTTL,
		refreshWindow:  refreshWin,
		failureWindow:  failWin,
		maxFailures:    maxFails,
		blockDuration:  blockDur,
		noncesByVal:    make(map[string]*nonceRecord),
		latestByWallet: make(map[string]string),
		failuresByKey:  make(map[string]*failureTracker),
		nowFunc:        func() time.Time { return time.Now().UTC() },
	}
}

// SetClock overrides the time source for deterministic unit testing.
func (g *WalletAuthGuard) SetClock(now func() time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if now != nil {
		g.nowFunc = now
	}
}

// SetDeviceRevokedCheck installs or replaces the paired-device revocation check
// evaluated on every device-bound JWT validation (F-MOB-01).
func (g *WalletAuthGuard) SetDeviceRevokedCheck(fn func(deviceID string) bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.deviceRevoked = fn
}

// NodeAddr returns the normalized operator wallet address bound into JWTs.
func (g *WalletAuthGuard) NodeAddr() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.nodeAddr
}

// SetNodeAddr updates the node operator wallet address bound into login
// messages and JWTs (used when SetupWizard generates the node key after the
// router has started without an explicit EMBASSY_NODE_ADDR).
func (g *WalletAuthGuard) SetNodeAddr(addr string) {
	norm := walletauth.NormalizeWallet(addr)
	if !walletauth.IsValidWalletAddress(norm) {
		return
	}
	g.mu.Lock()
	g.nodeAddr = norm
	g.mu.Unlock()
}

// MintDeviceJWT issues a device-bound HS256 JWT for a paired mobile Officer
// device (F-MOB-01). Its lifetime follows the standard AccessTTL (30m) and can
// be refreshed up to RefreshWindow (8h) while the device remains active.
func (g *WalletAuthGuard) MintDeviceJWT(wallet, role, deviceID string) (string, time.Time, error) {
	normWallet := walletauth.NormalizeWallet(wallet)
	if !walletauth.IsValidWalletAddress(normWallet) {
		return "", time.Time{}, errors.New("invalid wallet address")
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return "", time.Time{}, errors.New("device_id is required")
	}
	g.mu.Lock()
	now := g.nowFunc().UTC()
	exp := now.Add(g.accessTTL)
	g.mu.Unlock()
	token, err := g.mintJWTWithDevice(normWallet, role, deviceID, now, now, exp)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, exp, nil
}

// NonceRequest is the JSON request body for POST /api/v1/auth/nonce (§6.1).
type NonceRequest struct {
	WalletAddress string `json:"walletAddress"`
	Wallet        string `json:"wallet"`
}

// NonceResponse is the JSON response body for POST /api/v1/auth/nonce (§6.1).
type NonceResponse struct {
	Nonce     string `json:"nonce"`
	Message   string `json:"message"`
	IssuedAt  string `json:"issuedAt"`
	ExpiresAt int64  `json:"expiresAt"` // unix ms UTC (Plan §4)
}

// VerifyRequest is the JSON request body for POST /api/v1/auth/verify (§6.1).
type VerifyRequest struct {
	Wallet    string `json:"wallet"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
	IssuedAt  string `json:"issuedAt,omitempty"`
}

// VerifyResponse is the JSON response body for POST /api/v1/auth/verify (§6.1).
type VerifyResponse struct {
	Token     string `json:"token"`
	Role      string `json:"role"`
	ExpiresAt int64  `json:"expiresAt"` // unix ms UTC
}

// RefreshResponse is the JSON response body for POST /api/v1/auth/refresh (§6.1).
type RefreshResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"` // unix ms UTC
}

// RegisterRoutes mounts the §6.1 AUTH routes onto mux under prefix (e.g. "/api/v1").
func (g *WalletAuthGuard) RegisterRoutes(mux *http.ServeMux, prefix string) {
	prefix = strings.TrimRight(prefix, "/")
	mux.HandleFunc(prefix+"/auth/nonce", g.HandleNonce)
	mux.HandleFunc(prefix+"/auth/verify", g.HandleVerify)
	mux.HandleFunc(prefix+"/auth/refresh", g.HandleRefresh)
}

// HandleNonce serves POST /api/v1/auth/nonce (Plan §6.1).
func (g *WalletAuthGuard) HandleNonce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	var req NonceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	rawWallet := strings.TrimSpace(req.WalletAddress)
	if rawWallet == "" {
		rawWallet = strings.TrimSpace(req.Wallet)
	}
	if !walletauth.IsValidWalletAddress(rawWallet) {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	wallet := walletauth.NormalizeWallet(rawWallet)
	clientIP := ClientIPFromRequest(r)

	g.mu.Lock()
	now := g.nowFunc().UTC()
	if blocked, retrySec := g.isBlockedLocked(now, wallet, clientIP); blocked {
		g.mu.Unlock()
		w.Header().Set("Retry-After", strconv.Itoa(retrySec))
		g.emitAudit(r, wallet, AuditEventLoginDenied, map[string]string{
			"reason": ErrCodeWalletBlocked,
			"ip":     clientIP,
		})
		WriteCatalogError(w, r, ErrCodeWalletBlocked)
		return
	}

	nonce, err := walletauth.GenerateNonce()
	if err != nil {
		g.mu.Unlock()
		WriteCatalogError(w, r, ErrCodeInternal)
		return
	}

	// Invalidate any previous active nonce for this wallet (rotation on re-request).
	if prev, ok := g.latestByWallet[wallet]; ok {
		delete(g.noncesByVal, prev)
	}
	g.purgeExpiredNoncesLocked(now)

	issuedISO := now.Format(time.RFC3339)
	expiresAt := now.Add(g.nonceTTL)
	g.noncesByVal[nonce] = &nonceRecord{
		Nonce:     nonce,
		Wallet:    wallet,
		IssuedAt:  now,
		IssuedISO: issuedISO,
		ExpiresAt: expiresAt,
		Used:      false,
	}
	g.latestByWallet[wallet] = nonce
	nodeAddr := g.nodeAddr
	g.mu.Unlock()

	msg := walletauth.FormatEmbassyLoginMessage(nodeAddr, wallet, nonce, issuedISO)
	writeJSON(w, http.StatusOK, NonceResponse{
		Nonce:     nonce,
		Message:   msg,
		IssuedAt:  issuedISO,
		ExpiresAt: expiresAt.UnixMilli(),
	})
}

// HandleVerify serves POST /api/v1/auth/verify (Plan §6.1).
func (g *WalletAuthGuard) HandleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	if !walletauth.IsValidWalletAddress(req.Wallet) || strings.TrimSpace(req.Nonce) == "" || strings.TrimSpace(req.Signature) == "" {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	wallet := walletauth.NormalizeWallet(req.Wallet)
	nonce := strings.TrimSpace(req.Nonce)
	sig := strings.TrimSpace(req.Signature)
	clientIP := ClientIPFromRequest(r)

	g.mu.Lock()
	now := g.nowFunc().UTC()

	// 1. Check active brute-force block on wallet or IP.
	if blocked, retrySec := g.isBlockedLocked(now, wallet, clientIP); blocked {
		g.mu.Unlock()
		w.Header().Set("Retry-After", strconv.Itoa(retrySec))
		g.emitAudit(r, wallet, AuditEventLoginDenied, map[string]string{
			"reason": ErrCodeWalletBlocked,
			"ip":     clientIP,
		})
		WriteCatalogError(w, r, ErrCodeWalletBlocked)
		return
	}

	// 2. Lookup & consume nonce on first attempt (single-use / rotation on any outcome).
	rec, exists := g.noncesByVal[nonce]
	if exists {
		rec.Used = true
		delete(g.noncesByVal, nonce)
		if g.latestByWallet[rec.Wallet] == nonce {
			delete(g.latestByWallet, rec.Wallet)
		}
	}
	// Also invalidate whatever nonce is currently stored for this wallet so a
	// failed attempt forces a fresh /auth/nonce call (same guarantee as auth-service).
	if activeNonce, ok := g.latestByWallet[wallet]; ok {
		delete(g.noncesByVal, activeNonce)
		delete(g.latestByWallet, wallet)
	}

	if !exists || rec == nil || rec.Used && rec.Wallet != wallet || rec.Wallet != wallet {
		justBlocked, retrySec := g.recordFailureLocked(now, wallet, clientIP)
		g.mu.Unlock()
		g.respondAuthFailure(w, r, wallet, clientIP, "nonce_mismatch", justBlocked, retrySec)
		return
	}

	if now.After(rec.ExpiresAt) {
		justBlocked, retrySec := g.recordFailureLocked(now, wallet, clientIP)
		g.mu.Unlock()
		g.respondAuthFailure(w, r, wallet, clientIP, "nonce_expired", justBlocked, retrySec)
		return
	}

	// 3. Determine Issued ISO-8601 string and verify ±2 minute clock-skew tolerance (§6).
	issuedISO := rec.IssuedISO
	if clientIssued := strings.TrimSpace(req.IssuedAt); clientIssued != "" {
		parsedIssued, err := parseISO8601(clientIssued)
		if err != nil || absDuration(parsedIssued.Sub(rec.IssuedAt)) > g.skewTolerance {
			justBlocked, retrySec := g.recordFailureLocked(now, wallet, clientIP)
			g.mu.Unlock()
			g.respondAuthFailure(w, r, wallet, clientIP, "issued_clock_skew", justBlocked, retrySec)
			return
		}
		issuedISO = clientIssued
	} else {
		// Verify stored IssuedAt is not skewed in the future beyond tolerance.
		if rec.IssuedAt.Sub(now) > g.skewTolerance {
			justBlocked, retrySec := g.recordFailureLocked(now, wallet, clientIP)
			g.mu.Unlock()
			g.respondAuthFailure(w, r, wallet, clientIP, "issued_clock_skew", justBlocked, retrySec)
			return
		}
	}

	nodeAddr := g.nodeAddr
	g.mu.Unlock()

	// 4. Verify EIP-191 personal_sign signature over the node-bound message (§7).
	expectedMsg := walletauth.FormatEmbassyLoginMessage(nodeAddr, wallet, nonce, issuedISO)
	match, sigErr := walletauth.VerifyPersonalSign(expectedMsg, sig, wallet)
	if sigErr != nil || !match {
		g.mu.Lock()
		now = g.nowFunc().UTC()
		justBlocked, retrySec := g.recordFailureLocked(now, wallet, clientIP)
		g.mu.Unlock()
		reason := "signature_mismatch"
		if sigErr != nil {
			reason = "invalid_signature"
		}
		g.respondAuthFailure(w, r, wallet, clientIP, reason, justBlocked, retrySec)
		return
	}

	// 5. Resolve role (if RoleResolver is configured).
	role := DefaultRoleOfficer
	if g.roleResolver != nil {
		resolvedRole, err := g.roleResolver(r.Context(), wallet)
		if err != nil {
			WriteCatalogError(w, r, ErrCodeInternal)
			return
		}
		if strings.TrimSpace(resolvedRole) == "" {
			g.emitAudit(r, wallet, AuditEventLoginDenied, map[string]string{
				"reason": ErrCodeRoleMissing,
				"ip":     clientIP,
			})
			WriteCatalogError(w, r, ErrCodeRoleMissing)
			return
		}
		role = strings.TrimSpace(resolvedRole)
	}

	// 6. Clear failure counters and mint 30m HS256 JWT (with 8h orig_iat ceiling).
	g.mu.Lock()
	now = g.nowFunc().UTC()
	g.clearFailuresLocked(wallet, clientIP)
	g.mu.Unlock()

	exp := now.Add(g.accessTTL)
	tokenStr, err := g.mintJWT(wallet, role, now, now, exp)
	if err != nil {
		WriteCatalogError(w, r, ErrCodeInternal)
		return
	}

	g.emitAudit(r, wallet, AuditEventLogin, map[string]string{
		"role": role,
		"ip":   clientIP,
	})
	writeJSON(w, http.StatusOK, VerifyResponse{
		Token:     tokenStr,
		Role:      role,
		ExpiresAt: exp.UnixMilli(),
	})
}

// refreshRoleTimeout bounds the chain lookup during a session refresh.
const refreshRoleTimeout = 5 * time.Second

// HandleRefresh serves POST /api/v1/auth/refresh (Plan §6.1).
// Issues a new 30-minute access token provided the current token is valid and
// the 8-hour maximum refresh ceiling since initial login (orig_iat) has not
// elapsed. The wallet's role is resolved again, as at login.
func (g *WalletAuthGuard) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	claims, err := g.AuthenticateRequest(r)
	if err != nil {
		if errors.Is(err, ErrDeviceRevoked) {
			WriteCatalogError(w, r, ErrCodeDeviceRevoked)
			return
		}
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}

	g.mu.Lock()
	now := g.nowFunc().UTC()
	g.mu.Unlock()

	maxCeiling := claims.OrigIssuedAt.Add(g.refreshWindow)
	if !now.Before(maxCeiling) {
		g.emitAudit(r, claims.Wallet, AuditEventLoginDenied, map[string]string{
			"reason": "refresh_window_exceeded",
		})
		WriteCatalogError(w, r, ErrCodeAuthFailed)
		return
	}

	newExp := now.Add(g.accessTTL)
	if newExp.After(maxCeiling) {
		newExp = maxCeiling
	}

	// Roles can change on chain during a session (an Officer added or removed),
	// so a wallet session takes its role again. A paired device keeps the role
	// it was paired with; its own revocation check ran above. When the chain
	// does not answer (public RPCs rate-limit), the session keeps its role:
	// signing people out would not make the node safer, because the contract
	// checks every Officer signature itself.
	role := claims.Role
	if g.roleResolver != nil && claims.DeviceID == "" {
		ctx, cancel := context.WithTimeout(r.Context(), refreshRoleTimeout)
		resolved, err := g.roleResolver(ctx, claims.Wallet)
		cancel()
		if err != nil {
			slog.Warn("session refresh kept the old role: role lookup failed", "error", err)
		} else if role = strings.TrimSpace(resolved); role == "" {
			g.emitAudit(r, claims.Wallet, AuditEventLoginDenied, map[string]string{
				"reason": ErrCodeRoleMissing,
			})
			WriteCatalogError(w, r, ErrCodeRoleMissing)
			return
		}
	}

	tokenStr, err := g.mintJWTWithDevice(claims.Wallet, role, claims.DeviceID, now, claims.OrigIssuedAt, newExp)
	if err != nil {
		WriteCatalogError(w, r, ErrCodeInternal)
		return
	}

	writeJSON(w, http.StatusOK, RefreshResponse{
		Token:     tokenStr,
		ExpiresAt: newExp.UnixMilli(),
	})
}

// RequireAuth is an HTTP middleware that validates the caller's Bearer JWT and
// stores the resulting *AuthClaims in the request context.
func (g *WalletAuthGuard) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := g.AuthenticateRequest(r)
		if err != nil {
			code := ErrCodeAuthFailed
			if errors.Is(err, ErrDeviceRevoked) {
				code = ErrCodeDeviceRevoked
			}
			g.emitAudit(r, ClientIPFromRequest(r), AuditEventAccessDenied, map[string]string{
				"reason": code,
				"path":   r.URL.Path,
			})
			WriteCatalogError(w, r, code)
			return
		}
		ctx := WithAuthClaims(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AuthenticateRequest extracts and validates the Bearer HS256 JWT from r.
func (g *WalletAuthGuard) AuthenticateRequest(r *http.Request) (*AuthClaims, error) {
	if r == nil {
		return nil, errors.New("nil request")
	}
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, errors.New("missing bearer token")
	}
	rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if rawToken == "" {
		return nil, errors.New("empty bearer token")
	}
	return g.ValidateJWT(rawToken)
}

// ValidateJWT verifies rawToken's HS256 signature, expiration, and node binding.
func (g *WalletAuthGuard) ValidateJWT(rawToken string) (*AuthClaims, error) {
	secret, err := g.resolveSecret()
	if err != nil {
		return nil, err
	}

	g.mu.Lock()
	now := g.nowFunc().UTC()
	nodeAddr := g.nodeAddr
	deviceRevoked := g.deviceRevoked
	g.mu.Unlock()

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	parsed, err := parser.Parse(rawToken, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	})
	if err != nil || !parsed.Valid {
		return nil, errors.New("invalid or expired token")
	}

	mapClaims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	wallet, _ := mapClaims["wallet"].(string)
	role, _ := mapClaims["role"].(string)
	tokenNode, _ := mapClaims["node"].(string)
	if !walletauth.IsValidWalletAddress(wallet) || !strings.EqualFold(tokenNode, nodeAddr) {
		return nil, errors.New("token node or wallet mismatch")
	}

	iatUnix, ok1 := claimInt64(mapClaims["iat"])
	origIatUnix, ok2 := claimInt64(mapClaims["orig_iat"])
	expUnix, ok3 := claimInt64(mapClaims["exp"])
	if !ok1 || !ok3 {
		return nil, errors.New("missing timestamp claims")
	}
	if !ok2 {
		origIatUnix = iatUnix
	}

	expTime := time.Unix(expUnix, 0).UTC()
	if !now.Before(expTime) {
		return nil, errors.New("token expired")
	}

	deviceID, _ := mapClaims["dev"].(string)
	deviceID = strings.TrimSpace(deviceID)
	if deviceID != "" && deviceRevoked != nil && deviceRevoked(deviceID) {
		return nil, ErrDeviceRevoked
	}

	return &AuthClaims{
		Wallet:       walletauth.NormalizeWallet(wallet),
		Role:         role,
		NodeAddr:     walletauth.NormalizeWallet(tokenNode),
		DeviceID:     deviceID,
		IssuedAt:     time.Unix(iatUnix, 0).UTC(),
		OrigIssuedAt: time.Unix(origIatUnix, 0).UTC(),
		ExpiresAt:    expTime,
	}, nil
}

func (g *WalletAuthGuard) mintJWT(wallet, role string, iat, origIat, exp time.Time) (string, error) {
	return g.mintJWTWithDevice(wallet, role, "", iat, origIat, exp)
}

func (g *WalletAuthGuard) mintJWTWithDevice(wallet, role, deviceID string, iat, origIat, exp time.Time) (string, error) {
	secret, err := g.resolveSecret()
	if err != nil {
		return "", err
	}
	nodeAddr := g.NodeAddr()
	claims := jwt.MapClaims{
		"sub":      wallet,
		"wallet":   wallet,
		"role":     role,
		"node":     nodeAddr,
		"iat":      iat.Unix(),
		"orig_iat": origIat.Unix(),
		"exp":      exp.Unix(),
	}
	if deviceID != "" {
		claims["dev"] = deviceID
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func (g *WalletAuthGuard) resolveSecret() ([]byte, error) {
	if g.secretProvider != nil {
		s, err := g.secretProvider()
		if err != nil {
			return nil, err
		}
		if len(s) == 0 {
			return nil, errors.New("empty JWT secret from provider")
		}
		return s, nil
	}
	if len(g.jwtSecret) == 0 {
		return nil, errors.New("JWT secret not configured")
	}
	return g.jwtSecret, nil
}

func (g *WalletAuthGuard) respondAuthFailure(w http.ResponseWriter, r *http.Request, wallet, clientIP, reason string, justBlocked bool, retrySec int) {
	if justBlocked {
		w.Header().Set("Retry-After", strconv.Itoa(retrySec))
		g.emitAudit(r, wallet, AuditEventLoginDenied, map[string]string{
			"reason": ErrCodeWalletBlocked,
			"cause":  reason,
			"ip":     clientIP,
		})
		WriteCatalogError(w, r, ErrCodeWalletBlocked)
		return
	}
	g.emitAudit(r, wallet, AuditEventLoginFailed, map[string]string{
		"reason": reason,
		"ip":     clientIP,
	})
	WriteCatalogError(w, r, ErrCodeAuthFailed)
}

func (g *WalletAuthGuard) isBlockedLocked(now time.Time, wallet, clientIP string) (bool, int) {
	var maxUntil time.Time
	for _, key := range []string{"w:" + wallet, "ip:" + clientIP} {
		tr, ok := g.failuresByKey[key]
		if !ok {
			continue
		}
		if now.Before(tr.blockedUntil) && tr.blockedUntil.After(maxUntil) {
			maxUntil = tr.blockedUntil
		}
	}
	if !maxUntil.IsZero() {
		sec := int(math.Ceil(maxUntil.Sub(now).Seconds()))
		if sec < 1 {
			sec = 1
		}
		return true, sec
	}
	return false, 0
}

func (g *WalletAuthGuard) recordFailureLocked(now time.Time, wallet, clientIP string) (blocked bool, retrySec int) {
	cutoff := now.Add(-g.failureWindow)
	for _, key := range []string{"w:" + wallet, "ip:" + clientIP} {
		tr, ok := g.failuresByKey[key]
		if !ok {
			tr = &failureTracker{}
			g.failuresByKey[key] = tr
		}
		// Filter out attempts older than the 10-minute sliding window.
		kept := tr.failures[:0]
		for _, ts := range tr.failures {
			if !ts.Before(cutoff) {
				kept = append(kept, ts)
			}
		}
		tr.failures = append(kept, now)
		if len(tr.failures) >= g.maxFailures {
			tr.blockedUntil = now.Add(g.blockDuration)
			blocked = true
		}
	}
	if blocked {
		retrySec = int(math.Ceil(g.blockDuration.Seconds()))
		if retrySec < 1 {
			retrySec = 1
		}
	}
	return blocked, retrySec
}

func (g *WalletAuthGuard) clearFailuresLocked(wallet, clientIP string) {
	delete(g.failuresByKey, "w:"+wallet)
	delete(g.failuresByKey, "ip:"+clientIP)
}

func (g *WalletAuthGuard) purgeExpiredNoncesLocked(now time.Time) {
	for k, v := range g.noncesByVal {
		if now.After(v.ExpiresAt) || v.Used {
			delete(g.noncesByVal, k)
			if g.latestByWallet[v.Wallet] == k {
				delete(g.latestByWallet, v.Wallet)
			}
		}
	}
}

func (g *WalletAuthGuard) emitAudit(r *http.Request, actor, eventType string, refs map[string]string) {
	if g.audit == nil {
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
	g.audit.RecordAudit(ctx, AuditEvent{
		Timestamp:   g.nowFunc().UTC().UnixMilli(),
		EventType:   eventType,
		Actor:       actor,
		PayloadRefs: refs,
	})
}

func parseISO8601(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func claimInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(clientStatus(status))
	_ = json.NewEncoder(w).Encode(payload)
}
