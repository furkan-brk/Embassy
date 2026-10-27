// Package sandbox is the hardened container layer shared by the runners that
// execute untrusted code: cmd/stdiorunner (MCP servers) and cmd/foreignrunner
// (user Python). It speaks the Docker Engine API as plain HTTP over the
// runtime's socket (unix), named pipe (npipe, Windows dev) or a TCP endpoint —
// deliberately NOT importing github.com/docker/docker, whose dependency tree
// would blow up the pinned go.mod (see CLAUDE.md).
//
// SECURITY: this package is the ONLY place in the repo that holds a Docker
// socket handle. It is linked only into the runner binaries, which have zero
// public routes. embassy-service itself never links it — it reaches a runner
// over that runner's narrow internal HTTP API.
package sandbox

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

// APIVersion is the Engine API path prefix this package prefers, and the
// one used when the engine cannot be asked (see Negotiate). It was pinned to
// v1.43 and every call then failed with "client version 1.43 is too old" on
// Docker Engine 29, whose minimum supported API is 1.44. Every call here exists
// unchanged in 1.44; Negotiate moves off it only when the
// engine's range excludes it (Docker 24 tops out at 1.43).
const APIVersion = "v1.44"

// SandboxNetwork is the legacy shared bridge network, used ONLY when no egress
// proxy is configured (local development). It has open internet egress and is
// shared by every sandbox, so the runner refuses to use it in production —
// see Options.EgressContainer.
const SandboxNetwork = "agenttale-stdio-sandbox"

// LabelNetwork marks the per-session networks this runner creates, so the
// startup sweep can remove ones orphaned by a crash.
const LabelNetwork = "agenttale.stdio-sandbox"

// User is the unprivileged uid:gid every sandbox runs as. The official
// node/uv/deno images default to root, which would make a container escape a
// root-in-container escape.
// User is the unprivileged uid:gid every sandbox runs as.
const User = "10001:10001"

// Home is the writable HOME inside a sandbox (a tmpfs; the root filesystem is
// read-only).
const Home = "/home/sandbox"

// Resource caps applied to every sandbox container.
const (
	sandboxMemoryBytes = 512 << 20 // 512 MiB
	sandboxPidsLimit   = 256
	sandboxCPUPeriod   = 100000 // 100ms
	sandboxCPUQuota    = 50000  // → 0.5 CPU
)

// Docker is a minimal Engine API client over one runtime endpoint.
type Docker struct {
	http    *http.Client
	apiBase string
	// apiVersion is the negotiated path prefix ("" = APIVersion).
	apiVersion string
	// dial opens a fresh connection to the same endpoint, used for the
	// hijacked bidirectional attach stream (which http.Client cannot serve).
	dial func(ctx context.Context) (net.Conn, error)
}

