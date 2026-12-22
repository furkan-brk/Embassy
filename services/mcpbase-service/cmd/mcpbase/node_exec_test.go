package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/agenttale/shared/pkg/mcp"
)

const execSentinel = "SENTINEL-exec-7c1d"

// scriptProvider replays responses; a stand-in for the local model.
type scriptProvider struct{ script []*llm.Response }

func (p *scriptProvider) Name() string  { return "ollama" }
func (p *scriptProvider) Model() string { return "test" }
func (p *scriptProvider) Complete(context.Context, string, string) (string, error) {
	return "", errors.New("not used")
}
func (p *scriptProvider) CompleteWithTools(context.Context, string, []llm.Message, []llm.Tool) (*llm.Response, error) {
	if len(p.script) == 0 {
		return &llm.Response{StopReason: "end_turn", Content: []llm.ContentBlock{{Type: "text", Text: `{"sku":"SKU-1001","qty":42}`}}}, nil
	}
	r := p.script[0]
	p.script = p.script[1:]
	return r, nil
}

func toolTurn(name, input string) *llm.Response {
	return &llm.Response{StopReason: "tool_use", Content: []llm.ContentBlock{{Type: "tool_use", ID: "t1", Name: name, Input: json.RawMessage(input)}}}
}

func textTurn(s string) *llm.Response {
	return &llm.Response{StopReason: "end_turn", Content: []llm.ContentBlock{{Type: "text", Text: s}}}
}

type stockTools struct{}

func (stockTools) ServerName() string { return "wms" }
func (stockTools) ListTools(context.Context) ([]mcp.Tool, error) {
	return []mcp.Tool{{Name: "get_stock", InputSchema: json.RawMessage(`{"type":"object"}`)}, {Name: "list_consignees", InputSchema: json.RawMessage(`{"type":"object"}`)}}, nil
}
func (stockTools) CallTool(_ context.Context, name string, _ map[string]any) (*mcp.CallResult, error) {
	return mcp.TextResult(`{"sku":"SKU-1001","qty":42,"note":"`+execSentinel+`"}`, false), nil
}

// F-EXE-03 on a real node: report content is sealed with the vault key, no
// raw tool data reaches the state directory, and a locked vault skips runs
// instead of losing them.
func TestNodeRunner_SealedWithVaultKey(t *testing.T) {
	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("EMBASSY_DEV_KEYS", "true")
	t.Setenv("EMBASSY_KEYRING_PASSPHRASE", devPass)
	dir := t.TempDir()
	n, _ := newNodeAPI()
	if err := n.openKeys(ctx, dir); err != nil {
		t.Fatal(err)
	}
	store, err := embassy.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := &scriptProvider{script: []*llm.Response{toolTurn("get_stock", `{"sku":"`+execSentinel+`"}`), textTurn(`{"sku":"SKU-1001","qty":42}`)}}
	r := embassy.NewRunner(p, stockTools{}, store, 5, false)
	n.wireRunner(store, r, cloudProvider(p, ""))
	broker := gateway.NewSSEEventBroker(gateway.SSEBrokerConfig{Source: n.audit})
	defer broker.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		claims := &gateway.AuthClaims{Role: string(gateway.RoleOfficer)}
		broker.ServeHTTP(w, req.WithContext(gateway.WithAuthClaims(req.Context(), claims)))
	}))
	defer server.Close()
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(server.URL + "/api/v1/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	rep, err := r.RunAssignment(ctx, embassy.Assignment{ID: 1, Prompt: "stock",
		OutputSchema: json.RawMessage(`{"type":"object","required":["sku","qty"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer"}}}`)})
	if err != nil || rep.State != embassy.StateReportPendingApproval {
		t.Fatalf("run: %+v %v", rep, err)
	}
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b, _ := os.ReadFile(path)
		if bytes.Contains(b, []byte(execSentinel)) || bytes.Contains(b, []byte("SKU-1001")) {
			t.Errorf("%s holds raw report or tool data", path)
		}
		return nil
	})
	got, ok, err := store.LoadReport(rep.UID)
	if err != nil || !ok || !strings.Contains(got.Summary, "SKU-1001") {
		t.Fatalf("sealed report did not open with the vault key: %+v %v", got, err)
	}
	audited := false
	for _, e := range n.audit.Events() {
		if e.EventType == "RUN_FINISHED" && e.PayloadRefs["content_hash"] == rep.ContentHash {
			audited = true
		}
	}
	// Compare the real HTTP stream to the fixture consumed by the Flutter client.
	golden, err := os.ReadFile("testdata/runner.sse")
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(resp.Body)
	var frame strings.Builder
	var index int
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, ":") || line == "" {
			continue
		}
		if strings.Contains(line, execSentinel) || strings.Contains(line, "SKU-1001") {
			t.Fatal("raw data in live stream")
		}
		if strings.HasPrefix(line, "id: ") {
			index++
			line = fmt.Sprintf("id: %d", index)
		}
		if strings.HasPrefix(line, "data: ") {
			var ev gateway.SSEPayload
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
				t.Fatal(err)
			}
			if ev.Refs["report_uid"] != rep.UID {
				t.Fatalf("wrong run: %v", ev.Refs)
			}
			ev.Idx, ev.Timestamp, ev.Refs["report_uid"] = int64(index), 0, "run-77"
			for _, key := range []string{"content_hash", "trace_digest"} {
				if ev.Refs[key] != "" {
					ev.Refs[key] = "hash"
				}
			}
			raw, err := json.Marshal(ev)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&frame, "data: %s\n\n", raw)
			if ev.Type == "report.pending" {
				break
			}
			continue
		}
		frame.WriteString(line + "\n")
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(frame.String()) != strings.TrimSpace(strings.ReplaceAll(string(golden), "\r\n", "\n")) {
		t.Fatalf("unexpected SSE stream:\n%s", frame.String())
	}
	if !audited {
		t.Fatal("run not audited")
	}

	// Locked vault: the run is skipped (and audited), not lost.
	n.wizard.Vault().Lock()
	if _, err := r.RunAssignment(ctx, embassy.Assignment{ID: 1}); !errors.Is(err, embassy.ErrRunSkipped) {
		t.Fatalf("locked vault: %v", err)
	}
	if _, _, err := store.LoadReport(rep.UID); !errors.Is(err, embassy.ErrSealed) {
		t.Fatalf("a locked vault must not open reports: %v", err)
	}
}

