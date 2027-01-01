package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/llm"
)

const gmOtherWallet = "0x00000000000000000000000000000000000000ee"

func gmStore(t *testing.T) *embassydb.DungeonMaster {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := embassydb.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return embassydb.NewDungeonMaster(db)
}

// gmCall returns the status and the decoded body.
func gmCall(t *testing.T, dr *DashboardRouter, wallet, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, dungeonMasterPrefix+path, strings.NewReader(body))
	if wallet != "" {
		req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: wallet, Role: string(RoleAuditor)}))
	}
	rec := httptest.NewRecorder()
	dr.ServeHTTP(rec, req)
	out := map[string]any{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
	}
	return rec.Code, out
}

const gmPlanReply = "Here you go:\n```json\n" + `{"question":"","reply":"Two roles are enough.","name":"Stock crew",
"team":[{"type":"Oracle","role":"Stock analyst","reason":"Reads the numbers."},{"type":"oracle","role":"Twice"},{"type":"dragon","role":"No"},{"type":"guardian","role":"Checker"}],
"plan":[{"title":"Collect","owner":"Guardian"},{"title":"Report","description":"Weekly","owner":"bard"}],"risks":["Late data"],"success":["On time"]}` + "\n```"

func TestDungeonMasterConversation(t *testing.T) {
	var system, prompt string
	replies := []string{}
	audit := NewMemoryAuditRecorder()
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Audit: audit, Assistant: chatStub(func(s, p string) string {
		system, prompt = s, p
		r := replies[0]
		replies = replies[1:]
		return r
	})})
	code, project := gmCall(t, dr, testAdminWallet, "POST", "projects", `{"name":"Stock","description":"Always weekly"}`)
	if code != 200 {
		t.Fatal(code, project)
	}

	// The opening message may be answered with one question.
	replies = []string{`{"question":"Which store?","options":["All","One"]}`}
	code, s := gmCall(t, dr, testAdminWallet, "POST", "turns", fmt.Sprintf(`{"message":"I want a stock report","project_id":%.0f}`, project["id"]))
	if code != 200 || s["clarify"] == nil || len(s["messages"].([]any)) != 2 || s["suggestion"] != nil {
		t.Fatal(code, s)
	}
	if !strings.Contains(prompt, "Always weekly") {
		t.Fatalf("project instructions missing: %s", prompt)
	}
	id := fmt.Sprintf("%.0f", s["id"])

	// The next one builds the team; unknown and repeated types are dropped.
	replies = []string{gmPlanReply}
	code, s = gmCall(t, dr, testAdminWallet, "POST", "turns", `{"session_id":`+id+`,"message":"All"}`)
	if code != 200 || strings.Contains(system, "ask ONE question") {
		t.Fatal(code, s)
	}
	team := s["suggestion"].(map[string]any)["matching_agents"].([]any)
	if len(team) != 2 || team[0].(map[string]any)["title"] != "Oracle" || team[0].(map[string]any)["id"] != 3.0 {
		t.Fatal(team)
	}

	// Each step names a member of the team; an owner who is not on it gives the
	// step to the first member.
	plan := s["suggestion"].(map[string]any)["plan"].([]any)
	if len(plan) != 2 || plan[0].(map[string]any)["owner"] != "guardian" || plan[1].(map[string]any)["owner"] != "oracle" {
		t.Fatal(plan)
	}

	// Every member answers in one model call, under its own name.
	replies = []string{`{"replies":[{"type":"guardian","text":"Check twice."},{"type":"oracle","text":"Watch Mondays."}]}`}
	code, s = gmCall(t, dr, testAdminWallet, "POST", "turns", `{"session_id":`+id+`,"message":"Any advice?","target":"team"}`)
	msgs := s["messages"].([]any)
	if code != 200 || len(msgs) != 7 || msgs[5].(map[string]any)["agent_title"] != "Oracle" || s["suggestion"] == nil {
		t.Fatal(code, s)
	}
	if code, _ := gmCall(t, dr, testAdminWallet, "POST", "turns", `{"session_id":`+id+`,"message":"Hi","target":"wizard"}`); code != 400 {
		t.Fatalf("absent member = %d", code)
	}

	// Two unusable answers fail the turn and save nothing.
	replies = []string{"no json", `{"reply":""}`}
	if code, _ := gmCall(t, dr, testAdminWallet, "POST", "turns", `{"session_id":`+id+`,"message":"Again"}`); code != 503 || len(replies) != 0 {
		t.Fatal(code, replies)
	}
	code, list := gmCall(t, dr, testAdminWallet, "GET", "sessions", "")
	row := list["sessions"].([]any)[0].(map[string]any)
	if code != 200 || list["model"] != true || row["message_count"] != 7.0 || row["title"] != "I want a stock report" {
		t.Fatal(code, list)
	}

	// Audit names the event, never the text.
	raw, err := json.Marshal(audit.Events())
	if err != nil || strings.Count(string(raw), "DUNGEON_MASTER_TURN") != 3 || strings.Contains(string(raw), "stock report") {
		t.Fatalf("audit = %s %v", raw, err)
	}

	// Another wallet, even with the same role, reaches none of it.
	for _, c := range [][3]string{
		{"GET", "sessions/" + id, ""},
		{"PATCH", "sessions/" + id, `{"pinned":true}`},
		{"DELETE", "sessions/" + id, ""},
		{"POST", "turns", `{"session_id":` + id + `,"message":"Hi"}`},
		{"POST", "turns", fmt.Sprintf(`{"project_id":%.0f,"message":"Hi"}`, project["id"])},
		{"DELETE", fmt.Sprintf("projects/%.0f", project["id"]), ""},
	} {
		if code, body := gmCall(t, dr, gmOtherWallet, c[0], c[1], c[2]); code != 404 {
			t.Errorf("%v by another wallet = %d %v", c, code, body)
		}
	}

	for _, c := range [][3]string{
		{"PATCH", "sessions/" + id, `{"title":"Renamed","pinned":true,"project_id":0}`},
		{"PATCH", fmt.Sprintf("projects/%.0f", project["id"]), `{"name":"New","description":""}`},
		{"DELETE", fmt.Sprintf("projects/%.0f", project["id"]), ""},
		{"DELETE", "sessions/" + id, ""},
	} {
		if code, body := gmCall(t, dr, testAdminWallet, c[0], c[1], c[2]); code != 200 {
			t.Errorf("%v = %d %v", c, code, body)
		}
	}
	if _, list := gmCall(t, dr, testAdminWallet, "GET", "sessions", ""); len(list["sessions"].([]any)) != 0 {
		t.Fatal(list)
	}
}

