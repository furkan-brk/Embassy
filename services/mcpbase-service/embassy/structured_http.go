package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

const structuredMaxRequestBody = 1 << 20 // 1 MiB

// StructuredAIRequest is the request payload for POST /ai/structured and
// POST /api/v1/ai/structured. It supports:
//   - OpenAI / vLLM `response_format` (`json_schema` or `json_object`)
//   - vLLM `structured_outputs` (`{"json": ...}`)
//   - Shorthand `schema` + `schema_name`
//   - Legacy `lm-format-enforcer` fields (`guided_json`, `guided_regex`,
//     `guided_choice`, `guided_grammar`, `guided_decoding_backend`), which are
//     automatically migrated to `response_format` + `structured_outputs` per
//     https://docs.vllm.ai/en/latest/features/structured_outputs/#migrating-from-lm-format-enforcer.
type StructuredAIRequest struct {
	System                string                       `json:"system,omitempty"`
	Prompt                string                       `json:"prompt,omitempty"`
	Messages              []llm.Message                `json:"messages,omitempty"`
	ResponseFormat        *llm.ResponseFormat          `json:"response_format,omitempty"`
	StructuredOutputs     *llm.StructuredOutputsConfig `json:"structured_outputs,omitempty"`
	Schema                json.RawMessage              `json:"schema,omitempty"`
	SchemaName            string                       `json:"schema_name,omitempty"`
	GuidedJSON            json.RawMessage              `json:"guided_json,omitempty"`
	GuidedRegex           string                       `json:"guided_regex,omitempty"`
	GuidedChoice          []string                     `json:"guided_choice,omitempty"`
	GuidedGrammar         string                       `json:"guided_grammar,omitempty"`
	GuidedDecodingBackend string                       `json:"guided_decoding_backend,omitempty"`
	UseTools              bool                         `json:"use_tools,omitempty"`
	MaxTurns              int                          `json:"max_turns,omitempty"`
}

// StructuredAIResponse is the JSON response returned by POST /ai/structured.
type StructuredAIResponse struct {
	Status                   string             `json:"status"`
	Provider                 string             `json:"provider"`
	Model                    string             `json:"model"`
	ResponseFormat           llm.ResponseFormat `json:"response_format"`
	Output                   json.RawMessage    `json:"output"`
	OutputJSON               string             `json:"output_json"`
	RawText                  string             `json:"raw_text,omitempty"`
	Repaired                 bool               `json:"repaired"`
	Repairs                  int                `json:"repairs"`
	MigratedFromLegacyGuided bool               `json:"migrated_from_legacy_guided,omitempty"`
	ToolCalls                []ToolCall         `json:"tool_calls,omitempty"`
	Error                    string             `json:"error,omitempty"`
	Violations               []string           `json:"violations,omitempty"`
}

