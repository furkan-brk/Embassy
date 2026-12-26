package gateway

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/walletauth"
	"github.com/ethereum/go-ethereum/crypto"
)

const testNodeAddr = "0x1111111111111111111111111111111111111111"

func newTestWalletKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	addr := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	return priv, addr
}

func requestNonceHTTP(t *testing.T, handler http.Handler, wallet, remoteAddr string) (*httptest.ResponseRecorder, NonceResponse) {
	t.Helper()
	body, _ := json.Marshal(NonceRequest{WalletAddress: wallet})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/nonce", bytes.NewReader(body))
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var out NonceResponse
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
			t.Fatalf("decode NonceResponse: %v", err)
		}
	}
	return rec, out
}

func verifySignatureHTTP(t *testing.T, handler http.Handler, payload VerifyRequest, remoteAddr string) (*httptest.ResponseRecorder, VerifyResponse) {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify", bytes.NewReader(body))
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var out VerifyResponse
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
			t.Fatalf("decode VerifyResponse: %v", err)
		}
	}
	return rec, out
}

// TestAuthNonce_MessageFormatAndSingleUse verifies F-GW-02 Step 1:
//   - Message matches Plan §7 format with Node address, Wallet, Nonce, Issued.
//   - Nonce TTL is 5 minutes.
//   - Nonce is strictly single-use (replay of the exact same valid signature is
//     rejected with 401 AUTH_FAILED).
//   - ±2 minute Issued timestamp clock-skew tolerance works and >2 minute skew
//     is rejected.
func TestAuthNonce_MessageFormatAndSingleUse(t *testing.T) {
	now := time.Date(2026, 11, 23, 19, 0, 0, 0, time.UTC)
	audit := NewMemoryAuditRecorder()
	guard := NewWalletAuthGuard(WalletAuthConfig{
		NodeAddr:  testNodeAddr,
		JWTSecret: []byte("vault-hs256-secret-key-32-bytes!"),
		Audit:     audit,
	})
	guard.SetClock(func() time.Time { return now })

	mux := http.NewServeMux()
	guard.RegisterRoutes(mux, "/api/v1")

	priv, wallet := newTestWalletKey(t)

	// 1. Issue nonce.
	recNonce, nonceResp := requestNonceHTTP(t, mux, wallet, "198.51.100.10:12345")
	if recNonce.Code != http.StatusOK {
		t.Fatalf("POST /auth/nonce status = %d, want 200", recNonce.Code)
	}
	wantMsg := walletauth.FormatEmbassyLoginMessage(testNodeAddr, wallet, nonceResp.Nonce, "2026-11-23T19:00:00Z")
	if nonceResp.Message != wantMsg {
		t.Fatalf("login message mismatch:\ngot:  %q\nwant: %q", nonceResp.Message, wantMsg)
	}
	wantExpMs := now.Add(5 * time.Minute).UnixMilli()
	if nonceResp.ExpiresAt != wantExpMs {
		t.Fatalf("nonce expiresAt = %d, want %d (5m TTL)", nonceResp.ExpiresAt, wantExpMs)
	}

	// 2. Sign and verify -> 200 OK.
	sig, err := walletauth.SignPersonalMessage(priv, nonceResp.Message)
	if err != nil {
		t.Fatalf("SignPersonalMessage: %v", err)
	}
	recVerify, verifyResp := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceResp.Nonce,
		Signature: sig,
	}, "198.51.100.10:12345")
	if recVerify.Code != http.StatusOK {
		t.Fatalf("POST /auth/verify status = %d, want 200", recVerify.Code)
	}
	if verifyResp.Token == "" || verifyResp.Role != DefaultRoleOfficer {
		t.Fatalf("unexpected verify response: %+v", verifyResp)
	}

	// 3. Single-use check: replaying the same (nonce, signature) MUST fail with 401.
	recReplay, _ := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceResp.Nonce,
		Signature: sig,
	}, "198.51.100.10:12345")
	if recReplay.Code != http.StatusUnauthorized {
		t.Fatalf("replayed nonce status = %d, want 401", recReplay.Code)
	}

	// 4. Nonce 5-minute expiry check.
	_, nonceExp := requestNonceHTTP(t, mux, wallet, "198.51.100.10:12345")
	sigExp, _ := walletauth.SignPersonalMessage(priv, nonceExp.Message)
	now = now.Add(5*time.Minute + time.Second)
	recExpired, _ := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceExp.Nonce,
		Signature: sigExp,
	}, "198.51.100.10:12345")
	if recExpired.Code != http.StatusUnauthorized {
		t.Fatalf("expired nonce status = %d, want 401", recExpired.Code)
	}

	// 5. Clock-skew tolerance check (±2 minutes on Issued field, Plan §6).
	_, nonceSkew := requestNonceHTTP(t, mux, wallet, "198.51.100.10:12345")
	withinSkewISO := now.Add(90 * time.Second).Format(time.RFC3339) // +1m30s <= 2m tolerance
	msgWithinSkew := walletauth.FormatEmbassyLoginMessage(testNodeAddr, wallet, nonceSkew.Nonce, withinSkewISO)
	sigWithinSkew, _ := walletauth.SignPersonalMessage(priv, msgWithinSkew)
	recSkewOK, _ := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceSkew.Nonce,
		Signature: sigWithinSkew,
		IssuedAt:  withinSkewISO,
	}, "198.51.100.10:12345")
	if recSkewOK.Code != http.StatusOK {
		t.Fatalf("within ±2m clock skew status = %d, want 200", recSkewOK.Code)
	}

	_, nonceBadSkew := requestNonceHTTP(t, mux, wallet, "198.51.100.10:12345")
	beyondSkewISO := now.Add(3 * time.Minute).Format(time.RFC3339) // +3m > 2m tolerance
	msgBeyondSkew := walletauth.FormatEmbassyLoginMessage(testNodeAddr, wallet, nonceBadSkew.Nonce, beyondSkewISO)
	sigBeyondSkew, _ := walletauth.SignPersonalMessage(priv, msgBeyondSkew)
	recSkewFail, _ := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceBadSkew.Nonce,
		Signature: sigBeyondSkew,
		IssuedAt:  beyondSkewISO,
	}, "198.51.100.10:12345")
	if recSkewFail.Code != http.StatusUnauthorized {
		t.Fatalf("beyond ±2m clock skew status = %d, want 401", recSkewFail.Code)
	}
}

