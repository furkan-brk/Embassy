package llm

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/agenttale/shared/pkg/claude"
)

// The Anthropic provider is a translation layer over pkg/claude, whose HTTP
// endpoint is hardcoded and which must not be modified. So these tests cover
// what this package actually owns: that the llm wire types are shape-identical
// to the claude ones and that the mapping is lossless in both directions.

func TestContentBlockShapeMatchesClaude(t *testing.T) {
	assertSameShape(t, reflect.TypeOf(ContentBlock{}), reflect.TypeOf(claude.ContentBlock{}))
	assertSameShape(t, reflect.TypeOf(Tool{}), reflect.TypeOf(claude.Tool{}))
	assertSameShape(t, reflect.TypeOf(Message{}), reflect.TypeOf(claude.ToolMessage{}))

	// Response mirrors claude.ToolResponse field-for-field (names only; the
	// block element type differs by package).
	got, want := reflect.TypeOf(Response{}), reflect.TypeOf(claude.ToolResponse{})
	if got.NumField() != want.NumField() {
		t.Fatalf("Response has %d fields, claude.ToolResponse has %d", got.NumField(), want.NumField())
	}
	for i := 0; i < got.NumField(); i++ {
		if got.Field(i).Name != want.Field(i).Name {
			t.Errorf("Response field %d = %q, claude.ToolResponse has %q", i, got.Field(i).Name, want.Field(i).Name)
		}
	}
}

func assertSameShape(t *testing.T, got, want reflect.Type) {
	t.Helper()
	if got.NumField() != want.NumField() {
		t.Fatalf("%s has %d fields, %s has %d", got, got.NumField(), want, want.NumField())
	}
	for i := 0; i < got.NumField(); i++ {
		g, w := got.Field(i), want.Field(i)
		if g.Name != w.Name || g.Type != w.Type || g.Tag.Get("json") != w.Tag.Get("json") {
			t.Errorf("%s field %d: got %s %s `%s`, want %s %s `%s`",
				got, i, g.Name, g.Type, g.Tag.Get("json"), w.Name, w.Type, w.Tag.Get("json"))
		}
	}
}

func TestBlockMappingRoundTripsLosslessly(t *testing.T) {
	in := []ContentBlock{
		{Type: "text", Text: "hello"},
		{Type: "tool_use", ID: "tu_1", Name: "search", Input: json.RawMessage(`{"q":"x"}`)},
		{Type: "tool_result", ToolUseID: "tu_1", Content: "boom", IsError: true},
	}
	back := fromClaudeBlocks(toClaudeBlocks(in))
	if !reflect.DeepEqual(in, back) {
		t.Fatalf("round trip lost data:\n got %+v\nwant %+v", back, in)
	}

	// Identical JSON is the real invariant — that is what reaches the API.
	gotJSON, err := json.Marshal(toClaudeBlocks(in))
	if err != nil {
		t.Fatalf("marshal claude blocks: %v", err)
	}
	wantJSON, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal llm blocks: %v", err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("JSON diverges:\n claude %s\n llm    %s", gotJSON, wantJSON)
	}
}

func TestToClaudeMessagesPreservesStringAndBlockForms(t *testing.T) {
	msgs := toClaudeMessages([]Message{
		TextMessage("user", "plain"),
		BlockMessage("assistant", []ContentBlock{{Type: "tool_use", ID: "a", Name: "t", Input: json.RawMessage(`{}`)}}),
	})
	if len(msgs) != 2 {
		t.Fatalf("got %d messages, want 2", len(msgs))
	}
	if s, ok := msgs[0].Content.(string); !ok || s != "plain" {
		t.Fatalf("plain-text turn was not kept as a string: %#v", msgs[0].Content)
	}
	blocks, ok := msgs[1].Content.([]claude.ContentBlock)
	if !ok || len(blocks) != 1 || blocks[0].ID != "a" {
		t.Fatalf("block turn mapped wrong: %#v", msgs[1].Content)
	}
}

func TestToClaudeToolsFillsMissingSchema(t *testing.T) {
	tools := toClaudeTools([]Tool{{Name: "t"}})
	if len(tools) != 1 {
		t.Fatalf("got %d tools, want 1", len(tools))
	}
	// A nil schema must not serialize as `null` — the API rejects that.
	if string(tools[0].InputSchema) != "{}" {
		t.Fatalf("InputSchema = %q, want {}", string(tools[0].InputSchema))
	}
}

func TestNewAnthropicRejectsKeylessClient(t *testing.T) {
	if _, err := NewAnthropic(nil, "sonnet"); err == nil {
		t.Fatal("expected an error for a nil client")
	}
	if _, err := NewAnthropic(claude.NewClient(""), "sonnet"); err == nil {
		t.Fatal("expected an error for a keyless client")
	}
}

func TestNewAnthropicDefaultsModel(t *testing.T) {
	p, err := NewAnthropic(claude.NewClient("sk-test"), "")
	if err != nil {
		t.Fatalf("NewAnthropic: %v", err)
	}
	if p.Name() != "anthropic" {
		t.Fatalf("Name = %q", p.Name())
	}
	if p.Model() != "sonnet" {
		t.Fatalf("Model = %q, want sonnet", p.Model())
	}
}

func TestResponseTextAndToolUses(t *testing.T) {
	r := &Response{StopReason: "tool_use", Content: []ContentBlock{
		{Type: "text", Text: "a"},
		{Type: "tool_use", ID: "1"},
		{Type: "text", Text: "b"},
		{Type: "tool_use", ID: "2"},
	}}
	if got := r.Text(); got != "ab" {
		t.Fatalf("Text() = %q, want ab", got)
	}
	if got := r.ToolUses(); len(got) != 2 || got[0].ID != "1" || got[1].ID != "2" {
		t.Fatalf("ToolUses() = %+v", got)
	}
	empty := &Response{}
	if empty.Text() != "" || empty.ToolUses() != nil {
		t.Fatal("zero Response should yield empty text and no tool uses")
	}
}
