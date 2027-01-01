package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/llm"
)

// gmAs is gmCall with a chosen role.
func gmAs(t *testing.T, dr *DashboardRouter, role Role, body string) (int, map[string]any) {
	t.Helper()
	rec := askAt(dr, role, dungeonMasterPrefix+"turns", body)
	out := map[string]any{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return rec.Code, out
}

func TestDungeonMasterWork(t *testing.T) {
	var systems, prompts, replies []string
	audit := NewMemoryAuditRecorder()
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Audit: audit, Assistant: chatStub(func(s, p string) string {
		systems, prompts = append(systems, s), append(prompts, p)
		if len(replies) == 0 {
			t.Fatalf("unexpected model call: %s", p)
		}
		r := replies[0]
		replies = replies[1:]
		return r
	})})
	role := RoleOperator
	turn := func(body string, want int) map[string]any {
		t.Helper()
		code, out := gmAs(t, dr, role, body)
		if code != want {
			t.Fatalf("%s = %d %v", body, code, out)
		}
		return out
	}
	replies = []string{`{"reply":"Two steps.","name":"Crew","team":[{"type":"oracle","role":"Analyst"},{"type":"scholar","role":"Writer"}],
		"plan":[{"title":"Check pending jobs","owner":"oracle"},{"title":"Prepare the report template","owner":"scholar"}]}`}
	s := turn(`{"message":"Weekly stock report"}`, 200)
	id := jsonText(t, s["id"])
	ses := `{"session_id":` + id + `,"mode":"work"`
	step := func(s map[string]any, n int) map[string]any {
		return s["suggestion"].(map[string]any)["plan"].([]any)[n].(map[string]any)
	}

	// Steps run in order, and the first one carries the message that starts it.
	turn(ses+`,"step":2,"message":"Start"}`, 409)
	turn(ses+`,"step":1}`, 400)

	// The member reads first, then answers under its own role.
	systems, prompts = nil, nil
	replies = []string{`{"reply":"","actions":[{"name":"pendingJobs","args":{}}]}`, `{"reply":"No job is waiting.","actions":[]}`}
	s = turn(ses+`,"step":1,"message":"Start"}`, 200)
	first := step(s, 0)
	if first["status"] != "done" || first["result"] != "No job is waiting." || jsonText(t, first["tools"]) != `["pendingJobs"]` {
		t.Fatal(first)
	}
	if !strings.Contains(systems[0], "You are Oracle, Analyst.") || !strings.Contains(prompts[1], "pending_count") {
		t.Fatal(systems[0], prompts[1])
	}
	if s["suggestion"].(map[string]any)["work_at"] != 2.0 || len(s["messages"].([]any)) != 3 {
		t.Fatal(s)
	}

	// Only an Officer may save templates, so only an Officer's member can ask
	// for it. A change that cannot work is sent back; a good one waits for approval.
	replies = []string{
		`{"reply":"x","actions":[{"name":"saveTemplate","args":{"templateId":"stock","name":"Stock","format":"csv"}}]}`,
		`{"reply":"x","actions":[{"name":"deregister","args":{}}]}`,
		`{"reply":"Please approve the template.","actions":[{"name":"saveTemplate","args":{"templateId":"stock","name":"Stock","format":"csv","csv":{"columns":[{"name":"sku","type":"string","required":true}]}}}]}`,
	}
	prompts, role = nil, RoleOfficer
	s = turn(ses+`,"step":2}`, 200)
	second := step(s, 1)
	if second["status"] != "waiting" || len(second["proposals"].([]any)) != 1 || len(replies) != 0 || !strings.Contains(prompts[0], "No job is waiting.") {
		t.Fatal(second, replies)
	}
	// The templates were read first, and the row the node asks for was added.
	if args := second["proposals"].([]any)[0].(map[string]any)["args"].(map[string]any); args["example"] != "sku\nornek\n" || second["tools"].([]any)[0] != "templates" {
		t.Fatal(second)
	}
	turn(ses+`,"step":2}`, 409) // still waiting

	// A question during Work never changes the plan.
	replies = []string{`{"reply":"It saves a CSV template.","team":[{"type":"bard","role":"X"}]}`}
	s = turn(ses+`,"message":"What does it save?"}`, 200)
	if step(s, 1)["status"] != "waiting" {
		t.Fatal(s)
	}

	for body, want := range map[string]int{
		`,"step":2,"decision":{"index":4,"state":"applied"}}`:               409,
		`,"step":1,"decision":{"index":0,"state":"applied"}}`:               409,
		`,"step":2,"decision":{"index":0,"state":"maybe"}}`:                 400,
		`,"step":2,"decision":{"index":0,"state":"applied","args":{}}}`:     409,
		`,"step":2,"target":"team"}`:                                        400,
		`,"step":2,"message":"x","decision":{"index":0,"state":"applied"}}`: 400,
	} {
		turn(ses+body, want)
	}
	s = turn(ses+`,"step":2,"decision":{"index":0,"state":"applied","note":"0xabc"}}`, 200)
	if second = step(s, 1); second["status"] != "done" || second["proposals"].([]any)[0].(map[string]any)["note"] != "0xabc" {
		t.Fatal(second)
	}
	turn(ses+`,"step":2}`, 409) // finished

	// A new plan keeps the finished results in the conversation.
	replies = []string{`{"reply":"New plan.","team":[{"type":"bard","role":"Writer"}],"plan":[{"title":"Write"}]}`}
	s = turn(`{"session_id":`+id+`,"message":"Another plan"}`, 200)
	if all := jsonText(t, s["messages"]); !strings.Contains(all, "No job is waiting.") || step(s, 0)["status"] != nil {
		t.Fatal(s)
	}

	raw := jsonText(t, audit.Events())
	if strings.Count(raw, "DUNGEON_MASTER_STEP") != 2 || strings.Count(raw, "DUNGEON_MASTER_DECISION") != 1 || strings.Contains(raw, "No job is waiting") || strings.Contains(raw, "0xabc") {
		t.Fatal(raw)
	}
}

