// What a Dungeon Master turn does, event by event: sent to the panel while it
// happens and stored with the answer.

package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

const (
	gmEventAgent    = "agent"    // a role was called; Name is its type, Text its task
	gmEventThinking = "thinking" // Text is the model's own thinking
	gmEventTool     = "tool"     // a read; Name is the action
	gmEventApproval = "approval" // a change waits for the user; Name is the action

	gmThinkingMax  = 2000 // runes per model call
	gmEventDataMax = 3000 // bytes
	gmEventGap     = 300 * time.Millisecond
	gmHeartbeat    = 15 * time.Second
)

// gmEvent is always sent whole: the panel replaces the one with the same id.
type gmEvent struct {
	ID   int            `json:"id"`
	Kind string         `json:"kind"`
	Name string         `json:"name,omitempty"`
	Text string         `json:"text,omitempty"`
	Args map[string]any `json:"args,omitempty"`
	// Data is what a read returned, already cleaned by chatProjection. A large
	// answer is cut and kept as Text.
	Data json.RawMessage `json:"data,omitempty"`
	// Error is the HTTP status of a read that failed.
	Error   int   `json:"error,omitempty"`
	Hidden  bool  `json:"hidden,omitempty"` // the text looked like a credential
	Running bool  `json:"running,omitempty"`
	Ms      int64 `json:"ms,omitempty"`
}

// gmActivity collects the events of one turn. Only the turn's goroutine uses it.
type gmActivity struct {
	stream *gmStream // nil when the caller wants one JSON answer
	events []gmEvent
	starts []time.Time
}

// gmActivityFor reports to w when it is a stream.
func gmActivityFor(w http.ResponseWriter) *gmActivity {
	stream, _ := w.(*gmStream)
	return &gmActivity{stream: stream}
}

func (a *gmActivity) begin(e gmEvent) int {
	e.ID, e.Running = len(a.events)+1, true
	a.events, a.starts = append(a.events, e), append(a.starts, time.Now())
	a.send(e.ID)
	return e.ID
}

func (a *gmActivity) send(id int) {
	if a.stream != nil {
		a.stream.frame("activity", a.events[id-1])
	}
}

func (a *gmActivity) end(id int) {
	e := &a.events[id-1]
	if e.Running {
		e.Running, e.Ms = false, max(1, time.Since(a.starts[id-1]).Milliseconds())
		a.send(id)
	}
}

// endAll closes what is still open and returns the events.
func (a *gmActivity) endAll() []gmEvent {
	for _, e := range a.events {
		a.end(e.ID)
	}
	return a.events
}

// json returns the finished events for a message, "" when there are none.
func (a *gmActivity) json() string { return gmEventsJSON(a.endAll()) }

func gmEventsJSON(events []gmEvent) string {
	if len(events) == 0 {
		return ""
	}
	raw, _ := json.Marshal(events)
	return string(raw)
}

func (a *gmActivity) read(c chatAction, run func() (any, int)) (any, int) {
	id := a.begin(gmEvent{Kind: gmEventTool, Name: c.Name, Args: c.Args})
	data, status := run()
	e := &a.events[id-1]
	if raw, err := json.Marshal(data); status != http.StatusOK || err != nil {
		e.Error = status
	} else if len(raw) <= gmEventDataMax {
		e.Data = raw
	} else {
		e.Text = gmCut(string(raw), gmEventDataMax/2)
	}
	a.end(id)
	return data, status
}

// think returns ctx for one model call that reports the model's thinking, if
// it has any, and a func to call when that call returned.
func (a *gmActivity) think(ctx context.Context, effort string) (context.Context, func()) {
	id, text := 0, ""
	var last time.Time
	finish := func() {
		if id == 0 {
			return
		}
		e := &a.events[id-1]
		if !e.Hidden {
			e.Text = gmCut(strings.TrimSpace(text), gmThinkingMax)
			if e.Hidden = sensitiveChat.MatchString(text); e.Hidden {
				e.Text = ""
			}
		}
		a.end(id)
		id, text = 0, ""
	}
	return llm.WithThinking(ctx, effort, func(delta string) {
		if delta == "" {
			finish()
			return
		}
		if id == 0 {
			id = a.begin(gmEvent{Kind: gmEventThinking})
		}
		e := &a.events[id-1]
		if e.Hidden || len(text) > 4*gmThinkingMax {
			return
		}
		text += delta
		if !strings.ContainsAny(delta, ".!?\n") || time.Since(last) < gmEventGap {
			return
		}
		// Whole sentences only, so a credential is seen before it is sent.
		shown := text[:strings.LastIndexAny(text, ".!?\n")+1]
		if e.Hidden = sensitiveChat.MatchString(text); e.Hidden {
			shown = ""
		}
		e.Text, last = gmCut(strings.TrimSpace(shown), gmThinkingMax), time.Now()
		a.send(id)
	}), finish
}

// gmWorkEffort lets a node think in Work while its other calls do not.
func gmWorkEffort() string {
	return llm.ReasoningEffort(os.Getenv("EMBASSY_LLM_WORK_REASONING_EFFORT"))
}

// gmStream is the response of a turn whose caller accepts server-sent events.
// The handlers write their JSON answer to it as usual. Nothing is sent before
// open, so a refused request keeps its HTTP status; after it, the answer goes
// out as one last "result" event with the status inside.
type gmStream struct {
	chatBuffer
	w      http.ResponseWriter
	mu     sync.Mutex // the heartbeat writes too
	opened bool
	done   chan struct{}
}

func newGMStream(w http.ResponseWriter) *gmStream {
	return &gmStream{chatBuffer: chatBuffer{header: w.Header(), status: http.StatusOK}, w: w, done: make(chan struct{})}
}

// open starts the stream. Comments every few seconds keep proxies, which drop
// a silent connection after about 100 seconds, from ending a slow turn.
func (s *gmStream) open() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opened {
		return
	}
	s.opened = true
	h := s.w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-store, no-transform")
	h.Set("X-Accel-Buffering", "no")
	s.w.WriteHeader(http.StatusOK)
	s.raw(": open\n\n")
	go func() {
		tick := time.NewTicker(gmHeartbeat)
		defer tick.Stop()
		for {
			select {
			case <-s.done:
				return
			case <-tick.C:
				s.mu.Lock()
				select {
				case <-s.done: // the handler returned; w is no longer ours
				default:
					s.raw(": wait\n\n")
				}
				s.mu.Unlock()
			}
		}
	}()
}

// raw needs s.mu. A write to a gone client fails; its context ends the turn.
func (s *gmStream) raw(text string) {
	if _, err := fmt.Fprint(s.w, text); err == nil {
		_ = http.NewResponseController(s.w).Flush()
	}
}

func (s *gmStream) frame(event string, v any) {
	s.open()
	raw, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.raw("event: " + event + "\ndata: " + string(raw) + "\n\n")
}

// result sends the answer the handlers wrote.
func (s *gmStream) result() {
	if !s.opened {
		s.w.WriteHeader(s.status)
		_, _ = s.w.Write(s.Bytes())
		return
	}
	s.frame("result", map[string]any{"status": s.status, "body": json.RawMessage(s.Bytes())})
}

func (s *gmStream) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	close(s.done)
}
