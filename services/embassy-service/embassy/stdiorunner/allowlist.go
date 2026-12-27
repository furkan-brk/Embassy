// Which commands and environment variables a sandboxed MCP server may use.

package stdiorunner

// allowlist.go is the security boundary's front door. Everything that reaches
// sandbox.Docker.Create has passed through ValidateSpec, and ValidateSpec is the
// AUTHORITATIVE check — the frontend validates too, but only for the error
// message. Any new caller must go through here.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// sandboxHome is the writable HOME inside a sandbox (a tmpfs; the root
// filesystem is read-only). npx and uvx both need somewhere to unpack.
const sandboxHome = sandbox.Home

// runtimeImage maps an allowlisted command to the minimal image that can run
// it. The map's keys ARE the command allowlist — there is deliberately one
// source of truth, so a command with no image can never be executed.
//
// Only commands that run a PUBLISHED PACKAGE are here. node, python and python3
// were removed (2026-10-12): they execute arbitrary code (-e, -c, a script
// path) and cannot be tied to a reviewed catalog entry. embassy applies the
// same restriction first (stdio_catalog.go); this map is the independent second
// check.
//
// Images are pinned to the manifest-list digest, so a moved tag cannot swap the
// runtime under us. Node 24 is required for NODE_USE_ENV_PROXY (the sandbox's
// only way out is the egress proxy). Refresh deliberately: re-resolve with
// `docker buildx imagetools inspect <tag>` and update the digest in a reviewed
// change.
var runtimeImage = map[string]string{
	"npx": "node:24-alpine@sha256:ebfe2f90462722a7a4de65e91990e97fe0d401c70e0e762c5b53302f905ec1c1",
	// uv ships uvx; the official image is Python + uv preinstalled.
	"uvx": "ghcr.io/astral-sh/uv:python3.12-alpine@sha256:7fb7cdfb345b596cf096f713fafb78fd814bb594a0d4136d32f6fdcc73ad5a00",
	// Deno's official alpine variant is the smallest image with `deno` on PATH.
	"deno": "denoland/deno:alpine@sha256:8ce780168429c4bf5962652e6cbea3fd45254ae902069e90585fb33f74c56968",
}