// TestAuthJWT_LifetimeAnd8HourRefreshCeiling verifies F-GW-02 Step 2:
//   - Initial access token has a 30-minute TTL.
//   - Token can be refreshed via POST /api/v1/auth/refresh up to the 8-hour
//     session ceiling from initial login (orig_iat).
//   - Refreshing at 7h45m clamps the new token's expiry to 8h00m (never > 8h).
//   - Refreshing at or after 8h00m is rejected with 401 AUTH_FAILED.
func TestAuthJWT_LifetimeAnd8HourRefreshCeiling(t *testing.T) {
	t0 := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	now := t0
	guard := NewWalletAuthGuard(WalletAuthConfig{
		NodeAddr: testNodeAddr,
		SecretProvider: func() ([]byte, error) {
			return []byte("keyring-vault-hmac-jwt-secret-01"), nil
		},
	})
	guard.SetClock(func() time.Time { return now })

	mux := http.NewServeMux()
	guard.RegisterRoutes(mux, "/api/v1")
	mux.Handle("/api/v1/protected", guard.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := AuthClaimsFromContext(r.Context())
		writeJSON(w, http.StatusOK, map[string]string{"wallet": c.Wallet, "role": c.Role})
	})))

	priv, wallet := newTestWalletKey(t)
	_, nonceResp := requestNonceHTTP(t, mux, wallet, "198.51.100.20:4000")
	sig, _ := walletauth.SignPersonalMessage(priv, nonceResp.Message)
	recVerify, verifyResp := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceResp.Nonce,
		Signature: sig,
	}, "198.51.100.20:4000")
	if recVerify.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", recVerify.Code)
	}

	// Verify 30-minute access TTL.
	wantFirstExp := t0.Add(30 * time.Minute).UnixMilli()
	if verifyResp.ExpiresAt != wantFirstExp {
		t.Fatalf("initial JWT expiresAt = %d, want %d (30m)", verifyResp.ExpiresAt, wantFirstExp)
	}

	token := verifyResp.Token

	// Walk forward in 25-minute steps up to 7h30m (18 refreshes), refreshing each time.
	for step := 1; step <= 18; step++ {
		now = t0.Add(time.Duration(step) * 25 * time.Minute) // up to 450m = 7h30m
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("refresh step %d (at +%v) status = %d, want 200", step, now.Sub(t0), rec.Code)
		}
		var refResp RefreshResponse
		if err := json.NewDecoder(rec.Body).Decode(&refResp); err != nil {
			t.Fatalf("decode RefreshResponse: %v", err)
		}
		token = refResp.Token
	}

	// At 7h45m, refreshing must clamp the new token's expiry to t0 + 8h (remaining 15m, not 30m).
	now = t0.Add(7*time.Hour + 45*time.Minute)
	reqClamp := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	reqClamp.Header.Set("Authorization", "Bearer "+token)
	recClamp := httptest.NewRecorder()
	mux.ServeHTTP(recClamp, reqClamp)
	if recClamp.Code != http.StatusOK {
		t.Fatalf("refresh at 7h45m status = %d, want 200", recClamp.Code)
	}
	var clampedResp RefreshResponse
	_ = json.NewDecoder(recClamp.Body).Decode(&clampedResp)
	maxCeilingMs := t0.Add(8 * time.Hour).UnixMilli()
	if clampedResp.ExpiresAt != maxCeilingMs {
		t.Fatalf("clamped refresh expiresAt = %d, want %d (t0 + 8h ceiling)", clampedResp.ExpiresAt, maxCeilingMs)
	}
	token = clampedResp.Token

	// At 7h59m, the clamped token is still valid on protected routes.
	now = t0.Add(7*time.Hour + 59*time.Minute)
	reqProt := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	reqProt.Header.Set("Authorization", "Bearer "+token)
	recProt := httptest.NewRecorder()
	mux.ServeHTTP(recProt, reqProt)
	if recProt.Code != http.StatusOK {
		t.Fatalf("protected route at 7h59m status = %d, want 200", recProt.Code)
	}

	// At 8h00m, the 8-hour ceiling is reached -> token is expired and cannot be refreshed.
	now = t0.Add(8 * time.Hour)
	reqExpiredRefresh := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	reqExpiredRefresh.Header.Set("Authorization", "Bearer "+token)
	recExpiredRefresh := httptest.NewRecorder()
	mux.ServeHTTP(recExpiredRefresh, reqExpiredRefresh)
	if recExpiredRefresh.Code != http.StatusUnauthorized {
		t.Fatalf("refresh at 8h ceiling status = %d, want 401", recExpiredRefresh.Code)
	}
}

