// Tool side of a run: which tools the agent sees, how a call is authorised and
// executed, and the value-free call trace.

package embassy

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

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/llm"
)

// EffectiveAllowList is the set of tools a run of a may use (NFR-X5): an
// agreement assignment uses exactly its allow-list, and an EMPTY allow-list
// there allows nothing. A platform assignment (no agreement) with an empty
// list keeps the pre-agreement rule: every tool the catalogue enables for
// agents. none reports "no tool at all".
func EffectiveAllowList(a Assignment) (allow []string, none bool) {
	if a.AgreementID != "" && len(a.AllowList) == 0 {
		return nil, true
	}
	return a.AllowList, false
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func digestCall(name string, args json.RawMessage, result string, isErr bool) ToolCall {
	return ToolCall{Name: name, ArgsSHA256: sha256Hex(normalizedArgs(args)), ArgsBytes: len(args),
		ResultSHA256: sha256Hex([]byte(result)), ResultBytes: len(result), IsError: isErr}
}

// normalizedArgs hashes "no arguments" the same whether the model sent
// nothing, null or {} (toolgate.Caller does the same).
func normalizedArgs(args json.RawMessage) []byte {
	s := strings.TrimSpace(string(args))
	if s == "" || s == "null" {
		return []byte("{}")
	}
	return args
}

// traceDigest is SHA-256 over the JCS form of the call digests ("" for none).
func traceDigest(calls []ToolCall) string {
	if len(calls) == 0 {
		return ""
	}
	h, err := canon.Hash(calls)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("0x%x", h)
}

// callTool invokes one tool and renders its outcome as tool_result text,
// plus the digest-only record of the call (FR-M7). A failure is reported back
// to the model rather than aborting the run: the model can correct itself,
// and the operator still sees the failure in the report. A tool outside the
// allow-list is refused without being called.
func (r *Runner) callTool(ctx context.Context, runID string, use llm.ContentBlock, a Assignment) (string, bool, ToolCall) {
	start := time.Now()
	finish := func(text string, isErr bool, errKind string) (string, bool, ToolCall) {
		c := digestCall(use.Name, use.Input, text, isErr)
		c.Ms, c.Err = time.Since(start).Milliseconds(), errKind
		return text, isErr, c
	}
	allow, none := EffectiveAllowList(a)
	if none || (len(allow) > 0 && !contains(allow, use.Name)) {
		return finish("tool not allowed for this assignment: "+use.Name, true, "denied")
	}
	if r.ToolCaller != nil {
		res, err := r.ToolCaller.CallTool(ctx, runID, use.Name, use.Input)
		var text string
		if json.Unmarshal(res.Content, &text) != nil {
			text = string(res.Content)
		}
		switch {
		case errors.Is(err, embassyports.ErrToolDenied):
			return finish("tool not allowed for this run: "+use.Name, true, "denied")
		case err != nil:
			if text == "" {
				text = "tool execution failed: " + err.Error()
			}
			kind := res.Trace.Err
			if kind == "" {
				kind = "error"
			}
			return finish(text, true, kind)
		}
		c := digestCall(use.Name, use.Input, text, res.IsError)
		c.Ms, c.Err = res.Trace.Ms, res.Trace.Err
		return text, res.IsError, c
	}
	args := map[string]any{}
	if len(use.Input) > 0 {
		if err := json.Unmarshal(use.Input, &args); err != nil {
			return finish("invalid tool arguments: "+err.Error(), true, "bad_args")
		}
	}
	result, err := r.tools.CallTool(ctx, use.Name, args)
	if err != nil {
		return finish("tool execution failed: "+err.Error(), true, "error")
	}
	if result == nil || len(result.Content) == 0 {
		return finish("", false, "")
	}
	kind := ""
	if result.IsError {
		kind = "tool_error"
	}
	return finish(result.Content[0].Text, result.IsError, kind)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// mcpTools converts the embassy's own tool definitions into the LLM shape,
// keeping only the effective allow-list (EffectiveAllowList).
func (r *Runner) mcpTools(ctx context.Context, a Assignment) ([]llm.Tool, error) {
	allow, none := EffectiveAllowList(a)
	if none {
		return []llm.Tool{}, nil
	}
	defs, err := r.tools.ListTools(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]llm.Tool, 0, len(defs))
	for _, d := range defs {
		if len(allow) > 0 && !contains(allow, d.Name) {
			continue
		}
		out = append(out, llm.Tool{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: d.InputSchema,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
