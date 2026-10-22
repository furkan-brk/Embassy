package stdiorunner

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateSpec_AllowsExactlyTheAllowlist(t *testing.T) {
	want := []string{"deno", "npx", "uvx"}
	got := AllowedCommands()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("AllowedCommands() = %v, want %v", got, want)
	}
	for _, cmd := range want {
		img, err := ValidateSpec(cmd, []string{"-y", "some-pkg"}, map[string]string{"K": "v"})
		if err != nil {
			t.Fatalf("ValidateSpec(%q) = %v, want allowed", cmd, err)
		}
		if img == "" {
			t.Fatalf("ValidateSpec(%q) returned an empty image", cmd)
		}
	}
}

// The whole security boundary rests on this rejection set, so it is spelled
// out rather than fuzzed: a regression here means arbitrary host-side
// execution, not a cosmetic bug.
func TestValidateSpec_RejectsEverythingElse(t *testing.T) {
	cases := []string{
		"",
		" ",
		"npx ",           // untrimmed
		" npx",           //
		"NPX",            // case-sensitive
		"Npx",            //
		"/usr/bin/npx",   // absolute path
		"./npx",          // relative path
		`C:\bin\npx.exe`, // windows path
		"node",           // removed 2026-10-12: arbitrary scripts (-e) cannot map to a catalog package
		"python",
		"python3",
		"bash",
		"sh",
		"/bin/sh",
		"npx; rm -rf /",
		"npx && curl evil.sh",
		"npx|nc",
		"npx$(id)",
		"npx`id`",
		"npx\nnode",
		"npx\x00node",
		"docker",
		"curl",
	}
	for _, cmd := range cases {
		if _, err := ValidateSpec(cmd, nil, nil); err == nil {
			t.Fatalf("ValidateSpec(%q) was allowed; every one of these must be rejected", cmd)
		}
	}
}

// A caller's mistake is a 400, never a 502 ("the sandbox failed"): found on a
// live runner, where a reserved NODE_OPTIONS was refused but reported as 5xx.
func TestValidateSpec_CallerMistakesAre400NotBadGateway(t *testing.T) {
	cases := map[string]error{}
	_, cases["reserved env key"] = ValidateSpec("npx", []string{"-y", "p@1.0.0"}, map[string]string{"NODE_OPTIONS": "--require /x"})
	_, cases["reserved prefix"] = ValidateSpec("npx", []string{"-y", "p@1.0.0"}, map[string]string{"ld_preload": "/x"})
	_, cases["bad env key"] = ValidateSpec("npx", nil, map[string]string{"A=B": "x"})
	_, cases["too many args"] = ValidateSpec("npx", make([]string, maxArgs+1), nil)
	_, cases["NUL in arg"] = ValidateSpec("npx", []string{"a\x00b"}, nil)
	for name, err := range cases {
		var invalid *ErrInvalidSpec
		if !errors.As(err, &invalid) {
			t.Errorf("%s: err = %T (%v), want *ErrInvalidSpec", name, err, err)
			continue
		}
		if got := statusFor(err); got != 400 {
			t.Errorf("%s: statusFor = %d, want 400", name, got)
		}
	}
	// A runner-side failure is still a 502.
	if got := statusFor(errors.New("docker api: boom")); got != 502 {
		t.Errorf("runner failure: statusFor = %d, want 502", got)
	}
}

func TestValidateSpec_DisallowedCommandIsTypedForA400(t *testing.T) {
	_, err := ValidateSpec("bash", nil, nil)
	var notAllowed *ErrCommandNotAllowed
	if !errors.As(err, &notAllowed) {
		t.Fatalf("err = %T (%v), want *ErrCommandNotAllowed so the API maps it to 400", err, err)
	}
	if statusFor(err) != 400 {
		t.Fatalf("statusFor = %d, want 400", statusFor(err))
	}
	if !strings.Contains(err.Error(), "bash") {
		t.Fatalf("error should name the rejected command: %v", err)
	}
}

