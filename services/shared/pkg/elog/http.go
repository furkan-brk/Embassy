// Gives every request an id and a trace id.

package elog

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

// HeaderRequestID is the request correlation header (set by the edge).
const HeaderRequestID = "X-Request-Id"

// HeaderTraceparent is the W3C Trace Context header.
const HeaderTraceparent = "traceparent"

// Middleware puts request_id and trace_id into every request's context, so
// log lines written with slog.*Context(r.Context(), …) carry both as JSON
// fields (F-FND-04). The request id comes from X-Request-Id when it is safe
// (≤ 128 chars of [A-Za-z0-9._-]) and is otherwise generated; it is echoed in
// the response. The trace id is the W3C traceparent trace-id when valid and
// is otherwise generated.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		reqID := RequestID(ctx)
		if reqID == "" {
			if reqID = SanitizeRequestID(r.Header.Get(HeaderRequestID)); reqID == "" {
				reqID = randomHex(16)
			}
			ctx = WithRequestID(ctx, reqID)
		}
		if TraceID(ctx) == "" {
			ctx = WithTraceID(ctx, TraceIDFromHeader(r.Header))
		}
		w.Header().Set(HeaderRequestID, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TraceIDFromHeader returns the trace-id of a valid W3C traceparent header
// ("00-<32 hex>-<16 hex>-<2 hex>", not all zeros), or a new random one.
func TraceIDFromHeader(h http.Header) string {
	parts := strings.Split(strings.TrimSpace(h.Get(HeaderTraceparent)), "-")
	if len(parts) == 4 && len(parts[0]) == 2 && parts[0] != "ff" && isLowerHex(parts[1], 32) &&
		isLowerHex(parts[2], 16) && isLowerHex(parts[3], 2) && strings.Trim(parts[1], "0") != "" {
		return parts[1]
	}
	return NewTraceID()
}

// NewTraceID returns a random 32-hex-digit trace id.
func NewTraceID() string { return randomHex(16) }

// SanitizeRequestID returns id when it is 1–128 chars of [A-Za-z0-9._-],
// else "" (a client cannot inject log syntax through the header).
func SanitizeRequestID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 128 {
		return ""
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-') {
			return ""
		}
	}
	return id
}

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
