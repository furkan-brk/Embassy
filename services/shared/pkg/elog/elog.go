// Package elog is the Embassy structured logger (F-FND-04, NFR-S2): JSON
// lines with ts, level, msg, request_id, trace_id and subsystem, and a
// redaction layer so keys, signatures, prompts and tool arguments never reach
// a log.
//
// Redaction is layered on top of the types that already mask themselves
// (embassycrypto.PrivateKey, embassyblob.KeySigner, Config.MaskedAPIKey):
//
//   - attributes whose key names a secret (key, secret, token, signature,
//     passphrase, password, prompt, args, arguments, result, authorization,
//     cookie, credential, private) are replaced with "[REDACTED]";
//   - values implementing Redactable are replaced;
//   - structs, maps and slices of them are refused by default ("[REDACTED
//     struct]"): to log one, give it a LogValue method (slog.LogValuer) that
//     returns exactly the fields that are safe.
//
// Free-text messages from the standard log package are passed through as
// msg: they cannot be parsed, so code must not format secrets into them.
package elog

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"reflect"
	"strings"

	"github.com/agenttale/shared/pkg/egress"
)

// Redacted is the replacement for any value elog refuses to print.
const Redacted = "[REDACTED]"

// Redactable marks a type whose values must never be logged.
type Redactable interface{ RedactInLogs() }

// sensitiveWords are matched against the words of an attribute key, split on
// '_', '-', '.', spaces and camelCase: "api_key", "X-Peer-Sig", "toolArgs"
// and "privateKey" match; "assignment_id" (which merely contains "sig") does
// not.
var sensitiveWords = map[string]bool{
	"key": true, "apikey": true, "secret": true, "token": true, "jwt": true,
	"signature": true, "sig": true, "passphrase": true, "password": true,
	"prompt": true, "args": true, "arguments": true, "result": true,
	"authorization": true, "cookie": true, "credential": true,
	"credentials": true, "private": true, "seed": true, "mnemonic": true,
}

// allowedKeys contain a sensitive word but are known to be safe.
var allowedKeys = map[string]bool{
	"key_version": true, "keyversion": true, "pubkey": true, "public_key": true,
}

func isSensitiveKey(k string) bool {
	if allowedKeys[strings.ToLower(k)] {
		return false
	}
	for _, w := range keyWords(k) {
		if sensitiveWords[w] {
			return true
		}
	}
	return false
}

// keyWords splits "X-Peer-Sig" → [x peer sig], "toolArgs" → [tool args].
func keyWords(k string) []string {
	var words []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, strings.ToLower(cur.String()))
			cur.Reset()
		}
	}
	prevLower := false
	for _, r := range k {
		switch {
		case r == '_' || r == '-' || r == '.' || r == ' ' || r == '/':
			flush()
			prevLower = false
		case r >= 'A' && r <= 'Z':
			if prevLower {
				flush()
			}
			cur.WriteRune(r)
			prevLower = false
		default:
			cur.WriteRune(r)
			prevLower = r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		}
	}
	flush()
	return words
}

type ctxKey int

const (
	requestIDKey ctxKey = iota
	traceIDKey
)

// WithRequestID returns ctx carrying the request ID that log lines made with
// it will show.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// WithTraceID returns ctx carrying a trace ID.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceIDKey, id)
}

// RequestID returns the request ID stored in ctx, or "".
func RequestID(ctx context.Context) string { return ctxString(ctx, requestIDKey) }

// TraceID returns the trace ID stored in ctx, or "".
func TraceID(ctx context.Context) string { return ctxString(ctx, traceIDKey) }

func ctxString(ctx context.Context, k ctxKey) string {
	if ctx == nil {
		return ""
	}
	s, _ := ctx.Value(k).(string)
	return s
}

// Options configures New.
type Options struct {
	Subsystem string     // e.g. "mcpbase", "embassyjobs", "gateway"
	Level     slog.Level // minimum level
}

// New returns a JSON logger writing to w with redaction and context IDs.
func New(w io.Writer, opts Options) *slog.Logger {
	jh := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       opts.Level,
		ReplaceAttr: replaceAttr,
	})
	var h slog.Handler = &ctxHandler{inner: jh}
	if opts.Subsystem != "" {
		h = h.WithAttrs([]slog.Attr{slog.String("subsystem", opts.Subsystem)})
	}
	return slog.New(h)
}

// Setup installs a JSON logger on stderr as the process default, so both slog
// and the standard log package (log.Printf) go through it. The level comes
// from LOG_LEVEL, or EMBASSY_LOG_LEVEL for the Embassy binaries
// (debug|info|warn|error, default info).
func Setup(subsystem string) *slog.Logger {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		level = os.Getenv("EMBASSY_LOG_LEVEL")
	}
	l := New(os.Stderr, Options{Subsystem: subsystem, Level: ParseLevel(level)})
	slog.SetDefault(l)
	log.SetFlags(0) // the JSON handler stamps ts itself
	return l
}

// ParseLevel maps debug|info|warn|error (any case) to a slog level; anything
// else is info.
func ParseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// ctxHandler adds request_id / trace_id from the record's context.
type ctxHandler struct{ inner slog.Handler }

func (h *ctxHandler) Enabled(ctx context.Context, l slog.Level) bool { return h.inner.Enabled(ctx, l) }

func (h *ctxHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := RequestID(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	if id := TraceID(ctx); id != "" {
		r.AddAttrs(slog.String("trace_id", id))
	}
	return h.inner.Handle(ctx, r)
}

func (h *ctxHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return &ctxHandler{inner: h.inner.WithAttrs(as)}
}

func (h *ctxHandler) WithGroup(name string) slog.Handler {
	return &ctxHandler{inner: h.inner.WithGroup(name)}
}

func replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch a.Key {
		case slog.TimeKey:
			a.Key = "ts"
			return a
		case slog.LevelKey:
			return a
		case slog.MessageKey:
			return slog.String(a.Key, egress.MaskSentinels(a.Value.String()))
		}
	}
	a.Key = egress.MaskSentinels(a.Key)
	if isSensitiveKey(a.Key) {
		return slog.String(a.Key, Redacted)
	}
	return slog.Attr{Key: a.Key, Value: safeValue(a.Value)}
}

func safeValue(v slog.Value) slog.Value {
	if v.Kind() == slog.KindString {
		return slog.StringValue(egress.MaskSentinels(v.String()))
	}
	if v.Kind() != slog.KindAny {
		return v
	}
	x := v.Any()
	switch t := x.(type) {
	case nil:
		return v
	case Redactable:
		return slog.StringValue(Redacted)
	case error:
		return slog.StringValue(egress.MaskSentinels(t.Error()))
	}
	rv := reflect.ValueOf(x)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return v
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
			return slog.StringValue(Redacted) // raw bytes: keys, ciphertexts, bodies
		}
		if isScalarSlice(rv) {
			if rv.Type().Elem().Kind() == reflect.String {
				values := make([]string, rv.Len())
				for i := range values {
					values[i] = egress.MaskSentinels(rv.Index(i).String())
				}
				return slog.AnyValue(values)
			}
			return v
		}
		return slog.StringValue(Redacted + " struct")
	}
	return v
}

// isScalarSlice lets []string / []int through; anything nested is refused.
func isScalarSlice(rv reflect.Value) bool {
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return false
	}
	switch rv.Type().Elem().Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return true
	}
	return false
}
