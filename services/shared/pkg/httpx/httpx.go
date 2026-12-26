// Package httpx writes error responses for the Gin services in one place
// (platform-parity RFC A.1). The JSON body is the one every service already
// sends — {"error": "<message>"} — so moving a handler onto httpx changes
// nothing for the frontend; what it adds is one code path that logs the
// failure with the request id (elog) and never leaks an internal error's text
// on a 5xx.
//
// Two ways in:
//
//   - JSON / Abort take a status and a message: a mechanical replacement for
//     c.JSON(status, gin.H{"error": msg}) and c.AbortWithStatusJSON(…).
//   - Error takes an error from the service layer: an *apperr.Error picks its
//     own status and message; anything else is a 500 with a generic message
//     and its text goes to the log only.
package httpx

import (
	"log/slog"
	"net/http"

	"github.com/agenttale/shared/pkg/apperr"
	"github.com/gin-gonic/gin"
)

// InternalMessage is what a client sees for an unclassified error.
const InternalMessage = "internal server error"

// Body is the error response body.
func Body(msg string) gin.H { return gin.H{"error": msg} }

// JSON writes {"error": msg} with status and lets the handler chain go on
// (same as c.JSON).
func JSON(c *gin.Context, status int, msg string) {
	logIfServerError(c, status, msg, nil)
	c.JSON(status, Body(msg))
}

// Abort writes {"error": msg} with status and stops the handler chain (same
// as c.AbortWithStatusJSON) — for middleware.
func Abort(c *gin.Context, status int, msg string) {
	logIfServerError(c, status, msg, nil)
	c.AbortWithStatusJSON(status, Body(msg))
}

// Error writes the response for a service-layer error. An *apperr.Error
// chooses the status and the client-visible message; any other error is a
// 500 with InternalMessage, and its text is only logged.
func Error(c *gin.Context, err error) {
	if err == nil {
		return
	}
	if e, ok := apperr.As(err); ok {
		status := e.Kind.Status()
		msg := e.Msg
		if msg == "" {
			msg = http.StatusText(status)
		}
		if status >= http.StatusInternalServerError {
			logIfServerError(c, status, msg, err)
			if e.Kind == apperr.Internal {
				msg = InternalMessage
			}
			c.JSON(status, Body(msg))
			return
		}
		c.JSON(status, Body(msg))
		return
	}
	logIfServerError(c, http.StatusInternalServerError, InternalMessage, err)
	c.JSON(http.StatusInternalServerError, Body(InternalMessage))
}

// AbortError is Error followed by c.Abort().
func AbortError(c *gin.Context, err error) {
	Error(c, err)
	c.Abort()
}

func logIfServerError(c *gin.Context, status int, msg string, err error) {
	if status < http.StatusInternalServerError {
		return
	}
	attrs := []any{
		"status", status,
		"method", c.Request.Method,
		"path", c.FullPath(),
		"msg_sent", msg,
	}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	}
	slog.ErrorContext(c.Request.Context(), "request failed", attrs...)
}
