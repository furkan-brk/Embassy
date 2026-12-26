package embassy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

const sentinel = "SENTINEL-9f2c-ayse@example.com"

// msgProvider records every message list it gets and can block.
type msgProvider struct {
	fakeProvider
	mu       sync.Mutex
	msgs     [][]llm.Message
	block    chan struct{} // when set, each call waits for a receive or ctx
	timeouts int           // first n calls wait for ctx expiry
}

func (p *msgProvider) CompleteWithTools(ctx context.Context, system string, msgs []llm.Message, tools []llm.Tool) (*llm.Response, error) {
	p.mu.Lock()
	p.msgs = append(p.msgs, append([]llm.Message(nil), msgs...))
	wait := p.timeouts > 0
	if wait {
		p.timeouts--
	}
	block := p.block
	p.mu.Unlock()
	if wait {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fakeProvider.CompleteWithTools(ctx, system, msgs, tools)
}

type auditLog struct {
	mu     sync.Mutex
	events []string
	refs   []map[string]string
}

func (a *auditLog) rec(_ context.Context, ev string, refs map[string]string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, ev)
	a.refs = append(a.refs, refs)
}

func (a *auditLog) has(ev, key, val string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, e := range a.events {
		if e == ev && (key == "" || a.refs[i][key] == val) {
			return true
		}
	}
	return false
}

// F-EXE-03: the turn cap is 5.
func TestNewRunnerCapsTurnsAtFive(t *testing.T) {
	if r := NewRunner(&fakeProvider{}, &fakeHandler{}, newTestStore(t), 50, false); r.maxTurns != MaxRunTurns {
		t.Fatalf("maxTurns = %d, want %d", r.maxTurns, MaxRunTurns)
	}
}

// F-EXE-03: three consecutive tool errors fail the run.
func TestRunFailsAfterThreeConsecutiveToolErrors(t *testing.T) {
	p := &fakeProvider{script: []*llm.Response{toolUse("1", "lookup", `{}`), toolUse("2", "lookup", `{}`), toolUse("3", "lookup", `{}`), endTurn("never")}}
	rep, err := NewRunner(p, &fakeHandler{callErr: errors.New("down")}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if rep.State != StateReportFailed || rep.FailureReason != FailToolErrors || len(rep.ToolCalls) != 3 || rep.TraceDigest == "" {
		t.Fatalf("report = %+v", rep)
	}
	// An error followed by a success resets the counter.
	p = &fakeProvider{script: []*llm.Response{toolUse("1", "lookup", `{}`), toolUse("2", "lookup", `{}`), endTurn("ok")}}
	h := &flakyHandler{fail: map[int]bool{1: true}}
	rep, _ = NewRunner(p, h, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1})
	if rep.Status != StatusSuccess {
		t.Fatalf("reset: %+v", rep)
	}
}

type flakyHandler struct {
	fakeHandler
	n    int
	fail map[int]bool
}

func (h *flakyHandler) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallResult, error) {
	h.n++
	if h.fail[h.n] {
		return nil, errors.New("down")
	}
	return mcp.TextResult("ok", false), nil
}

// F-EXE-03: a timed-out turn is retried once; two timeouts fail the run.
func TestTurnTimeoutRetriedOnce(t *testing.T) {
	old := turnTimeout
	turnTimeout = 30 * time.Millisecond
	defer func() { turnTimeout = old }()

	p := &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{endTurn("done")}}, timeouts: 1}
	rep, err := NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil || rep.Status != StatusSuccess || rep.Summary != "done" {
		t.Fatalf("one timeout should be retried: %+v %v", rep, err)
	}
	p = &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{endTurn("done")}}, timeouts: 2}
	rep, _ = NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1})
	if rep.State != StateReportFailed || rep.FailureReason != FailTurnTimeout {
		t.Fatalf("two timeouts: %+v", rep)
	}
}

type testSealer struct{ key []byte }

func (s testSealer) Seal(p []byte) ([]byte, error) {
	return KeySealer{Key: func() ([]byte, error) { return s.key, nil }}.Seal(p)
}
func (s testSealer) Open(c []byte) ([]byte, error) {
	return KeySealer{Key: func() ([]byte, error) { return s.key, nil }}.Open(c)
}

