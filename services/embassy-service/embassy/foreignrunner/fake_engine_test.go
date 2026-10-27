package foreignrunner

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// engineMode is what the fake sandbox does once it gets its stdin line.
type engineMode int

const (
	modeRunPython engineMode = iota // run the real argv with a local interpreter
	modeHang                        // read stdin, then never answer
	modeDie                         // close without answering (OOM-kill, PID limit…)
	modeHuge                        // answer with a line over the result cap
	modeCanned                      // answer with fakeEngine.reply, remembering the stdin line
)

// fakeEngine is a Docker Engine API double: it records what the runner creates
// and removes, and plays the hijacked attach stream.
type fakeEngine struct {
	t    *testing.T
	srv  *httptest.Server
	mode engineMode

	mu         sync.Mutex
	createBody []byte
	creates    int
	removed    []string
	listed     []string            // ids the label listing returns (orphans)
	reply      string              // modeCanned's answer (one JSON line)
	stdin      []byte              // the stdin line the sandbox received
	onRequest  func(*http.Request) // sees every engine call (optional)
	runtimes   map[string]json.RawMessage
}

func newFakeEngine(t *testing.T, mode engineMode) (*fakeEngine, *sandbox.Docker) {
	t.Helper()
	f := &fakeEngine{t: t, mode: mode, runtimes: map[string]json.RawMessage{"runsc": json.RawMessage(`{}`)}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f, f.client()
}

func (f *fakeEngine) host() string { return "tcp://" + strings.TrimPrefix(f.srv.URL, "http://") }

func (f *fakeEngine) client() *sandbox.Docker {
	d, err := sandbox.NewDocker(f.host())
	if err != nil {
		f.t.Fatal(err)
	}
	return d
}

// lastStdin is the line the sandbox received.
func (f *fakeEngine) lastStdin() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]byte(nil), f.stdin...)
}

func (f *fakeEngine) snapshot() (creates int, removed []string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.creates, append([]string(nil), f.removed...), append([]byte(nil), f.createBody...)
}

func (f *fakeEngine) handle(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	f.mu.Lock()
	hook := f.onRequest
	f.mu.Unlock()
	if hook != nil {
		hook(r)
	}
	switch {
	case strings.HasSuffix(p, "/info"):
		_ = json.NewEncoder(w).Encode(map[string]any{"Runtimes": f.runtimes})
	case strings.Contains(p, "/images/") && strings.HasSuffix(p, "/json"):
		_, _ = w.Write([]byte(`{}`))
	case strings.HasSuffix(p, "/containers/json"):
		f.mu.Lock()
		ids := f.listed
		f.mu.Unlock()
		out := make([]map[string]string, 0, len(ids))
		for _, id := range ids {
			out = append(out, map[string]string{"Id": id})
		}
		_ = json.NewEncoder(w).Encode(out)
	case strings.HasSuffix(p, "/containers/create"):
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.createBody, f.creates = b, f.creates+1
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{"Id":"cid1"}`))
	case strings.HasSuffix(p, "/attach"):
		f.attach(w)
	case strings.HasSuffix(p, "/start"):
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete && strings.Contains(p, "/containers/"):
		f.mu.Lock()
		f.removed = append(f.removed, p[strings.LastIndex(p, "/")+1:])
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeEngine) attach(w http.ResponseWriter) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		f.t.Error("test server cannot hijack")
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		f.t.Error(err)
		return
	}
	defer conn.Close()
	_, _ = rw.WriteString("HTTP/1.1 101 UPGRADED\r\nContent-Type: application/vnd.docker.raw-stream\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
	_ = rw.Flush()

	line, err := bufio.NewReader(rw).ReadBytes('\n')
	if err != nil {
		return // the runner went away first (cancellation, timeout)
	}
	f.mu.Lock()
	f.stdin = append([]byte(nil), line...)
	f.mu.Unlock()
	switch f.mode {
	case modeCanned:
		f.mu.Lock()
		reply := f.reply
		f.mu.Unlock()
		_, _ = conn.Write(frame(1, reply+"\n"))
	case modeHang:
		_, _ = io.Copy(io.Discard, conn) // until the runner closes it
	case modeDie:
		// closing is the answer
	case modeHuge:
		_, _ = conn.Write(frame(1, strings.Repeat("a", MaxResultBytes+10)+"\n"))
	case modeRunPython:
		_, _ = conn.Write(frame(1, f.runShippedCommand(line)))
	}
}

// runShippedCommand runs the exact argv the runner asked for, with a local
// interpreter standing in for the image. That makes the bootstrap script part
// of the test instead of an assumption.
func (f *fakeEngine) runShippedCommand(stdin []byte) string {
	_, _, body := f.snapshot()
	var create struct {
		Cmd []string `json:"Cmd"`
	}
	if err := json.Unmarshal(body, &create); err != nil || len(create.Cmd) == 0 {
		f.t.Errorf("no Cmd in the create body: %s", body)
		return ""
	}
	py := localPython(f.t)
	cmd := exec.Command(py, create.Cmd[1:]...)
	cmd.Stdin = bytes.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run() // a crash shows up as a missing/garbled line, which is the point
	return out.String()
}

// frame wraps payload in a Docker attach stream frame.
func frame(stream byte, payload string) []byte {
	b := make([]byte, 8+len(payload))
	b[0] = stream
	binary.BigEndian.PutUint32(b[4:8], uint32(len(payload)))
	copy(b[8:], payload)
	return b
}

func localPython(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"python3", "python"} {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		// The Windows Store "python" stub exists but cannot run anything.
		if err := exec.Command(path, "-I", "-S", "-c", "import json").Run(); err == nil {
			return path
		}
	}
	t.Skip("no usable local python interpreter")
	return ""
}
