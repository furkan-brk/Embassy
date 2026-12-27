// Short help text the assistant gets about the open page.

package gateway

import "strings"

// What each node screen is for, so "how do I …" on a screen gets an answer
// about that screen. Only the first known path segment is used: no query,
// id or other caller text reaches the system prompt.
var chatPageGuides = map[string]string{
	"dashboard":  "Overview: node health, pending work and recent activity.",
	"approvals":  "Approvals: an Officer opens a report, reads it and signs approve or reject with their wallet. Operators cannot approve.",
	"delivery":   "Delivery: Inbound lists reports from peers with their verification result, Outbound lists sent ones. An Officer can dispute an inbound report with violations. An undeliverable outbound message can be retried.",
	"inbound":    "Inbound reports: verification compares the content hash with the chain and checks the schema. An Officer can download, add to Lore or dispute.",
	"outbox":     "Outbound messages: state, attempts and last error. A message that ran out of attempts can be retried.",
	"agreements": "Agreements: propose from a template, then both nodes sign. An active agreement can be cancelled from its page. Agents are bound on the agreement page.",
	"runs":       "Runs: executions of bound agents, their tool calls and result.",
	"jobs":       "Jobs: work sent to and received from peers. An inbound job waiting for approval is accepted or rejected on this page, an open sent job can be cancelled.",
	"tools":      "Tools and links: import services, choose allowed tools, and link tools to a peer with an hourly quota and an end date.",
	"audit":      "Audit: hash-chained event log. It can be verified and exported.",
	"lore":       "Lore: search in reports that an Officer added from inbound.",
	"settings":   "Settings: node, model and peers. Never ask for secrets.",
	"officers":   "Officers: adding or removing one needs the Owner's wallet signature and a chain confirmation.",
	"terminal":   "Terminal: text commands for the same node actions.",
}

func chatPageGuide(page string) string {
	for _, part := range strings.Split(strings.ToLower(page), "/") {
		if hint, ok := chatPageGuides[part]; ok {
			return "The user is on this screen. " + hint + " For a how-to question explain the steps on screen briefly and return actions:[].\n"
		}
	}
	return ""
}