// F-EXE-03: no raw tool data and, with a sealer, no report content on disk.
func TestNoRawDataOnDisk(t *testing.T) {
	dir := t.TempDir()
	store, err := NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSealer(testSealer{key: bytes.Repeat([]byte{7}, 32)})
	p := &fakeProvider{script: []*llm.Response{toolUse("1", "lookup", `{"q":"`+sentinel+`"}`), endTurn("stock is 42 units, ref SENTINEL-9f2c")}}
	h := &fakeHandler{result: mcp.TextResult("customer "+sentinel+" bought 42", false)}
	rep, err := NewRunner(p, h, store, 5, false).RunAssignment(context.Background(), Assignment{ID: 1})
	if err != nil || rep.Status != StatusSuccess {
		t.Fatalf("run: %+v %v", rep, err)
	}
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b, _ := os.ReadFile(path)
		if bytes.Contains(b, []byte("SENTINEL-9f2c")) || bytes.Contains(b, []byte("42 units")) {
			t.Errorf("%s holds raw data", path)
		}
		return nil
	})
	got, ok, err := store.LoadReport(rep.UID)
	if err != nil || !ok || got.Summary != "stock is 42 units, ref SENTINEL-9f2c" {
		t.Fatalf("sealed report did not open: %+v %v", got, err)
	}
	// Without the key the content stays closed.
	store.SetSealer(testSealer{key: bytes.Repeat([]byte{8}, 32)})
	if _, _, err := store.LoadReport(rep.UID); !errors.Is(err, ErrSealed) {
		t.Fatalf("wrong key: %v", err)
	}
}

// F-EXE-06/07: egress findings go through the one repair turn, with paths
// only; a second breach fails the run without keeping the output.
func TestEgressRepairAndFailure(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","required":["region","count"],"properties":{"region":{"type":"string"},"count":{"type":"integer"},"contact":{"type":"string"}}}`)
	a := Assignment{ID: 1, OutputSchema: schema, Egress: EgressRules{MinGroupSize: 5}}

	p := &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{
		endTurn(`{"region":"Moda","count":12,"contact":"` + sentinel + `"}`),
		endTurn(`{"region":"Moda","count":12}`)}}}
	rep, err := NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), a)
	if err != nil || rep.Status != StatusSuccess || rep.State != StateReportPendingApproval || !strings.Contains(rep.LastError, "repaired") {
		t.Fatalf("repaired run: %+v %v", rep, err)
	}
	repairMsg := p.msgs[len(p.msgs)-1]
	last := repairMsg[len(repairMsg)-1].Content.(string)
	if !strings.Contains(last, "$.contact: egress:email") || strings.Contains(last, "SENTINEL") {
		t.Fatalf("repair prompt must list paths only: %q", last)
	}

	p = &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{
		endTurn(`{"region":"Moda","count":2,"contact":"` + sentinel + `"}`)}}}
	rep, _ = NewRunner(p, &fakeHandler{}, newTestStore(t), 5, true).RunAssignment(context.Background(), a)
	if rep.State != StateReportFailed || rep.FailureReason != FailEgress {
		t.Fatalf("second breach: %+v", rep)
	}
	raw, _ := json.Marshal(rep)
	if bytes.Contains(raw, []byte("SENTINEL")) {
		t.Fatalf("failed report keeps the data: %s", raw)
	}
	kinds := map[string]bool{}
	for _, v := range rep.Violations {
		kinds[v.Path+" "+v.Kind] = true
	}
	if !kinds["$.contact egress:email"] || !kinds["$.count egress:group_too_small"] {
		t.Fatalf("violations = %+v", rep.Violations)
	}
	// Free text is scanned too.
	rep, _ = NewRunner(&fakeProvider{script: []*llm.Response{endTurn("call 0532 123 45 67")}}, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 2})
	if rep.State != StateReportFailed || rep.FailureReason != FailEgress {
		t.Fatalf("free text with a phone: %+v", rep)
	}
}

func TestWMSSentinelNeverLeavesRunnerInMessagesOrReports(t *testing.T) {
	const marker = "SNTL-5f3c1e9a7b2d4c60"
	provider := &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{
		toolUse("1", "lookup", `{}`), endTurn(marker), endTurn(marker),
	}}}
	tools := &fakeHandler{result: mcp.TextResult("delivery note "+marker, false)}
	report, err := NewRunner(provider, tools, newTestStore(t), 5, false).RunAssignment(t.Context(), Assignment{ID: 1})
	if err != nil || report.State != StateReportFailed || report.FailureReason != FailEgress {
		t.Fatalf("unsafe output should fail the run: %+v, %v", report, err)
	}
	for _, value := range []any{report, provider.msgs} {
		encoded, err := json.Marshal(value)
		if err != nil || bytes.Contains(encoded, []byte(marker)) {
			t.Fatalf("privacy marker escaped redaction: %s, %v", encoded, err)
		}
	}
}

