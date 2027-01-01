// Streamed thinking of OpenAI-compatible models.

package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

type thinkingKey struct{}

type thinkingOption struct {
	effort string
	on     func(delta string)
}

// WithThinking streams an OpenAI-compatible text call made with ctx and hands
// the model's thinking to on as it arrives; an empty delta marks its end. A
// model that does not think never calls it. effort replaces the provider's
// reasoning effort, "" keeps it. Calls with tools are not streamed.
func WithThinking(ctx context.Context, effort string, on func(delta string)) context.Context {
	return context.WithValue(ctx, thinkingKey{}, thinkingOption{effort, on})
}

// ThinkingFrom returns the callback of WithThinking; it does nothing when ctx
// has none.
func ThinkingFrom(ctx context.Context) func(delta string) {
	if t, ok := ctx.Value(thinkingKey{}).(thinkingOption); ok {
		return t.on
	}
	return func(string) {}
}

var errStreamCut = errors.New("stream ended early")

// readThinkingStream collects a chat/completions stream into the shape of a
// plain response.
func readThinkingStream(body io.Reader, on func(delta string)) (oaResponse, error) {
	var out oaResponse
	var text strings.Builder
	finish, thinking, ended := "", false, false
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		if data = strings.TrimSpace(data); data == "[DONE]" {
			ended = true
			break
		}
		var chunk struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Delta        struct {
					Content string `json:"content"`
					// Ollama says reasoning, vLLM reasoning_content.
					Reasoning        string `json:"reasoning"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"delta"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return out, err
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			return out, errors.New("stream error: " + snippet(chunk.Error))
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		c := chunk.Choices[0]
		if delta := c.Delta.Reasoning + c.Delta.ReasoningContent; delta != "" {
			thinking = true
			on(delta)
		}
		if c.Delta.Content != "" && thinking {
			thinking = false
			on("")
		}
		text.WriteString(c.Delta.Content)
		if c.FinishReason != "" {
			finish = c.FinishReason
		}
	}
	if err := lines.Err(); err != nil {
		return out, err
	}
	if !ended && finish == "" {
		return out, errStreamCut
	}
	if thinking {
		on("")
	}
	raw, err := json.Marshal(map[string]any{"choices": []any{map[string]any{
		"finish_reason": finish, "message": map[string]any{"content": text.String()},
	}}})
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	return out, err
}

type temperatureKey struct{}

// WithTemperature sets how freely the model picks its words in calls made with
// the returned context. Without it the model server's own default applies,
// which for small local models is often too high to follow a task.
func WithTemperature(ctx context.Context, t float64) context.Context {
	return context.WithValue(ctx, temperatureKey{}, t)
}
