package stdiorunner

// dockerapi.go speaks the Docker Engine API as plain HTTP over the runtime's
// socket (unix), named pipe (npipe, Windows dev) or a TCP endpoint —
// deliberately NOT importing github.com/docker/docker, whose dependency tree
// would blow up the pinned go.mod (see CLAUDE.md). The read-only half of this
// pattern already exists in mcpbase-service/discover/docker.go; this file adds
// the mutating calls (create/start/attach/remove) that the stdio MCP sandbox
// needs.
//
// SECURITY: this package is the ONLY place in the repo that holds a Docker
// socket handle. It is compiled into cmd/stdiorunner, a binary with zero
// public routes. mcpbridge-service itself never links it — it reaches the
// runner over the narrow internal HTTP API in api.go.

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"
)

// dockerAPIVersion pins the Engine API path prefix; 1.43 ships with Docker 24+.
const dockerAPIVersion = "v1.43"

// LabelToolSet marks every container this runner creates, so a restart can
// sweep containers orphaned by a crash. Mirrors discover/docker.go's
// "agenttale.discover" / "agenttale.base-url" label convention.
const LabelToolSet = "agenttale.stdio-toolset"

// SandboxNetwork is the dedicated bridge network every sandbox joins. It is
// NOT the platform's compose network: a sandbox therefore has egress (npx/uvx
// must fetch their package) but no route to postgres, redis, or any other
// internal service container.
const SandboxNetwork = "agenttale-stdio-sandbox"

// Resource caps applied to every sandbox container.
const (
	sandboxMemoryBytes = 512 << 20 // 512 MiB
	sandboxPidsLimit   = 256
	sandboxCPUPeriod   = 100000 // 100ms
	sandboxCPUQuota    = 50000  // → 0.5 CPU
)

// dockerClient is a minimal Engine API client over one runtime endpoint.
type dockerClient struct {
	http    *http.Client
	apiBase string
	// dial opens a fresh connection to the same endpoint, used for the
	// hijacked bidirectional attach stream (which http.Client cannot serve).
	dial func(ctx context.Context) (net.Conn, error)
}

// newDockerClient builds a client for the given host. Supported forms:
// "unix:///path", "npipe:////./pipe/name", "tcp://host:port". Empty host
// defaults to the platform's conventional endpoint.
func newDockerClient(host string) (*dockerClient, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		host = defaultDockerHost()
	}

	var (
		dial    func(ctx context.Context) (net.Conn, error)
		apiBase string
	)
	switch {
	case strings.HasPrefix(host, "tcp://"):
		addr := strings.TrimPrefix(host, "tcp://")
		apiBase = "http://" + addr
		dial = func(ctx context.Context) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", addr)
		}
	case strings.HasPrefix(host, "unix://"):
		socket := strings.TrimPrefix(host, "unix://")
		apiBase = "http://docker"
		dial = func(ctx context.Context) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
		}
	case strings.HasPrefix(host, "npipe://"):
		pipe := npipePath(strings.TrimPrefix(host, "npipe://"))
		apiBase = "http://docker"
		dial = func(ctx context.Context) (net.Conn, error) {
			return dialNamedPipe(ctx, pipe)
		}
	default:
		return nil, fmt.Errorf("unsupported docker host %q (want unix://, npipe:// or tcp://)", host)
	}

	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dial(ctx)
	}}
	return &dockerClient{
		http:    &http.Client{Transport: tr, Timeout: 60 * time.Second},
		apiBase: apiBase,
		dial:    dial,
	}, nil
}

func defaultDockerHost() string {
	if runtime.GOOS == "windows" {
		return `npipe:////./pipe/docker_engine`
	}
	return "unix:///var/run/docker.sock"
}

