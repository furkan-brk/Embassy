package openapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestBuildRequest(t *testing.T) {
	petTool := &Tool{
		Name:         "getPet",
		HTTPMethod:   "GET",
		PathTemplate: "/pets/{petId}",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"petId": map[string]any{"type": "string"},
				"limit": map[string]any{"type": "integer", "x-location": "query"},
			},
			"required": []string{"petId"},
		},
	}
	createTool := &Tool{
		Name:         "createPet",
		HTTPMethod:   "POST",
		PathTemplate: "pets",
		InputSchema: map[string]any{
			"properties": map[string]any{"body": map[string]any{"type": "object"}},
			// []any is what a schema decoded from stored JSON looks like.
			"required": []any{"body"},
		},
	}

	bearer := func(r *http.Request) error { r.Header.Set("Authorization", "Bearer tok"); return nil }
	queryKey := func(r *http.Request) error {
		q := r.URL.Query()
		q.Set("api_key", "k&1")
		r.URL.RawQuery = q.Encode()
		return nil
	}

	cases := []struct {
		name       string
		base       string
		tool       *Tool
		args       map[string]any
		auth       AuthApplier
		wantURL    string
		wantMethod string
		wantBody   string
		wantHeader map[string]string
		wantErr    string
	}{
		{
			name:       "path param and declared query",
			base:       "https://api.example.com/v1/",
			tool:       petTool,
			args:       map[string]any{"petId": "42", "limit": 5},
			wantURL:    "https://api.example.com/v1/pets/42?limit=5",
			wantMethod: "GET",
			wantHeader: map[string]string{"Accept": "application/json"},
		},
		{
			name:    "undeclared arg is dropped",
			base:    "https://api.example.com",
			tool:    petTool,
			args:    map[string]any{"petId": "1", "admin": true},
			wantURL: "https://api.example.com/pets/1",
		},
		{
			name:    "path value is escaped",
			base:    "https://api.example.com",
			tool:    petTool,
			args:    map[string]any{"petId": "a/b c?"},
			wantURL: "https://api.example.com/pets/a%2Fb%20c%3F",
		},
		{
			name:    "required arg missing",
			base:    "https://api.example.com",
			tool:    petTool,
			args:    map[string]any{"limit": 1},
			wantErr: "missing required parameter(s): petId",
		},
		{
			name:    "nil required arg counts as missing",
			base:    "https://api.example.com",
			tool:    createTool,
			args:    map[string]any{"body": nil},
			wantErr: "missing required parameter(s): body",
		},
		{
			name:       "json body",
			base:       "https://api.example.com",
			tool:       createTool,
			args:       map[string]any{"body": map[string]any{"name": "rex"}},
			wantURL:    "https://api.example.com/pets",
			wantMethod: "POST",
			wantBody:   `{"name":"rex"}`,
			wantHeader: map[string]string{"Content-Type": "application/json"},
		},
		{
			name:       "auth header",
			base:       "https://api.example.com",
			tool:       petTool,
			args:       map[string]any{"petId": "1"},
			auth:       bearer,
			wantURL:    "https://api.example.com/pets/1",
			wantHeader: map[string]string{"Authorization": "Bearer tok"},
		},
		{
			name:    "auth query param is encoded",
			base:    "https://api.example.com",
			tool:    petTool,
			args:    map[string]any{"petId": "1"},
			auth:    queryKey,
			wantURL: "https://api.example.com/pets/1?api_key=k%261",
		},
		{
			name:    "query value is encoded",
			base:    "https://api.example.com",
			tool:    &Tool{HTTPMethod: "GET", PathTemplate: "/s", InputSchema: map[string]any{"properties": map[string]any{"q": map[string]any{}}}},
			args:    map[string]any{"q": "a b&c"},
			wantURL: "https://api.example.com/s?q=a+b%26c",
		},
		{
			name:    "unfilled template token",
			base:    "https://api.example.com",
			tool:    &Tool{HTTPMethod: "GET", PathTemplate: "/a/{id}"},
			args:    map[string]any{},
			wantErr: "missing path parameter(s) in /a/{id}",
		},
		{
			name:    "auth failure propagates",
			base:    "https://api.example.com",
			tool:    petTool,
			args:    map[string]any{"petId": "1"},
			auth:    func(*http.Request) error { return errors.New("decrypt failed") },
			wantErr: "decrypt failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := BuildRequest(context.Background(), tc.base, tc.tool, tc.args, tc.auth)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := req.URL.String(); got != tc.wantURL {
				t.Errorf("url = %q, want %q", got, tc.wantURL)
			}
			if tc.wantMethod != "" && req.Method != tc.wantMethod {
				t.Errorf("method = %q, want %q", req.Method, tc.wantMethod)
			}
			for k, v := range tc.wantHeader {
				if got := req.Header.Get(k); got != v {
					t.Errorf("header %s = %q, want %q", k, got, v)
				}
			}
			if tc.wantBody != "" {
				b, _ := io.ReadAll(req.Body)
				if string(b) != tc.wantBody {
					t.Errorf("body = %s, want %s", b, tc.wantBody)
				}
			} else if req.Body != nil && req.Body != http.NoBody {
				t.Errorf("unexpected body on %s", tc.name)
			}
		})
	}
}

func TestToolFromStored(t *testing.T) {
	tool, err := ToolFromStored("x", "GET", "/a", `{"properties":{"q":{}},"required":["q"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildRequest(context.Background(), "https://h", tool, map[string]any{}, nil); err == nil ||
		!strings.Contains(err.Error(), "missing required parameter(s): q") {
		t.Fatalf("stored required list not honoured: %v", err)
	}
	if _, err := ToolFromStored("x", "GET", "/a", "{not json"); err == nil {
		t.Fatal("expected corrupt schema error")
	}
}