// A member that never finishes stops at the read limit and saves nothing.
func TestDungeonMasterWorkLimits(t *testing.T) {
	calls, planned := 0, false
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Assistant: chatStub(func(_, p string) string {
		if !planned {
			planned = true
			return `{"reply":"ok","team":[{"type":"oracle","role":"A"}],"plan":[{"title":"Read the audit log"}]}`
		}
		calls++
		if n := strings.Count(p, "\nObservation: "); n > gmWorkTools {
			t.Fatalf("%d observations", n)
		}
		return `{"reply":"","actions":[{"name":"audit","args":{"limit":` + strings.Repeat("1", calls) + `}}]}`
	})})
	_, s := gmAs(t, dr, RoleAuditor, `{"message":"Audit"}`)
	id := jsonText(t, s["id"])
	if code, _ := gmAs(t, dr, RoleAuditor, `{"session_id":`+id+`,"mode":"work","step":1,"message":"Start"}`); code != 503 || calls != gmWorkRounds {
		t.Fatal(code, calls)
	}
	_, s = gmCall(t, dr, testAdminWallet, "GET", "sessions/"+id, "")
	if len(s["messages"].([]any)) != 2 || strings.Contains(jsonText(t, s["suggestion"]), "work_at") {
		t.Fatal(s)
	}
}