// npipePath normalises "//./pipe/docker_engine" into `\\.\pipe\docker_engine`.
func npipePath(p string) string {
	return `\\` + strings.ReplaceAll(strings.TrimLeft(p, "/"), "/", `\`)
}

func (d *dockerClient) urlFor(path string) string {
	return d.apiBase + "/" + dockerAPIVersion + path
}

// do performs one Engine API request with a JSON body and decodes into dest.
func (d *dockerClient) do(ctx context.Context, method, path string, body, dest any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = strings.NewReader(string(b))
	}
	req, err := http.NewRequestWithContext(ctx, method, d.urlFor(path), rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return &dockerError{Status: resp.StatusCode, Body: strings.TrimSpace(string(msg))}
	}
	if dest != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(dest)
	}
	return nil
}

// dockerError carries an Engine API failure so callers can branch on status
// (e.g. 409 "network already exists" is benign).
type dockerError struct {
	Status int
	Body   string
}

func (e *dockerError) Error() string {
	return fmt.Sprintf("docker api: HTTP %d: %s", e.Status, e.Body)
}

// EnsureNetwork creates the restricted sandbox network if it is missing.
// A 409 (already exists) is success.
func (d *dockerClient) EnsureNetwork(ctx context.Context) error {
	err := d.do(ctx, http.MethodPost, "/networks/create", map[string]any{
		"Name":           SandboxNetwork,
		"Driver":         "bridge",
		"CheckDuplicate": true,
		"Labels":         map[string]string{"agenttale.stdio-sandbox": "true"},
	}, nil)
	var de *dockerError
	if err != nil {
		if asDockerError(err, &de) && (de.Status == http.StatusConflict || de.Status == http.StatusNotModified) {
			return nil
		}
		return err
	}
	return nil
}

func asDockerError(err error, out **dockerError) bool {
	if de, ok := err.(*dockerError); ok {
		*out = de
		return true
	}
	return false
}

// CreateSpec describes one sandbox container.
type CreateSpec struct {
	ToolSetID string
	Image     string
	Cmd       []string
	Env       []string
}

// CreateContainer creates a locked-down container for spec and returns its id.
//
// Every hardening knob here is load-bearing: the command and its arguments are
// user-supplied by definition, so the container gets no host mounts, a
// read-only root filesystem (with tmpfs for the package caches npx/uvx need),
// all capabilities dropped, no privilege escalation, hard memory/PID/CPU caps,
// and only the restricted sandbox network. Cmd is the argv array verbatim —
// never "/bin/sh -c", so there is no shell to interpolate into.
func (d *dockerClient) CreateContainer(ctx context.Context, spec CreateSpec) (string, error) {
	payload := map[string]any{
		"Image":        spec.Image,
		"Cmd":          spec.Cmd,
		"Env":          spec.Env,
		"AttachStdin":  true,
		"AttachStdout": true,
		"AttachStderr": true,
		"OpenStdin":    true,
		"StdinOnce":    false,
		"Tty":          false,
		"WorkingDir":   sandboxHome,
		"Labels": map[string]string{
			LabelToolSet: spec.ToolSetID,
		},
		"HostConfig": map[string]any{
			"AutoRemove":     true,
			"ReadonlyRootfs": true,
			"NetworkMode":    SandboxNetwork,
			"Memory":         int64(sandboxMemoryBytes),
			"MemorySwap":     int64(sandboxMemoryBytes), // no swap headroom
			"PidsLimit":      int64(sandboxPidsLimit),
			"CpuPeriod":      int64(sandboxCPUPeriod),
			"CpuQuota":       int64(sandboxCPUQuota),
			"CapDrop":        []string{"ALL"},
			"SecurityOpt":    []string{"no-new-privileges"},
			"Privileged":     false,
			// No Binds/Mounts key at all: a sandbox never sees a host path.
			"Tmpfs": map[string]string{
				"/tmp":      "rw,noexec,nosuid,size=256m",
				sandboxHome: "rw,nosuid,size=256m",
			},
		},
		"NetworkingConfig": map[string]any{
			"EndpointsConfig": map[string]any{
				SandboxNetwork: map[string]any{},
			},
		},
	}
	var out struct {
		ID string `json:"Id"`
	}
	if err := d.do(ctx, http.MethodPost, "/containers/create", payload, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("docker create returned no container id")
	}
	return out.ID, nil
}

// StartContainer starts a created container.
func (d *dockerClient) StartContainer(ctx context.Context, id string) error {
	return d.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(id)+"/start", nil, nil)
}

// RemoveContainer force-removes a container and its anonymous volumes. A 404
// is treated as success (AutoRemove may have won the race).
func (d *dockerClient) RemoveContainer(ctx context.Context, id string) error {
	err := d.do(ctx, http.MethodDelete, "/containers/"+url.PathEscape(id)+"?force=1&v=1", nil, nil)
	var de *dockerError
	if err != nil && asDockerError(err, &de) && de.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// ListStdioContainers returns the ids of every container labelled as a sandbox
// of this runner — used by the startup sweep to reap leftovers from a previous
// process that crashed before its shutdown hook ran.
func (d *dockerClient) ListStdioContainers(ctx context.Context) ([]string, error) {
	filters := url.QueryEscape(`{"label":["` + LabelToolSet + `"]}`)
	var out []struct {
		ID string `json:"Id"`
	}
	if err := d.do(ctx, http.MethodGet, "/containers/json?all=1&filters="+filters, nil, &out); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(out))
	for _, c := range out {
		ids = append(ids, c.ID)
	}
	return ids, nil
}

// attachConn is the hijacked bidirectional stream to a container's stdio.
type attachConn struct {
	conn net.Conn
	// br buffers the demultiplexed frame reader; stdout payloads are copied
	// out of the frames by Read.
	br *bufio.Reader

	// pending holds leftover stdout bytes from a partially consumed frame.
	pending []byte
}

// Attach hijacks the HTTP connection for POST /containers/{id}/attach.
//
// http.Client cannot serve this: after the switch, the socket becomes a raw
// full-duplex byte stream, and the client's response-body plumbing owns the
// read side without exposing the write side. So we dial the endpoint directly,
// write the request line by hand, consume the response head with
// http.ReadResponse, and then read/write on the net.Conn itself — the same
// shape Docker's own CLI uses.
func (d *dockerClient) Attach(ctx context.Context, id string) (*attachConn, error) {
	conn, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	path := "/" + dockerAPIVersion + "/containers/" + url.PathEscape(id) +
		"/attach?stream=1&stdin=1&stdout=1&stderr=1"
	req := "POST " + path + " HTTP/1.1\r\n" +
		"Host: docker\r\n" +
		"Content-Length: 0\r\n" +
		"Connection: Upgrade\r\n" +
		"Upgrade: tcp\r\n\r\n"
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	if _, err := conn.Write([]byte(req)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("attach write: %w", err)
	}
	br := bufio.NewReaderSize(conn, 64<<10)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("attach response: %w", err)
	}
	// 101 (upgraded) and 200 (plain hijack) both mean the stream is live.
	if resp.StatusCode != http.StatusSwitchingProtocols && resp.StatusCode != http.StatusOK {
		conn.Close()
		return nil, fmt.Errorf("attach: HTTP %d", resp.StatusCode)
	}
	// Clear the handshake deadline; per-call deadlines are set by the session.
	_ = conn.SetDeadline(time.Time{})
	return &attachConn{conn: conn, br: br}, nil
}

// Docker's attach stream frame header, present whenever Tty is false:
//
//	[0]   stream type (0 stdin, 1 stdout, 2 stderr)
//	[1:4] reserved (zero)
//	[4:8] big-endian uint32 payload length
const (
	frameHeaderLen = 8
	streamStdout   = 1
)

// maxFramePayload bounds one frame so a hostile server cannot make the runner
// allocate without limit.
const maxFramePayload = 8 << 20 // 8 MiB

// Read demultiplexes the attach stream and yields only stdout payload bytes;
// stderr frames are discarded here (the session logs them separately when it
// needs diagnostics). This makes attachConn an io.Reader over clean stdout,
// which is exactly what the newline-delimited JSON-RPC framing needs.
func (a *attachConn) Read(p []byte) (int, error) {
	for {
		if len(a.pending) > 0 {
			n := copy(p, a.pending)
			a.pending = a.pending[n:]
			return n, nil
		}
		var hdr [frameHeaderLen]byte
		if _, err := io.ReadFull(a.br, hdr[:]); err != nil {
			return 0, err
		}
		length := binary.BigEndian.Uint32(hdr[4:8])
		if length > maxFramePayload {
			return 0, fmt.Errorf("attach frame too large (%d bytes)", length)
		}
		if length == 0 {
			continue
		}
		buf := make([]byte, length)
		if _, err := io.ReadFull(a.br, buf); err != nil {
			return 0, err
		}
		if hdr[0] != streamStdout {
			// stderr / stdin echo — not part of the JSON-RPC stream.
			continue
		}
		a.pending = buf
	}
}

// Write sends bytes to the container's stdin. The stdin direction of a hijacked
// attach stream is NOT framed — raw bytes go straight through.
func (a *attachConn) Write(p []byte) (int, error) { return a.conn.Write(p) }

// SetDeadline bounds one exchange on the raw stream.
func (a *attachConn) SetDeadline(t time.Time) error { return a.conn.SetDeadline(t) }

func (a *attachConn) Close() error { return a.conn.Close() }
