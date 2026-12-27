// Refreshes the OAuth access token of a toolset when it is about to expire.

package embassy

// oauth.go implements the NON-INTERACTIVE half of OAuth 2.0 for toolsets:
// RFC 6749 §6 refresh_token grant. An admin supplies client_id, client_secret,
// refresh_token and token_endpoint by hand (that is how service-to-service
// access to most MCP servers is provisioned); this file exchanges them for a
// short-lived access token and caches it, encrypted, on the ToolSet row.
//
// There is deliberately NO authorization-code / redirect / consent flow here.
// Adding one is a separate, larger piece of work (callback route, state
// handling, per-user tokens) and is intentionally out of scope.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
)

// AuthTypeOAuthRefresh marks a toolset whose upstream credential is an OAuth
// access token refreshed on demand from a stored refresh token.
const AuthTypeOAuthRefresh = "oauth2_refresh"

// tokenExpirySkew is how early a cached access token is considered stale, so a
// call never goes out with a token that expires mid-flight.
const tokenExpirySkew = 60 * time.Second

// maxTokenBody caps the token endpoint response we read.
const maxTokenBody = 64 << 10

// tokenResponse is the RFC 6749 §5.1 success payload. refresh_token is present
// only on providers that rotate it.
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// ensureAccessToken returns a usable OAuth access token for ts, refreshing it
// through the token endpoint when the cached one is missing or (nearly)
// expired. Concurrent callers for the same toolset collapse into a single
// refresh via singleflight — providers that rotate refresh tokens invalidate
// the old one, so two parallel refreshes would race into invalid_grant.
//
// On a refresh rejection the toolset is flipped to Status "degraded" so the
// owner sees it needs reconnecting instead of it failing silently forever.
func (s *Service) ensureAccessToken(ctx context.Context, ts *models.ToolSet) (string, error) {
	if ts.AccessTokenEnc != "" && ts.AccessTokenExpiresAt != nil &&
		time.Now().Add(tokenExpirySkew).Before(*ts.AccessTokenExpiresAt) {
		tok, err := pkgcrypto.Decrypt(ts.AccessTokenEnc, s.encKey)
		if err != nil {
			return "", fmt.Errorf("access token decrypt failed (key changed?): %w", err)
		}
		if tok != "" {
			return tok, nil
		}
	}

	v, err, _ := s.refreshGroup.Do(ts.Slug, func() (any, error) {
		// Re-read inside the flight: a sibling call may have just refreshed.
		if database.DB != nil && ts.ID != 0 {
			var fresh models.ToolSet
			if err := database.DB.WithContext(ctx).Where("id = ?", ts.ID).First(&fresh).Error; err == nil {
				if fresh.AccessTokenEnc != "" && fresh.AccessTokenExpiresAt != nil &&
					time.Now().Add(tokenExpirySkew).Before(*fresh.AccessTokenExpiresAt) {
					tok, derr := pkgcrypto.Decrypt(fresh.AccessTokenEnc, s.encKey)
					if derr == nil && tok != "" {
						ts.AccessTokenEnc = fresh.AccessTokenEnc
						ts.AccessTokenExpiresAt = fresh.AccessTokenExpiresAt
						return tok, nil
					}
				}
			}
		}
		return s.refreshAccessToken(ctx, ts)
	})
	if err != nil {
		return "", err
	}
	tok, _ := v.(string)
	return tok, nil
}

