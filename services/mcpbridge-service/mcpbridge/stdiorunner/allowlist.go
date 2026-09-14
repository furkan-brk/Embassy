package stdiorunner

// allowlist.go is the security boundary's front door. Everything that reaches
// CreateContainer has passed through ValidateSpec, and ValidateSpec is the
// AUTHORITATIVE check — the frontend validates too, but only for the error
// message. Any new caller must go through here.

import (
	"fmt"
	"sort"
	"strings"
)

// sandboxHome is the writable HOME inside a sandbox (a tmpfs; the root
// filesystem is read-only). npx and uvx both need somewhere to unpack.
const sandboxHome = "/home/sandbox"

// runtimeImage maps an allowlisted command to the minimal image that can run
// it. The map's keys ARE the command allowlist — there is deliberately one
// source of truth, so a command with no image can never be executed.
//
// TODO(mcpbridge): richer per-image selection (pinned digests, a private
// mirror, per-toolset image overrides for admins). The security properties do
// not depend on it: whatever image is chosen still runs with no mounts, a
// read-only rootfs, dropped capabilities and the restricted network.
var runtimeImage = map[string]string{
	"npx":  "node:20-alpine",
	"node": "node:20-alpine",
	// uv ships uvx; the official image is Python + uv preinstalled, which is
	// what a "uvx <mcp-server>" entry needs. python3/python get the same image
	// so a toolset can mix the two without a second pull.
	"python3": "ghcr.io/astral-sh/uv:python3.12-alpine",
	"python":  "ghcr.io/astral-sh/uv:python3.12-alpine",
	"uvx":     "ghcr.io/astral-sh/uv:python3.12-alpine",
	// Deno's official alpine variant is the smallest image that provides the
	// `deno` binary on PATH.
	"deno": "denoland/deno:alpine",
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
		return "", fmt.Errorf("too many args (%d > %d)", len(args), maxArgs)
	}
	for _, a := range args {
		if len(a) > maxValueLen {
			return "", fmt.Errorf("arg too long (%d > %d bytes)", len(a), maxValueLen)
		}
		if strings.ContainsRune(a, 0) {
			return "", fmt.Errorf("arg contains a NUL byte")
		}
	}
	if len(env) > maxEnv {
		return "", fmt.Errorf("too many env entries (%d > %d)", len(env), maxEnv)
	}
	for k, v := range env {
		if k == "" || strings.ContainsAny(k, "=\x00\n\r") {
			return "", fmt.Errorf("invalid env key %q", k)
		}
		if len(k)+len(v) > maxValueLen {
			return "", fmt.Errorf("env entry %q too long", k)
		}
		if strings.ContainsRune(v, 0) {
			return "", fmt.Errorf("env value for %q contains a NUL byte", k)
		}
	}
	return img, nil
}

// buildEnv renders the container Env array: the sandbox's own HOME/cache
// pointers first (they must land on the tmpfs, since the rootfs is read-only),
// then the caller's entries — which may deliberately override them.
func buildEnv(env map[string]string) []string {
	base := []string{
		"HOME=" + sandboxHome,
		"npm_config_cache=" + sandboxHome + "/.npm",
		"npm_config_update_notifier=false",
		"XDG_CACHE_HOME=" + sandboxHome + "/.cache",
		"XDG_DATA_HOME=" + sandboxHome + "/.local/share",
		"UV_CACHE_DIR=" + sandboxHome + "/.uv",
		"DENO_DIR=" + sandboxHome + "/.deno",
		"PYTHONUNBUFFERED=1",
		"NODE_NO_WARNINGS=1",
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic, so tests and logs are stable
	for _, k := range keys {
		base = append(base, k+"="+env[k])
	}
	return base
}
