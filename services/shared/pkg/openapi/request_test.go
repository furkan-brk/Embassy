package openapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func spec(method, path string, schema string) *RequestSpec {
	s, err := SpecFromStored("t", method, path, []byte(schema))
	if err != nil {
		panic(err)
	}
	return s
}

func TestBuildRequest_PathQueryBody(t *testing.T) {
	s := spec("POST", "/agents/{id}/notes",
		`{"properties":{"id":{},"limit":{},"body":{}},"required":["id"]}`)
	req, err := BuildRequest(context.Background(), "http://h:8080/", s, map[string]any{
		"id":    "a b",
		"limit": 5,
		"admin": true, // undeclared: must be dropped
		"body":  map[string]any{"x": 1},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := req.URL.String(), "http://h:8080/agents/a%20b/notes?limit=5"; got != want {
		t.Fatalf("url = %q, want %q", got, want)
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("content-type = %q", req.Header.Get("Content-Type"))
	}
	b, _ := io.ReadAll(req.Body)
	if strings.TrimSpace(string(b)) != `{"x":1}` {
		t.Fatalf("body = %s", b)
	}
}

func TestBuildRequest_Rejects(t *testing.T) {
	s := spec("GET", "/a/{id}", `{"properties":{"id":{}},"required":["id"]}`)
	if _, err := BuildRequest(context.Background(), "http://h", s, map[string]any{}, nil); err == nil ||
		!strings.Contains(err.Error(), "missing required parameter(s): id") {
		t.Fatalf("err = %v", err)
	}
	// A path token no argument fills must not reach the network.
	noReq := spec("GET", "/a/{id}", `{"properties":{"id":{}}}`)
	if _, err := BuildRequest(context.Background(), "http://h", noReq, map[string]any{}, nil); err == nil ||
		!strings.Contains(err.Error(), "missing path parameter") {
		t.Fatalf("err = %v", err)
	}
	if _, err := BuildRequest(context.Background(), "http://h", nil, nil, nil); err == nil {
		t.Fatal("nil spec must error")
	}
}

func TestBuildRequest_Auth(t *testing.T) {
	s := spec("GET", "/x", "")
	req, err := BuildRequest(context.Background(), "http://h", s, nil, func(r *http.Request) error {
		r.Header.Set("Authorization", "Bearer t")
		return nil
	})
	if err != nil || req.Header.Get("Authorization") != "Bearer t" {
		t.Fatalf("req=%v err=%v", req, err)
	}
	boom := errors.New("boom")
	if _, err := BuildRequest(context.Background(), "http://h", s, nil, func(*http.Request) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("auth error must propagate, got %v", err)
	}
}

func TestSpecFromStored_Corrupt(t *testing.T) {
	if _, err := SpecFromStored("t", "GET", "/x", []byte("{nope")); err == nil {
		t.Fatal("corrupt schema must error")
	}
}
