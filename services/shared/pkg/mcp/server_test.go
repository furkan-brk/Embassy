package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type fakeHandler struct {
	callName string
	callArgs map[string]any
	failList bool
}

func (f *fakeHandler) ServerName() string { return "test-server" }

func (f *fakeHandler) ListTools(ctx context.Context) ([]Tool, error) {
	if f.failList {
		return nil, errors.New("boom")
	}
	return []Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}, nil
}

func (f *fakeHandler) CallTool(ctx context.Context, name string, args map[string]any) (*CallResult, error) {
	f.callName, f.callArgs = name, args
	return TextResult("ok:"+name, false), nil
}

func req(t *testing.T, body string) *Response {
	t.Helper()
	return HandleRaw(context.Background(), []byte(body), &fakeHandler{})
}

func TestInitialize(t *testing.T) {
	resp := req(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if resp.Error != nil {
		t.Fatalf("error: %+v", resp.Error)
	}
	result := resp.Result.(map[string]any)
	if result["protocolVersion"] != ProtocolVersion {
		t.Errorf("protocolVersion = %v", result["protocolVersion"])
	}
	if string(resp.ID) != "1" {
		t.Errorf("id = %s", resp.ID)
	}
}

func TestNotificationGetsNoResponse(t *testing.T) {
	if resp := req(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); resp != nil {
		t.Fatalf("notification must not be answered, got %+v", resp)
	}
}

func TestToolsList(t *testing.T) {
	resp := req(t, `{"jsonrpc":"2.0","id":"a","method":"tools/list"}`)
	if resp.Error != nil {
		t.Fatalf("error: %+v", resp.Error)
	}
	tools := resp.Result.(map[string]any)["tools"].([]Tool)
	if len(tools) != 1 || tools[0].Name != "echo" {
		t.Errorf("tools = %+v", tools)
	}
}

func TestToolsCall(t *testing.T) {
	h := &fakeHandler{}
	resp := Handle(context.Background(), &Request{
		JSONRPC: "2.0", ID: json.RawMessage("7"), Method: "tools/call",
		Params: json.RawMessage(`{"name":"echo","arguments":{"x":1}}`),
	}, h)
	if resp.Error != nil {
		t.Fatalf("error: %+v", resp.Error)
	}
	if h.callName != "echo" || h.callArgs["x"] != float64(1) {
		t.Errorf("call routed wrong: %s %v", h.callName, h.callArgs)
	}
	cr := resp.Result.(*CallResult)
	if cr.IsError || cr.Content[0].Text != "ok:echo" {
		t.Errorf("result = %+v", cr)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		body string
		code int
	}{
		{`not json`, CodeParseError},
		{`{"jsonrpc":"1.0","id":1,"method":"ping"}`, CodeInvalidRequest},
		{`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, CodeMethodNotFound},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}`, CodeInvalidParams},
	}
	for _, c := range cases {
		resp := req(t, c.body)
		if resp == nil || resp.Error == nil || resp.Error.Code != c.code {
			t.Errorf("body %q: want code %d, got %+v", c.body, c.code, resp)
		}
	}
}

func TestListFailureIsInternalError(t *testing.T) {
	resp := Handle(context.Background(), &Request{
		JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "tools/list",
	}, &fakeHandler{failList: true})
	if resp.Error == nil || resp.Error.Code != CodeInternalError {
		t.Fatalf("want internal error, got %+v", resp)
	}
}
