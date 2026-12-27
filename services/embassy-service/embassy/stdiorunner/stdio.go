// JSON-RPC over the sandboxed process's stdin and stdout.

package stdiorunner

// stdio.go implements MCP's stdio transport: newline-delimited JSON-RPC 2.0
// messages, one JSON object per line, in both directions. This is NOT the
// Content-Length framing LSP uses — MCP's stdio transport is line-based, and
// a message may therefore never contain a raw newline (encoding/json's
// compact output satisfies that).
//
// Only the transport is new. The message shapes are MCP's own JSON-RPC, and
// the result types (mcp.Tool, mcp.CallResult, mcp.ContentBlock) are reused
// verbatim from shared/pkg/mcp rather than redefined here.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/agenttale/shared/pkg/mcp"
)

// maxLineBytes caps one JSON-RPC line. A server that emits more than this is
// treated as broken rather than allowed to exhaust the runner's memory.
const maxLineBytes = 4 << 20 // 4 MiB

// protocolVersion is the MCP revision announced in initialize.
const protocolVersion = "2024-11-05"

// rpcRequest / rpcResponse are the JSON-RPC 2.0 envelopes on the wire.
type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int64 `json:"id,omitempty"` // omitted → notification
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("jsonrpc error %d: %s", e.Code, e.Message)
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// stdioConn speaks JSON-RPC over one stdin/stdout pair.
//
// Concurrency: one write mutex serialises outgoing lines, and one call mutex
// serialises whole request/response exchanges. MCP servers are free to
// interleave notifications and responses, so correlation is by JSON-RPC id:
// readResponse skips any line that is a notification or carries a different
// id, which keeps a stray server-initiated message from being mistaken for
// the answer to our request.
type stdioConn struct {
	w  io.Writer
	br *bufio.Reader

	writeMu sync.Mutex
	callMu  sync.Mutex
	nextID  atomic.Int64
}

func newStdioConn(rw io.ReadWriter) *stdioConn {
	br := bufio.NewReaderSize(rw, 64<<10)
	return &stdioConn{w: rw, br: br}
}

// send writes one JSON-RPC message followed by '\n'.
func (c *stdioConn) send(msg any) error {
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_, err = c.w.Write(b)
	return err
}

// readLine reads one line, rejecting anything longer than maxLineBytes.
func (c *stdioConn) readLine() ([]byte, error) {
	var buf []byte
	for {
		chunk, err := c.br.ReadSlice('\n')
		buf = append(buf, chunk...)
		if len(buf) > maxLineBytes {
			return nil, fmt.Errorf("jsonrpc line exceeds %d bytes", maxLineBytes)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			if len(buf) > 0 && err == io.EOF {
				return buf, nil
			}
			return nil, err
		}
		return buf, nil
	}
}

// call performs one request/response exchange and unmarshals the result into
// dest. A JSON-RPC error response comes back as *rpcError.
func (c *stdioConn) call(ctx context.Context, method string, params any, dest any) error {
	c.callMu.Lock()
	defer c.callMu.Unlock()

	id := c.nextID.Add(1)
	if err := c.send(rpcRequest{JSONRPC: "2.0", ID: &id, Method: method, Params: params}); err != nil {
		return fmt.Errorf("write %s: %w", method, err)
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		line, err := c.readLine()
		if err != nil {
			return fmt.Errorf("read %s response: %w", method, err)
		}
		var resp rpcResponse
		if err := json.Unmarshal(trimLine(line), &resp); err != nil {
			// Servers occasionally print non-JSON banners to stdout before the
			// protocol starts; skip rather than fail the whole session.
			continue
		}
		if resp.ID == nil || *resp.ID != id {
			continue // notification, or an answer to something else
		}
		if resp.Error != nil {
			return resp.Error
		}
		if dest == nil || len(resp.Result) == 0 {
			return nil
		}
		return json.Unmarshal(resp.Result, dest)
	}
}

// notify sends a JSON-RPC notification (no id, no response expected).
func (c *stdioConn) notify(method string, params any) error {
	return c.send(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
}

func trimLine(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

// initialize runs the MCP handshake and returns the server's advertised name.
func (c *stdioConn) initialize(ctx context.Context) (string, error) {
	var res struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "agent-tale-stdiorunner", "version": "1.0"},
	}, &res)
	if err != nil {
		return "", err
	}
	// Per the spec the client MUST follow initialize with this notification;
	// several servers refuse tools/list until they have seen it.
	if err := c.notify("notifications/initialized", map[string]any{}); err != nil {
		return "", fmt.Errorf("initialized notification: %w", err)
	}
	return res.ServerInfo.Name, nil
}

// listTools performs tools/list and returns the tools verbatim.
func (c *stdioConn) listTools(ctx context.Context) ([]mcp.Tool, error) {
	var res struct {
		Tools []mcp.Tool `json:"tools"`
	}
	if err := c.call(ctx, "tools/list", map[string]any{}, &res); err != nil {
		return nil, err
	}
	return res.Tools, nil
}

// callTool performs tools/call and returns the MCP result.
func (c *stdioConn) callTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	if args == nil {
		args = map[string]any{}
	}
	var res mcp.CallResult
	if err := c.call(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": args,
	}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
