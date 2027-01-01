// Package pushsub checks browser Web Push subscriptions and reads push
// service answers. agent-service and the Embassy node share it; encrypting and
// sending stays with them (webpush-go is not a dependency of shared).
package pushsub

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/agenttale/shared/pkg/netguard"
)

// MaxEndpointLen bounds a stored push service URL.
const MaxEndpointLen = 1024

// ErrInvalid is returned for a subscription that must not be stored.
var ErrInvalid = errors.New("invalid push subscription")

// Input is PushSubscription.toJSON() as the browser sends it.
type Input struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// DecodeKey decodes base64url with or without padding.
func DecodeKey(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(s), "="))
}

// ValidKeys reports whether p256dh is a P-256 public key and auth 16 bytes.
func ValidKeys(p256dh, auth string) bool {
	pk, err := DecodeKey(p256dh)
	if err != nil || len(pk) != 65 || pk[0] != 4 {
		return false
	}
	if _, err := ecdh.P256().NewPublicKey(pk); err != nil {
		return false
	}
	a, err := DecodeKey(auth)
	return err == nil && len(a) == 16
}

// CheckEndpoint accepts an absolute https URL of bounded length whose host
// resolves to an address guard allows. The server POSTs to whatever URL a
// browser handed it, so this is the SSRF wall. devHost (may be nil) names local
// test receivers that skip it and may use http.
func CheckEndpoint(guard *netguard.Guard, raw string, devHost func(host string) bool) error {
	if raw == "" || len(raw) > MaxEndpointLen {
		return fmt.Errorf("%w: endpoint must be 1-%d bytes", ErrInvalid, MaxEndpointLen)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return fmt.Errorf("%w: endpoint must be an absolute URL", ErrInvalid)
	}
	dev := devHost != nil && devHost(u.Hostname())
	if u.Scheme != "https" && (!dev || u.Scheme != "http") {
		return fmt.Errorf("%w: endpoint must be https", ErrInvalid)
	}
	if dev {
		return nil
	}
	if err := guard.Check(raw); err != nil {
		return fmt.Errorf("%w: endpoint host is not allowed", ErrInvalid)
	}
	return nil
}

// Outcome classifies one push service answer.
type Outcome int

const (
	Sent     Outcome = iota
	Gone             // 404/410: the subscription no longer exists
	Retry            // network error, 429, 5xx
	Rejected         // other 4xx: retrying the same message will not help
)

// Classify maps a push service status to an Outcome.
func Classify(status int) Outcome {
	switch {
	case status >= 200 && status < 300:
		return Sent
	case status == http.StatusNotFound || status == http.StatusGone:
		return Gone
	case status == http.StatusTooManyRequests || status >= 500:
		return Retry
	default:
		return Rejected
	}
}