// AllowedCommands returns the allowlist, sorted, for error messages and for
// the API's capability response.
func AllowedCommands() []string {
	out := make([]string, 0, len(runtimeImage))
	for k := range runtimeImage {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// forbiddenRunes are shell metacharacters and path separators. None of them
// can actually be interpreted — the argv array is exec'd directly, with no
// shell in the chain — but rejecting them keeps the stored Command a bare
// program name, so "/usr/bin/npx" or "npx; rm -rf /" never becomes a row in
// the database that a future code path might treat differently.
const forbiddenRunes = "/\\;&|<>$`\n\r\t\"'*?(){}[]!#~ "

// ErrCommandNotAllowed is returned for any command outside the allowlist. The
// API maps it to 400.
type ErrCommandNotAllowed struct{ Command string }

func (e *ErrCommandNotAllowed) Error() string {
	return fmt.Sprintf("command %q is not allowed (allowed: %s)",
		e.Command, strings.Join(AllowedCommands(), ", "))
}

// maxArgs / maxEnv / maxValueLen bound the payload so a single toolset cannot
// build a multi-megabyte container spec.
const (
	maxArgs     = 64
	maxEnv      = 64
	maxValueLen = 4096
)

// reservedEnvExact / reservedEnvPrefix are environment variables a caller may
// never set. They change what code the runtime loads (NODE_OPTIONS=--require,
// LD_PRELOAD, PYTHONSTARTUP…), where packages come from (npm_config_registry,
// UV_INDEX_URL…), or where traffic goes (HTTP_PROXY…) — each is a way to turn
// "run an approved package" into "run my code". Matching is case-insensitive.
var reservedEnvExact = map[string]bool{
	"HOME": true, "PATH": true, "USER": true, "SHELL": true, "TMPDIR": true,
	"NODE_OPTIONS": true, "NODE_PATH": true, "NODE_EXTRA_CA_CERTS": true,
	"NODE_USE_ENV_PROXY": true, "NODE_NO_WARNINGS": true,
	"HTTP_PROXY": true, "HTTPS_PROXY": true, "NO_PROXY": true, "ALL_PROXY": true,
	"SSL_CERT_FILE": true, "SSL_CERT_DIR": true, "REQUESTS_CA_BUNDLE": true,
	"CURL_CA_BUNDLE": true, "GIT_SSH_COMMAND": true,
}

var reservedEnvPrefix = []string{
	"LD_", "DYLD_", "PYTHON", "PIP_", "UV_", "NPM_", "NPX_", "DENO_", "XDG_",
}

func isReservedEnvKey(k string) bool {
	u := strings.ToUpper(k)
	if reservedEnvExact[u] {
		return true
	}
	for _, p := range reservedEnvPrefix {
		if strings.HasPrefix(u, p) {
			return true
		}
	}
	return false // npm_config_* is covered by NPM_ after upper-casing
}

// ValidateSpec checks command/args/env and returns the image to run.
//
// Rules, in order:
//   - command must be a bare, case-sensitive member of the allowlist;
//   - no path separator or shell metacharacter anywhere in the command;
//   - args/env counts and lengths are bounded;
//   - env keys must look like environment variable names (no "=", no NUL),
//     because they are serialised as "K=V" into the container's Env array.
//
// Args are NOT sanitised beyond length: they are passed as distinct elements
// of the argv array, never concatenated into a command line, so their content
// cannot escape the process boundary. Env VALUES are likewise free-form —
// they are routinely API keys.
func ValidateSpec(command string, args []string, env map[string]string) (image string, err error) {
	if strings.TrimSpace(command) != command || command == "" {
		return "", &ErrCommandNotAllowed{Command: command}
	}
	if strings.ContainsAny(command, forbiddenRunes) || strings.ContainsRune(command, 0) {
		return "", &ErrCommandNotAllowed{Command: command}
	}
	img, ok := runtimeImage[command] // case-sensitive by construction
	if !ok {
		return "", &ErrCommandNotAllowed{Command: command}
	}
	if len(args) > maxArgs {
		return "", invalidSpec("too many args (%d > %d)", len(args), maxArgs)
	}
	for _, a := range args {
		if len(a) > maxValueLen {
			return "", invalidSpec("arg too long (%d > %d bytes)", len(a), maxValueLen)
		}
		if strings.ContainsRune(a, 0) {
			return "", invalidSpec("arg contains a NUL byte")
		}
	}
	if len(env) > maxEnv {
		return "", invalidSpec("too many env entries (%d > %d)", len(env), maxEnv)
	}
	for k, v := range env {
		if k == "" || strings.ContainsAny(k, "=\x00\n\r") {
			return "", invalidSpec("invalid env key %q", k)
		}
		if isReservedEnvKey(k) {
			return "", invalidSpec("env key %q is reserved by the sandbox and cannot be set", k)
		}
		if len(k)+len(v) > maxValueLen {
			return "", invalidSpec("env entry %q too long", k)
		}
		if strings.ContainsRune(v, 0) {
			return "", invalidSpec("env value for %q contains a NUL byte", k)
		}
	}
	return img, nil
}

// buildEnv renders the container Env array. The caller's entries come FIRST and
// the sandbox's own settings LAST: for a duplicate key the container runtime
// keeps the last value, so the platform's HOME/cache/proxy pointers always win
// (reserved keys are already rejected by ValidateSpec; this ordering is the
// belt to that suspender).
//
// egressProxy, when set, is the only way out of the sandbox network: npm/uv/
// deno and any HTTP client that honours the proxy variables are pointed at it.
func buildEnv(env map[string]string, egressProxy string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic, so tests and logs are stable
	out := make([]string, 0, len(keys)+16)
	for _, k := range keys {
		out = append(out, k+"="+env[k])
	}
	out = append(out,
		"HOME="+sandboxHome,
		"npm_config_cache="+sandboxHome+"/.npm",
		"npm_config_update_notifier=false",
		// Package install scripts (postinstall) never run: a published package
		// can still do its work at runtime, but not at install time before the
		// MCP handshake.
		"npm_config_ignore_scripts=true",
		"XDG_CACHE_HOME="+sandboxHome+"/.cache",
		"XDG_DATA_HOME="+sandboxHome+"/.local/share",
		"UV_CACHE_DIR="+sandboxHome+"/.uv",
		"DENO_DIR="+sandboxHome+"/.deno",
		"PYTHONUNBUFFERED=1",
		"NODE_NO_WARNINGS=1",
	)
	if egressProxy != "" {
		out = append(out,
			"HTTP_PROXY="+egressProxy, "HTTPS_PROXY="+egressProxy, "ALL_PROXY="+egressProxy,
			"http_proxy="+egressProxy, "https_proxy="+egressProxy,
			"NO_PROXY=", "no_proxy=",
			"NODE_USE_ENV_PROXY=1",
		)
	}
	return out
}

// ErrInvalidSpec is a request the caller got wrong (too many args, a reserved
// env key, a malformed name…). It is a distinct type so the API answers 400 —
// as a plain error it fell through to 502, reporting the caller's mistake as a
// runner-side failure.
type ErrInvalidSpec struct{ Reason string }

func (e *ErrInvalidSpec) Error() string { return e.Reason }

func invalidSpec(format string, a ...any) error {
	return &ErrInvalidSpec{Reason: fmt.Sprintf(format, a...)}
}