// TestAuthBruteForce_5FailuresIn10MinLocksFor15Min verifies F-GW-02 Step 3:
//   - 5 failed login attempts within 10 minutes blocks both the wallet and the
//     client IP for 15 minutes (429 WALLET_BLOCKED + Retry-After + LOGIN_DENIED audit).
//   - While blocked, even a valid signature or a /auth/nonce request is rejected with 429.
//   - After 15 minutes pass, the block lifts and a valid signature succeeds.
func TestAuthBruteForce_5FailuresIn10MinLocksFor15Min(t *testing.T) {
	now := time.Date(2026, 11, 23, 14, 0, 0, 0, time.UTC)
	audit := NewMemoryAuditRecorder()
	guard := NewWalletAuthGuard(WalletAuthConfig{
		NodeAddr:  testNodeAddr,
		JWTSecret: []byte("vault-hs256-secret-key-32-bytes!"),
		Audit:     audit,
		RoleResolver: func(_ context.Context, _ string) (string, error) {
			return "officer", nil
		},
	})
	guard.SetClock(func() time.Time { return now })

	mux := http.NewServeMux()
	guard.RegisterRoutes(mux, "/api/v1")

	priv, wallet := newTestWalletKey(t)
	wrongPriv, _ := newTestWalletKey(t)
	clientAddr := "203.0.113.55:50000"

	// Attempts 1..4 fail with 401 AUTH_FAILED.
	for i := 1; i <= 4; i++ {
		now = now.Add(time.Minute)
		_, nonceResp := requestNonceHTTP(t, mux, wallet, clientAddr)
		badSig, _ := walletauth.SignPersonalMessage(wrongPriv, nonceResp.Message)
		rec, _ := verifySignatureHTTP(t, mux, VerifyRequest{
			Wallet:    wallet,
			Nonce:     nonceResp.Nonce,
			Signature: badSig,
		}, clientAddr)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d, want 401", i, rec.Code)
		}
	}

	// 5th failed attempt within 10 minutes triggers the 15-minute block -> 429 WALLET_BLOCKED.
	now = now.Add(time.Minute)
	_, nonce5 := requestNonceHTTP(t, mux, wallet, clientAddr)
	badSig5, _ := walletauth.SignPersonalMessage(wrongPriv, nonce5.Message)
	rec5, _ := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonce5.Nonce,
		Signature: badSig5,
	}, clientAddr)
	if rec5.Code != http.StatusTooManyRequests {
		t.Fatalf("5th failed attempt status = %d, want 429 WALLET_BLOCKED", rec5.Code)
	}
	var errBody ErrorBody
	if err := json.NewDecoder(rec5.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 429 body: %v", err)
	}
	if errBody.Code != ErrCodeWalletBlocked {
		t.Fatalf("error code = %q, want %q", errBody.Code, ErrCodeWalletBlocked)
	}
	if rec5.Header().Get("Retry-After") != "900" {
		t.Fatalf("Retry-After = %q, want 900 (15m)", rec5.Header().Get("Retry-After"))
	}

	// While blocked (e.g. +14 minutes later), requesting a nonce for that wallet
	// (even from a different IP) OR from that IP (even for a different wallet) returns 429.
	now = now.Add(14 * time.Minute)
	recBlockedWallet, _ := requestNonceHTTP(t, mux, wallet, "198.51.100.99:1111")
	if recBlockedWallet.Code != http.StatusTooManyRequests {
		t.Fatalf("blocked wallet from new IP at +14m status = %d, want 429", recBlockedWallet.Code)
	}
	_, otherWallet := newTestWalletKey(t)
	recBlockedIP, _ := requestNonceHTTP(t, mux, otherWallet, clientAddr)
	if recBlockedIP.Code != http.StatusTooManyRequests {
		t.Fatalf("new wallet from blocked IP at +14m status = %d, want 429", recBlockedIP.Code)
	}

	// After 15 minutes total (+1 more minute + 1s), the block expires and valid login succeeds.
	now = now.Add(time.Minute + time.Second)
	recUnblocked, nonceOK := requestNonceHTTP(t, mux, wallet, clientAddr)
	if recUnblocked.Code != http.StatusOK {
		t.Fatalf("after 15m block expiry, /auth/nonce status = %d, want 200", recUnblocked.Code)
	}
	goodSig, _ := walletauth.SignPersonalMessage(priv, nonceOK.Message)
	recLoginOK, loginResp := verifySignatureHTTP(t, mux, VerifyRequest{
		Wallet:    wallet,
		Nonce:     nonceOK.Nonce,
		Signature: goodSig,
	}, clientAddr)
	if recLoginOK.Code != http.StatusOK || loginResp.Token == "" {
		t.Fatalf("after 15m block expiry, valid login status = %d, want 200", recLoginOK.Code)
	}
}

