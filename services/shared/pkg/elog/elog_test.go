package elog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"strings"
	"testing"
)

const sentinel = "SNTL-5f3c1e9a7b2d4c60"

func newTest(buf *bytes.Buffer) *slog.Logger {
	return New(buf, Options{Subsystem: "test", Level: slog.LevelDebug})
}

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not a JSON line: %q", l)
		}
		out = append(out, m)
	}
	return out
}

type secretThing struct{ Raw string }

func (secretThing) RedactInLogs() {}

type report struct {
	UID    string
	Prompt string
	Args   map[string]any
}

type safeReport struct{ UID, Prompt string }

func (r safeReport) LogValue() slog.Value { return slog.GroupValue(slog.String("uid", r.UID)) }

// F-FND-04 Step 3: a sentinel planted in every way a secret could be logged
// never appears in the output.
func TestSentinelNeverReachesTheLog(t *testing.T) {
	var buf bytes.Buffer
	l := newTest(&buf)
	ctx := WithRequestID(context.Background(), "req-1")

	l.InfoContext(ctx, "run finished",
		"api_key", sentinel,
		"X-Peer-Sig", sentinel,
		"toolArgs", `{"sku":"`+sentinel+`"}`,
		"prompt", sentinel,
		"privateKey", sentinel,
		"jwt_token", sentinel,
		"vault", secretThing{Raw: sentinel},
		"report", report{UID: "r1", Prompt: sentinel, Args: map[string]any{"x": sentinel}},
		"report_ptr", &report{Prompt: sentinel},
		"body", []byte(sentinel),
		"nested", map[string]string{"note": sentinel},
		"safe", safeReport{UID: "r2", Prompt: sentinel},
	)
	l.WithGroup("tool").Info("call", "result", sentinel)
	l.Info("upstream detail: "+sentinel, "detail", sentinel, "details", []string{"safe", sentinel})

	if strings.Contains(buf.String(), sentinel) {
		t.Fatalf("sentinel leaked into the log:\n%s", buf.String())
	}
	got := lines(t, &buf)[0]
	if got["safe"].(map[string]any)["uid"] != "r2" {
		t.Fatalf("LogValue fields must still be logged: %v", got["safe"])
	}
}

func TestLineShape(t *testing.T) {
	var buf bytes.Buffer
	l := newTest(&buf)
	ctx := WithTraceID(WithRequestID(context.Background(), "req-9"), "tr-1")
	l.WarnContext(ctx, "hello", "assignment_id", 7, "tools", []string{"a", "b"}, "err", errors.New("boom"))

	m := lines(t, &buf)[0]
	for k, want := range map[string]any{
		"level": "WARN", "msg": "hello", "subsystem": "test",
		"request_id": "req-9", "trace_id": "tr-1", "assignment_id": float64(7), "err": "boom",
	} {
		if m[k] != want {
			t.Errorf("%s = %v, want %v", k, m[k], want)
		}
	}
	if _, ok := m["ts"]; !ok {
		t.Error("missing ts")
	}
	if _, ok := m["time"]; ok {
		t.Error("time must be renamed to ts")
	}
	if tools, _ := m["tools"].([]any); len(tools) != 2 {
		t.Errorf("scalar slices are allowed, got %v", m["tools"])
	}
}

func TestKeyWords(t *testing.T) {
	for k, want := range map[string]bool{
		"api_key": true, "X-Peer-Sig": true, "toolArgs": true, "privateKey": true,
		"MCP_ADMIN_TOKEN": true, "signature": true, "passphrase_file": true,
		"assignment_id": false, "design": false, "tokens_used": false, "key_version": false,
		"subsystem": false, "report_id": false, "publicKey": true, "public_key": false,
	} {
		if got := isSensitiveKey(k); got != want {
			t.Errorf("isSensitiveKey(%q) = %v, want %v", k, got, want)
		}
	}
}

func TestSetupBridgesStdLog(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	defer slog.SetDefault(prev)
	slog.SetDefault(New(&buf, Options{Subsystem: "bridge"}))
	log.Printf("plain message %d", 1)
	m := lines(t, &buf)[0]
	if m["msg"] != "plain message 1" || m["subsystem"] != "bridge" {
		t.Fatalf("std log line = %v", m)
	}
}

func TestParseLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{"debug": slog.LevelDebug, "WARN": slog.LevelWarn, "error": slog.LevelError, "": slog.LevelInfo, "nope": slog.LevelInfo} {
		if got := ParseLevel(in); got != want {
			t.Errorf("ParseLevel(%q) = %v", in, got)
		}
	}
}
