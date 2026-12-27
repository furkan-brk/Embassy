// Which proxies may set the client address.

package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

// privateNetworkCIDRs are the RFC1918 + link-local ranges every reverse proxy
// in this stack sits on: Railway's edge connects to the container over its
// own private network, and in Docker Compose the gateway reaches backend
// services over the compose bridge network — never over a public address.
var privateNetworkCIDRs = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

// ApplyTrustedProxies configures r to trust X-Forwarded-For/X-Real-IP only
// when the immediate TCP peer is on a private network.
//
// SECURITY: gin's default (no SetTrustedProxies call) trusts every peer's
// X-Forwarded-For header unconditionally, so c.ClientIP() — which every
// RateLimiter in this codebase keys on — can be spoofed by any caller simply
// by setting that header, defeating rate limiting entirely (auth
// brute-force, expensive-endpoint abuse). A direct public-internet caller's
// TCP peer address is NOT spoofable (TCP requires a real handshake), so
// restricting trust to private-network peers means only our own reverse
// proxy's forwarded value is ever honored; a public caller's forged header
// is ignored and c.ClientIP() falls back to their real connecting address.
func ApplyTrustedProxies(r *gin.Engine) {
	if err := r.SetTrustedProxies(privateNetworkCIDRs); err != nil {
		log.Printf("[middleware] SetTrustedProxies failed (falling back to gin default, ClientIP() may trust any caller): %v", err)
	}
}