func TestDungeonMasterRefuses(t *testing.T) {
	calls := 0
	stub := chatStub(func(string, string) string { calls++; return `{"reply":"api_key: abc"}` })
	store := gmStore(t)
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: store, Assistant: stub})
	for _, c := range [][2]string{
		{"turns", `{"message":""}`},
		{"turns", `{"message":"password: abc"}`},
		{"turns", `{"message":"hi","target":"root"}`},
		{"turns", `{"message":"hi","wallet":"0x1"}`},
		{"turns", `{"message":"` + strings.Repeat("x", gmMessageMax+1) + `"}`},
		{"projects", `{"name":"P","description":"secret=abc"}`},
	} {
		if code, _ := gmCall(t, dr, testAdminWallet, "POST", c[0], c[1]); code != 400 {
			t.Errorf("%v = %d", c, code)
		}
	}
	if code, _ := gmCall(t, dr, "", "GET", "sessions", ""); code != 401 || calls != 0 {
		t.Fatal(code, calls)
	}
	// A reply that looks like a credential is never stored.
	if code, _ := gmCall(t, dr, testAdminWallet, "POST", "turns", `{"message":"hi"}`); code != 503 {
		t.Fatal(code)
	}
	if rows, _ := store.Sessions(context.Background(), testAdminWallet); len(rows) != 0 {
		t.Fatal(rows)
	}

	// A second turn of the same wallet is refused while the first one runs.
	var inner int
	dr = NewDashboardRouter(RouterConfig{DungeonMaster: store, Assistant: chatStub(func(string, string) string {
		inner, _ = gmCall(t, dr, testAdminWallet, "POST", "turns", `{"message":"second"}`)
		return `{"reply":"ok"}`
	})})
	if code, _ := gmCall(t, dr, testAdminWallet, "POST", "turns", `{"message":"first"}`); code != 200 || inner != 429 {
		t.Fatal(code, inner)
	}

	// No model: history stays readable, sending says why.
	dr = NewDashboardRouter(RouterConfig{DungeonMaster: store})
	if code, list := gmCall(t, dr, testAdminWallet, "GET", "sessions", ""); code != 200 || list["model"] != false || len(list["sessions"].([]any)) != 1 {
		t.Fatal(code, list)
	}
	if code, body := gmCall(t, dr, testAdminWallet, "POST", "turns", `{"message":"hi"}`); code != 503 {
		t.Fatal(code, body)
	}
	if code, _ := gmCall(t, NewDashboardRouter(RouterConfig{}), testAdminWallet, "GET", "sessions", ""); code != 503 {
		t.Fatal(code)
	}
}