func jsonText(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Events arrive in order while the step runs, and stay with the step.
func TestDungeonMasterEvents(t *testing.T) {
	t.Setenv("EMBASSY_LLM_WORK_REASONING_EFFORT", "low")
	think := []string{}
	replies := []string{}
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Assistant: gmThinker(func(on func(string)) string {
		for _, d := range think {
			on(d)
		}
		r := replies[0]
		replies = replies[1:]
		return r
	})})
	turn := func(body string) (string, []map[string]any, map[string]any) {
		t.Helper()
		req := httptest.NewRequest("POST", dungeonMasterPrefix+"turns", strings.NewReader(body))
		req.Header.Set("Accept", "text/event-stream")
		req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: testAdminWallet, Role: string(RoleOperator)}))
		rec := httptest.NewRecorder()
		dr.ServeHTTP(rec, req)
		events, result := []map[string]any{}, map[string]any{}
		for _, frame := range strings.Split(rec.Body.String(), "\n\n") {
			name, data, _ := strings.Cut(frame, "\ndata: ")
			switch name {
			case "event: activity":
				e := map[string]any{}
				if err := json.Unmarshal([]byte(data), &e); err != nil {
					t.Fatal(err)
				}
				events = append(events, e)
			case "event: result":
				if err := json.Unmarshal([]byte(data), &result); err != nil {
					t.Fatal(err)
				}
			}
		}
		return rec.Result().Header.Get("Content-Type") + " " + strconv.Itoa(rec.Code), events, result
	}

	replies = []string{`{"reply":"ok","team":[{"type":"oracle","role":"A"},{"type":"bard","role":"B"}],"plan":[{"title":"Check pending jobs","owner":"oracle"}]}`}
	_, events, result := turn(`{"message":"Jobs"}`)
	if len(events) != 0 || result["status"] != 200.0 {
		t.Fatal(events, result)
	}
	id := jsonText(t, result["body"].(map[string]any)["id"])

	// A refused request keeps its status.
	if head, _, _ := turn(`{"session_id":` + id + `,"mode":"work","step":4}`); !strings.HasSuffix(head, " 409") {
		t.Fatal(head)
	}

	think = []string{"Look at the jobs. ", "The api key: abc", ""}
	replies = []string{`{"reply":"","actions":[{"name":"pendingJobs","args":{}}]}`, `{"reply":"None.","actions":[]}`}
	head, events, result := turn(`{"session_id":` + id + `,"mode":"work","step":1,"message":"Start"}`)
	if !strings.HasPrefix(head, "text/event-stream") || events[0]["kind"] != "agent" || events[0]["name"] != "oracle" || events[0]["running"] != true {
		t.Fatal(head, events)
	}
	if jsonText(t, events[2]["text"]) != `"Look at the jobs."` || strings.Contains(jsonText(t, events), "abc") {
		t.Fatal(events)
	}
	step := result["body"].(map[string]any)["suggestion"].(map[string]any)["plan"].([]any)[0].(map[string]any)
	stored := step["events"].([]any)
	if len(stored) != 4 || strings.Contains(jsonText(t, stored), "running") || stored[1].(map[string]any)["hidden"] != true {
		t.Fatal(jsonText(t, stored))
	}
	if read := stored[2].(map[string]any); read["kind"] != "tool" || read["name"] != "pendingJobs" || read["data"] == nil {
		t.Fatal(read)
	}

	// Members asked together are events of their first answer, and a model
	// failure after the start arrives inside the stream.
	think = nil
	replies = []string{`{"oracle":"x","bard":"y"}`}
	_, _, result = turn(`{"session_id":` + id + `,"message":"Advice?","target":"team"}`)
	msgs := result["body"].(map[string]any)["messages"].([]any)
	if got := msgs[len(msgs)-2].(map[string]any)["events"].([]any); len(got) != 2 || msgs[len(msgs)-1].(map[string]any)["events"] != nil {
		t.Fatal(msgs)
	}
	replies = []string{"no", "no"}
	head, _, result = turn(`{"session_id":` + id + `,"message":"Advice?","target":"team"}`)
	if !strings.HasSuffix(head, " 200") || result["status"] != 503.0 || result["body"].(map[string]any)["code"] != "LLM_BAD_ANSWER" {
		t.Fatal(head, result)
	}
}

// gmThinker streams its thinking the way the local model client does.
type gmThinker func(on func(string)) string

func (g gmThinker) Complete(ctx context.Context, _, _ string) (string, error) {
	return g(llm.ThinkingFrom(ctx)), nil
}

func TestDungeonMasterTemplateProposal(t *testing.T) {
	column := func(name, kind string) map[string]any {
		return map[string]any{"name": name, "type": kind, "required": true}
	}
	args := func(id string, columns ...any) map[string]any {
		return map[string]any{"templateId": id, "name": "Stok", "format": "csv", "schema": map[string]any{}, "csv": map[string]any{"columns": columns, "delimiter": ";"}}
	}
	a := args("Haftalık Stok.csv", column("sku", "string"), column("miktar", "number"), column("güncelleme_tarihi", "date"))
	if why := gmFixTemplate(a, ""); why != "" || a["templateId"] != "haftalik-stok-csv" || a["example"] != "sku;miktar;güncelleme_tarihi\nornek;1;2026-01-05\n" {
		t.Fatal(why, a)
	}
	own := args("Stok_V1", column("sku", "string"))
	own["example"] = "sku\nA-1\n"
	if why := gmFixTemplate(own, `{"templateId":"Stok_V1"}`); why != "" || own["templateId"] != "Stok_V1" || own["example"] != "sku\nA-1\n" {
		t.Fatal(why, own)
	}
	for _, bad := range []map[string]any{args("x"), args("x", column("sku", "metin")), args("", column("sku", "string")), {"templateId": "x", "name": "X", "format": "json"}} {
		if gmFixTemplate(bad, "") == "" {
			t.Errorf("accepted %v", bad)
		}
	}
	plan := []gmStep{{Proposals: []gmProposal{{chatAction: chatAction{"saveTemplate", a}, State: "applied"}}}}
	again := chatAction{"saveTemplate", args("other", column("SKU", "string"), column("Miktar", "int"), column("guncelleme tarihi", "date"))}
	if !gmAlreadyMade(plan, again) || gmAlreadyMade(plan, chatAction{"saveTemplate", own}) {
		t.Fatal("repeated template")
	}
	plan[0].Proposals[0].State = "rejected"
	if gmAlreadyMade(plan, again) {
		t.Fatal("a rejected change may be asked for again")
	}
}

