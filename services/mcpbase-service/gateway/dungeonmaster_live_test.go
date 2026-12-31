package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/llm"
)

// Both Dungeon Master surfaces against a real local model: the node assistant
// and the team-plan page, five Turkish and five English questions each, at
// the production time limit. Set EMBASSY_LIVE_LLM_URL and
// EMBASSY_LIVE_LLM_MODEL; add EMBASSY_LLM_REASONING_EFFORT=none for a model
// that thinks before it answers.
func liveRouter(t *testing.T) (*DashboardRouter, *MemoryAuditRecorder) {
	t.Helper()
	base, name := os.Getenv("EMBASSY_LIVE_LLM_URL"), os.Getenv("EMBASSY_LIVE_LLM_MODEL")
	if base == "" || name == "" {
		t.Skip("EMBASSY_LIVE_LLM_URL / EMBASSY_LIVE_LLM_MODEL not set")
	}
	model, err := llm.NewNodeLocalText(base, name, "")
	if err != nil {
		t.Fatal(err)
	}
	audit := NewMemoryAuditRecorder()
	return NewDashboardRouter(RouterConfig{Assistant: model, DungeonMaster: gmStore(t), Audit: audit}), audit
}

func TestLive_AssistantQuestions(t *testing.T) {
	dr, audit := liveRouter(t)
	for _, q := range []struct{ message, page, action string }{
		{"Bekleyen işleri listele", "/jobs", "pendingJobs"},
		{"Düğümün durumunu göster", "/dashboard", "health"},
		{"Bir raporu nasıl onaylarım?", "/approvals", ""},
		{"Denetim günlüğü ne işe yarar?", "/audit", ""},
		{"27 numaralı işi iptal et", "/jobs", "cancelJob"},
		{"Show the node health", "/dashboard", "health"},
		{"List the reports awaiting approval", "/approvals", "approvals"},
		{"How do I connect a tool to a partner?", "/tools", ""},
		{"What is an agreement in this node?", "/agreements", ""},
		{"Cancel job 27", "/jobs", "cancelJob"},
	} {
		t.Run(q.message, func(t *testing.T) {
			body, _ := json.Marshal(chatInput{Message: q.message, Page: q.page})
			start := time.Now()
			role := RoleOperator
			if q.action == "approvals" {
				role = RoleOfficer // the approval list is the officer's
			}
			rec := askNode(dr, role, string(body))
			took := time.Since(start)
			t.Logf("LIVE assistant %.1fs %d %s", took.Seconds(), rec.Code, strings.TrimSpace(rec.Body.String()))
			if rec.Code != http.StatusOK || took > 85*time.Second {
				t.Fatalf("no answer in time: %d after %s", rec.Code, took)
			}
			var out struct {
				Reply   string
				Actions []chatAction
				Results []struct{ Name string }
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			used := []string{}
			for _, a := range out.Actions {
				used = append(used, a.Name)
			}
			for _, r := range out.Results {
				used = append(used, r.Name)
			}
			if q.action != "" && !slices.Contains(used, q.action) {
				t.Errorf("used %v, want %s", used, q.action)
			}
			if q.action == "" && (len(out.Actions) > 0 || out.Reply == "") {
				t.Errorf("a question must be answered in words: %s", rec.Body)
			}
		})
	}
	for _, e := range audit.Events() {
		if e.EventType != "ASSISTANT_PREVIEW" {
			t.Errorf("the assistant caused %s", e.EventType)
		}
	}
}

func TestLive_TeamPlanQuestions(t *testing.T) {
	dr, audit := liveRouter(t)
	id := ""
	for _, q := range []struct{ message, target string }{
		{"Depomuzda her hafta azalan stokları bulup tedarikçiye rapor gönderecek küçük bir ekip kur. Rapor pazartesi sabahı hazır olsun.", ""},
		{"Bu planda en büyük risk nedir?", ""},
		{"İlk hafta neye dikkat etmeliyim?", "team"},
		{"Plana son kontrol için bir adım ekle.", ""},
		{"Raporun doğruluğunu nasıl ölçerim?", "team"},
		{"Build a small team that checks late shipments every Friday and writes a one-page summary for our partner.", ""},
		{"What is the biggest risk in this plan?", ""},
		{"What should each of you do first?", "team"},
		{"Add a review step at the end of the plan.", ""},
		{"How do we know the summary is correct?", "team"},
	} {
		if strings.HasPrefix(q.message, "Build a small team") {
			id = "" // the English conversation
		}
		t.Run(q.message, func(t *testing.T) {
			turn := map[string]any{"message": q.message, "target": q.target}
			if id != "" {
				turn["session_id"] = json.Number(id)
			}
			body, _ := json.Marshal(turn)
			start := time.Now()
			code, out := gmCall(t, dr, testAdminWallet, "POST", "turns", string(body))
			took := time.Since(start)
			msgs, _ := out["messages"].([]any)
			answers := []any{}
			for i := len(msgs) - 1; i >= 0 && msgs[i].(map[string]any)["role"] != "user"; i-- {
				m := msgs[i].(map[string]any)
				answers = append(answers, fmt.Sprintf("%v: %v", m["agent_title"], m["content"]))
			}
			t.Logf("LIVE plan %.1fs %d target=%q clarify=%v team=%v answers=%v error=%v", took.Seconds(), code, q.target, out["clarify"] != nil, out["suggestion"] != nil, answers, out["error"])
			if code != http.StatusOK || took > gmTurnTimeout+time.Second || len(answers) == 0 {
				t.Fatalf("no answer in time: %d after %s", code, took)
			}
			id = fmt.Sprintf("%.0f", out["id"])
			if out["suggestion"] == nil {
				t.Error("the conversation has no team")
			}
		})
	}
	for _, e := range audit.Events() {
		if e.EventType != "DUNGEON_MASTER_TURN" {
			t.Errorf("a conversation caused %s", e.EventType)
		}
	}
}
