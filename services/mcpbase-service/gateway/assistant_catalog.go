package gateway

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// A recipe references the dashboard permission matrix. Only explicit reads can
// be dispatched on the node. Other recipes are inert client proposals.
type chatRecipe struct {
	method, path, fields string
	preview              bool
}

var chatCatalog = map[string]chatRecipe{
	"health":           {"GET", "/api/v1/health", "", false},
	"identity":         {"GET", "/api/v1/node", "", false},
	"overview":         {"GET", "/api/v1/node/overview", "", false},
	"settings":         {"GET", "/api/v1/settings", "", false},
	"officers":         {"GET", "/api/v1/officers", "", false},
	"tools":            {"GET", "/api/v1/mcp/tools", "", false},
	"peers":            {"GET", "/api/v1/peers", "", false},
	"directory":        {"GET", "/api/v1/directory", "", false},
	"links":            {"GET", "/api/v1/links", "", false},
	"capabilities":     {"GET", "/api/v1/links-v2/{id}/capabilities", "id", false},
	"jobs":             {"GET", "/api/v1/jobs", "direction? before:i? limit:i?", false},
	"pendingJobs":      {"GET", "/api/v1/jobs/approvals/pending", "before:i? limit:i?", false},
	"job":              {"GET", "/api/v1/jobs/{id}", "id", false},
	"policies":         {"GET", "/api/v1/policies", "", false},
	"templates":        {"GET", "/api/v1/templates", "", false},
	"versions":         {"GET", "/api/v1/templates/{id}/versions", "id", false},
	"workspace":        {"GET", "/api/v1/templates/workspace", "", false},
	"agreements":       {"GET", "/api/v1/agreements", "status? counterparty?", false},
	"agreement":        {"GET", "/api/v1/agreements/{id}", "id", false},
	"assignments":      {"GET", "/api/v1/assignments", "", false},
	"runs":             {"GET", "/api/v1/runs", "assignment:i?", false},
	"run":              {"GET", "/api/v1/runs/{id}", "id", false},
	"approvals":        {"GET", "/api/v1/approvals", "status? page:i? size:i?", false},
	"approval":         {"GET", "/api/v1/approvals/{id}", "id", false},
	"outbox":           {"GET", "/api/v1/outbox", "", false},
	"inbound":          {"GET", "/api/v1/inbound", "", false},
	"report":           {"GET", "/api/v1/inbound/{id}", "id", false},
	"previewReport":    {"GET", "/api/v1/inbound/{id}/preview", "id", false},
	"searchLore":       {"GET", "/api/v1/inbound/lore/search", "q", false},
	"audit":            {"GET", "/api/v1/audit", "type? actor? agreement? from? to? order? after:i? limit:i?", false},
	"devices":          {"GET", "/api/v1/devices", "", false},
	"verifyAudit":      {"POST", "/api/v1/audit/verify", "from:i? to:i?", false},
	"exportAudit":      {"POST", "/api/v1/audit/export", "format? type? actor? agreement? from? to?", true},
	"download":         {"GET", "/api/v1/inbound/{id}/download", "id", true},
	"pairPeer":         {"POST", "/api/v1/peers/pair", "wallet endpoint?", true},
	"confirmPeer":      {"POST", "/api/v1/peers/{wallet}/confirm", "wallet accept:b", true},
	"revokePeer":       {"POST", "/api/v1/peers/{wallet}/revoke", "wallet", true},
	"saveTemplate":     {"POST", "/api/v1/templates", "templateId name format purpose? maxBytes:i? schema:m? csv:m? example:any?", true},
	"editTemplate":     {"POST", "/api/v1/templates/workspace", "operation:draft,preview templateId name format purpose? maxBytes:i? schema:m? csv:m? example:any?", true},
	"archiveTemplate":  {"POST", "/api/v1/templates/workspace", "templateId version:i", true},
	"restoreTemplate":  {"POST", "/api/v1/templates/workspace", "templateId", true},
	"proposeAgreement": {"POST", "/api/v1/agreements", "provider templateHash validUntil:i maxRuns:i schedule? conditions:m?", true},
	"decideAgreement":  {"POST", "/api/v1/agreements/{id}/decision", "id decision:accept,reject,change_request,withdraw,request_cancellation reason? change:m?", true},
	"agreementLore":    {"PATCH", "/api/v1/agreements/{id}/lore", "id enabled:b", true},
	"bindAgent":        {"POST", "/api/v1/agreements/{id}/assignments", "id tools:l maxTurns:i? cron? title?", true},
	"trigger":          {"POST", "/api/v1/assignments/{id}/trigger", "id dryRun:b?", true},
	"decideReport":     {"POST", "/api/v1/approvals/{id}/decision", "id decision:approve,reject,reject_rerun reason?", true},
	"retryDelivery":    {"POST", "/api/v1/outbox/{id}/retry", "id", true},
	"dispute":          {"POST", "/api/v1/inbound/{id}/dispute", "id reason", true},
	"addLore":          {"POST", "/api/v1/inbound/{id}/lore", "id", true},
	"removeLore":       {"DELETE", "/api/v1/inbound/{id}/lore", "id", true},
	"createLink":       {"POST", "/api/v1/links", "peer tools:l terms:m?", true},
	"decideLink":       {"POST", "/api/v1/links/{id}/decision", "peer decision:accept,reject,counter,accept_counter tools:l? direction? terms:m?", true},
	"grantLink":        {"POST", "/api/v1/links/{id}/grant", "peer tools:l", true},
	"revokeLink":       {"POST", "/api/v1/links/{id}/revoke", "peer direction?", true},
	"attachScope":      {"POST", "/api/v1/links/{id}/scope", "peer direction:in,out kind tools:l", true},
	"createJob":        {"POST", "/api/v1/jobs", "peer tool args:m?", true},
	"cancelJob":        {"POST", "/api/v1/jobs/{id}/cancel", "id", true},
	"decideJob":        {"POST", "/api/v1/jobs/{id}/decision", "id approve:b reasonCode:i? note?", true},
	"savePolicy":       {"PUT", "/api/v1/policies", "peer tool mode", true},
	"deletePolicy":     {"DELETE", "/api/v1/policies/{id}", "id", true},
	"discover":         {"POST", "/api/v1/mcp/services/discover", "cidrs:l? useDocker:b?", true},
	"importSpec":       {"POST", "/api/v1/mcp/services/import", "specUrl? spec? baseUri? serviceId?", true},
	"confirmImport":    {"POST", "/api/v1/mcp/services/import/confirm", "previewId operations:l classes:m", true},
	"approveResync":    {"POST", "/api/v1/mcp/services/import/confirm", "diffId serviceId?", true},
	"resyncService":    {"POST", "/api/v1/mcp/services/{id}/resync", "id", true},
	"serviceAuth":      {"PUT", "/api/v1/mcp/services/{id}/auth", "id kind:none,bearer,header,basic header?", true},
	"updateTool":       {"PATCH", "/api/v1/mcp/tools/{id}", "id dataClass? agentEnabled:b?", true},
	"testTool":         {"POST", "/api/v1/mcp/tools/{id}/test", "id args:m?", true},
	"updateSettings":   {"PUT", "/api/v1/settings", "provider? baseUrl? model? cloudEnabled:b? defaultDataClass? pushEnabled:b? cidrs:l?", true},
	"testModel":        {"POST", "/api/v1/settings/llm/test", "provider? baseUrl? model? cloudEnabled:b?", true},
	"changeOfficer":    {"PUT", "/api/v1/officers", "officer active:b", true},
	"cancelOfficer":    {"PUT", "/api/v1/officers", "officer active:b", true},
	"freeze":           {"POST", "/api/v1/node/freeze", "", true},
	"updateNode":       {"POST", "/api/v1/node/update", "displayName? blobEndpoint?", true},
	"rotateKey":        {"POST", "/api/v1/node/rotate-key", "", true},
	"deregister":       {"POST", "/api/v1/node/deregister", "", true},
	"pairDevice":       {"POST", "/api/v1/devices/pair/code", "", true},
	"revokeDevice":     {"DELETE", "/api/v1/devices/{id}", "id", true},
	"testPush":         {"POST", "/api/v1/devices/{id}/test-push", "id", true},
}