// Every schema the model is held to must be valid JSON and name its action first.
func TestDungeonMasterWorkSchema(t *testing.T) {
	raw := string(gmWorkSchema(chatCatalog))
	if !json.Valid([]byte(raw)) || strings.Index(raw, `"name":{"const"`) > strings.Index(raw, `"args":`) || strings.Count(raw, `"saveTemplate"`) != 2 {
		t.Fatal(raw)
	}
	if !json.Valid(gmWorkSchema(nil)) || !strings.Contains(raw, `"enum":["draft","preview"]`) {
		t.Fatal(raw)
	}
}

// An id the model made up is never read, so it cannot become a known one.
func TestDungeonMasterInventedID(t *testing.T) {
	replies := []string{
		`{"reply":"x","team":[{"type":"scholar","role":"Analyst"}],"plan":[{"title":"Check the jobs","owner":"scholar"}]}`,
		`{"reply":"","actions":[{"name":"job","args":{"id":"47291836"}}]}`,
		`{"reply":"x","actions":[{"name":"cancelJob","args":{"id":"47291836"}}]}`,
		`{"reply":"x","actions":[{"name":"cancelJob","args":{"id":"47291836"}}]}`,
		`{"reply":"x","actions":[{"name":"cancelJob","args":{"id":"47291836"}}]}`,
		`{"reply":"x","actions":[{"name":"pendingJobs","args":{}}]}`, // actions are over
		`{"reply":"No job was named.","actions":[]}`,
	}
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Assistant: gmFlaky(func() (string, error) {
		next := replies[0]
		replies = replies[1:]
		return next, nil
	})})
	_, s := gmAs(t, dr, RoleOperator, `{"message":"Check our jobs"}`)
	code, s := gmAs(t, dr, RoleOperator, `{"session_id":`+jsonText(t, s["id"])+`,"mode":"work","step":1,"message":"Start"}`)
	if raw := jsonText(t, s["suggestion"]); code != 200 || strings.Contains(raw, "47291836") || !strings.Contains(raw, "No job was named.") {
		t.Fatal(code, raw)
	}
}

// A model that fails while thinking is asked again without it.
func TestDungeonMasterThinkingFallsBack(t *testing.T) {
	t.Setenv("EMBASSY_LLM_WORK_REASONING_EFFORT", "low")
	replies := []string{
		`{"reply":"x","team":[{"type":"scholar","role":"Analyst","reason":"r"}],"plan":[{"title":"Count the jobs","owner":"scholar"}]}`,
		`{"reply":"One job.","actions":[]}`,
	}
	calls := 0
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Assistant: gmFlaky(func() (string, error) {
		if calls++; calls == 2 { // the step's first call
			return "", errors.New("context full")
		}
		next := replies[0]
		replies = replies[1:]
		return next, nil
	})})
	_, s := gmAs(t, dr, RoleOperator, `{"message":"Count our jobs"}`)
	code, s := gmAs(t, dr, RoleOperator, `{"session_id":`+jsonText(t, s["id"])+`,"mode":"work","step":1,"message":"Start"}`)
	if code != 200 || calls != 3 || len(replies) != 0 {
		t.Fatal(code, calls, replies, s)
	}
}

type gmFlaky func() (string, error)

func (f gmFlaky) Complete(context.Context, string, string) (string, error) { return f() }
