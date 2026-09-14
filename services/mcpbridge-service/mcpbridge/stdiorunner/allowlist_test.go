package stdiorunner

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateSpec_AllowsExactlyTheAllowlist(t *testing.T) {
	want := []string{"deno", "node", "npx", "python", "python3", "uvx"}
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

func TestBuildEnv_SandboxDefaultsThenCallerOverrides(t *testing.T) {
	env := buildEnv(map[string]string{"API_KEY": "secret", "HOME": "/elsewhere"})
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "API_KEY=secret") {
		t.Fatalf("caller env missing: %v", env)
	}
	// The sandbox default comes first, the caller's override later — Docker
	// takes the last occurrence, so an explicit HOME wins.
	first := strings.Index(joined, "HOME="+sandboxHome)
	override := strings.Index(joined, "HOME=/elsewhere")
	if first < 0 || override < 0 || override < first {
		t.Fatalf("override ordering wrong: %v", env)
	}
}
