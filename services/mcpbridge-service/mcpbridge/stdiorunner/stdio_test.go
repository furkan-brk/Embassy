package stdiorunner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
)

// fakeStdio is an in-memory MCP server speaking the line protocol, so the
// framing and correlation logic can be tested with no Docker daemon.
type fakeStdio struct {
	mu      sync.Mutex
	toSrv   bytes.Buffer
	fromSrv chan []byte
	handle  func(req map[string]any) (any, *rpcError)
}

func newFakeStdio(handle func(map[string]any) (any, *rpcError)) *fakeStdio {
	return &fakeStdio{fromSrv: make(chan []byte, 32), handle: handle}
}

func (f *fakeStdio) Write(p []byte) (int, error) {
	f.mu.Lock()
	f.toSrv.Write(p)
	f.mu.Unlock()
	for {
		f.mu.Lock()
		line, err := f.toSrv.ReadBytes('\n')
		if err != nil {
			f.toSrv.Write(line) // put the partial line back
			f.mu.Unlock()
			return len(p), nil
		}
		f.mu.Unlock()
		var req map[string]any
		if json.Unmarshal(trimLine(line), &req) != nil {
			continue
		}
		if _, ok := req["id"]; !ok {
			continue // notification
		}
		res, rerr := f.handle(req)
		resp := map[string]any{"jsonrpc": "2.0", "id": req["id"]}
		if rerr != nil {
			resp["error"] = map[string]any{"code": rerr.Code, "message": rerr.Message}
		} else {
			resp["result"] = res
		}
		b, _ := json.Marshal(resp)
		f.fromSrv <- append(b, '\n')
	}
}

func (f *fakeStdio) Read(p []byte) (int, error) {
	b, ok := <-f.fromSrv
	if !ok {
		return 0, io.EOF
	}
	return copy(p, b), nil
}

func TestStdioConn_InitializeListAndCall(t *testing.T) {
	srv := newFakeStdio(func(req map[string]any) (any, *rpcError) {
		switch req["method"] {
		case "initialize":
			return map[string]any{"serverInfo": map[string]any{"name": "clickup"}}, nil
		case "tools/list":
			return map[string]any{"tools": []any{
				map[string]any{"name": "create_task", "description": "d",
					"inputSchema": map[string]any{"type": "object"}},
			}}, nil
		case "tools/call":
			p := req["params"].(map[string]any)
			return map[string]any{"content": []any{
				map[string]any{"type": "text", "text": "called " + p["name"].(string)},
			}}, nil
		}
		return nil, &rpcError{Code: -32601, Message: "method not found"}
	})
	c := newStdioConn(srv)
	ctx := context.Background()

	name, err := c.initialize(ctx)
	if err != nil || name != "clickup" {
		t.Fatalf("initialize = %q, %v", name, err)
	}
	tools, err := c.listTools(ctx)
	if err != nil || len(tools) != 1 || tools[0].Name != "create_task" {
		t.Fatalf("listTools = %+v, %v", tools, err)
	}
	if string(tools[0].InputSchema) != `{"type":"object"}` {
		t.Fatalf("schema stored non-verbatim: %s", tools[0].InputSchema)
	}
	res, err := c.callTool(ctx, "create_task", map[string]any{"x": 1})
	if err != nil {
		t.Fatalf("callTool: %v", err)
	}
	if len(res.Content) != 1 || res.Content[0].Text != "called create_task" {
		t.Fatalf("result = %+v", res)
	}
}

func TestStdioConn_JSONRPCErrorIsTyped(t *testing.T) {
	srv := newFakeStdio(func(map[string]any) (any, *rpcError) {
		return nil, &rpcError{Code: -32602, Message: "bad params"}
	})
	c := newStdioConn(srv)
	err := c.call(context.Background(), "tools/call", nil, nil)
	rerr, ok := err.(*rpcError)
	if !ok {
		t.Fatalf("err = %T, want *rpcError", err)
	}
	if rerr.Code != -32602 || !strings.Contains(rerr.Error(), "bad params") {
		t.Fatalf("rpcError = %+v", rerr)
	}
}

// A server that prints a banner or emits a notification before answering must
// not derail correlation.
func TestStdioConn_SkipsNoiseAndMismatchedIDs(t *testing.T) {
	srv := newFakeStdio(func(req map[string]any) (any, *rpcError) {
		return map[string]any{"serverInfo": map[string]any{"name": "ok"}}, nil
	})
	// Queued ahead of the real answer: a startup banner, a server-initiated
	// notification, and a response carrying somebody else's id.
	srv.fromSrv <- []byte("Debugger listening on ws://127.0.0.1:9229\n")
	srv.fromSrv <- []byte(`{"jsonrpc":"2.0","method":"notifications/message","params":{"x":1}}` + "\n")
	srv.fromSrv <- []byte(`{"jsonrpc":"2.0","id":9999,"result":{"stale":true}}` + "\n")

	c := newStdioConn(srv)
	name, err := c.initialize(context.Background())
	if err != nil || name != "ok" {
		t.Fatalf("initialize = %q, %v — noise must be skipped, not fatal", name, err)
	}
}

func TestReadLine_RejectsOverlongLine(t *testing.T) {
	huge := bytes.Repeat([]byte("a"), maxLineBytes+64)
	c := newStdioConn(readWriter{r: bytes.NewReader(append(huge, '\n'))})
	if _, err := c.readLine(); err == nil {
		t.Fatal("an over-long line was accepted; this is the memory-exhaustion guard")
	}
}

func newBufReader(b []byte) *bufio.Reader { return bufio.NewReader(bytes.NewReader(b)) }

type readWriter struct{ r io.Reader }

func (rw readWriter) Read(p []byte) (int, error)  { return rw.r.Read(p) }
func (rw readWriter) Write(p []byte) (int, error) { return len(p), nil }

// --- Docker attach stream demultiplexing ---

func frame(stream byte, payload string) []byte {
	b := make([]byte, frameHeaderLen+len(payload))
	b[0] = stream
	binary.BigEndian.PutUint32(b[4:8], uint32(len(payload)))
	copy(b[frameHeaderLen:], payload)
	return b
}

func TestAttachConn_DemuxesStdoutAndDropsStderr(t *testing.T) {
	var raw bytes.Buffer
	raw.Write(frame(2, "npm WARN deprecated\n"))    // stderr — dropped
	raw.Write(frame(1, `{"jsonrpc":"2.0",`))        // stdout, split mid-JSON
	raw.Write(frame(2, "another warning\n"))        // stderr between halves
	raw.Write(frame(1, `"id":1,"result":{}}`+"\n")) // stdout remainder
	raw.Write(frame(1, ""))                         // zero-length frame

	a := &attachConn{br: newBufReader(raw.Bytes())}
	got, err := io.ReadAll(a)
	if err != nil && err != io.EOF {
		t.Fatalf("read: %v", err)
	}
	want := `{"jsonrpc":"2.0","id":1,"result":{}}` + "\n"
	if string(got) != want {
		t.Fatalf("demuxed stdout = %q, want %q", got, want)
	}
}

func TestAttachConn_RejectsOversizedFrame(t *testing.T) {
	hdr := make([]byte, frameHeaderLen)
	hdr[0] = 1
	binary.BigEndian.PutUint32(hdr[4:8], maxFramePayload+1)
	a := &attachConn{br: newBufReader(hdr)}
	if _, err := a.Read(make([]byte, 16)); err == nil {
		t.Fatal("an oversized frame header was accepted")
	}
}
