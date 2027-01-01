// Words and target page of a pushed notification.

package gateway

import (
	"net/url"
	"slices"
)

// The panel words its rows itself (nodeNotificationItem in
// agent_tale_embassy_ui); a push is shown by the browser while no panel is
// open, so the node words it. Keep both in step.

type pushWords struct{ en, tr string }

var pushTitles = map[string]pushWords{
	AuditEventReportPending:      {"A report awaits your approval", "Bir rapor onayını bekliyor"},
	AuditEventApprovalReminder:   {"A report is still waiting for your approval", "Bir rapor hâlâ onayınızı bekliyor"},
	AuditEventRunFailed:          {"Run failed", "Çalıştırma başarısız"},
	AuditEventDeliveryDead:       {"Not delivered", "Teslim edilemedi"},
	AuditEventDeliveryBlocked:    {"Delivery stopped", "Teslimat durduruldu"},
	"AGREEMENT_RECEIVED":         {"New agreement proposal", "Yeni anlaşma önerisi"},
	AuditEventAgreementRejected:  {"Agreement rejected", "Anlaşma reddedildi"},
	AuditEventAgreementActivated: {"Agreement is active", "Anlaşma yürürlüğe girdi"},
	AuditEventAgreementCancelled: {"Agreement cancelled", "Anlaşma iptal edildi"},
	AuditEventAgreementExpired:   {"Agreement expired", "Anlaşmanın süresi doldu"},
	AuditEventAgreementSuspended: {"Agreement suspended", "Anlaşma askıya alındı"},
	AuditEventAgreementResumed:   {"Agreement resumed", "Anlaşma askıdan çıktı"},
	AuditEventAgreementMismatch:  {"Agreement terms do not match", "Anlaşma şartları uyuşmuyor"},
	AuditEventAgreementChangeReq: {"Agreement change requested", "Anlaşmada değişiklik istendi"},
	"AGREEMENT_WITHDRAWN":        {"Agreement proposal withdrawn", "Anlaşma önerisi geri çekildi"},
	"AGREEMENT_CANCEL_REQUESTED": {"Agreement cancellation requested", "Anlaşmanın iptali istendi"},
	"PEER_PAIR_REQUESTED":        {"New pairing request", "Yeni eşleşme isteği"},
	AuditEventPeerPaired:         {"Pairing complete", "Eşleşme tamamlandı"},
	AuditEventPeerRejected:       {"Pairing rejected", "Eşleşme reddedildi"},
	AuditEventPeerRevoked:        {"Pairing removed", "Eşleşme kaldırıldı"},
	AuditEventPeerPairExpired:    {"Pairing request expired", "Eşleşme isteğinin süresi doldu"},
	AuditEventLinkProposed:       {"New tool link proposal", "Yeni araç bağlantısı önerisi"},
	"LINK_COUNTERED":             {"Counter-offer on a tool link", "Araç bağlantısına karşı öneri"},
	AuditEventLinkActivated:      {"Tool link is active", "Araç bağlantısı açıldı"},
	"LINK_REJECTED":              {"Tool link rejected", "Araç bağlantısı reddedildi"},
	AuditEventLinkRevoked:        {"Tool link removed", "Araç bağlantısı kaldırıldı"},
	AuditEventHealthAlert:        {"Node health problem", "Düğüm sağlığı bozuldu"},

	// Events whose title depends on the status.
	"REPORT_RECEIVED":                          {"New report received", "Yeni rapor geldi"},
	"REPORT_RECEIVED:verified":                 {"New report verified", "Yeni rapor doğrulandı"},
	"REPORT_RECEIVED:verified_with_violations": {"Received report has violations", "Gelen raporda ihlal var"},
	"REPORT_RECEIVED:disputed":                 {"Received report disputed", "Gelen rapora itiraz edildi"},
	"JOB_STATUS_CHANGED":                       {"Job failed", "İş başarısız"},
	"JOB_STATUS_CHANGED:waiting_approval":      {"A job awaits your approval", "Bir iş onayını bekliyor"},
	"JOB_STATUS_CHANGED:completed":             {"Remote job completed", "Uzak iş tamamlandı"},
	"JOB_STATUS_CHANGED:rejected":              {"Remote job rejected", "Uzak iş reddedildi"},
	"JOB_STATUS_CHANGED:expired":               {"Remote job expired", "Uzak işin süresi doldu"},
}

