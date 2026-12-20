package gateway

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/llm"
)

// Opt-in smoke test. The only writes are inert review objects.
func TestChatLocalModel(t *testing.T) {
	name := os.Getenv("EMBASSY_TEST_CHAT_MODEL")
	if name == "" {
		t.Skip("set EMBASSY_TEST_CHAT_MODEL to test local Ollama")
	}
	model, err := llm.NewNodeLocalText("http://127.0.0.1:11434/v1", name, "")
	if err != nil {
		t.Fatal(err)
	}
	dr := NewDashboardRouter(RouterConfig{Assistant: model})
	for _, test := range []struct{ message, expect string }{
		{"Bekleyen işleri listele", "pendingJobs"},
		{"Düğümün durumunu göster", "health"},
		{"peer:12 ve peer:13 teslimatlarını yeniden dene", "retryDelivery"},
		{"Cancel job 27", "cancelJob"},
	} {
		t.Run(test.expect, func(t *testing.T) {
			body, _ := json.Marshal(chatInput{Message: test.message, Page: "/dashboard"})
			rec := askNode(dr, RoleOperator, string(body))
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"`+test.expect+`"`) {
				t.Errorf("%d %s", rec.Code, rec.Body)
			}
			if !chatCatalog[test.expect].preview && strings.Contains(rec.Body.String(), `"reply":""`) {
				t.Error("local model did not summarize the observation")
			}
		})
	}
}
