package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSyncSendsCredentialsAndDecodesAssignments(t *testing.T) {
	var gotPath, gotQuery, gotAuth, gotVersion string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query().Get("base_id")
		gotAuth = r.Header.Get("Authorization")
		gotVersion = r.Header.Get("X-Runner-Version")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"base":{"id":"b1"},"sync_interval_sec":300,"assignments":[
			{"id":4,"agent_id":9,"agent_title":"Auditor","prompt":"audit","prompt_version":2,"max_turns":3,"enabled":true}
		]}`)
	}))
	defer srv.Close()

	c := NewPlatformClient(srv.URL+"/", "agst_secret", "b1")
	assignments, err := c.Sync(context.Background(), "1.2.3")
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if gotPath != "/api/v1/embassy/sync" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotQuery != "b1" {
		t.Fatalf("base_id = %q", gotQuery)
	}
	if gotAuth != "Bearer agst_secret" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if gotVersion != "1.2.3" {
		t.Fatalf("runner version = %q", gotVersion)
	}
	if len(assignments) != 1 {
		t.Fatalf("assignments = %d, want 1", len(assignments))
	}
	a := assignments[0]
	if a.ID != 4 || a.AgentID != 9 || a.AgentTitle != "Auditor" || a.Prompt != "audit" || a.PromptVersion != 2 || a.MaxTurns != 3 || !a.Enabled {
		t.Fatalf("assignment decoded wrong: %+v", a)
	}
}

func TestSyncNonOKIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"bad key"}`)
	}))
	defer srv.Close()

	if _, err := NewPlatformClient(srv.URL, "k", "b1").Sync(context.Background(), ""); err == nil {
		t.Fatal("want an error on 401")
	}
}

func TestSubmitReportPostsContractBody(t *testing.T) {
	var body map[string]any
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":1,"deduped":false}`)
	}))
	defer srv.Close()

	approvedAt := time.Date(2026, 8, 14, 10, 0, 0, 0, time.UTC)
	report := Report{
		UID:           "uid-1",
		AssignmentID:  4,
		AgentID:       9,
		PromptVersion: 2,
		Status:        StatusSuccess,
		Summary:       "all good",
		OutputJSON:    `"all good"`,
		ToolCalls:     []ToolCall{{Name: "lookup", ArgsSHA256: "aa", ArgsBytes: 7, ResultSHA256: "bb", ResultBytes: 2}},
		Provider:      "openai-compat",
		Model:         "qwen2.5:14b",
		StartedAt:     approvedAt.Add(-time.Minute),
		FinishedAt:    approvedAt,
		ApprovedBy:    "operator",
		ApprovedAt:    &approvedAt,
	}

	deduped, err := NewPlatformClient(srv.URL, "agst_secret", "b1").SubmitReport(context.Background(), report)
	if err != nil {
		t.Fatalf("SubmitReport: %v", err)
	}
	if deduped {
		t.Fatal("201 must not be reported as deduped")
	}
	if gotPath != "/api/v1/embassy/reports" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer agst_secret" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if body["base_id"] != "b1" || body["report_id"] != "uid-1" {
		t.Fatalf("identity fields wrong: %v", body)
	}
	if body["status"] != StatusSuccess || body["provider"] != "openai-compat" || body["model"] != "qwen2.5:14b" {
		t.Fatalf("run fields wrong: %v", body)
	}
	if body["approved_by"] != "operator" || body["approved_at"] == nil {
		t.Fatalf("approval fields wrong: %v", body)
	}
	calls, ok := body["tool_calls"].([]any)
	if !ok || len(calls) != 1 {
		t.Fatalf("tool_calls wrong: %v", body["tool_calls"])
	}
	// F-EXE-03: only digests leave the node.
	c := calls[0].(map[string]any)
	if c["args_sha256"] != "aa" || c["result_bytes"] != float64(2) || c["args"] != nil || c["result"] != nil {
		t.Fatalf("tool call must be sent as a digest only: %v", c)
	}
}

func TestSubmitReportDedupeOn200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"id":1,"deduped":true}`)
	}))
	defer srv.Close()

	deduped, err := NewPlatformClient(srv.URL, "k", "b1").SubmitReport(context.Background(), Report{UID: "uid-1"})
	if err != nil {
		t.Fatalf("SubmitReport: %v", err)
	}
	if !deduped {
		t.Fatal("200 must be reported as deduped")
	}
}

func TestSubmitReportErrorCarriesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = io.WriteString(w, "too big")
	}))
	defer srv.Close()

	_, err := NewPlatformClient(srv.URL, "k", "b1").SubmitReport(context.Background(), Report{UID: "uid-1"})
	var subErr *SubmitError
	if !errors.As(err, &subErr) {
		t.Fatalf("want a *SubmitError, got %v", err)
	}
	if subErr.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", subErr.StatusCode)
	}
}

func TestSubmitReportOmitsAuthorizationWhenKeyEmpty(t *testing.T) {
	var hasAuth bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, hasAuth = r.Header["Authorization"]
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	if _, err := NewPlatformClient(srv.URL, "", "b1").SubmitReport(context.Background(), Report{UID: "u"}); err != nil {
		t.Fatalf("SubmitReport: %v", err)
	}
	if hasAuth {
		t.Fatal("empty key must not produce an Authorization header")
	}
}
