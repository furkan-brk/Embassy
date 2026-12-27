// Sends the tool request, with address checks, a timeout and a size limit.

package toolgate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
)

// Executor limits (F-MCP-04).
const (
	DefaultTimeout   = 10 * time.Second
	MaxTimeout       = 30 * time.Second
	MaxErrorBodyText = 2 << 10   // upstream error bodies reach the agent cut to 2 KiB
	DefaultMaxBody   = 256 << 10 // success bodies are capped by the caller's limit
)

// ClampTimeout keeps an operator value within (0, MaxTimeout]; 0 → DefaultTimeout.
func ClampTimeout(d time.Duration) time.Duration {
	switch {
	case d <= 0:
		return DefaultTimeout
	case d > MaxTimeout:
		return MaxTimeout
	}
	return d
}

// ParseTimeout reads EMBASSY_TOOL_TIMEOUT-style values ("10s", "15") and clamps them.
func ParseTimeout(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultTimeout, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		var secs int
		if _, scanErr := fmt.Sscanf(raw, "%d", &secs); scanErr != nil || fmt.Sprint(secs) != raw {
			return 0, fmt.Errorf("toolgate: timeout %q is not a duration", raw)
		}
		d = time.Duration(secs) * time.Second
	}
	return ClampTimeout(d), nil
}

// Credential is the upstream's static header (e.g. "Authorization: Bearer …"
// or "X-Api-Key: …"). Its value never reaches logs, errors or JSON.
type Credential struct {
	Header string
	value  string
}

// NewCredential builds a credential; header "" means Authorization.
func NewCredential(header, value string) Credential {
	header = strings.TrimSpace(header)
	if header == "" {
		header = "Authorization"
	}
	return Credential{Header: header, value: value}
}

// Bearer is NewCredential("Authorization", "Bearer "+token).
func Bearer(token string) Credential { return NewCredential("Authorization", "Bearer "+token) }

// Empty reports whether no secret is configured.
func (c Credential) Empty() bool { return c.value == "" }

func (c Credential) apply(req *http.Request) {
	if !c.Empty() {
		req.Header.Set(c.Header, c.value)
	}
}

func (c Credential) String() string {
	if c.Empty() {
		return "Credential{none}"
	}
	return "Credential{" + c.Header + ": [REDACTED]}"
}
func (c Credential) GoString() string             { return c.String() }
func (c Credential) Format(f fmt.State, _ rune)   { _, _ = io.WriteString(f, c.String()) }
func (c Credential) MarshalJSON() ([]byte, error) { return []byte(`"[REDACTED]"`), nil }
func (c Credential) LogValue() slog.Value         { return slog.StringValue(c.String()) }

// Result is one upstream answer.
type Result struct {
	Status    int
	Body      []byte
	Truncated bool
}

// IsError reports a failed call (HTTP status ≥ 400).
func (r Result) IsError() bool { return r.Status >= 400 }

// Executor calls the organisation's upstream API for one tool (F-MCP-04).
// Every request goes through the SSRF guard WITHOUT redirects; the upstream
// base URL must therefore be in the guard's allow-list (ALLOWED_TOOL_CIDRS)
// when it is an internal address.
type Executor struct {
	BaseURL    string
	Guard      *netguard.Guard
	Timeout    time.Duration
	Credential Credential
	// Credentials, when set, is read on every call and wins over Credential
	// when it returns one (the vault-sealed CredentialStore, F-MCP-04). An
	// error fails the call closed: a stored secret behind a locked vault is
	// never replaced by a weaker fallback.
	Credentials func(ctx context.Context) (Credential, error)
	MaxBody     int64
	// Client is optional (tests); its Timeout is always overridden.
	Client *http.Client
}

// ErrUpstreamTimeout: the upstream did not answer within Timeout.
var ErrUpstreamTimeout = newPortError("toolgate: upstream did not answer in time", embassyports.ErrUpstreamTimeout)

// ErrSSRFBlocked: the guard refused the destination (not in
// ALLOWED_TOOL_CIDRS, metadata / link-local, a redirect, a bad host).
var ErrSSRFBlocked = newPortError("toolgate: destination blocked by the SSRF guard", embassyports.ErrSSRFBlocked)

// ErrUpstreamFailed: the upstream could not be reached (connection refused,
// TLS error …). An HTTP error status is a Result, not this error.
var ErrUpstreamFailed = newPortError("toolgate: upstream call failed", embassyports.ErrUpstream)

// isSSRF reports a guard refusal anywhere in err's chain.
func isSSRF(err error) bool {
	return errors.Is(err, netguard.ErrBlocked) || errors.Is(err, netguard.ErrRedirectBlocked)
}

// Call builds the request from def (shared openapi.BuildRequest — the same
// convention the platform uses) and executes it.
func (e *Executor) Call(ctx context.Context, def openapi.Tool, args map[string]any) (Result, error) {
	if e.Guard == nil {
		return Result{}, errors.New("toolgate: executor needs an SSRF guard")
	}
	timeout := ClampTimeout(e.Timeout)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := openapi.BuildRequest(ctx, e.BaseURL, &def, args, nil)
	if err != nil {
		return Result{}, fmt.Errorf("toolgate: build request: %w", err)
	}
	cred := e.Credential
	if e.Credentials != nil {
		stored, err := e.Credentials(ctx)
		if err != nil {
			return Result{}, fmt.Errorf("toolgate: upstream credential: %w", err)
		}
		if !stored.Empty() {
			cred = stored
		}
	}
	cred.apply(req)
	client := &http.Client{Timeout: timeout}
	if e.Client != nil {
		c := *e.Client
		c.Timeout = timeout
		client = &c
	}
	limit := e.MaxBody
	if limit <= 0 {
		limit = DefaultMaxBody
	}
	resp, err := e.Guard.WithoutRedirects().DoResponse(client, req)
	if err != nil {
		if ctx.Err() != nil || isTimeout(err) {
			return Result{}, fmt.Errorf("%w (%s) — raise EMBASSY_TOOL_TIMEOUT (max %s) if the upstream is just slow",
				ErrUpstreamTimeout, timeout, MaxTimeout)
		}
		if isSSRF(err) {
			return Result{}, fmt.Errorf("%w: %w", ErrSSRFBlocked, stripSecret(err, cred))
		}
		return Result{}, fmt.Errorf("%w: %w", ErrUpstreamFailed, stripSecret(err, cred))
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, fmt.Errorf("%w (%s)", ErrUpstreamTimeout, timeout)
		}
		return Result{}, fmt.Errorf("toolgate: read upstream body: %w", err)
	}
	res := Result{Status: resp.StatusCode, Body: body}
	if int64(len(body)) > limit {
		res.Body, res.Truncated = body[:limit], true
	}
	if res.IsError() && len(res.Body) > MaxErrorBodyText {
		res.Body, res.Truncated = res.Body[:MaxErrorBodyText], true
	}
	return res, nil
}

func isTimeout(err error) bool {
	var te interface{ Timeout() bool }
	return errors.As(err, &te) && te.Timeout() || errors.Is(err, context.DeadlineExceeded)
}

// stripSecret removes the credential value from an error message, should a
// transport ever echo a header.
func stripSecret(err error, c Credential) error {
	if c.Empty() || !strings.Contains(err.Error(), c.value) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), c.value, "[REDACTED]"))
}
