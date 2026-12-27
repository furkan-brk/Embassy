// Request log that hides wallets and tokens.

package middleware

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var authNoncePathPattern = regexp.MustCompile(`(?i)(/api/v1/auth/nonce/)[^/?#]+`)

// SecureLogger is Gin's request logger with auth-sensitive path/query values
// redacted. The default Gin logger prints the full path, which leaks wallet
// addresses for GET /auth/nonce/:wallet and can leak token-like values if a
// future auth endpoint accepts them in the query string.
func SecureLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		path := RedactAuthLogPath(p.Path)
		return fmt.Sprintf("[GIN] %v | %3d | %13v | %15s | %-7s %#v\n",
			p.TimeStamp.Format("2006/01/02 - 15:04:05"),
			p.StatusCode,
			p.Latency,
			p.ClientIP,
			p.Method,
			path,
		)
	})
}

// RedactAuthLogPath removes credential-bearing or account-identifying values
// from request paths before they are written to access logs.
func RedactAuthLogPath(path string) string {
	if path == "" {
		return path
	}
	parts := strings.SplitN(path, "?", 2)
	cleanPath := authNoncePathPattern.ReplaceAllString(parts[0], "${1}:wallet")
	if len(parts) == 1 {
		return cleanPath
	}

	values, err := url.ParseQuery(parts[1])
	if err != nil {
		return cleanPath + "?[redacted-query]"
	}
	for key := range values {
		if isSensitiveQueryKey(key) {
			values[key] = []string{"[redacted]"}
		}
	}
	return cleanPath + "?" + values.Encode()
}

func isSensitiveQueryKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "token", "ticket", "access_token", "id_token", "refresh_token", "authorization",
		"password", "signature", "nonce", "email", "wallet":
		return true
	default:
		return false
	}
}