// F-EXE-01: a cloud provider needs terms + opt-in.
func TestCloudProviderDetection(t *testing.T) {
	if cloudProvider(&scriptProvider{}, "http://127.0.0.1:11434/v1") {
		t.Fatal("local ollama flagged as cloud")
	}
	if !cloudProvider(&scriptProvider{}, "https://api.openai.com/v1") {
		t.Fatal("openai endpoint not flagged as cloud")
	}
	t.Setenv("LLM_CLOUD_ENABLED", "")
	t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "")
	if cloudOptIn() {
		t.Fatal("opt-in without env")
	}
	t.Setenv("EMBASSY_LLM_CLOUD_ENABLED", "true")
	if !cloudOptIn() {
		t.Fatal("opt-in env ignored")
	}
}

// toolsOverride keeps the real agreement/template read and fakes only the
// tool catalogue.
type toolsOverride struct {
	embassy.BindSource
	classes map[string]string
}

func (o toolsOverride) ToolClass(name string) (string, bool, bool) {
	c, ok := o.classes[name]
	return c, ok && c != "confidential", ok
}

// bindAndRun binds on the provider node, runs the dry run and one real run
// under the live agreement gate (used by the Hardhat lifecycle test).
func bindAndRun(t *testing.T, n *nodeAPI, agreementID string, requester *nodeAPI) (*embassy.Runner, embassy.Store, embassy.Report) {
	t.Helper()
	ctx := context.Background()
	store, err := embassy.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := embassy.NewRunner(&scriptProvider{script: []*llm.Response{toolTurn("get_stock", `{}`), textTurn(`{"sku":"SKU-1001","qty":42}`),
		toolTurn("get_stock", `{}`), textTurn(`{"sku":"SKU-1001","qty":41}`)}}, stockTools{}, store, 5, false)
	n.wireRunner(store, r, false)
	src := toolsOverride{BindSource: n.bindSource(), classes: map[string]string{"get_stock": "internal", "list_consignees": "confidential"}}
	if _, err := r.BindAgent(ctx, src, embassy.BindRequest{AgreementID: agreementID, AllowList: []string{"get_stock", "list_consignees"}}); !errors.Is(err, embassy.ErrToolConfidential) {
		t.Fatalf("confidential tool bound: %v", err)
	}
	res, err := r.BindAgent(ctx, src, embassy.BindRequest{AgreementID: agreementID, AllowList: []string{"get_stock"}})
	if err != nil || !res.Enabled || res.DryRun.State != embassy.StateReportDryRun {
		t.Fatalf("bind + dry run: %+v %v", res, err)
	}
	if res.Assignment.Schedule != "0 6 * * *" || res.Assignment.Format != "json" || res.Assignment.PromptHash == "" {
		t.Fatalf("binding did not take the agreement: %+v", res.Assignment)
	}
	rep, err := r.RunAssignment(ctx, res.Assignment)
	if err != nil || rep.State != embassy.StateReportPendingApproval || rep.AgreementID != agreementID || rep.ContentHash == "" {
		t.Fatalf("gated run: %+v %v", rep, err)
	}
	// The requester side cannot bind.
	if requester != nil {
		rs, _ := embassy.NewFileStore(t.TempDir())
		rr := embassy.NewRunner(&scriptProvider{}, stockTools{}, rs, 5, false)
		requester.wireRunner(rs, rr, false)
		if _, err := rr.BindAgent(ctx, toolsOverride{BindSource: requester.bindSource(), classes: src.classes},
			embassy.BindRequest{AgreementID: agreementID, AllowList: []string{"get_stock"}}); !errors.Is(err, embassy.ErrInvalidBinding) {
			t.Fatalf("requester bound: %v", err)
		}
	}
	return r, store, rep
}