type chatAction struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

var chatID = regexp.MustCompile(`^[[:alnum:]_:-][[:alnum:]_.:-]{0,255}$`)

func (recipe chatRecipe) valid(a chatAction) bool {
	remaining := len(a.Args)
	for _, field := range strings.Fields(recipe.fields) {
		key, kind, _ := strings.Cut(strings.TrimSuffix(field, "?"), ":")
		value, ok := a.Args[key]
		if !ok {
			if strings.HasSuffix(field, "?") {
				continue
			}
			return false
		}
		remaining--
		text, isText := value.(string)
		if key == "id" {
			if n, ok := value.(float64); ok && n > 0 && n == float64(int64(n)) {
				text = fmt.Sprint(int64(n))
				a.Args[key] = text
			}
			if !chatID.MatchString(text) {
				return false
			}
			continue
		}
		switch kind {
		case "b":
			if _, ok := value.(bool); !ok {
				return false
			}
		case "i":
			if n, ok := value.(float64); !ok || n < 0 || n > 9007199254740991 || n != float64(int64(n)) {
				return false
			}
		case "l":
			list, ok := value.([]any)
			if !ok {
				return false
			}
			for _, v := range list {
				if s, ok := v.(string); !ok || strings.TrimSpace(s) == "" {
					return false
				}
			}
		case "m":
			if _, ok := value.(map[string]any); !ok {
				return false
			}
		case "any":
			if value == nil {
				return false
			}
		case "":
			if !isText || strings.TrimSpace(text) == "" {
				return false
			}
		default:
			if !slices.Contains(strings.Split(kind, ","), text) {
				return false
			}
		}
	}
	raw, _ := json.Marshal(a.Args)
	return remaining == 0 && !sensitiveChat.Match(raw)
}

func (dr *DashboardRouter) chatTools(roles []Role) map[string]chatRecipe {
	out := make(map[string]chatRecipe)
	for name, recipe := range chatCatalog {
		perm, ok := dr.rbac.matchPermission(recipe.method, recipe.path)
		if !ok || (!perm.Public && !hasAnyRole(roles, perm.AllowedRoles)) || dr.checkModule(recipe.method, recipe.path) != nil {
			continue
		}
		if dr.livePorts != nil && !dr.livePorts.routeAvailable(recipe.path) &&
			!(dr.requesterOnly && (name == "assignments" || name == "runs")) {
			continue
		}
		out[name] = recipe
	}
	return out
}