// NewDocker builds a client for the given host. Supported forms:
// "unix:///path", "npipe:////./pipe/name", "tcp://host:port". Empty host
// defaults to the platform's conventional endpoint.
func NewDocker(host string) (*Docker, error) {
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
	return &Docker{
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

// version is the API path prefix in effect.
func (d *Docker) version() string {
	if d.apiVersion != "" {
		return d.apiVersion
	}
	return APIVersion
}

// Negotiate asks the engine which API versions it serves (GET /version is
// answered on the unversioned path by every engine, and passes the socket proxy
// by default) and picks the closest to APIVersion. It never fails the
// caller: an engine or proxy that will not answer simply keeps the preferred
// version, which is what the hardening tests' fake engines rely on too.
func (d *Docker) Negotiate(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.apiBase+"/version", nil)
	if err != nil {
		return
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	var v struct {
		APIVersion    string `json:"ApiVersion"`
		MinAPIVersion string `json:"MinAPIVersion"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v) != nil {
		return
	}
	d.apiVersion = pickAPIVersion(APIVersion, v.APIVersion, v.MinAPIVersion)
}

// pickAPIVersion clamps preferred ("v1.44") into the engine's [min, max]
// range ("1.52", "1.44"). Unparseable bounds are ignored.
func pickAPIVersion(preferred, serverMax, serverMin string) string {
	want, ok := parseAPIVersion(preferred)
	if !ok {
		return preferred
	}
	if hi, ok := parseAPIVersion(serverMax); ok && hi < want {
		want = hi
	}
	if lo, ok := parseAPIVersion(serverMin); ok && want < lo {
		want = lo
	}
	return fmt.Sprintf("v%d.%d", want/1000, want%1000)
}

// parseAPIVersion turns "v1.44" / "1.44" into major*1000+minor.
func parseAPIVersion(s string) (int, bool) {
	var major, minor int
	if _, err := fmt.Sscanf(strings.TrimPrefix(strings.TrimSpace(s), "v"), "%d.%d", &major, &minor); err != nil {
		return 0, false
	}
	return major*1000 + minor, true
}

func (d *Docker) urlFor(path string) string {
	return d.apiBase + "/" + d.version() + path
}

// do performs one Engine API request with a JSON body and decodes into dest.
func (d *Docker) do(ctx context.Context, method, path string, body, dest any) error {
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
		return &DockerError{Status: resp.StatusCode, Body: strings.TrimSpace(string(msg))}
	}
	if dest != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(dest)
	}
	return nil
}

// DockerError carries an Engine API failure so callers can branch on status
// (e.g. 409 "network already exists" is benign).
type DockerError struct {
	Status int
	Body   string
}

func (e *DockerError) Error() string {
	return fmt.Sprintf("docker api: HTTP %d: %s", e.Status, e.Body)
}

// EnsureNetwork creates the legacy shared sandbox network if it is missing.
// A 409 (already exists) is success. Development fallback only.
func (d *Docker) EnsureNetwork(ctx context.Context) error {
	err := d.do(ctx, http.MethodPost, "/networks/create", map[string]any{
		"Name":           SandboxNetwork,
		"Driver":         "bridge",
		"CheckDuplicate": true,
		"Labels":         map[string]string{LabelNetwork: "true"},
	}, nil)
	var de *DockerError
	if err != nil {
		if asDockerError(err, &de) && (de.Status == http.StatusConflict || de.Status == http.StatusNotModified) {
			return nil
		}
		return err
	}
	return nil
}

// CreateNetwork creates one isolated bridge network for a single sandbox.
// Internal means Docker installs no route off the bridge: the sandbox can
// reach only what is attached to the same network (the egress proxy).
func (d *Docker) CreateNetwork(ctx context.Context, name string, internal bool) error {
	return d.do(ctx, http.MethodPost, "/networks/create", map[string]any{
		"Name":           name,
		"Driver":         "bridge",
		"Internal":       internal,
		"CheckDuplicate": true,
		"Labels":         map[string]string{LabelNetwork: "true"},
	}, nil)
}

// EgressAlias is the DNS name sandboxes use for the egress proxy, regardless of
// the proxy container's own name.
const EgressAlias = "stdioegress"

// ConnectNetwork attaches an existing container (the egress proxy) to a network
// under the EgressAlias DNS name.
func (d *Docker) ConnectNetwork(ctx context.Context, network, container string) error {
	return d.do(ctx, http.MethodPost, "/networks/"+url.PathEscape(network)+"/connect", map[string]any{
		"Container":      container,
		"EndpointConfig": map[string]any{"Aliases": []string{EgressAlias}},
	}, nil)
}

// EnsureImage makes sure image is present locally, pulling it when it is not.
// Images are digest-pinned, so what gets pulled is exactly what was reviewed.
// The pull runs on the Docker host (not in the sandbox), against a client with
// no overall timeout — the caller's ctx bounds it.
func (d *Docker) EnsureImage(ctx context.Context, image string) error {
	err := d.do(ctx, http.MethodGet, "/images/"+image+"/json", nil, nil)
	var de *DockerError
	if err == nil {
		return nil
	}
	if !asDockerError(err, &de) || de.Status != http.StatusNotFound {
		return err
	}
	// "repo[:tag]@sha256:…" → fromImage=repo, tag=sha256:…
	repo, digest := image, ""
	if i := strings.Index(image, "@"); i >= 0 {
		repo, digest = image[:i], image[i+1:]
	}
	if i := strings.LastIndex(repo, ":"); i > strings.LastIndex(repo, "/") {
		repo = repo[:i]
	}
	q := "fromImage=" + url.QueryEscape(repo)
	if digest != "" {
		q += "&tag=" + url.QueryEscape(digest)
	}
	pc := *d.http
	pc.Timeout = 0
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.urlFor("/images/create?"+q), nil)
	if err != nil {
		return err
	}
	resp, err := pc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return &DockerError{Status: resp.StatusCode, Body: strings.TrimSpace(string(msg))}
	}
	// The body is a JSON progress stream; a failed pull still returns 200 with
	// an {"error":…} object in it, so it has to be read.
	dec := json.NewDecoder(io.LimitReader(resp.Body, 64<<20))
	for {
		var msg struct {
			Error string `json:"error"`
		}
		if err := dec.Decode(&msg); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if msg.Error != "" {
			return fmt.Errorf("pull %s: %s", image, msg.Error)
		}
	}
}

// RemoveNetwork disconnects the proxy (force) and deletes the network. A 404 is
// success; failures are returned so the caller can log them — the startup sweep
// is the backstop.
func (d *Docker) RemoveNetwork(ctx context.Context, network, proxyContainer string) error {
	if proxyContainer != "" {
		_ = d.do(ctx, http.MethodPost, "/networks/"+url.PathEscape(network)+"/disconnect",
			map[string]any{"Container": proxyContainer, "Force": true}, nil)
	}
	err := d.do(ctx, http.MethodDelete, "/networks/"+url.PathEscape(network), nil, nil)
	var de *DockerError
	if err != nil && asDockerError(err, &de) && de.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// ListSandboxNetworks returns the names of every per-session network.
func (d *Docker) ListSandboxNetworks(ctx context.Context) ([]string, error) {
	filters := url.QueryEscape(`{"label":["` + LabelNetwork + `=true"]}`)
	var out []struct {
		Name string `json:"Name"`
	}
	if err := d.do(ctx, http.MethodGet, "/networks?filters="+filters, nil, &out); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(out))
	for _, n := range out {
		if n.Name != SandboxNetwork {
			names = append(names, n.Name)
		}
	}
	return names, nil
}

// HasRuntime reports whether the engine has the named OCI runtime registered
// (e.g. "runsc" for gVisor).
func (d *Docker) HasRuntime(ctx context.Context, name string) (bool, error) {
	var info struct {
		Runtimes map[string]json.RawMessage `json:"Runtimes"`
	}
	if err := d.do(ctx, http.MethodGet, "/info", nil, &info); err != nil {
		return false, err
	}
	_, ok := info.Runtimes[name]
	return ok, nil
}

func asDockerError(err error, out **DockerError) bool {
	if de, ok := err.(*DockerError); ok {
		*out = de
		return true
	}
	return false
}

// Limits caps one sandbox's resources. A zero field takes the default.
type Limits struct {
	MemoryBytes int64
	PidsLimit   int64
	// CPUQuota is microseconds of CPU per 100ms period (50000 = 0.5 CPU).
	CPUQuota int64
}

func (l Limits) withDefaults() Limits {
	if l.MemoryBytes == 0 {
		l.MemoryBytes = sandboxMemoryBytes
	}
	if l.PidsLimit == 0 {
		l.PidsLimit = sandboxPidsLimit
	}
	if l.CPUQuota == 0 {
		l.CPUQuota = sandboxCPUQuota
	}
	return l
}

// NetworkNone is the Network value for a sandbox with no networking at all (no
// interface but loopback). Nothing needs to be attached to it.
const NetworkNone = "none"

// Spec describes one sandbox container.
type Spec struct {
	// LabelKey/LabelValue mark the container, so a runner's startup sweep can
	// find — and only find — its own leftovers. Required.
	LabelKey, LabelValue string
	Image                string
	Cmd                  []string
	Env                  []string
	// Network is the network the sandbox joins (per-session, or the legacy
	// shared one in development), or NetworkNone.
	Network string
	// Runtime is the OCI runtime ("runsc" = gVisor). Empty uses the engine
	// default — development only; the runners refuse that in production.
	Runtime string
	Limits  Limits
	// HomeNoExec mounts HOME noexec. npx/uvx must run what they unpack into
	// HOME, so the MCP runner leaves it exec; code that unpacks nothing should
	// set this.
	HomeNoExec bool
}

// Create creates a locked-down container for spec and returns its id.
//
// Every hardening knob here is load-bearing: the command and its arguments are
// user-influenced by definition, so the container gets no host mounts, a
// read-only root filesystem (with tmpfs for the caches a runtime needs), all
// capabilities dropped, no privilege escalation, hard memory/PID/CPU caps, and
// only the restricted sandbox network. Cmd is the argv array verbatim — never
// "/bin/sh -c", so there is no shell to interpolate into.
func (d *Docker) Create(ctx context.Context, spec Spec) (string, error) {
	if spec.LabelKey == "" {
		return "", fmt.Errorf("sandbox spec has no label key (its leftovers could not be swept)")
	}
	lim := spec.Limits.withDefaults()
	homeOpts := "rw,exec,nosuid,size=256m,uid=10001,gid=10001,mode=0700"
	if spec.HomeNoExec {
		homeOpts = "rw,noexec,nosuid,size=256m,uid=10001,gid=10001,mode=0700"
	}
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
		"WorkingDir":   Home,
		"User":         User,
		"Labels": map[string]string{
			spec.LabelKey: spec.LabelValue,
		},
		"HostConfig": map[string]any{
			"AutoRemove":     true,
			"ReadonlyRootfs": true,
			"NetworkMode":    spec.Network,
			"IpcMode":        "private",
			"Runtime":        spec.Runtime,
			"Memory":         lim.MemoryBytes,
			"MemorySwap":     lim.MemoryBytes, // no swap headroom
			"PidsLimit":      lim.PidsLimit,
			"CpuPeriod":      int64(sandboxCPUPeriod),
			"CpuQuota":       lim.CPUQuota,
			"CapDrop":        []string{"ALL"},
			"SecurityOpt":    []string{"no-new-privileges"},
			"Privileged":     false,
			// No Binds/Mounts key at all: a sandbox never sees a host path.
			"Tmpfs": map[string]string{
				"/tmp": "rw,noexec,nosuid,size=256m,uid=10001,gid=10001,mode=0700",
				// "exec" is NOT optional for npx/uvx: Docker adds noexec,nosuid,nodev
				// to every tmpfs unless told otherwise, and they run the package
				// they just unpacked into HOME — without it every launch died with
				// "sh: <bin>: Permission denied" (found by the first real-engine
				// run). It stays nosuid and non-root, with all capabilities
				// dropped and (in production) gVisor; /tmp remains noexec.
				Home: homeOpts,
			},
		},
	}
	if spec.Network != NetworkNone {
		payload["NetworkingConfig"] = map[string]any{
			"EndpointsConfig": map[string]any{
				spec.Network: map[string]any{},
			},
		}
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

// Start starts a created container.
func (d *Docker) Start(ctx context.Context, id string) error {
	return d.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(id)+"/start", nil, nil)
}

// Remove force-removes a container and its anonymous volumes. A 404
// is treated as success (AutoRemove may have won the race).
func (d *Docker) Remove(ctx context.Context, id string) error {
	err := d.do(ctx, http.MethodDelete, "/containers/"+url.PathEscape(id)+"?force=1&v=1", nil, nil)
	var de *DockerError
	if err != nil && asDockerError(err, &de) && de.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// ListByLabel returns the ids of every container carrying the label key — used
// by a runner's startup sweep to reap leftovers from a previous process that
// crashed before its shutdown hook ran. Each runner uses its own key, so one
// never reaps the other's sandboxes.
func (d *Docker) ListByLabel(ctx context.Context, labelKey string) ([]string, error) {
	filters := url.QueryEscape(`{"label":["` + labelKey + `"]}`)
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

// AttachConn is the hijacked bidirectional stream to a container's stdio.
type AttachConn struct {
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
func (d *Docker) Attach(ctx context.Context, id string) (*AttachConn, error) {
	conn, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	path := "/" + d.version() + "/containers/" + url.PathEscape(id) +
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
	return &AttachConn{conn: conn, br: br}, nil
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
// needs diagnostics). This makes AttachConn an io.Reader over clean stdout,
// which is exactly what the newline-delimited JSON-RPC framing needs.
func (a *AttachConn) Read(p []byte) (int, error) {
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
func (a *AttachConn) Write(p []byte) (int, error) { return a.conn.Write(p) }

// SetDeadline bounds one exchange on the raw stream.
func (a *AttachConn) SetDeadline(t time.Time) error { return a.conn.SetDeadline(t) }

func (a *AttachConn) Close() error { return a.conn.Close() }
