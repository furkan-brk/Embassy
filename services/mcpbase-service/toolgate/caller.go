// Calls a tool for an agent run and records a hash of its arguments, never
// the values.

package toolgate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/mcp"
)

// IMCPToolCaller (SDD Table 17, F-MCP-07, FR-M7): agents list and call only
// the tools their assignment allows; every call is checked through
// IToolScopeVerifier, passes the SSRF guard, and leaves a digest-only trace
// {tool, arg_hash, result_digest, bytes, ms, err}. The result itself goes to
// the caller's memory only.

// AssignmentLookup returns an assignment's allow-list and agreement id
// (embassyports.ErrAssignmentNotFound when there is none).
type AssignmentLookup func(ctx context.Context, assignmentID string) (allow []string, agreementID string, err error)

// Caller implements embassyports.IMCPToolCaller over a Gate.
type Caller struct {
	Gate *Gate
	// Scope confirms every call (required: a Caller without a verifier
	// refuses every call, it never falls open).
	Scope embassyports.IToolScopeVerifier
	// Assignments backs ListAllowedTools.
	Assignments AssignmentLookup
	// Local serves the node's built-in tools that are not in the catalogue
	// (describe_project, pathfinder_discover). nil = none.
	Local mcp.Handler
	// LocalTools lists the names Local serves.
	LocalTools []string
	// Now is the clock (tests).
	Now func() time.Time
}

var _ embassyports.IMCPToolCaller = (*Caller)(nil)

// ArgHash is the SHA-256 (hex) of the arguments' JSON encoding (keys sorted).
func ArgHash(args map[string]any) string {
	if args == nil {
		args = map[string]any{}
	}
	b, _ := json.Marshal(args)
	return digest(b)
}

func digest(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Trace builds the digest-only record of one call.
func Trace(tool, argHash, text string, d time.Duration, err error, res Result) embassyports.ToolTrace {
	t := embassyports.ToolTrace{Tool: tool, ArgHash: argHash, ResultDigest: digest([]byte(text)),
		Bytes: len(text), Ms: d.Milliseconds()}
	switch {
	case errors.Is(err, ErrUpstreamTimeout):
		t.Err = "timeout"
	case errors.Is(err, ErrSSRFBlocked):
		t.Err = "ssrf_blocked"
	case errors.Is(err, ErrToolDisabled), errors.Is(err, embassyports.ErrToolDenied):
		t.Err = "denied"
	case errors.Is(err, ErrUnknownTool):
		t.Err = "unknown_tool"
	case err != nil:
		t.Err = "upstream_error"
	case res.IsError():
		t.Err = fmt.Sprintf("http_%d", res.Status)
	}
	return t
}

func (c *Caller) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Caller) isLocal(name string) bool {
	for _, n := range c.LocalTools {
		if n == name {
			return true
		}
	}
	return false
}

