// Client for the stdio runner, which starts command-line MCP servers in a
// sandbox.

package embassy

// stdio_bridge.go is embassy-service's half of the stdio-MCP feature: a thin
// HTTP client for cmd/stdiorunner's internal API.
//
// It deliberately does NOT import embassy/stdiorunner. That package holds
// the Docker socket client, and keeping it out of this binary's import graph
// is what makes "embassy-service cannot execute processes" a property of the
// build, not of a code review. The request/response shapes are duplicated
// here (small, stable) rather than shared through a type import.

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/httputil"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
)

// StdioPayload is the plaintext behind ToolSet.StdioPayloadEnc: the argv tail
// and the environment for the server process. env routinely carries API keys,
// which is why the whole blob is AES-GCM encrypted at rest and never appears
// in a response or a log line.
type StdioPayload struct {
	Args []string          `json:"args"`
	Env  map[string]string `json:"env"`
}

// stdioSessionRequest mirrors stdiorunner.SessionRequest.
type stdioSessionRequest struct {
	ToolSetID string            `json:"toolset_id"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
}

// StdioToolPreview is one tool as reported by the runner's tools/list.
type StdioToolPreview struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// StdioSessionResult is the runner's warm-or-create response.
type StdioSessionResult struct {
	ToolSetID  string             `json:"toolset_id"`
	ServerName string             `json:"server_name"`
	Tools      []StdioToolPreview `json:"tools"`
}

type stdioCallRequest struct {
	ToolName string               `json:"tool_name"`
	Args     map[string]any       `json:"args"`
	Spec     *stdioSessionRequest `json:"spec,omitempty"`
}

// StdioRunner is the interface the executor and the import path depend on.
// An interface (rather than the concrete client) keeps both testable without
// a Docker daemon and keeps deployments where no runner is configured honest:
// a nil runner reports a clear error instead of silently doing nothing.
type StdioRunner interface {
	// EnsureSession warms (or creates) the sandbox and returns its tool list.
	EnsureSession(ctx context.Context, toolSetID, command string, args []string, env map[string]string) (*StdioSessionResult, error)
	// CallTool runs one tool, warming the session in the same round-trip.
	CallTool(ctx context.Context, toolSetID, command string, args []string, env map[string]string, toolName string, toolArgs map[string]any) (*mcp.CallResult, error)
	// DropSession force-tears-down the sandbox for a toolset.
	DropSession(ctx context.Context, toolSetID string) error
}

// HTTPStdioRunner talks to cmd/stdiorunner over the internal network. The
// shared INTERNAL_SERVICE_TOKEN is attached by httputil.ServiceClient.
type HTTPStdioRunner struct {
	client *httputil.ServiceClient
}

// NewHTTPStdioRunner builds the client, or returns nil when no runner URL is
// configured — deployments without the runner keep working for every other
// toolset kind, and stdio_mcp calls report that the runner is absent.
func NewHTTPStdioRunner(baseURL string) *HTTPStdioRunner {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil
	}
	// Generous: `npx -y <pkg>` downloads the package on a cold start.
	return &HTTPStdioRunner{client: httputil.NewServiceClientWithTimeout(baseURL, 5*time.Minute)}
}

func (r *HTTPStdioRunner) EnsureSession(ctx context.Context, toolSetID, command string, args []string, env map[string]string) (*StdioSessionResult, error) {
	var out StdioSessionResult
	err := r.client.Post(ctx, "/internal/stdio/sessions", stdioSessionRequest{
		ToolSetID: toolSetID, Command: command, Args: args, Env: env,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *HTTPStdioRunner) CallTool(ctx context.Context, toolSetID, command string, args []string, env map[string]string, toolName string, toolArgs map[string]any) (*mcp.CallResult, error) {
	var out mcp.CallResult
	err := r.client.Post(ctx, "/internal/stdio/sessions/"+toolSetID+"/call", stdioCallRequest{
		ToolName: toolName,
		Args:     toolArgs,
		Spec:     &stdioSessionRequest{ToolSetID: toolSetID, Command: command, Args: args, Env: env},
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *HTTPStdioRunner) DropSession(ctx context.Context, toolSetID string) error {
	return r.client.Delete(ctx, "/internal/stdio/sessions/"+toolSetID)
}

// SetStdioRunner wires the runner into the service (import + delete paths).
// Post-construction, mirroring SetAgentOwnerLookup, so NewService's signature
// stays stable.
func (s *Service) SetStdioRunner(r StdioRunner) { s.stdio = r }

// StdioRunnerConfigured reports whether this deployment can run stdio toolsets.
func (s *Service) StdioRunnerConfigured() bool { return s.stdio != nil }

// errNoStdioRunner is what every stdio path reports when the runner is absent.
var errNoStdioRunner = fmt.Errorf("stdio MCP servers are not enabled on this deployment (no stdio runner configured)")

// decodeStdioPayload decrypts a stdio toolset's args/env blob. Same envelope
// as CredentialEnc — and the same rule: the plaintext never reaches a log
// line, an error message, or an API response.
func (s *Service) decodeStdioPayload(ts *models.ToolSet) (*StdioPayload, error) {
	if strings.TrimSpace(ts.StdioPayloadEnc) == "" {
		return &StdioPayload{}, nil
	}
	raw, err := pkgcrypto.Decrypt(ts.StdioPayloadEnc, s.encKey)
	if err != nil {
		return nil, fmt.Errorf("stdio payload decrypt failed (key changed?): %w", err)
	}
	var p StdioPayload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		// Deliberately does not echo raw — it holds the env.
		return nil, fmt.Errorf("stdio payload is corrupt")
	}
	return &p, nil
}

// encodeStdioPayload encrypts args/env into the stored blob.
func (s *Service) encodeStdioPayload(args []string, env map[string]string) (string, error) {
	b, err := json.Marshal(StdioPayload{Args: args, Env: env})
	if err != nil {
		return "", err
	}
	enc, err := pkgcrypto.Encrypt(string(b), s.encKey)
	if err != nil {
		return "", fmt.Errorf("credential encryption unavailable: %w", err)
	}
	return enc, nil
}

// stdioSessionKey is the runner's session key for a toolset. The DB id is used
// (not the slug) so renaming a toolset never orphans its sandbox.
func stdioSessionKey(ts *models.ToolSet) string {
	return strconv.FormatUint(uint64(ts.ID), 10)
}
