// Cross-origin rules.

package middleware

import (
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware returns a configured CORS middleware for the API Gateway.
func CORSMiddleware(allowedOrigins string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		o := strings.TrimRight(strings.TrimSpace(origin), "/")
		if o != "" {
			allowed[o] = struct{}{}
		}
	}

	isAllowedOrigin := func(origin string) bool {
		if origin == "" {
			return true
		}
		if _, ok := allowed[origin]; ok {
			return true
		}
		if isProductionEnvironment() {
			return false
		}
		return isDevelopmentOrigin(origin)
	}

	corsConfig := cors.Config{
		AllowOriginFunc: isAllowedOrigin,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		// If-Match carries the optimistic-concurrency revision id on agent,
		// mission, legend and toolset writes. Omitting it here fails the
		// preflight ("request header field if-match is not allowed"), so the
		// PUT never leaves the browser cross-origin.
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "If-Match", "X-Workspace-Id"},
		ExposeHeaders:    []string{"Content-Length", "ETag"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}
	return cors.New(corsConfig)
}

func isProductionEnvironment() bool {
	return os.Getenv("RAILWAY_ENVIRONMENT") == "production" ||
		os.Getenv("GO_ENV") == "production"
}

// isDevelopmentOrigin allows Flutter's dynamically assigned local dev ports
// without accepting lookalike domains such as localhost.example.com.
func isDevelopmentOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1"
}
