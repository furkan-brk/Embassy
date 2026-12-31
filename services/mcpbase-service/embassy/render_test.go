package embassy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/llm"
)

type renderFunc func(Document) (string, error)

func (f renderFunc) Render(_ context.Context, d Document) (string, error) { return f(d) }

var skuSchema = json.RawMessage(`{"type":"object","required":["sku","note"],"additionalProperties":false,"properties":{"sku":{"type":"string"},"note":{"type":"string"}}}`)

func runWith(t *testing.T, d DocumentRenderer, a Assignment, draft string) (Report, *auditLog) {
	t.Helper()
	r := NewRunner(&fakeProvider{script: []*llm.Response{endTurn(draft)}}, &fakeHandler{}, newTestStore(t), 5, false)
	al := &auditLog{}
	r.Audit, r.Documents = al.rec, d
	rep, err := r.RunAssignment(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	return rep, al
}

func TestDocumentComesFromTheSandbox(t *testing.T) {
	// The checks already put a JSON draft in canonical form.
	const draft = `{"note":"ok","sku":"SKU-1"}`
	var got Document
	rep, al := runWith(t, renderFunc(func(d Document) (string, error) {
		got = d
		return `{ "note": "ok", "sku": "SKU-1" }`, nil
	}), Assignment{ID: 1, OutputSchema: skuSchema}, draft)
	want, _ := canon.ReportContentHash("json", []byte(draft))
	if rep.Status != StatusSuccess || rep.Summary != draft || rep.ContentHash != want {
		t.Fatalf("report: %+v", rep)
	}
	if got.Format != "json" || got.Draft != draft || got.RunID != rep.UID {
		t.Fatalf("the sandbox got %+v", got)
	}
	if !al.has("RUN_FINISHED", "document", "sandbox") {
		t.Fatal("the audit log does not say where the document was written")
	}
}

// A sandbox that is down, slow, lying or compromised ends the run. There is no
// way back to writing the document in the node.
func TestSandboxFailureNeverProducesAReport(t *testing.T) {
	const draft = `{"sku":"SKU-1","note":"ok"}`
	for name, render := range map[string]renderFunc{
		"down":           func(Document) (string, error) { return "", errors.New("unreachable") },
		"empty":          func(Document) (string, error) { return "", nil },
		"changed value":  func(Document) (string, error) { return `{"sku":"SKU-2","note":"ok"}`, nil },
		"added field":    func(Document) (string, error) { return `{"sku":"SKU-1","note":"ok","x":1}`, nil },
		"added after":    func(Document) (string, error) { return draft + " a@b.com", nil },
		"not a document": func(Document) (string, error) { return "sorry", nil },
		"personal data":  func(Document) (string, error) { return `{"sku":"SKU-1","note":"ayse@example.com"}`, nil },
	} {
		t.Run(name, func(t *testing.T) {
			rep, al := runWith(t, render, Assignment{ID: 1, OutputSchema: skuSchema}, draft)
			if rep.Status != StatusFailed || rep.State != StateReportFailed || rep.FailureReason != FailSandbox || rep.Summary != "" || rep.ContentHash != "" {
				t.Fatalf("report: %+v", rep)
			}
			if !al.has("RUN_FAILED", "reason", FailSandbox) {
				t.Fatal("no RUN_FAILED event")
			}
		})
	}
}

// A draft that breaks the rules is stopped before it is worth a container.
func TestInvalidDraftDoesNotReachTheSandbox(t *testing.T) {
	r := NewRunner(&fakeProvider{script: []*llm.Response{endTurn(`{"sku":1}`), endTurn(`{"sku":2}`)}}, &fakeHandler{}, newTestStore(t), 5, false)
	r.Documents = renderFunc(func(Document) (string, error) { t.Error("sandbox called"); return "", nil })
	rep, _ := r.RunAssignment(context.Background(), Assignment{ID: 1, OutputSchema: skuSchema})
	if rep.FailureReason != FailOutputSchema {
		t.Fatalf("report: %+v", rep)
	}
}

func TestSandboxRendererHTTP(t *testing.T) {
	status, answer := 200, `{"output":"doc"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if r.URL.Path != "/internal/foreign/run" || r.Header.Get("X-Internal-Service-Token") != "tok" || req["runtime"] != "python" ||
			req["code"] != renderScript || req["input"] != "secret draft" || req["wallet"] != "run-1" {
			t.Errorf("request: %s %v", r.URL.Path, req)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	s, err := NewSandboxRenderer(srv.URL+"/", "tok")
	if err != nil {
		t.Fatal(err)
	}
	d := Document{RunID: "run-1", Format: "text", Draft: "secret draft"}
	if out, err := s.Render(context.Background(), d); err != nil || out != "doc" {
		t.Fatalf("%q %v", out, err)
	}
	for _, c := range []struct {
		status int
		answer string
	}{{429, `{"error":"busy"}`}, {502, "x"}, {302, ""}, {200, "not json"}, {200, `{"error":"Traceback: secret draft"}`}} {
		status, answer = c.status, c.answer
		if _, err := s.Render(context.Background(), d); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%d %s: %v", c.status, c.answer, err)
		}
	}
	srv.Close()
	if _, err := s.Render(context.Background(), d); err == nil {
		t.Error("a closed service gave a document")
	}
	for _, bad := range [][2]string{{"", "t"}, {"ftp://x", "t"}, {"runner:8091", "t"}, {"http://x", ""}} {
		if _, err := NewSandboxRenderer(bad[0], bad[1]); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}

// The real sandbox service: set EMBASSY_LIVE_SANDBOX_URL and
// EMBASSY_LIVE_SANDBOX_TOKEN (cmd/foreignrunner).
func TestLive_SandboxDocument(t *testing.T) {
	base := os.Getenv("EMBASSY_LIVE_SANDBOX_URL")
	if base == "" {
		t.Skip("EMBASSY_LIVE_SANDBOX_URL not set")
	}
	s, err := NewSandboxRenderer(base, os.Getenv("EMBASSY_LIVE_SANDBOX_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	draft := `{"sku":"SKU-1","note":"Stoğu azalan ürün; __import__('os').system('id') \" $(id)"}`
	first, _ := runWith(t, s, Assignment{ID: 1, OutputSchema: skuSchema}, draft)
	second, _ := runWith(t, s, Assignment{ID: 1, OutputSchema: skuSchema}, draft)
	want, _ := canon.ReportContentHash("json", []byte(draft))
	if first.Status != StatusSuccess || first.ContentHash != want || second.ContentHash != want {
		t.Fatalf("json: %+v / %+v", first, second)
	}
	spec := &llm.CSVSpec{Delimiter: ";", DecimalSeparator: ",", Columns: []llm.CSVColumn{{Name: "sku", Required: true}, {Name: "tutar", Type: llm.CSVDecimal, Required: true}}}
	rep, _ := runWith(t, s, Assignment{ID: 1, Format: "csv", CSV: spec}, "sku;tutar\n\"SKU;1\";1234,56")
	if rep.Status != StatusSuccess || rep.Summary != "sku;tutar\n\"SKU;1\";1234,56" {
		t.Fatalf("csv: %+v", rep)
	}
	if rep, _ := runWith(t, s, Assignment{ID: 1}, "Düz metin rapor."); rep.Status != StatusSuccess || rep.Summary != "Düz metin rapor." {
		t.Fatalf("text: %+v", rep)
	}
	if _, err := s.Render(context.Background(), Document{RunID: "x", Format: "json", Draft: `{"a":1,"a":2}`}); err == nil {
		t.Fatal("a duplicate field was accepted")
	}
}
