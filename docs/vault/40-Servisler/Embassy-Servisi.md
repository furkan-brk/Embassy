---
tip: servis
katman: backend
durum: aktif
etiketler: [servis, backend, mcp]
---
# MCP Bridge Servisi

> [!info] [[MCP-Bridge]] kavramının servis gerçeklemesi: OpenAPI import → araç kaydı, `/mcp/:slug` JSON-RPC 2.0 wire, kota, metrik, auto-discovery. v3.16'da yeni servis olarak eklendi (`cmd/embassysvc/`); connector hub'ı v3.30'da kaldırıldı.

| Dosya | Görev |
|---|---|
| `service.go` / `handler.go` | [[ToolSet]] CRUD + JSON-RPC yüzeyi |
| `executor.go` | araç çağrısı: [[SSRF-Guard|SSRF guard]] + spend gate |
| `quota.go` | per-toolset günlük/aylık kredi kotası (v3.20) |
| `metrics.go` | çağrı/hata/harcama/kota metrikleri |
| `probe.go` / `infer.go` / `validate.go` | auto-discovery: well-known probe + LLM şema çıkarımı + doğrulama (v3.18) |
| `openapi/parse.go` | OpenAPI parser (leaf parser [[MCP-Base]] introspection'da da kullanılır) |
| `openapi/request.go` | `BuildRequest` — executor ile on-prem düğümün paylaştığı tek istek kurucu (E9 #13) |
| `embassy_toolset.go` / `embassy_sync_handler.go` | `Kind:"embassy"` toolset'leri: McpBase → toolset sync (`SyncBase`/`RemoveBase`), legacy token göçü, `/internal/embassy-sync` (E9 #13) |
| `mcp_import.go` | native-MCP import (v3.66) + dry-run önizleme + resync (v3.67) + OAuth refresh doğrulaması (v3.68) |
| `authority.go` / `agent_grants.go` | agent ↔ toolset yetki resolver'ı + grant CRUD (v3.67) |
| `oauth.go` | etkileşimsiz OAuth refresh-token akışı, `singleflight` korumalı (v3.68) |

> [!warning] v3.30: `connector_hub.go` / `connector_handler.go` ve `connector://` yönlendirmesi [[Connector]] ile birlikte silindi.

Endpoint prefix: `/api/v1/toolsets/*` + `/mcp/:slug` + `/api/v1/agents/:id/toolsets` (v3.67). Güvenlik katmanları: [[Guvenlik]].

Düğüm rapor modeli, platform vaka çalıştırması ve şema çıkarımı ortak
katalogdan yerel sağlayıcı seçer. Düğümün model sağlık sorgusu aynı yerel
taşıma yolunu kullanır.

## Agent ↔ ToolSet Yetkisi (v3.67)

Bir agent'ın çağırabileceği toolset kümesi artık cüzdan-geneli kuralla
(`published || owner`) SINIRLI DEĞİL — üstüne `models.AgentToolSetGrant`
ekleniyor. Tek resolver `authority.go`:

- `VisibleToolSets(wallet)` — bugünkü cüzdan-geneli kural (agentID=0 ile
  aynı sonucu verir, `ListToolSets`'in eski davranışı).
- `AgentToolSets(wallet, agentID)` — agentID>0 ise grant'lerle daraltılmış
  liste; grant TEK BAŞINA yetki vermez, toolset hâlâ `published||owner`
  olmalı (sonradan private'a çekilmiş bir toolset'in grant'i geçersizleşir).
- `EffectiveTools`/`CanCallTool` — `ToolSet.EnabledTools ∩ Grant.EnabledTools`
  kesişimi (ikisi de boş = hepsi). Bozuk JSON fail-closed.
- `Executor.Call`'daki agent kontrolü `toolEnabled`'dan hemen sonra, quota'dan
  ÖNCE — reddedilen çağrı hiçbir kotaya girmez.

Agent sahipliği modül sınırını aşıyor (mcpbridge, agent-service'i import
edemez) — `AgentOwnerLookup` bridge-interface: monolith'te in-process,
mikroserviste `agent-service`'in `GET /internal/agents/:id/owner`'ına HTTP.
Lookup yoksa fail-safe: yalnız toolset sahibi grant verebilir.

Tüketiciler: `assistant-service/bridge.go` (chat, opsiyonel `agent_id`),
`mcpbridge/legend_adapter.go` + `workspace.NodeToolRunner` (Legend). **v3.68
güncellemesi**: node-bazlı gerçek `agentID` akışı tamamlandı — `node.RefID`'den
parse edilip `runToolLoop`'a taşınıyor (şema değişikliği gerekmedi). Ayrıca
`NodeToolRunner` artık mikroservis modunda da wire edili (`workspace.
HTTPToolRunner`, `cmd/workspacesvc/main.go`) — v3.66'dan devreden "yalnız
monolith'te çalışır" açığı kapandı; `ListTools` node'un istediği slug'ları
`?agent_id=` sonucuyla kesiştirir, `CallTool` hâlâ sunucu tarafında
agent-seviyesi yetki uygulayamaz (`/mcp/:slug` agent context taşımıyor).
Sprint detayı: [[Sprint-Tarihi-MOC]] → v3.67, v3.68.

## Kaynak Dosyalar (repo)

- `services/embassy-service/mcpbridge/` · `cmd/embassysvc/` · sprint: [[v3.15-v3.20-MCP-Bridge-Cagi]]

## "Yerel komut" (stdio_mcp) — sertleştirilmiş (2026-10-12)

`.mcp.json` / "Local command" girdisi bir **paket kimliğine** `(npx|uvx|deno, paket, tam sürüm)` indirgenir
(`mcpbridge/stdio_catalog.go`); yalnız admin'in onayladığı `models.StdioPackage` kaydı çalışır ve çalışan argv kataloğun
`CanonicalArgs`'ıdır — kullanıcının yazdığı argv asla. Çözümleme import, dry-run ve **her tool çağrısında** yapılır
(`ErrStdioNotApproved` → 403, kredi düşmez); bu yüzden eski `stdio_mcp` satırları veri göçü olmadan güvenli.
Uçlar: `GET /toolsets/capabilities`, `POST /toolsets/stdio/{resolve,requests}` (herkes), `…/stdio/catalog[/:id/{approve,reject}]` (admin).
Çalıştırma tarafı: `cmd/stdiorunner` (gVisor, non-root, digest'li image, oturum başına `internal` ağ) + `cmd/stdioegress`

**`foreignrunner` (v3.157)**: Legend `python` düğümünün sandbox'ı. `embassy/sandbox` paketi (Docker Engine istemcisi + sertleştirilmiş `Create`, `stdiorunner` ile **ortak**) üstünde çağrı başına tek konteyner; `NetworkMode: none`, etiket `agenttale.foreign-sandbox` (stdiorunner'ınki `agenttale.stdio-toolset` — biri ötekinin konteynerini süpüremez). Rotalar yalnız `/internal/foreign/{run,manifest}` (`INTERNAL_SERVICE_TOKEN`). Eşzamanlılık: genel 8 + cüzdan başına 2, aşımda 429. Docker erişimi `stdio-docker-proxy` üzerinden. Dağıtım: yalnız `microservices` profili (stdiorunner gibi). Kod/girdi loglanmaz.

**`foreignrunner` çok-runtime + credential (v3.158)**: runner artık runtime tablosuyla çalışır (`runtimes.go`): `python` (stok imaj, 256 MiB/64 PID, 10 sn) ve **`langflow`** (`FOREIGN_LANGFLOW_IMAGE` doluysa; `lfx` imajı, 1 GiB/128 PID/1 CPU, 60 sn, üst 120 sn). Langflow bootstrap'ı `lfx`'in kendi Component API'sini kullanır (`eval_custom_component_code` → `set` → `run`; tek düğümlük flow DEĞİL: `run_flow` çıktı bileşeni olmadan sonuç vermez). Girdi metnini bildirilen tipe çevirir (Data/DataFrame/Int/Bool/Message), bildirilmemiş alanları yok sayar. `/internal/foreign/manifest` yalnız etkin runtime'ları bildirir; üretimde imaj digest'siz ise runner başlamaz (`ValidateLangflowImage`). Credential'lar: `models.ForeignCredential` (cüzdan+ad benzersiz, `TOOLSET_ENCRYPTION_KEY` zarfı, değer yalnız yazılır), `GET/PUT/DELETE /api/v1/foreign-credentials[/:name]` (core-service öneki `/api/v1/foreign-credentials` → embassy) ve `POST /internal/foreign-credentials/resolve`. **Çözüm her zaman (çalıştıran cüzdan, ad)**; graf yalnız adı taşır, bu yüzden yayınlanmış/forklanmış bir workflow sahibinin sırrını taşımaz.
(netguard'lı çıkış proxy'si) + docker-socket-proxy. Güvenlik modeli: `docs/mimari/genel/SECURITY.md`; kurulum/doğrulama:
`docs/rehber/deploy/STDIO_GVISOR.md`. Frontend: `toolset_import_bar.dart` (çözümleme + onay isteme), `stdio_packages_panel.dart` (admin).


## Savunma Güncellemesi (27 Aralık 2026, rev `fc491a27` + P0/P1)

- **Denetim araması (v3.331):** `/audit` ve `/audit/export` `q` ile olay kodu, yapan, hash ve ref değerlerinde parça arar (`#12` = 12 numaralı kayıt); panel, okunur adı eşleşen olay kodlarını `q_types` ile gönderir. Panelde doğrulama sonucu imzasız bir rapor penceresidir, sunucuda saklanmaz.
- **FR-U4:** `POST /api/v1/audit/verify` artık kesinleşmiş zincir olaylarını (`AgreementProposed`, `AgreementAccepted`, `ReportAnchored`, `ReceiptConfirmed`, `ReportDisputed`) karşılaştırır; RPC/projeksiyon erişilemediğinde `partial: true` döner (`embassydb/audit_crosscheck.go`, `cmd/mcpbase/node_audit.go`).
- **NFR-X8:** Eş düğüm kimlik doğrulamasında 10 dakikada 5 başarısız deneme → 15 dakika HTTP 429 + `Retry-After` engeli (`embassyfed/server.go`).
- **FR-D6 (FR-D4 korunarak):** Alıcı teslimat yolunda (`onReportDeliver`) anlaşmaya bağlı şablon hash, format ve etkin boyut (`min(cond_max_bytes, tpl.MaxBytes)`) kontrolü.
- **FR-U1:** `POST /api/v1/audit/view` denetim ekranı açılışında tekil `AUDIT_VIEWED` yazar; `GET /api/v1/audit` salt okunur kalır.
- **FR-W5:** Ayarlarda yalnız desteklenen panel içi bildirim tercihleri açıktır; dış kanallar (`email`, `slack`, `webhook`, `mobile_push`) kapsam dışı olarak reddedilir. Tarayıcı bildirimi bu kanallardan değildir: cihaz başına açılır (v3.337).
- **Araç erişimi (`toolgate/catalog.go`):** `Confidential` araçlar her zaman engellidir; ilk içe aktarmada (`SyncService`/`ApplyImport`) seçilen diğer araçlar açık gelir; `ApproveServiceResync` yeni araçları kapalı ekler.
- **TLS & Sağlık (`gateway/edge.go`, `rbac.go`):** `TLS 1.2` minimum (`1.3` tercihli), `/health` ve `/api/v1/health` public.
- **Doğrulama:** `go_shared`, `go_mcpbase`, `go_embassyjobs`, `go_wmssim` exit 0; Flutter **478/478**; NFR-K1 (`linux/amd64`, `linux/arm64`, `windows/amd64`) OK. Kanıt: [KANIT_MATRISI.md](../../mimari/embassy/savunma/KANIT_MATRISI.md).