func TestValidateSpec_BoundsArgsAndEnv(t *testing.T) {
	many := make([]string, maxArgs+1)
	if _, err := ValidateSpec("npx", many, nil); err == nil {
		t.Fatal("too many args was accepted")
	}
	if _, err := ValidateSpec("npx", []string{strings.Repeat("a", maxValueLen+1)}, nil); err == nil {
		t.Fatal("over-long arg was accepted")
	}
	if _, err := ValidateSpec("npx", []string{"a\x00b"}, nil); err == nil {
		t.Fatal("NUL byte in arg was accepted")
	}
	bigEnv := map[string]string{}
	for i := 0; i <= maxEnv; i++ {
		bigEnv[string(rune('A'+i%26))+strings.Repeat("x", i)] = "v"
	}
	if _, err := ValidateSpec("npx", nil, bigEnv); err == nil {
		t.Fatal("too many env entries was accepted")
	}
	for _, bad := range []string{"", "A=B", "A\nB", "A\x00B"} {
		if _, err := ValidateSpec("npx", nil, map[string]string{bad: "v"}); err == nil {
			t.Fatalf("env key %q was accepted", bad)
		}
	}
}

// Args are NOT sanitised for shell syntax on purpose: they are argv elements,
// never a command line. This test pins that intent so nobody "hardens" it into
// rejecting legitimate MCP server arguments.
func TestValidateSpec_ArgsMayContainShellLookingText(t *testing.T) {
	if _, err := ValidateSpec("npx", []string{"-y", "mcp-remote", "https://mcp.clickup.com/mcp?a=1&b=2"}, nil); err != nil {
		t.Fatalf("legitimate args rejected: %v", err)
	}
}

func TestValidateSpec_RejectsReservedEnvKeys(t *testing.T) {
	for _, k := range []string{
		"NODE_OPTIONS", "node_options", "NODE_PATH", "LD_PRELOAD", "LD_LIBRARY_PATH",
		"DYLD_INSERT_LIBRARIES", "PYTHONSTARTUP", "PYTHONPATH", "PIP_INDEX_URL",
		"UV_INDEX_URL", "npm_config_registry", "NPM_CONFIG_SCRIPT_SHELL", "DENO_DIR",
		"HOME", "PATH", "XDG_CONFIG_HOME", "HTTP_PROXY", "https_proxy", "NO_PROXY",
		"NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE",
	} {
		if _, err := ValidateSpec("npx", nil, map[string]string{k: "x"}); err == nil {
			t.Fatalf("reserved env key %q was accepted", k)
		}
	}
	// Ordinary, secret-carrying keys must keep working.
	if _, err := ValidateSpec("npx", nil, map[string]string{"CLICKUP_TOKEN": "t", "GITHUB_PERSONAL_ACCESS_TOKEN": "t"}); err != nil {
		t.Fatalf("legitimate env rejected: %v", err)
	}
}

func TestBuildEnv_SandboxSettingsAreLastAndWin(t *testing.T) {
	// Even if a reserved key slipped past ValidateSpec, the platform's own value
	// is emitted last, and the runtime keeps the last occurrence.
	env := buildEnv(map[string]string{"API_KEY": "secret", "HOME": "/elsewhere"}, "http://stdioegress:3128")
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "API_KEY=secret") {
		t.Fatalf("caller env missing: %v", env)
	}
	caller := strings.Index(joined, "HOME=/elsewhere")
	platform := strings.Index(joined, "HOME="+sandboxHome)
	if caller < 0 || platform < 0 || platform < caller {
		t.Fatalf("sandbox HOME must come after the caller's: %v", env)
	}
	for _, want := range []string{
		"npm_config_ignore_scripts=true", "HTTPS_PROXY=http://stdioegress:3128",
		"NODE_USE_ENV_PROXY=1", "NO_PROXY=",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %v", want, env)
		}
	}
	if noProxy := buildEnv(nil, ""); strings.Contains(strings.Join(noProxy, "\n"), "PROXY") {
		t.Fatalf("proxy variables set without an egress proxy: %v", noProxy)
	}
}

func TestRuntimeImages_ArePinnedByDigest(t *testing.T) {
	for cmd, img := range runtimeImage {
		if !strings.Contains(img, "@sha256:") {
			t.Fatalf("image for %q is not digest-pinned: %s", cmd, img)
		}
	}
}
