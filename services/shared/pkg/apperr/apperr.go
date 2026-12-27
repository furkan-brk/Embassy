// Package apperr is the typed error that service code returns to its HTTP
// layer (platform-parity RFC A.1). A service method says *what kind* of
// failure happened (not found, invalid input, conflict …) and carries a
// message that is safe to show the caller; the handler turns it into a
// response with httpx.Error, which picks the status from the kind.
//
// Errors that are not *apperr.Error are treated as Internal: their text is
// logged, never sent to the client.
package apperr

import (
	"errors"
	"net/http"
)

// Kind classifies an error for the HTTP layer.
type Kind int

const (
	// Internal is a bug or an unexpected dependency failure (500). The
	// message shown to the client is generic.
	Internal Kind = iota
	// Invalid is a malformed or semantically wrong request (400).
	Invalid
	// Unauthorized means the caller is not authenticated (401).
	Unauthorized
	// PaymentRequired means the caller lacks credits (402).
	PaymentRequired
	// Forbidden means the caller may not do this (403).
	Forbidden
	// NotFound means the target does not exist or is not visible (404).
	NotFound
	// Conflict is a state or version conflict (409).
	Conflict
	// TooManyRequests is a rate or quota limit (429).
	TooManyRequests
	// Unavailable is a temporarily unreachable dependency (503).
	Unavailable
)

var statusOf = map[Kind]int{
	Internal:        http.StatusInternalServerError,
	Invalid:         http.StatusBadRequest,
	Unauthorized:    http.StatusUnauthorized,
	PaymentRequired: http.StatusPaymentRequired,
	Forbidden:       http.StatusForbidden,
	NotFound:        http.StatusNotFound,
	Conflict:        http.StatusConflict,
	TooManyRequests: http.StatusTooManyRequests,
	Unavailable:     http.StatusServiceUnavailable,
}

// Status returns the HTTP status for k.
func (k Kind) Status() int {
	if s, ok := statusOf[k]; ok {
		return s
	}
	return http.StatusInternalServerError
}

// Error is a classified error with a client-safe message and an optional
// wrapped cause (logged, not shown).
type Error struct {
	Kind Kind
	// Msg is shown to the client as-is.
	Msg string
	// Err is the underlying cause, for logs and errors.Is/As.
	Err error
}

func (e *Error) Error() string {
	if e.Err != nil {
		if e.Msg == "" {
			return e.Err.Error()
		}
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

func (e *Error) Unwrap() error { return e.Err }

// New returns an error of kind k with a client-safe message.
func New(k Kind, msg string) *Error { return &Error{Kind: k, Msg: msg} }

// Wrap returns an error of kind k with a client-safe message and a cause.
func Wrap(k Kind, msg string, err error) *Error { return &Error{Kind: k, Msg: msg, Err: err} }

// Shorthands for the common kinds.
func InvalidInput(msg string) *Error { return New(Invalid, msg) }

// NotFoundf returns a not-found error.
func NotFoundf(msg string) *Error { return New(NotFound, msg) }

// Forbid returns a forbidden error.
func Forbid(msg string) *Error { return New(Forbidden, msg) }

// Conflicted returns a conflict error.
func Conflicted(msg string) *Error { return New(Conflict, msg) }

// As returns the *Error in err's chain, if any.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// KindOf returns the Kind of err, or Internal when err is not an *Error.
func KindOf(err error) Kind {
	if e, ok := As(err); ok {
		return e.Kind
	}
	return Internal
}