// NewStructuredAIHandler returns an http.HandlerFunc that executes structured
// JSON generation against provider (and optionally invokes tools on mcpHandler
// when `use_tools: true` is passed in the request).
func NewStructuredAIHandler(provider llm.Provider, mcpHandler mcp.Handler, defaultMaxTurns int) http.HandlerFunc {
	if defaultMaxTurns < 1 {
		defaultMaxTurns = DefaultMaxToolTurns
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed; use POST"})
			return
		}
		if provider == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ai provider is not configured"})
			return
		}

		raw, err := io.ReadAll(io.LimitReader(r.Body, structuredMaxRequestBody))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read request body"})
			return
		}

		var req StructuredAIRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body: " + err.Error()})
			return
		}

		msgs := make([]llm.Message, 0, len(req.Messages)+1)
		msgs = append(msgs, req.Messages...)
		if strings.TrimSpace(req.Prompt) != "" {
			msgs = append(msgs, llm.TextMessage("user", req.Prompt))
		}
		if len(msgs) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "either 'prompt' or 'messages' must be provided"})
			return
		}

		migratedLegacy := len(bytes.TrimSpace(req.GuidedJSON)) > 0 ||
			req.GuidedRegex != "" ||
			len(req.GuidedChoice) > 0 ||
			req.GuidedGrammar != "" ||
			req.GuidedDecodingBackend != ""

		rf, err := llm.NormalizeStructuredInput(llm.LegacyGuidedInput{
			ResponseFormat:        req.ResponseFormat,
			StructuredOutputs:     req.StructuredOutputs,
			Schema:                req.Schema,
			SchemaName:            req.SchemaName,
			GuidedJSON:            req.GuidedJSON,
			GuidedRegex:           req.GuidedRegex,
			GuidedChoice:          req.GuidedChoice,
			GuidedGrammar:         req.GuidedGrammar,
			GuidedDecodingBackend: req.GuidedDecodingBackend,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), turnTimeout)
		defer cancel()

		var recordedTools []ToolCall
		if req.UseTools && mcpHandler != nil {
			maxTurns := defaultMaxTurns
			if req.MaxTurns > 0 {
				maxTurns = req.MaxTurns
			}
			defs, err := mcpHandler.ListTools(ctx)
			if err == nil && len(defs) > 0 {
				llmTools := make([]llm.Tool, 0, len(defs))
				for _, d := range defs {
					llmTools = append(llmTools, llm.Tool{
						Name:        d.Name,
						Description: d.Description,
						InputSchema: d.InputSchema,
					})
				}
				for turn := 0; turn < maxTurns; turn++ {
					resp, callErr := provider.CompleteWithTools(ctx, req.System, msgs, llmTools)
					if callErr != nil {
						writeJSON(w, http.StatusBadGateway, StructuredAIResponse{
							Status:         StatusFailed,
							Provider:       provider.Name(),
							Model:          provider.Model(),
							ResponseFormat: rf,
							Error:          callErr.Error(),
						})
						return
					}
					if resp.StopReason != "tool_use" || len(resp.ToolUses()) == 0 {
						// Model finished without more tool calls; validate/repair its text directly
						// or proceed to final structured completion.
						if extracted, ok := llm.ExtractJSONBytes(resp.Text()); ok {
							if _, valErr := llm.ValidateStructuredJSON(extracted, rf.EffectiveSchema()); valErr == nil {
								writeJSON(w, http.StatusOK, StructuredAIResponse{
									Status:                   "ok",
									Provider:                 provider.Name(),
									Model:                    provider.Model(),
									ResponseFormat:           rf,
									Output:                   extracted,
									OutputJSON:               string(extracted),
									RawText:                  resp.Text(),
									Repaired:                 strings.TrimSpace(resp.Text()) != string(extracted),
									MigratedFromLegacyGuided: migratedLegacy,
									ToolCalls:                recordedTools,
								})
								return
							}
						}
						break
					}

					msgs = append(msgs, llm.BlockMessage("assistant", resp.Content))
					var results []llm.ContentBlock
					for _, use := range resp.ToolUses() {
						text, isErr := executeMCPTool(ctx, mcpHandler, use)
						recordedTools = append(recordedTools, ToolCall{
							Name:    use.Name,
							Args:    string(use.Input),
							Result:  text,
							IsError: isErr,
						})
						results = append(results, llm.ContentBlock{
							Type:      "tool_result",
							ToolUseID: use.ID,
							Content:   text,
							IsError:   isErr,
						})
					}
					msgs = append(msgs, llm.BlockMessage("user", results))
				}
			}
		}

		res, err := llm.CompleteStructured(ctx, provider, req.System, msgs, nil, rf)
		if err != nil {
			status := http.StatusUnprocessableEntity
			var outRaw json.RawMessage
			var rawText string
			var violations []string
			var repaired bool
			var repairs int
			if res != nil {
				outRaw = res.Output
				rawText = res.RawText
				violations = res.Violations
				repaired = res.Repaired
				repairs = res.Repairs
			} else {
				status = http.StatusBadGateway
			}
			writeJSON(w, status, StructuredAIResponse{
				Status:                   StatusFailed,
				Provider:                 provider.Name(),
				Model:                    provider.Model(),
				ResponseFormat:           rf,
				Output:                   outRaw,
				OutputJSON:               string(outRaw),
				RawText:                  rawText,
				Repaired:                 repaired,
				Repairs:                  repairs,
				MigratedFromLegacyGuided: migratedLegacy,
				ToolCalls:                recordedTools,
				Error:                    err.Error(),
				Violations:               violations,
			})
			return
		}

		writeJSON(w, http.StatusOK, StructuredAIResponse{
			Status:                   "ok",
			Provider:                 provider.Name(),
			Model:                    provider.Model(),
			ResponseFormat:           rf,
			Output:                   res.Output,
			OutputJSON:               string(res.Output),
			RawText:                  res.RawText,
			Repaired:                 res.Repaired,
			Repairs:                  res.Repairs,
			MigratedFromLegacyGuided: migratedLegacy,
			ToolCalls:                recordedTools,
		})
	}
}

func executeMCPTool(ctx context.Context, h mcp.Handler, use llm.ContentBlock) (string, bool) {
	toolCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	args := map[string]any{}
	if len(use.Input) > 0 {
		if err := json.Unmarshal(use.Input, &args); err != nil {
			return "invalid tool arguments: " + err.Error(), true
		}
	}
	result, err := h.CallTool(toolCtx, use.Name, args)
	if err != nil {
		return "tool execution failed: " + err.Error(), true
	}
	if result == nil || len(result.Content) == 0 {
		return "", false
	}
	return result.Content[0].Text, result.IsError
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
