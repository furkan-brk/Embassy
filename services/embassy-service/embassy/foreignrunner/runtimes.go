// The runtimes on offer (Python, Langflow) and the image each one uses.

package foreignrunner

// runtimes.go holds what differs between the runtimes this runner can start: the
// image, the fixed command, the limits and the shape of the one stdin line. A
// runtime is only present when it is configured (python always; langflow only
// when Options.LangflowImage names an image), and that is what the manifest
// reports — callers use it to decide which components can exist.

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// RuntimeLangflow runs a Langflow component with the real Langflow executor
// (lfx) in a purpose-built image.
const RuntimeLangflow = "langflow"

// Langflow imports pandas and langchain: ~225 MB resident and a cold start of
// several seconds on a laptop (more under gVisor), so it gets a bigger box and a
// longer clock than a short script.
const (
	langflowDefaultTimeout = 60 * time.Second
	langflowMaxTimeout     = 120 * time.Second
	langflowMemoryBytes    = 1 << 30
	langflowPidsLimit      = 128
	langflowCPUQuota       = 100000 // one CPU
)

// runtimeSpec is one runtime.
type runtimeSpec struct {
	name           string
	image          string
	cmd            []string
	env            []string
	limits         sandbox.Limits
	defaultTimeout time.Duration
	maxTimeout     time.Duration
	// stdin builds the value marshalled as the one stdin line.
	stdin func(*RunRequest) any
}

// timeout is the clock for a call: the caller's wish, clamped to this runtime.
func (s *runtimeSpec) timeout(ms int) time.Duration {
	d := time.Duration(ms) * time.Millisecond
	switch {
	case d <= 0:
		return s.defaultTimeout
	case d > s.maxTimeout:
		return s.maxTimeout
	}
	return d
}

func pythonSpec() *runtimeSpec {
	return &runtimeSpec{
		name:  RuntimePython,
		image: pythonImage,
		// Our own fixed script; the user's code is on stdin, never in argv.
		cmd:            []string{"python", "-I", "-S", "-c", pythonBootstrap},
		env:            []string{"HOME=" + sandbox.Home, "PYTHONDONTWRITEBYTECODE=1", "PYTHONUNBUFFERED=1", "PYTHONHASHSEED=0"},
		limits:         sandbox.Limits{MemoryBytes: sandboxMemoryBytes, PidsLimit: sandboxPidsLimit},
		defaultTimeout: DefaultTimeout,
		maxTimeout:     MaxTimeout,
		stdin: func(r *RunRequest) any {
			return struct {
				Code  string            `json:"code"`
				Input string            `json:"input"`
				Vars  map[string]string `json:"vars"`
			}{r.Code, r.Input, r.Vars}
		},
	}
}

func langflowSpec(image string) *runtimeSpec {
	return &runtimeSpec{
		name:  RuntimeLangflow,
		image: image,
		// No -S: lfx lives in site-packages. -I still ignores PYTHON* variables
		// and the user site, so nothing outside the image is importable.
		cmd: []string{"python", "-I", "-c", langflowBootstrap},
		env: []string{"HOME=" + sandbox.Home, "PYTHONDONTWRITEBYTECODE=1", "PYTHONUNBUFFERED=1",
			// lfx would otherwise try to phone home; the sandbox has no network.
			"DO_NOT_TRACK=true", "LANGFLOW_DO_NOT_TRACK=true"},
		limits:         sandbox.Limits{MemoryBytes: langflowMemoryBytes, PidsLimit: langflowPidsLimit, CPUQuota: langflowCPUQuota},
		defaultTimeout: langflowDefaultTimeout,
		maxTimeout:     langflowMaxTimeout,
		stdin: func(r *RunRequest) any {
			return struct {
				Code    string            `json:"code"`
				Inputs  map[string]string `json:"inputs"`
				Secrets map[string]string `json:"secrets"`
				Output  string            `json:"output"`
			}{r.Code, r.Inputs, r.Secrets, r.Output}
		},
	}
}

var digestRef = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)

// ValidateLangflowImage is the rule main.go applies before it starts: in
// production the image must be named by digest, so a moved tag cannot swap the
// runtime under us (the same rule the python image and stdiorunner's runtimes
// follow). Development may use a locally built tag. Empty means the runtime is
// off, which is always allowed.
func ValidateLangflowImage(image string, production bool) error {
	image = strings.TrimSpace(image)
	if image == "" || !production {
		return nil
	}
	if !digestRef.MatchString(image) {
		return fmt.Errorf("FOREIGN_LANGFLOW_IMAGE %q must be pinned by digest (…@sha256:<64 hex>) in production", image)
	}
	return nil
}
