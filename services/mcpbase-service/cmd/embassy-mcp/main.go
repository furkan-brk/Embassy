// embassy-mcp bridges one local STDIO client to one private node.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bridge struct {
	http                           *http.Client
	endpoint, panel, client, token string
	server                         *mcp.Server
	mu                             sync.Mutex
	previous                       string
	names                          []string
}

func local(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.User == nil && (u.Scheme == "https" || u.Scheme == "http") && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") && raw == u.Scheme+"://"+u.Host
}

// panelOrigin accepts the local dashboard or a public one over HTTPS. The
// bridge never calls it: it only prefixes the review links shown to the user.
func panelOrigin(raw string) bool {
	if local(raw) {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Hostname() != "" && raw == "https://"+u.Host
}
func main() {
	node := flag.String("node", "https://localhost:18090", "Local TLS origin")
	panel := flag.String("panel", "http://127.0.0.1:18443", "Dashboard origin: local, or public over HTTPS")
	ca := flag.String("ca", "", "Trusted node CA PEM")
	client := flag.String("client", "", "codex, claude-code or claude-desktop")
	flag.Parse()
	if !local(*node) || !strings.HasPrefix(*node, "https://") || !panelOrigin(*panel) || !slices.Contains([]string{"codex", "claude-code", "claude-desktop"}, *client) {
		log.Fatal("Invalid local device or origin")
	}
	cert, err := os.ReadFile(*ca)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(cert) {
		log.Fatal("Missing or invalid Embassy CA")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	token, err := credential(filepath.Join(dir, "Embassy", "MCP", *client+".device"))
	if err != nil {
		log.Fatal(err)
	}
	b := &bridge{client: *client, endpoint: *node + "/external/mcp", panel: *panel, token: token,
		http: &http.Client{Timeout: 95 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}},
		server: mcp.NewServer(&mcp.Implementation{Name: "embassy", Version: "1.0.0"}, nil)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Keep connect discoverable even while the local node boots.
	b.register(&mcp.Tool{Name: "embassy_connect", Description: "Connect this device to Embassy. Show the pairing link and code.", InputSchema: map[string]any{"type": "object"}})
	initCtx, stop := context.WithTimeout(ctx, 3*time.Second)
	b.refresh(initCtx)
	stop()
	go func() {
		tick := time.NewTicker(15 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				b.refresh(ctx)
			}
		}
	}()
	if err := b.server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
func credential(path string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		key := make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return "", err
		}
		data, err = protect(key, true)
		if err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			return "", errors.New("device credential write failed")
		}
	} else if err != nil {
		return "", err
	}
	key, err := protect(data, false)
	if err != nil || len(key) != 32 {
		return "", errors.New("device credential unavailable")
	}
	return hex.EncodeToString(key), nil
}

// Stateless Streamable HTTP in JSON response mode. No redirects or retries of writes.
func (b *bridge) request(ctx context.Context, method string, params any) (json.RawMessage, error) {
	raw, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", b.endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("X-Embassy-Client", b.client)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	resp, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var rpc struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	parsed := json.Unmarshal(body, &rpc) == nil
	if resp.StatusCode == 200 && parsed && rpc.Error == nil && len(rpc.Result) > 0 {
		return rpc.Result, nil
	}
	failure := &nodeError{status: resp.StatusCode}
	if parsed && rpc.Error != nil {
		failure.message = b.clean(rpc.Error.Message)
	} else if resp.StatusCode != 200 && strings.HasPrefix(resp.Header.Get("Content-Type"), "text/plain") {
		failure.message = b.clean(string(body))
	}
	return nil, failure
}

// nodeError is an answer from the node that carries no result.
type nodeError struct {
	status  int
	message string // already cleaned; may be empty
}

func (e *nodeError) Error() string {
	if e.message == "" {
		return fmt.Sprintf("HTTP %d", e.status)
	}
	return fmt.Sprintf("HTTP %d: %s", e.status, e.message)
}

// clean makes node text safe to show: one short line, never the device token.
func (b *bridge) clean(text string) string {
	if b.token != "" {
		text = strings.ReplaceAll(text, b.token, "[redacted]")
	}
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) > 200 {
		return string(runes[:200]) + "…"
	}
	return string(runes)
}

// explain turns a failed call into the text shown to the user. Transport errors
// are named by kind only, so no address or request content leaks into it.
func explain(err error) string {
	const retry = " Check operation state before retrying a write."
	var node *nodeError
	var cert *tls.CertificateVerificationError
	var network net.Error
	switch {
	case errors.As(err, &node):
		switch node.status {
		case http.StatusOK:
			if node.message == "" {
				return "The Embassy node sent an unreadable answer (HTTP 200)." + retry
			}
			return "The Embassy node refused the call (" + node.Error() + ")." + retry
		case http.StatusBadRequest:
			return "The Embassy node rejected the request format (" + node.Error() + "). The bridge and node versions may not match; update the bridge." + retry
		case http.StatusUnauthorized:
			return "The Embassy node did not accept this device's identity (HTTP 401). Check the bridge's --client and --node settings." + retry
		case http.StatusServiceUnavailable:
			return "The Embassy node is not ready (HTTP 503). Check its setup and database, then try again." + retry
		}
		return "The Embassy node returned an error (" + node.Error() + ")." + retry
	case errors.As(err, &cert):
		return "The Embassy node's TLS certificate is not trusted. Check that the --ca file belongs to this node." + retry
	case errors.As(err, &network) && network.Timeout():
		return "The Embassy node did not answer in time. Check that it is running." + retry
	}
	return "Could not reach the local Embassy node. Check that it is running." + retry
}
func (b *bridge) refresh(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()
	raw, err := b.request(ctx, "tools/list", map[string]any{})
	if err != nil || string(raw) == b.previous {
		return
	}
	var result struct{ Tools []*mcp.Tool }
	if json.Unmarshal(raw, &result) != nil {
		return
	}
	var names []string
	for _, tool := range result.Tools {
		b.register(tool)
		names = append(names, tool.Name)
	}
	for _, name := range b.names {
		if !slices.Contains(names, name) {
			b.server.RemoveTools(name)
		}
	}
	b.names = names
	b.previous = string(raw)
}

// callParams drops the client's _meta. It can carry the protocol version of the
// client's own session, and the node rejects a version other than the header's.
func callParams(p *mcp.CallToolParamsRaw) map[string]any {
	out := map[string]any{"name": p.Name}
	if len(p.Arguments) > 0 {
		out["arguments"] = p.Arguments
	}
	return out
}

var panelPath = regexp.MustCompile(`^/external/(review/[0-9a-f]{32}|pair/[0-9a-f]{32}\?code=[0-9a-f]{8})$`)

func (b *bridge) register(tool *mcp.Tool) {
	b.server.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := b.request(ctx, "tools/call", callParams(req.Params))
		var result mcp.CallToolResult
		if err == nil && json.Unmarshal(raw, &result) != nil {
			err = &nodeError{status: http.StatusOK}
		}
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: explain(err)}}}, nil
		}
		for _, c := range result.Content {
			text, ok := c.(*mcp.TextContent)
			if !ok {
				continue
			}
			var payload struct{ PanelPath string }
			if json.Unmarshal([]byte(text.Text), &payload) == nil && panelPath.MatchString(payload.PanelPath) && !strings.HasPrefix(tool.Name, "embassy_tool_") {
				text.Text += "\n[Embassy — incele ve onayla](" + b.panel + payload.PanelPath + ")"
			}
		}
		if tool.Name == "embassy_connect" {
			b.refresh(ctx)
		}
		return &result, nil
	})
}
