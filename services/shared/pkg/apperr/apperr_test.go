package apperr

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestKindStatus(t *testing.T) {
	cases := map[Kind]int{
		Internal:        http.StatusInternalServerError,
		Invalid:         http.StatusBadRequest,
		Unauthorized:    http.StatusUnauthorized,
		PaymentRequired: http.StatusPaymentRequired,
		Forbidden:       http.StatusForbidden,
		NotFound:        http.StatusNotFound,
		Conflict:        http.StatusConflict,
		TooManyRequests: http.StatusTooManyRequests,
		Unavailable:     http.StatusServiceUnavailable,
		Kind(99):        http.StatusInternalServerError,
	}
	for k, want := range cases {
		if got := k.Status(); got != want {
			t.Errorf("Kind(%d).Status() = %d, want %d", k, got, want)
		}
	}
}

func TestKindOfThroughWrapping(t *testing.T) {
	base := NotFoundf("agent not found")
	wrapped := fmt.Errorf("load: %w", base)
	if got := KindOf(wrapped); got != NotFound {
		t.Fatalf("KindOf(wrapped) = %v, want NotFound", got)
	}
	if got := KindOf(errors.New("boom")); got != Internal {
		t.Fatalf("KindOf(plain) = %v, want Internal", got)
	}
	if got := KindOf(nil); got != Internal {
		t.Fatalf("KindOf(nil) = %v, want Internal", got)
	}
}

func TestErrorTextAndUnwrap(t *testing.T) {
	cause := errors.New("db down")
	e := Wrap(Unavailable, "try again later", cause)
	if !errors.Is(e, cause) {
		t.Fatal("errors.Is should reach the cause")
	}
	if e.Error() != "try again later: db down" {
		t.Fatalf("Error() = %q", e.Error())
	}
	if New(Invalid, "bad").Error() != "bad" {
		t.Fatal("message-only error text")
	}
	if (&Error{Kind: Internal, Err: cause}).Error() != "db down" {
		t.Fatal("cause-only error text")
	}
}