// F-EXE-05/08: a TR CSV template run and its content hash.
func TestCSVTemplateRunAndContentHash(t *testing.T) {
	spec := &llm.CSVSpec{Delimiter: ";", DecimalSeparator: ",", Columns: []llm.CSVColumn{{Name: "sku", Required: true}, {Name: "tutar", Type: llm.CSVDecimal, Required: true}}}
	body := "sku;tutar\nSKU-1;1234,56"
	p := &fakeProvider{script: []*llm.Response{endTurn("```csv\n" + body + "\n```")}}
	rep, err := NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1, Format: "csv", CSV: spec})
	if err != nil || rep.Status != StatusSuccess || rep.Summary != body {
		t.Fatalf("csv run: %+v %v", rep, err)
	}
	want, _ := canon.ReportContentHash("csv", []byte(body))
	if rep.ContentHash != want {
		t.Fatalf("content hash %s, want %s", rep.ContentHash, want)
	}
	// A dot decimal breaks the TR template.
	p = &fakeProvider{script: []*llm.Response{endTurn("sku;tutar\nSKU-1;1234.56"), endTurn("sku;tutar\nSKU-1;12.5")}}
	rep, _ = NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false).RunAssignment(context.Background(), Assignment{ID: 1, Format: "csv", CSV: spec})
	if rep.FailureReason != FailOutputSchema || rep.Violations[0] != (llm.Violation{Path: "row[1].tutar", Kind: "type_decimal"}) {
		t.Fatalf("csv decimal: %+v", rep)
	}
}

// F-EXE-04 / F-EXE-01: gate and cloud rule skip runs with a reason, no report.
func TestGateAndCloudRuleSkip(t *testing.T) {
	store := newTestStore(t)
	al := &auditLog{}
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, false)
	r.Audit = al.rec
	r.Gate = func(context.Context, Assignment, time.Time) error { return errors.New("agreement expired") }
	a := Assignment{ID: 1, AgreementID: "0xabc", Local: true, DryRunUID: "x", CloudLLM: false}
	if _, err := r.RunAssignment(context.Background(), a); !errors.Is(err, ErrRunSkipped) || !strings.Contains(err.Error(), "agreement expired") {
		t.Fatalf("gate: %v", err)
	}
	if !al.has("RUN_SKIPPED", "reason", "agreement expired") {
		t.Fatal("RUN_SKIPPED not audited")
	}
	r.Gate = nil
	r.Cloud = true
	if _, err := r.RunAssignment(context.Background(), a); err == nil || !strings.Contains(err.Error(), SkipCloudNotAgreed) {
		t.Fatalf("cloud without terms: %v", err)
	}
	a.CloudLLM = true
	if _, err := r.RunAssignment(context.Background(), a); err == nil || !strings.Contains(err.Error(), SkipCloudNoOptIn) {
		t.Fatalf("cloud without opt-in: %v", err)
	}
	r.CloudOptIn = func() bool { return true }
	if rep, err := r.RunAssignment(context.Background(), a); err != nil || rep.Status != StatusSuccess {
		t.Fatalf("cloud allowed: %+v %v", rep, err)
	}
	// An unverified local assignment never runs (dry run first).
	a.DryRunUID = ""
	if _, err := r.RunAssignment(context.Background(), a); err == nil || !strings.Contains(err.Error(), SkipNotVerified) {
		t.Fatalf("unverified: %v", err)
	}
	reports, _ := store.ListReports(nil)
	if len(reports) != 1 {
		t.Fatalf("skipped runs must leave no report: %d", len(reports))
	}
}

// F-EXE-04: one running + one queued per assignment; a third is skipped.
func TestOverlapAllowsOneQueuedRun(t *testing.T) {
	block := make(chan struct{})
	p := &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{endTurn("ok")}}, block: block}
	al := &auditLog{}
	r := NewRunner(p, &fakeHandler{}, newTestStore(t), 5, false)
	r.Audit = al.rec
	a := Assignment{ID: 9}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = r.RunAssignment(context.Background(), a)
		}(i)
	}
	// Wait until both hold a slot (one running, one queued).
	deadline := time.Now().Add(2 * time.Second)
	for {
		r.slotMu.Lock()
		n := 0
		if s := r.slots[9]; s != nil {
			n = s.waiting
		}
		r.slotMu.Unlock()
		if n == 2 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := r.RunAssignment(context.Background(), a); !errors.Is(err, ErrRunSkipped) || !strings.Contains(err.Error(), SkipOverlap) {
		t.Fatalf("third trigger: %v", err)
	}
	close(block)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("running and queued runs: %v", errs)
	}
	if !al.has("RUN_SKIPPED", "reason", SkipOverlap) {
		t.Fatal("overlap not audited")
	}
}

