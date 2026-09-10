package llm

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/agenttale/shared/pkg/claude"
)

// fakeProvider records what it was called with and returns a canned Response
// — used to test AsClaudeToolSender's translation without a real LLM call.
type fakeProvider struct {
	gotSystem string
	gotMsgs   []Message
	gotTools  []Tool
	resp      *Response
	err       error
}

func (f *fakeProvider) Name() string  { return "fake" }
func (f *fakeProvider) Model() string { return "fake-model" }
func (f *fakeProvider) Complete(ctx context.Context, system, prompt string) (string, error) {
	return "", nil
}
func (f *fakeProvider) CompleteWithTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*Response, error) {
	f.gotSystem, f.gotMsgs, f.gotTools = system, msgs, tools
	return f.resp, f.err
}

func TestAsClaudeToolSender_TranslatesRequestAndResponse(t *testing.T) {
	fp := &fakeProvider{resp: &Response{
		StopReason: "tool_use",
		Content: []ContentBlock{
			{Type: "text", Text: "thinking"},
			{Type: "tool_use", ID: "tu_1", Name: "search_lore", Input: json.RawMessage(`{"q":"x"}`)},
		},
	}}
	sender := AsClaudeToolSender(fp)

	msgs := []claude.ToolMessage{
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: []claude.ContentBlock{{Type: "tool_result", ToolUseID: "tu_0", Content: "ok"}}},
	}
	tools := []claude.Tool{{Name: "search_lore", Description: "search", InputSchema: json.RawMessage(`{"type":"object"}`)}}

	resp, err := sender.SendMessageWithTools(context.Background(), "sonnet", "you are helpful", msgs, tools)
	if err != nil {
		t.Fatalf("SendMessageWithTools: %v", err)
	}

	if fp.gotSystem != "you are helpful" {
		t.Fatalf("system prompt not forwarded: %q", fp.gotSystem)
	}
	if len(fp.gotMsgs) != 2 || fp.gotMsgs[0].Content.(string) != "hello" {
		t.Fatalf("messages not translated correctly: %+v", fp.gotMsgs)
	}
	if blocks, ok := fp.gotMsgs[1].Content.([]ContentBlock); !ok || len(blocks) != 1 || blocks[0].ToolUseID != "tu_0" {
		t.Fatalf("block message not translated correctly: %#v", fp.gotMsgs[1].Content)
	}
	if len(fp.gotTools) != 1 || fp.gotTools[0].Name != "search_lore" {
		t.Fatalf("tools not translated correctly: %+v", fp.gotTools)
	}

	if resp.StopReason != "tool_use" {
		t.Fatalf("StopReason = %q, want tool_use", resp.StopReason)
	}
	if resp.Text() != "thinking" {
		t.Fatalf("Text() = %q, want thinking", resp.Text())
	}
	uses := resp.ToolUses()
	if len(uses) != 1 || uses[0].Name != "search_lore" || string(uses[0].Input) != `{"q":"x"}` {
		t.Fatalf("ToolUses() = %+v", uses)
	}
}

func TestAsClaudeToolSender_PropagatesError(t *testing.T) {
	fp := &fakeProvider{err: context.DeadlineExceeded}
	sender := AsClaudeToolSender(fp)
	if _, err := sender.SendMessageWithTools(context.Background(), "sonnet", "sys", nil, nil); err == nil {
		t.Fatal("expected the provider error to propagate")
	}
}