var pushBodies = map[string]pushWords{
	AuditEventReportPending:    {"Open it to sign.", "İmzalamak için aç."},
	AuditEventApprovalReminder: {"Open it to sign.", "İmzalamak için aç."},
	AuditEventDeliveryDead:     {"The peer node could not be reached. It can be retried.", "Karşı düğüme ulaşılamadı. Yeniden denenebilir."},
	AuditEventDeliveryBlocked:  {"The report no longer matches its approved hash.", "Rapor içeriği onaylanan özetle uyuşmuyor."},

	"REPORT_RECEIVED:verified_with_violations": {"Some fields break the schema.", "Şemaya uymayan alanlar var."},
	"REPORT_RECEIVED:disputed":                 {"The content does not match the hash on chain.", "İçerik zincirdeki özetle aynı değil."},

	"HEALTH_ALERT:llm":          {"The model is not responding.", "Dil modeli yanıt vermiyor."},
	"HEALTH_ALERT:rpc":          {"The chain RPC has a problem.", "Zincir bağlantısı sorunlu."},
	"HEALTH_ALERT:audit":        {"The audit log failed its integrity check.", "Denetim kaydı bütünlük kontrolünden geçmedi."},
	"HEALTH_ALERT:db":           {"The database is down.", "Veritabanı yanıt vermiyor."},
	"HEALTH_ALERT:peers":        {"Peer nodes cannot be reached.", "Eş düğümlere ulaşılamıyor."},
	"HEALTH_ALERT:chain_worker": {"Chain transactions are not being sent.", "Zincir işlemleri gönderilemiyor."},
	"HEALTH_ALERT:listener_lag": {"Chain events are lagging behind.", "Zincir olayları geriden geliyor."},
}

func firstRef(refs map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := refs[k]; v != "" {
			return v
		}
	}
	return ""
}

func pushText(n NodeNotification, lang string) (title, body string) {
	variant := n.Event + ":" + firstRef(n.Refs, "status")
	if n.Event == AuditEventHealthAlert {
		variant = n.Event + ":" + n.Refs["component"]
	}
	pick := func(m map[string]pushWords) string {
		words, ok := m[variant]
		if !ok {
			words = m[n.Event]
		}
		if lang == "tr" {
			return words.tr
		}
		return words.en
	}
	title, body = pick(pushTitles), pick(pushBodies)
	if body == "" {
		if peer := firstRef(n.Refs, "peer", "peer_wallet", "from"); len(peer) > 12 {
			body = peer[:6] + "…" + peer[len(peer)-4:]
		}
	}
	return title, body
}

// pushLink is the panel page the notification opens (app-relative).
func pushLink(n NodeNotification, roles []Role) string {
	page := func(base, id string) string {
		if id == "" {
			return base
		}
		return base + "/" + url.PathEscape(id)
	}
	has := func(want ...Role) bool {
		return slices.ContainsFunc(want, func(r Role) bool { return slices.Contains(roles, r) })
	}
	report := firstRef(n.Refs, "report_uid", "report_id")
	switch n.Kind {
	case "report_pending":
		return page("/approvals", report)
	case "run_failed":
		return page("/runs", report)
	case "delivery_failed":
		if n.Event == AuditEventDeliveryBlocked {
			return "/delivery?tab=outbox"
		}
		return "/delivery?tab=outbox&status=dead"
	case "inbound_received":
		return page("/delivery/inbound", report)
	case "job":
		if n.Refs["status"] == "waiting_approval" && has(RoleOperator, RoleOfficer) {
			return "/approvals?tab=jobs"
		}
		return "/jobs"
	case "agreement":
		return page("/agreements", firstRef(n.Refs, "agreement", "agreement_id"))
	case "peer":
		return "/agreements?tab=partners"
	case "link":
		return "/tools?tab=links"
	case "health":
		if has(RoleOwner, RoleOperator) {
			return "/dashboard"
		}
	}
	return "/audit"
}
