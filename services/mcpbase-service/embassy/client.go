// HTTP client for the Agent Tale platform: fetch assignments, send reports.

package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// maxResponseBody caps what we read back from the platform. Sync responses are
// a handful of prompts; anything larger is a misconfigured endpoint.
const maxResponseBody = 4 << 20

// PlatformClient is the embassy's only outbound identity: it pulls assignments
// and pushes approved reports. It deliberately does not retry — sync retries by
// virtue of its ticker, and delivery retry/backoff belongs to the outbox pump,
// which owns the report's attempt bookkeeping.
type PlatformClient struct {
	baseURL       string
	apiKey        string
	embassyBaseID string
	http          *http.Client
}

// NewPlatformClient builds a client against the platform base URL.
func NewPlatformClient(baseURL, apiKey, embassyBaseID string) *PlatformClient {
	return &PlatformClient{
		baseURL:       strings.TrimRight(baseURL, "/"),
		apiKey:        apiKey,
		embassyBaseID: embassyBaseID,
		http:          &http.Client{Timeout: 30 * time.Second},
	}
}

// syncResponse is the platform's assignment snapshot. Only assignments are
// consumed today; the rest of the envelope is accepted and ignored so an older
// or newer platform does not break the parse.
type syncResponse struct {
	Assignments []Assignment `json:"assignments"`
}

// Sync fetches the current assignment snapshot for this base.
func (c *PlatformClient) Sync(ctx context.Context, runnerVersion string) ([]Assignment, error) {
	endpoint := c.baseURL + "/api/v1/embassy/sync?base_id=" + url.QueryEscape(c.embassyBaseID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req, runnerVersion)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embassy: sync request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return nil, fmt.Errorf("embassy: sync response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embassy: sync failed with status %d: %s", resp.StatusCode, truncate(string(body), responseBodyPreviewLimit))
	}
	var out syncResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("embassy: decode sync response: %w", err)
	}
	if out.Assignments == nil {
		out.Assignments = []Assignment{}
	}
	return out.Assignments, nil
}

// reportPayload is the submit body. Field names follow the platform contract.
type reportPayload struct {
	BaseID        string     `json:"base_id"`
	ReportID      string     `json:"report_id"`
	AssignmentID  uint       `json:"assignment_id"`
	AgentID       uint       `json:"agent_id"`
	PromptVersion int        `json:"prompt_version"`
	Status        string     `json:"status"`
	Summary       string     `json:"summary"`
	OutputJSON    string     `json:"output_json"`
	ToolCalls     []ToolCall `json:"tool_calls"`
	StartedAt     time.Time  `json:"started_at"`
	FinishedAt    time.Time  `json:"finished_at"`
	ApprovedBy    string     `json:"approved_by,omitempty"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	Provider      string     `json:"provider"`
	Model         string     `json:"model"`
}

// SubmitReport delivers one approved report. deduped is true when the platform
// recognised the report id from an earlier delivery (200 rather than 201), so a
// replay after a lost response is a success, not a duplicate row.
func (c *PlatformClient) SubmitReport(ctx context.Context, r Report) (bool, error) {
	payload := reportPayload{
		BaseID:        c.embassyBaseID,
		ReportID:      r.UID,
		AssignmentID:  r.AssignmentID,
		AgentID:       r.AgentID,
		PromptVersion: r.PromptVersion,
		Status:        r.Status,
		Summary:       r.Summary,
		OutputJSON:    r.OutputJSON,
		ToolCalls:     r.ToolCalls,
		StartedAt:     r.StartedAt,
		FinishedAt:    r.FinishedAt,
		ApprovedBy:    r.ApprovedBy,
		ApprovedAt:    r.ApprovedAt,
		Provider:      r.Provider,
		Model:         r.Model,
	}
	if payload.ToolCalls == nil {
		payload.ToolCalls = []ToolCall{}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/embassy/reports", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	c.setHeaders(req, "")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("embassy: submit request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	switch resp.StatusCode {
	case http.StatusCreated:
		return false, nil
	case http.StatusOK:
		return true, nil
	default:
		return false, &SubmitError{StatusCode: resp.StatusCode, Body: truncate(string(respBody), responseBodyPreviewLimit)}
	}
}

// SubmitError carries the platform's rejection so the outbox pump can decide
// between retrying (5xx, network) and giving up (4xx).
type SubmitError struct {
	StatusCode int
	Body       string
}

func (e *SubmitError) Error() string {
	return fmt.Sprintf("embassy: submit failed with status %d: %s", e.StatusCode, e.Body)
}

func (c *PlatformClient) setHeaders(req *http.Request, runnerVersion string) {
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if runnerVersion != "" {
		req.Header.Set("X-Runner-Version", runnerVersion)
	}
	req.Header.Set("Accept", "application/json")
}

// responseBodyPreviewLimit caps how much of an error response body gets
// embedded into an error message or stored report field.
const responseBodyPreviewLimit = 512
