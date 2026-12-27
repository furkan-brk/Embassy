// Request limit per IP address.

package gateway

import (
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Default per-IP rate limiter settings for the node edge (F-GW-01).
const (
	DefaultRatePerSecond = 20.0 // sustained requests/sec per IP
	DefaultBurst         = 40   // burst capacity per IP
	maxTrackedIPBuckets  = 8192
	bucketIdleTTL        = 10 * time.Minute
)

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

// IPRateLimiter implements a thread-safe per-IP token bucket rate limiter
// (Plan §3.2, §8 F-GW-01).
type IPRateLimiter struct {
	mu      sync.Mutex
	rate    float64 // tokens added per second
	burst   float64 // maximum tokens in bucket
	buckets map[string]*tokenBucket
	nowFunc func() time.Time
}

// NewIPRateLimiter creates a per-IP token bucket limiter with the given
// refill rate (tokens/second) and burst capacity. Non-positive values fall
// back to DefaultRatePerSecond and DefaultBurst.
func NewIPRateLimiter(ratePerSecond float64, burst int) *IPRateLimiter {
	if ratePerSecond <= 0 {
		ratePerSecond = DefaultRatePerSecond
	}
	if burst <= 0 {
		burst = DefaultBurst
	}
	return &IPRateLimiter{
		rate:    ratePerSecond,
		burst:   float64(burst),
		buckets: make(map[string]*tokenBucket),
		nowFunc: time.Now,
	}
}

// SetClock overrides the time source (for deterministic unit tests).
func (l *IPRateLimiter) SetClock(now func() time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now != nil {
		l.nowFunc = now
	}
}

// Allow consumes one token from ip's bucket and reports whether the request is
// permitted. If denied, retryAfterSeconds indicates the minimum wait time (>=1).
func (l *IPRateLimiter) Allow(ip string) (allowed bool, retryAfterSeconds int) {
	if ip == "" {
		ip = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.nowFunc()
	b, ok := l.buckets[ip]
	if !ok {
		if len(l.buckets) >= maxTrackedIPBuckets {
			l.evictStaleLocked(now)
		}
		l.buckets[ip] = &tokenBucket{
			tokens:   l.burst - 1,
			lastSeen: now,
		}
		return true, 0
	}

	elapsed := now.Sub(b.lastSeen).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
		b.lastSeen = now
	}

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true, 0
	}

	deficit := 1.0 - b.tokens
	waitSec := int(math.Ceil(deficit / l.rate))
	if waitSec < 1 {
		waitSec = 1
	}
	return false, waitSec
}

func (l *IPRateLimiter) evictStaleLocked(now time.Time) {
	for ip, b := range l.buckets {
		if now.Sub(b.lastSeen) > bucketIdleTTL {
			delete(l.buckets, ip)
		}
	}
	// If still at capacity (e.g. sudden IP flood), evict the oldest entry.
	if len(l.buckets) >= maxTrackedIPBuckets {
		var oldestIP string
		var oldestTime time.Time
		first := true
		for ip, b := range l.buckets {
			if first || b.lastSeen.Before(oldestTime) {
				oldestIP = ip
				oldestTime = b.lastSeen
				first = false
			}
		}
		if oldestIP != "" {
			delete(l.buckets, oldestIP)
		}
	}
}

// ClientIPFromRequest extracts the remote IP from r.RemoteAddr without
// trusting spoofable X-Forwarded-For or X-Real-IP headers on the public edge.
func ClientIPFromRequest(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	addr := strings.TrimSpace(r.RemoteAddr)
	if addr == "" {
		return "unknown"
	}
	if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
		return host
	}
	return addr
}
