// HTTP API of the foreign runner.

package foreignrunner

// api.go is the runner's entire externally reachable surface: two routes, both
// under /internal and both gated by the shared internal-service token. There are
// deliberately NO public routes — workspace-service (and the Temporal worker
// running Legend nodes) are the only intended callers, and the binary should be
// reachable only over the compose network (see cmd/foreignrunner/main.go).

import (
	"context"
	"errors"
	"github.com/agenttale/embassy-service/apierr"
	"net/http"
	"time"

	"github.com/agenttale/shared/pkg/middleware"
	"github.com/gin-gonic/gin"
)

// API adapts Runner to HTTP.
type API struct {
	r *Runner
}

// NewAPI returns the HTTP API of r.
func NewAPI(r *Runner) *API { return &API{r: r} }

// RegisterRoutes mounts the internal API on rt. token is the shared
// INTERNAL_SERVICE_TOKEN; the middleware rejects a missing or wrong header
// with 401 before any handler runs.
func RegisterRoutes(rt *gin.Engine, api *API, token string) {
	g := rt.Group("/internal/foreign", middleware.InternalServiceAuth(token))
	g.POST("/run", api.Run)
	g.GET("/manifest", api.Manifest)
}

// Run handles POST /internal/foreign/run. The user's code failing is still a
// 200 with `error` set; only a runner-side failure is an error status.
func (a *API) Run(c *gin.Context) {
	// Bound the body before decoding: a hostile caller must not make the runner
	// buffer without limit. The code/input/vars are re-checked after decoding.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxStdinBytes+4<<10)
	var req RunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, err.Error())
		return
	}
	res, err := a.r.Run(c.Request.Context(), req)
	if err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

// Manifest handles GET /internal/foreign/manifest: which runtimes this runner
// can start and their clocks, so a caller can hide components the deployment
// cannot back.
func (a *API) Manifest(c *gin.Context) {
	limits := map[string]gin.H{}
	for name, spec := range a.r.specs {
		limits[name] = gin.H{
			"timeout_default_ms": spec.defaultTimeout / time.Millisecond,
			"timeout_max_ms":     spec.maxTimeout / time.Millisecond,
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"runtimes":         a.r.Runtimes(),
		"limits":           limits,
		"code_max_bytes":   MaxCodeBytes,
		"result_max_bytes": MaxResultBytes,
	})
}

// statusFor maps runner errors onto HTTP status codes: the caller's mistake is
// 400, a concurrency limit is 429, everything else is a runner-side failure
// (502 — the sandbox is "upstream").
func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrBadRequest):
		return http.StatusBadRequest
	case errors.Is(err, ErrBusy):
		return http.StatusTooManyRequests
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout
	default:
		return http.StatusBadGateway
	}
}