type schemaStub func(schema string) string

func (f schemaStub) Complete(ctx context.Context, _, _ string) (string, error) {
	rf, _ := llm.ResponseFormatFromContext(ctx)
	return f(string(rf.EffectiveSchema())), nil
}

// A small model leaves the speaker of a reply empty unless a schema names the
// members, and the panel must learn why a turn failed.
func TestDungeonMasterTeamAnswer(t *testing.T) {
	var schemas []string
	answer := gmPlanReply
	dr := NewDashboardRouter(RouterConfig{DungeonMaster: gmStore(t), Assistant: schemaStub(func(s string) string {
		schemas = append(schemas, s)
		return answer
	})})
	turn := func(body string) (int, map[string]any) { return gmCall(t, dr, testAdminWallet, "POST", "turns", body) }
	_, s := turn(`{"message":"I want a stock report"}`)
	if len(schemas) != 1 || !strings.Contains(schemas[0], `"enum":["wizard"`) || !strings.Contains(schemas[0], `"question"`) {
		t.Fatal(schemas)
	}
	ask := fmt.Sprintf(`{"session_id":%.0f,"message":"Any advice?","target":"team"}`, s["id"])

	answer = `{"oracle":"Watch Mondays.","guardian":"Check twice."}`
	code, s := turn(ask)
	msgs := s["messages"].([]any)
	if code != 200 || len(msgs) != 5 || msgs[3].(map[string]any)["agent_title"] != "Oracle" || !strings.Contains(schemas[1], `"required":["guardian","oracle"]`) {
		t.Fatal(code, s, schemas[1])
	}

	// One member missing: the others are still shown.
	answer = `{"oracle":"","guardian":"Check twice."}`
	if code, s = turn(ask); code != 200 || len(s["messages"].([]any)) != 7 {
		t.Fatal(code, s)
	}

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	answer = `{"replies":[{"type":"","text":"Nobody said this."}]}`
	code, s = turn(ask)
	if code != 503 || s["code"] != ErrCodeLLMBadAnswer || s["next_step"] == "" {
		t.Fatal(code, s)
	}
	if !strings.Contains(logged.String(), "no reply names a team member") || strings.Contains(logged.String(), "Nobody said") {
		t.Fatal(logged.String())
	}
}

// Cloudflare replaces the body of a 502 or 504, so the node never sends one.
func TestCatalogErrorsKeepTheirBodyBehindCloudflare(t *testing.T) {
	for _, code := range []string{ErrCodeUpstreamFailed, ErrCodeUpstreamTimeout, ErrCodeTxAmbiguous} {
		rec := httptest.NewRecorder()
		WriteCatalogError(rec, httptest.NewRequest("GET", "/", nil), code)
		if rec.Code != 503 || !strings.Contains(rec.Body.String(), code) {
			t.Errorf("%s = %d %s", code, rec.Code, rec.Body)
		}
	}
}