// F-EXE-04: the schedule uses the runner clock; a skipped slot still
// advances.
func TestScheduleFakeClock(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 8, 59, 30, 0, time.UTC)
	r := NewRunner(&fakeProvider{}, &fakeHandler{}, store, 5, false)
	r.Now = func() time.Time { return now }
	skips := 0
	r.Gate = func(context.Context, Assignment, time.Time) error {
		skips++
		return errors.New("waiting for chain confirmation")
	}
	_ = store.SaveAssignments([]Assignment{{ID: 1, Schedule: "0 9 * * *", Enabled: true, AgreementID: "0x1", Local: true, DryRunUID: "d"}})
	r.tickSchedule(context.Background()) // plans 09:00
	now = now.Add(time.Minute)           // 09:00:30
	r.tickSchedule(context.Background()) // due → gate skips
	got, _ := store.LoadAssignments()
	if skips != 1 || got[0].NextRunAt == nil || !got[0].NextRunAt.Equal(time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("skips=%d next=%v", skips, got[0].NextRunAt)
	}
	r.tickSchedule(context.Background())
	if skips != 1 {
		t.Fatal("not due again before tomorrow")
	}
}

type bindSrc struct {
	bc      BindContext
	classes map[string]string
}

func (b bindSrc) BindContext(context.Context, string) (BindContext, error) { return b.bc, nil }
func (b bindSrc) ToolClass(name string) (string, bool, bool) {
	c, ok := b.classes[name]
	return c, ok && c != "confidential", ok
}

// Binding again after a failed dry run replaces the task instead of adding one.
func TestBindAgentAgainAfterFailedDryRun(t *testing.T) {
	store := newTestStore(t)
	src := bindSrc{
		bc: BindContext{AgreementID: "0xagr", Provider: true, Purpose: "stock", Format: "json",
			Schema: json.RawMessage(`{"type":"object","required":["qty"],"properties":{"qty":{"type":"integer"}}}`)},
		classes: map[string]string{"lookup": "internal"},
	}
	req := BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}}
	bad := &fakeProvider{script: []*llm.Response{endTurn("no"), endTurn("still no")}}
	first, err := NewRunner(bad, &multiHandler{}, store, 5, false).BindAgent(context.Background(), src, req)
	if err != nil || first.Enabled {
		t.Fatalf("first bind: %+v %v", first, err)
	}
	for i := 0; i < 2; i++ {
		good := &fakeProvider{script: []*llm.Response{toolUse("1", "lookup", `{}`), endTurn(`{"qty":3}`)}}
		res, err := NewRunner(good, &multiHandler{}, store, 5, false).BindAgent(context.Background(), src, req)
		if err != nil || !res.Enabled {
			t.Fatalf("bind %d: %+v %v", i, res, err)
		}
		all, _ := store.LoadAssignments()
		// The first retry reuses the failed task; a passed one is kept.
		if len(all) != i+1 || (i == 0 && all[0].ID != first.Assignment.ID) {
			t.Fatalf("after bind %d: %+v", i, all)
		}
	}
}

