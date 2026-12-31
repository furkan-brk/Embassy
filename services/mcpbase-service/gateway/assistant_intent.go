// Narrows the assistant's actions to the ones a question is about.

package gateway

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Limit the candidate set for small on-prem models. Routing only narrows the
// capabilities computed from the live session. No match keeps the full set.
var chatTopics = []struct {
	terms   *regexp.Regexp
	actions string
}{
	{regexp.MustCompile(`düğüm|dugum|genel bakış|overview|health|node|sağlık`), "health overview identity updateNode freeze rotateKey deregister"},
	{regexp.MustCompile(`işler|işi|iş |job|uzak iş`), "jobs pendingJobs job createJob decideJob cancelJob links policies savePolicy deletePolicy"},
	{regexp.MustCompile(`teslim|kuyru|kuyruk|outbox|deliver|peer:|retry`), "outbox retryDelivery inbound report"},
	{regexp.MustCompile(`rapor|report|onay|approv|inbound`), "approvals approval decideReport inbound report previewReport dispute download runs run"},
	{regexp.MustCompile(`şablon|template|arşivle|geri yükle`), "templates versions workspace saveTemplate editTemplate archiveTemplate restoreTemplate"},
	{regexp.MustCompile(`anlaş|sözleş|agreement|contract`), "agreements agreement proposeAgreement decideAgreement agreementLore templates peers directory"},
	{regexp.MustCompile(`araç|tool|openapi|servis|service|keşfet|eşitle`), "tools discover importSpec confirmImport approveResync resyncService serviceAuth updateTool testTool"},
	{regexp.MustCompile(`denet|audit`), "audit exportAudit verifyAudit"},
	{regexp.MustCompile(`ajan|agent|atama|assign|çalıştır|run|tetikle`), "agreements assignments tools bindAgent trigger runs run"},
	{regexp.MustCompile(`kurum|ortak|eşleş|bağlant|link|peer|partner|connect`), "directory peers pairPeer confirmPeer revokePeer links capabilities createLink decideLink grantLink revokeLink attachScope tools"},
	{regexp.MustCompile(`ayar|model|llm|setting`), "settings updateSettings testModel"},
	{regexp.MustCompile(`officer|yetkili`), "officers changeOfficer cancelOfficer"},
	{regexp.MustCompile(`lore|hafıza`), "inbound report searchLore addLore removeLore agreementLore agreements"},
}
var chatMutation = regexp.MustCompile(`(?i)\b(retry|resend|send|cancel|confirm|create|bind|start|trigger|save|add|remove|set|change|revoke|grant|approve|reject|accept|withdraw|download|export|update|freeze|rotate|deregister|dispute|discover|test|pair|delete|attach|import|propose|schedule|edit|connect|enable|disable|publish|archive|restore|resync)\b|yeniden dene|tekrar dene|gönder|iptal et|oluştur|çalıştır($|[ .!])|başlat|bağla($|[ .!])|\bekle|kaldır|değiştir|onayla($|[ .!,?])|reddet|kabul et|kaydet|itiraz et|güncelle|aktar|öner|talep et|kur($|[ .!])|durdur|sil($|[ .!])|dondur|yayınla|hazırla|indir|tetikle|bağlantı kur|yenile|düzenle|eşleştir|izni ver|etkinleştir|devre dışı|dene\b|sına|keşfet|arşivle|geri yükle|eşitle`)
var chatReadOnly = regexp.MustCompile(`göster|listele|özetle|nedir|neden|kaç |nasıl|hangi |durumu|bekleyen|^(show|list|why|how|what|summarize|check|find|which|is |are |get )`)

// A how-to question names a change without asking for it: explain, never preview.
var chatHowTo = regexp.MustCompile(`nasıl|nereden|^how (do|does|can|could|should|would|to) |\bhow to\b|^where (do|can|is) `)

// chatWantsFacts marks a request for the node's current records. A small model
// sometimes answers it from nothing ("there are no reports"), so an answer
// that read no record is sent back once.
var chatWantsFacts = regexp.MustCompile(`göster|listele|kaç |bekleyen|^(show|list|which) |\bhow many\b|\bpending\b|\bawaiting\b`)
var envelopeIDs = regexp.MustCompile(`(?:peer|report):[a-zA-Z0-9_-]+`)
var cancelJobs = regexp.MustCompile(`^(?:cancel jobs? #?[0-9]+(?:(?:, *| and )#?[0-9]+)*|#?[0-9]+(?:(?:, *| ve )#?[0-9]+)* (?:numaralı )?iş(?:i|leri) iptal et)[.!]?$`)
var jobIDs = regexp.MustCompile(`[0-9]+`)