// ListAllowedTools returns the tools on the assignment's allow-list that the
// catalogue enables for agents (NFR-X5). An agreement assignment with an
// empty allow-list gets no tools.
func (c *Caller) ListAllowedTools(ctx context.Context, assignmentID string) ([]embassyports.ToolDefinition, error) {
	if c.Assignments == nil {
		return nil, embassyports.ErrAssignmentNotFound
	}
	allow, agreementID, err := c.Assignments(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	if agreementID != "" && len(allow) == 0 {
		return []embassyports.ToolDefinition{}, nil
	}
	want := map[string]bool{}
	for _, n := range allow {
		want[n] = true
	}
	out := []embassyports.ToolDefinition{}
	for _, t := range c.Gate.AgentTools() {
		if len(want) > 0 && !want[t.Name] {
			continue
		}
		e, _ := c.Gate.Catalog.Get(t.Name)
		out = append(out, embassyports.ToolDefinition{ToolID: t.Name, Name: t.Name, Description: t.Description,
			InputSchema: t.InputSchema, DataClass: embassyports.DataClass(e.DataClass), AgentAllowed: true})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// CallTool runs toolID for runID. The scope is confirmed first; a refusal is
// ErrToolDenied and nothing is called. The returned Content is the tool's
// text as a JSON string; Trace is what may be stored.
func (c *Caller) CallTool(ctx context.Context, runID, toolID string, args json.RawMessage) (embassyports.ToolExecutionResult, error) {
	start := c.now()
	if c.Scope == nil {
		return embassyports.ToolExecutionResult{}, fmt.Errorf("%w: no scope verifier", embassyports.ErrToolDenied)
	}
	dec, err := c.Scope.IsToolInScope(ctx, embassyports.CallerContext{RunID: runID}, toolID)
	if err != nil {
		return embassyports.ToolExecutionResult{}, err
	}
	if !dec.InScope {
		return embassyports.ToolExecutionResult{}, fmt.Errorf("%w: %s", embassyports.ErrToolDenied, dec.Reason)
	}
	argHash := digest(normalizeArgs(args))
	m := map[string]any{}
	if len(args) > 0 && strings.TrimSpace(string(args)) != "null" {
		if err := json.Unmarshal(args, &m); err != nil {
			text := "invalid tool arguments: " + err.Error()
			tr := Trace(toolID, argHash, text, c.now().Sub(start), errors.New("bad_args"), Result{})
			tr.Err = "bad_args"
			return result(text, true, tr), nil
		}
	}
	if _, inCatalog := c.Gate.Catalog.Get(toolID); !inCatalog && c.Local != nil && c.isLocal(toolID) {
		res, err := c.Local.CallTool(ctx, toolID, m)
		text, isErr := "", false
		if err != nil {
			text, isErr = "tool execution failed: "+err.Error(), true
		} else if res != nil && len(res.Content) > 0 {
			text, isErr = res.Content[0].Text, res.IsError
		}
		tr := Trace(toolID, argHash, text, c.now().Sub(start), err, Result{})
		if isErr && tr.Err == "" {
			tr.Err = "tool_error"
		}
		return result(text, isErr, tr), nil
	}
	res, err := c.Gate.Execute(ctx, toolID, m)
	switch {
	case errors.Is(err, ErrSSRFBlocked), errors.Is(err, ErrUpstreamTimeout):
		// Typed errors of Table 17; the trace still goes to the caller.
		tr := Trace(toolID, argHash, err.Error(), c.now().Sub(start), err, res)
		return embassyports.ToolExecutionResult{IsError: true, Trace: tr,
			Content: jsonText(err.Error())}, err
	case errors.Is(err, ErrUnknownTool), errors.Is(err, ErrToolDisabled):
		return embassyports.ToolExecutionResult{}, fmt.Errorf("%w: %v", embassyports.ErrToolDenied, err)
	case err != nil:
		text := err.Error()
		return result(text, true, Trace(toolID, argHash, text, c.now().Sub(start), err, res)), nil
	}
	text := ResultText(res)
	return result(text, res.IsError(), Trace(toolID, argHash, text, c.now().Sub(start), nil, res)), nil
}

// normalizeArgs hashes "no arguments" the same whether it arrived as
// nothing, null or {}.
func normalizeArgs(args json.RawMessage) []byte {
	s := strings.TrimSpace(string(args))
	if s == "" || s == "null" {
		return []byte("{}")
	}
	return args
}

func result(text string, isErr bool, tr embassyports.ToolTrace) embassyports.ToolExecutionResult {
	return embassyports.ToolExecutionResult{Content: jsonText(text), IsError: isErr, Trace: tr}
}

func jsonText(s string) json.RawMessage {
	b, _ := json.Marshal(s)
	return b
}

// ContentText decodes a ToolExecutionResult's Content back to text.
func ContentText(r embassyports.ToolExecutionResult) string {
	var s string
	if json.Unmarshal(r.Content, &s) == nil {
		return s
	}
	return string(r.Content)
}