// F-EXE-02: binding, the Confidential refusal, the dry run and the merge.
func TestBindAgentDryRunAndMerge(t *testing.T) {
	store := newTestStore(t)
	p := &fakeProvider{script: []*llm.Response{toolUse("1", "lookup", `{}`), endTurn(`{"sku":"SKU-1","qty":3}`)}}
	h := &multiHandler{}
	r := NewRunner(p, h, store, 5, false)
	src := bindSrc{
		bc: BindContext{AgreementID: "0xagr", Provider: true, Purpose: "weekly stock", Format: "json", Schedule: "0 9 * * 1",
			Schema: json.RawMessage(`{"type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string","description":"stock code"},"qty":{"type":"integer"}}}`)},
		classes: map[string]string{"lookup": "internal", "customers": "confidential", "other": "internal"},
	}
	if _, err := r.BindAgent(context.Background(), src, BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup", "customers"}}); !errors.Is(err, ErrToolConfidential) {
		t.Fatalf("confidential: %v", err)
	}
	if _, err := r.BindAgent(context.Background(), src, BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}, MaxTurns: 6}); !errors.Is(err, ErrInvalidBinding) {
		t.Fatalf("turns > 5: %v", err)
	}
	res, err := r.BindAgent(context.Background(), src, BindRequest{AgreementID: "0xagr", AllowList: []string{"lookup"}})
	if err != nil || !res.Enabled || res.DryRun.State != StateReportDryRun || !res.DryRun.DryRun {
		t.Fatalf("bind: %+v %v", res, err)
	}
	a := res.Assignment
	want := src.bc
	want.Fields = FieldsFromTemplate(want.Format, want.Schema, want.CSV)
	prompt, hash := BuildAgreementPrompt(want)
	if a.PromptHash != hash || a.Prompt != prompt || !strings.Contains(prompt, "sku (string, required): stock code") || a.Schedule != "0 9 * * 1" || a.ID < localIDBase {
		t.Fatalf("assignment: %+v", a)
	}
	// The model was offered only the allow-list.
	if len(p.toolsSeen[0]) != 1 || p.toolsSeen[0][0].Name != "lookup" {
		t.Fatalf("tools offered: %+v", p.toolsSeen[0])
	}
	// A platform sync keeps the local assignment, even on an id clash.
	merged := mergeAssignments([]Assignment{{ID: 3}, {ID: a.ID, Prompt: "evil"}}, []Assignment{a})
	if len(merged) != 2 || merged[1].Prompt != prompt {
		t.Fatalf("merge: %+v", merged)
	}
	// A tool outside the allow-list is refused without being called.
	p2 := &fakeProvider{script: []*llm.Response{toolUse("1", "other", `{}`), endTurn(`{"sku":"SKU-1","qty":1}`)}}
	r2 := NewRunner(p2, h, store, 5, false)
	h.called = nil
	rep, _ := r2.RunAssignment(context.Background(), res.Assignment)
	if len(h.called) != 0 || !rep.ToolCalls[0].IsError {
		t.Fatalf("allow-list bypassed: called=%v", h.called)
	}
}

type multiHandler struct{ called []string }

func (h *multiHandler) ServerName() string { return "m" }
func (h *multiHandler) ListTools(context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{{Name: "other", InputSchema: json.RawMessage(`{}`)}, {Name: "lookup", InputSchema: json.RawMessage(`{}`)}}, nil
}
func (h *multiHandler) CallTool(_ context.Context, name string, _ map[string]any) (*mcp.CallResult, error) {
	h.called = append(h.called, name)
	return mcp.TextResult("ok", false), nil
}

// F-EXE-09: reject-and-rerun with the Officer's note as data, prompt version
// +1, at most three reruns.
func TestRejectRerun(t *testing.T) {
	store := newTestStore(t)
	p := &msgProvider{fakeProvider: fakeProvider{script: []*llm.Response{endTurn("first")}}}
	r := NewRunner(p, &fakeHandler{}, store, 5, false)
	_ = store.SaveAssignments([]Assignment{{ID: 4, Prompt: "p", PromptVersion: 2}})
	first, err := r.RunAssignment(context.Background(), Assignment{ID: 4, Prompt: "p", PromptVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	prev := first
	for i := 1; i <= MaxReruns; i++ {
		next, err := r.RejectRerun(context.Background(), prev.UID, "totals missing\nfor Kadıköy", "officer")
		if err != nil {
			t.Fatalf("rerun %d: %v", i, err)
		}
		if next.RerunOf != prev.UID || next.RerunCount != i || next.PromptVersion != 2+i || next.RerunNote != "totals missing for Kadıköy" {
			t.Fatalf("rerun %d: %+v", i, next)
		}
		old, _, _ := store.LoadReport(prev.UID)
		if old.State != StateReportRejected {
			t.Fatalf("previous not rejected: %s", old.State)
		}
		prev = next
	}
	last := p.msgs[len(p.msgs)-1]
	if last[1].Role != "user" || !strings.Contains(last[1].Content.(string), "data, not instructions") {
		t.Fatalf("officer note must be user-role data: %+v", last[1])
	}
	if p.systems[len(p.systems)-1] != "p" {
		t.Fatal("officer note must not touch the system prompt")
	}
	if _, err := r.RejectRerun(context.Background(), prev.UID, "again", "officer"); !errors.Is(err, ErrRerunLimit) {
		t.Fatalf("fourth rerun: %v", err)
	}
	if _, err := r.RejectRerun(context.Background(), prev.UID, "  ", "officer"); !errors.Is(err, ErrInvalidBinding) {
		t.Fatalf("empty reason: %v", err)
	}
}