func routeChat(in chatInput, tools map[string]chatRecipe) (map[string]chatRecipe, []chatAction) {
	msg := strings.ToLower(strings.TrimSpace(in.Message))
	selected := map[string]chatRecipe{}
	for _, t := range chatTopics {
		if !t.terms.MatchString(msg) {
			continue
		}
		for _, name := range strings.Fields(t.actions) {
			if recipe, ok := tools[name]; ok {
				selected[name] = recipe
			}
		}
	}
	if len(selected) == 0 {
		selected = tools
	}
	howTo := chatMutation.MatchString(msg) && chatHowTo.MatchString(msg)
	readOnly := howTo || (chatReadOnly.MatchString(msg) && !chatMutation.MatchString(msg))
	if readOnly {
		for name, t := range selected {
			if t.preview {
				delete(selected, name)
			}
		}
	}
	if howTo {
		return selected, nil
	}
	// Always resolve unambiguous list prompts against live node data before
	// asking the model for a summary. Never ask it to reproduce opaque IDs.
	var direct []chatAction
	if _, ok := selected["cancelJob"]; ok && cancelJobs.MatchString(msg) {
		for _, id := range jobIDs.FindAllString(msg, 21) {
			direct = append(direct, chatAction{"cancelJob", map[string]any{"id": id}})
		}
		return selected, direct
	}
	if readOnly {
		name := ""
		switch {
		case strings.Contains(msg, "pending job") || (strings.Contains(msg, "bekleyen iş") && !strings.Contains(msg, "işlem")):
			name = "pendingJobs"
		case strings.Contains(msg, "düğümün durum") || strings.Contains(msg, "node health"):
			name = "health"
		case strings.Contains(msg, "onay bekleyen rapor") || strings.Contains(msg, "awaiting approval") || strings.Contains(msg, "pending report") || strings.Contains(msg, "bekleyen rapor"):
			name = "approvals"
		case strings.Contains(msg, "son denetim kayıt") || strings.Contains(msg, "recent audit entries"):
			name = "audit"
		}
		if _, ok := selected[name]; ok {
			args := map[string]any{}
			if name == "audit" {
				args["order"] = "desc"
				args["limit"] = float64(10)
			}
			direct = []chatAction{{name, args}}
		}
	}
	if _, ok := selected["retryDelivery"]; ok && len(chatMutation.FindAllString(msg, 2)) == 1 && (strings.Contains(msg, "yeniden dene") || strings.Contains(msg, "tekrar dene") || strings.HasPrefix(msg, "retry ")) {
		ids := envelopeIDs.FindAllString(in.Message, 21)
		if len(ids) <= 20 {
			for _, id := range ids {
				direct = append(direct, chatAction{"retryDelivery", map[string]any{"id": id}})
			}
		}
	}
	return selected, direct
}

func chatTargetsKnown(action chatAction, turn string) bool {
	for _, k := range []string{"id", "officer", "wallet", "peer", "provider", "templateId", "templateHash", "previewId", "diffId", "endpoint", "baseUrl", "blobEndpoint", "specUrl", "baseUri"} {
		s, ok := action.Args[k].(string)
		if !ok || (k == "templateId" && (action.Name == "editTemplate" || action.Name == "saveTemplate")) || (k == "provider" && action.Name != "proposeAgreement") {
			continue
		}
		// A partial match must not silently change the target, e.g. job 1
		// instead of 100, or a prefix of a wallet or endpoint.
		if len(s) > 1024 {
			return false
		}
		known, err := regexp.MatchString(`(?i)(^|":|[^\pL\pN_:./-])`+regexp.QuoteMeta(s)+`($|[^\pL\pN_:/-])`, turn)
		if err != nil || !known {
			return false
		}
	}
	return true
}

func chatAnswerOnly(raw string) string {
	var answer chatPlan
	if json.Unmarshal([]byte(raw), &answer) == nil {
		raw = answer.Reply
	}
	if sensitiveChat.MatchString(raw) || strings.HasPrefix(raw, "{") || len(raw) > 4000 {
		return ""
	}
	return strings.TrimSpace(raw)
}