// refreshAccessToken performs the refresh_token grant and persists the result.
// Never include client_secret or token material in an error — errors surface to
// the caller as tool output.
func (s *Service) refreshAccessToken(ctx context.Context, ts *models.ToolSet) (string, error) {
	endpoint := strings.TrimSpace(ts.TokenEndpoint)
	if endpoint == "" {
		return "", fmt.Errorf("oauth refresh failed, toolset needs reconnection: %w",
			fmt.Errorf("token_endpoint is not configured"))
	}
	clientID, clientSecret, refreshToken, err := s.oauthSecrets(ts)
	if err != nil {
		return "", err
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	if clientID != "" {
		form.Set("client_id", clientID)
	}
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}

	// Every outbound call — including this one — goes through the SSRF guard.
	if err := s.guard.Check(endpoint); err != nil {
		return "", fmt.Errorf("token_endpoint rejected: %w", err)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "agenttale-mcpbridge/1.0")

	body, status, err := s.guard.Do(s.http, req, maxTokenBody)
	if err != nil {
		return "", fmt.Errorf("token endpoint unreachable: %w", err)
	}
	if status >= 400 {
		s.markDegraded(ctx, ts, oauthErrorCode(body))
		return "", fmt.Errorf("oauth refresh failed, toolset needs reconnection: %w",
			fmt.Errorf("token endpoint returned HTTP %d (%s)", status, oauthErrorCode(body)))
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil || strings.TrimSpace(tr.AccessToken) == "" {
		s.markDegraded(ctx, ts, "malformed token response")
		return "", fmt.Errorf("oauth refresh failed, toolset needs reconnection: %w",
			fmt.Errorf("token endpoint returned no access_token"))
	}

	accessEnc, err := pkgcrypto.Encrypt(tr.AccessToken, s.encKey)
	if err != nil {
		return "", fmt.Errorf("credential encryption unavailable: %w", err)
	}
	expiresIn := tr.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600 // RFC 6749 leaves expires_in optional; assume one hour.
	}
	expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Second)

	updates := map[string]any{
		"access_token_enc":        accessEnc,
		"access_token_expires_at": expiresAt,
	}
	ts.AccessTokenEnc = accessEnc
	ts.AccessTokenExpiresAt = &expiresAt
	if rt := strings.TrimSpace(tr.RefreshToken); rt != "" && rt != mustPlain(s, ts.RefreshTokenEnc) {
		rtEnc, encErr := pkgcrypto.Encrypt(rt, s.encKey)
		if encErr != nil {
			return "", fmt.Errorf("credential encryption unavailable: %w", encErr)
		}
		updates["refresh_token_enc"] = rtEnc
		ts.RefreshTokenEnc = rtEnc
	}
	// A previously degraded toolset recovers on a successful refresh.
	recovered := ts.Status == "degraded"
	if recovered {
		updates["status"] = "active"
		ts.Status = "active"
	}
	if database.DB != nil && ts.ID != 0 {
		if err := database.DB.WithContext(ctx).Model(&models.ToolSet{}).
			Where("id = ?", ts.ID).Updates(updates).Error; err != nil {
			return "", err
		}
		s.cache.DeletePrefix(cachePrefix)
		if recovered {
			// Status is part of the published list; a plain token rotation is not.
			s.bustToolsetCaches()
		}
	}
	return tr.AccessToken, nil
}

// oauthSecrets decrypts the three stored OAuth secrets. The refresh token is
// mandatory; client id/secret are optional (public clients omit the secret).
func (s *Service) oauthSecrets(ts *models.ToolSet) (clientID, clientSecret, refreshToken string, err error) {
	if ts.RefreshTokenEnc == "" {
		return "", "", "", fmt.Errorf("oauth refresh failed, toolset needs reconnection: %w",
			fmt.Errorf("no refresh token stored"))
	}
	if refreshToken, err = pkgcrypto.Decrypt(ts.RefreshTokenEnc, s.encKey); err != nil {
		return "", "", "", fmt.Errorf("credential decrypt failed (key changed?): %w", err)
	}
	if ts.ClientIDEnc != "" {
		if clientID, err = pkgcrypto.Decrypt(ts.ClientIDEnc, s.encKey); err != nil {
			return "", "", "", fmt.Errorf("credential decrypt failed (key changed?): %w", err)
		}
	}
	if ts.ClientSecretEnc != "" {
		if clientSecret, err = pkgcrypto.Decrypt(ts.ClientSecretEnc, s.encKey); err != nil {
			return "", "", "", fmt.Errorf("credential decrypt failed (key changed?): %w", err)
		}
	}
	return clientID, clientSecret, refreshToken, nil
}

// mustPlain decrypts best-effort, returning "" on failure. Used only to decide
// whether a returned refresh token actually differs from the stored one.
func mustPlain(s *Service, enc string) string {
	if enc == "" {
		return ""
	}
	v, err := pkgcrypto.Decrypt(enc, s.encKey)
	if err != nil {
		return ""
	}
	return v
}

// markDegraded records that the toolset can no longer authenticate, so the
// owner sees a reconnect-needed state rather than an endlessly failing tool.
func (s *Service) markDegraded(ctx context.Context, ts *models.ToolSet, _ string) {
	ts.Status = "degraded"
	if database.DB == nil || ts.ID == 0 {
		return
	}
	if err := database.DB.WithContext(ctx).Model(&models.ToolSet{}).
		Where("id = ?", ts.ID).Update("status", "degraded").Error; err == nil {
		s.cache.DeletePrefix(cachePrefix)
		s.bustToolsetCaches()
	}
}

// oauthErrorCode extracts the RFC 6749 §5.2 "error" code from a failed token
// response for the log/error text. Never echoes the whole body — it can carry
// request context we do not want in tool output.
func oauthErrorCode(body []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error != "" {
		return e.Error
	}
	return "unknown_error"
}