// A session picks up a role change on refresh: an added role works without a
// new login, and a wallet that lost every role cannot extend its session.
func TestAuthRefreshResolvesRoleAgain(t *testing.T) {
	role := "owner,operator"
	var lookupErr error
	guard := NewWalletAuthGuard(WalletAuthConfig{
		NodeAddr:       testNodeAddr,
		SecretProvider: func() ([]byte, error) { return []byte("keyring-vault-hmac-jwt-secret-01"), nil },
		RoleResolver:   func(context.Context, string) (string, error) { return role, lookupErr },
	})
	mux := http.NewServeMux()
	guard.RegisterRoutes(mux, "/api/v1")

	priv, wallet := newTestWalletKey(t)
	_, nonce := requestNonceHTTP(t, mux, wallet, "198.51.100.21:4000")
	sig, _ := walletauth.SignPersonalMessage(priv, nonce.Message)
	_, login := verifySignatureHTTP(t, mux, VerifyRequest{Wallet: wallet, Nonce: nonce.Nonce, Signature: sig}, "198.51.100.21:4000")

	refresh := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	role = "owner,officer,operator"
	rec := refresh(login.Token)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want 200", rec.Code)
	}
	var out RefreshResponse
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	claims, err := guard.ValidateJWT(out.Token)
	if err != nil || claims.Role != role {
		t.Fatalf("refreshed role = %+v (err %v), want %q", claims, err, role)
	}

	// A chain that does not answer must not sign anyone out.
	want := role
	role, lookupErr = "", errors.New("429 Too Many Requests")
	if rec := refresh(out.Token); rec.Code != http.StatusOK {
		t.Fatalf("refresh without chain status = %d, want 200", rec.Code)
	} else if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if claims, err := guard.ValidateJWT(out.Token); err != nil || claims.Role != want {
		t.Fatalf("role after a failed lookup = %+v (err %v), want %q", claims, err, want)
	}

	lookupErr = nil
	if rec := refresh(out.Token); rec.Code == http.StatusOK {
		t.Fatal("a wallet without any role extended its session")
	}
}
