# MCPBase Service

Müşterinin on-prem projelerini "elçilik" (MCP base) olarak kaydeden, MCP
handshake + OpenAPI fallback ile introspect eden ve N≥2 base üzerinde Case 1
(feature diff) / Case 2 (endpoint merge) çalıştıran servis; ayrıca on-prem
tarafta çalışan `pathfinder/` otomatik keşif motorunu (E9 #12'ye kadar adı
`discover/`) barındırır.

Klasör haritaları: [`cmd/mcpbase`](cmd/mcpbase/README.md) · [`embassy`](embassy/README.md) · [`gateway`](gateway/README.md) · [`toolgate`](toolgate/README.md) · [`mcpbase`](mcpbase/README.md) · [`pathfinder`](pathfinder/README.md).

## Sahiplik
- Agent: `mcpbase-service-dev` (`.claude/agents/mcpbase-service-dev.md`)
- Takım: `backend-core-team` (`.claude/teams/agent-tale/backend-core-team.json`)
- Vault notu: `docs/vault/40-Servisler/MCPBase-Servisi.md` (+ on-prem binary:
  `40-Servisler/MCPBase-Binary.md`, runner kavramı:
  `20-Kavramlar/Elcilik-Runner.md`)

## Hızlı Bilgiler
- Dil: Go (modül: `github.com/agenttale/mcpbase-service`, go 1.25.0)
- `services/go.work`'te mi: **evet**
- Dosya sayısı: 46 `.go` dosyası / 9.091 satır — `mcpbase/` 20, `embassy/` 15,
  `discover/` (bugün `pathfinder/`) 9, `cmd/mcpbase/` 2. Bunların 19'u `_test.go`. (Sayım
  2026-08-14; v3.63 denetimindeki 22 dosya/3.404 satır v3.64.1 + v3.65 ile
  büyüdü.)
- Bağımlılıklar (`replace` ile yerel): `shared`, `agent-service`,
  `aipipeline-service`, `auth-service`, `core-service`, `guild-service`,
  `embassy-service`, `workspace-service`.
  Kod düzeyinde fiilen kullanılanlar: `shared/pkg/{crypto,database,discovery,
  mcp,models,netguard,safego,claude,llm,middleware}` ve
  `embassy-service/mcpbridge/openapi` (yalnız leaf parser — mcpbridge servisi
  import edilmiyor). Dış: `robfig/cron/v3` (cron parse, hem `embassy/` hem
  `mcpbase/` tarafında).

## Sorumluluklar
- MCP base (elçilik) kayıt CRUD'u (`service.go`). **E9 #13**: her base
  `ToolSetSync` bridge arayüzü üzerinden bir `Kind:"embassy"` ToolSet'le
  aynalanır (`toolset_sync.go`; monolith ve embassysvc'de in-process
  `*embassy.Service`, bölünmüş mod için `HTTPToolSetSync` →
  `/internal/embassy-sync`). Düğüm token'ının tek kaynağı bağlı ToolSet'in
  `CredentialEnc`'i; `McpBase.AuthTokenEnc` legacy (yalnız sync yokken/başarısızken
  token kaybolmasın diye yazılır, yalnız göç kaynağı olarak okunur, kolon
  rollback için duruyor). Sync hatası kaydı düşürmez (`toolset_synced=false`,
  `/check` veya update'te yeniden denenir). Açılışta idempotent veri göçü:
  `BackfillToolSets` (her base'e toolset + legacy token taşıma + yetim toolset
  temizliği; ağ çağrısı yok).
- Araç listesi tek kopya: MCP kaynaklı profilde `profile_json` artık tool
  listesini tutmuyor (yalnız proje profili: ad/feature/spec); `GET
  /mcp-bases/:id` `profile.endpoints`'i bağlı toolset'in aktif ToolDef'lerinden
  yeniden kurar — yanıt şekli aynı, yeni alanlar (`toolset_slug`,
  `toolset_synced`) additive.
- Introspection: MCP `initialize` + `tools/list`, başarısızsa well-known
  OpenAPI yollarının SSRF-korumalı probe'u (`introspect.go`).
- Sağlık/liveness probe'u: `POST /mcp-bases/:id/check` → `last_status`
  (`online`/`offline`/`unknown`) + `profile_json` cache.
- On-prem otomatik keşif motoru **Pathfinder** (`pathfinder/`): Docker
  konteynerleri, proje dizini spec dosyaları, opt-in CIDR ağ taraması →
  `discovery.Candidate` listesi. Elçilikte `pathfinder_discover` MCP tool'u
  (eski ad `discover_services` alias), env `PATHFINDER_*` (eski `DISCOVER_*`
  fallback), platformda `POST /mcp-bases/:id/discover` + alias `/pathfinder`.
  Tüm giden istekler `netguard` `Do`/`DoResponse`/`DialContext` üstünden.
  Kavram: `docs/vault/20-Kavramlar/Auto-Discovery.md`.
- Case yürütücüleri: Case 1 (feature diff) ve Case 2 (endpoint merge), LLM
  üzerinden, asenkron (`case1_executor.go`, `case2_executor.go`).
- Opsiyonel on-chain attestation: başarılı bir run'ın output hash'ini zincire
  yazma (`AttestRun`) — hiçbir zaman yürütmeyi bloklamaz.
- On-prem elçilik runner'ı (`embassy/`): assignment senkronu, yerel LLM ile
  tool-use koşusu, cron zamanlaması, operatör onay yüzeyi ve onaylı raporların
  platforma teslimi (aşağıda).

## `embassy/` — on-prem runner paketi (v3.64.1, zamanlama v3.65)

Bu paket platform sürecinde değil, müşterinin çalıştırdığı `cmd/mcpbase`
binary'sinde koşar. Opt-in: üç `PLATFORM_*` env'i birden dolu olmadıkça
(`Config.Enabled`) hiç başlamaz ve binary v3.64.1 öncesiyle birebir aynı
davranır. Kavramsal anlatım: `docs/vault/20-Kavramlar/Elcilik-Runner.md`.

| Dosya | İçerik |
|---|---|
| `types.go` | `Assignment` / `Report` / `ToolCall` + `ReportState` durum makinesi sabitleri (`pending_approval → approved → delivering → delivered`, yan dallar `rejected`/`dead`) |
| `store.go` | `FileStore` — `assignments.json` + `reports/<uid>.json`, temp+fsync+rename ile atomik yazım (DB yok) |
| `runner.go` | Yerel tool-use döngüsü (`RunAssignment`), elçiliğin kendi MCP handler'ını in-process çağırır; `SyncLoop` + `syncOnce` |
| `schedule.go` | `ScheduleLoop` / `tickSchedule` / `mergeAssignments` / `cronParser` (5 alanlı, saniyesiz) |
| `deliver.go` | `Deliverer` outbox pump — 30s'den 30dk'ya üstel backoff + ±%20 jitter, 12 denemede dead-letter |
| `admin.go` | `AdminHandler` — `POST /admin/mcp` operatör yüzeyi, 8 tool (aşağıda) |
| `client.go` | `PlatformClient` — API-key'li outbound sync/submit istemcisi |
| `config.go` | `ConfigFromEnv` + `Enabled`/`AdminEnabled`/`MaskedAPIKey` ve default sabitleri |

`AdminHandler` tool'ları: `list_reports` · `get_report` · `approve_report` ·
`reject_report` · `retry_report` · `run_assignment` · `runner_status` ·
`list_assignments`. Bilerek `/mcp`'den **ayrı** bir `mcp.Handler` ve ayrı token
— platformun introspect ettiği listede asla görünmezler.

### Runner env (`config.go`)

| Env | Varsayılan | Amaç |
|---|---|---|
| `EMBASSY_AGREEMENT_RUNNER` | B profillerinde `true`, diğerlerinde kapalı | Yerel modelle platformdan bağımsız anlaşma çalıştırma ve rapor teslimi |
| `EMBASSY_REQUESTER_ONLY` | A profillerinde `true`, diğerlerinde kapalı | Yerel çalıştırıcı kullanmaz. Yetkili atama ve çalıştırma listelerinde `executionEnabled=false` döner. Platform veya anlaşma çalıştırıcısıyla birlikte etkinleştirilemez. |
| `PLATFORM_BASE_URL` | — | Platform API kökü. Senkron için üç platform değeri birlikte gerekir. |
| `PLATFORM_API_KEY` | — | `read:assignments` + `submit:report` scope'lu `agst_` key |
| `PLATFORM_BASE_ID` | — | Bu elçiliğin platformdaki McpBase id'si |
| `STATE_DIR` | `./mcpbase-state` | Assignment/rapor dosya deposu |
| `SYNC_INTERVAL` | `5m` | Assignment senkron aralığı |
| `SCHEDULE_TICK` | `30s` | Vakti gelen assignment taraması (cron dakika çözünürlüklü olduğu için dakika-altı) |
| `LLM_PROVIDER` / `LLM_BASE_URL` / `LLM_MODEL` / `LLM_API_KEY` | — | Yerel model; `shared/pkg/llm.FromEnv` |
| `MAX_TOOL_TURNS` | `5` | Koşu başına tool-use turu |
| `MCP_ADMIN_TOKEN` | — | Boşsa `/admin/mcp` kapalıdır. Paneldeki Officer onayı bağımsızdır. |
| `RUNNER_AUTO_APPROVE` | `false` | `"true"` yerel onayı atlar — tehlikeli, bilerek kapalı |
| `RUNNER_MAX_CONCURRENT` | `1` | İleride eşzamanlı koşular için ayrılmış |

Geçersiz/negatif değerler sessizce default'a düşer (`envInt`/`envDuration`).
Sırlar yalnız bellekte tutulur; `/health` ve loglar `MaskedAPIKey()` ile
sadece prefix gösterir.

## Komutlar
```bash
cd services/mcpbase-service && go vet ./...
cd services/mcpbase-service && go test ./...
cd services/mcpbase-service && go test ./... -race
cd services/mcpbase-service && go test ./mcpbase/... -run TestRunCase1SuccessAndCredits -v
```
- **Bare `go mod tidy` YASAK** — `cloud.google.com/go@v0.115.1` +
  `google.golang.org/genproto` pinlerini düşürür. `go get <paket>@<sürüm>`
  kullan, pinleri doğrula, `go.sum`'ı kardeş modüllere kopyala.
- Lokal `go test` Windows Smart App Control'e takılabilir; alternatif
  `golang:1.25` Docker veya CI.

## Denetim Durumu (Audit Status)
**Son denetim**: 2026-08-13 (v3.63 servis denetim turu) — `embassy/` paketi o
tarihte henüz yoktu, aşağıdaki tablo onu **kapsamıyor**.

| Kontrol | Sonuç | Not |
|---|---|---|
| `go vet ./...` | ✅ | Exit 0, hiç teşhis yok. Windows'ta lokal koşuldu. |
| `go test ./...` | ✅ | `discover` ok (20,5s), `mcpbase` ok (36,4s), `cmd/mcpbase` test dosyası yok. **`-race` KOŞULMADI.** |
| ApproveTool onay kapısı bypass edilemiyor | ⚠️ **Bu modülde böyle bir kapı yok** | `ApproveTool` `embassy-service`'te (`mcpbridge/infer.go:253`). Ayrıntı aşağıda. |

## Bilinen Boşluklar / Bulgular

### 1. `ApproveTool` bu modüle ait değil — sahiplik dokümanı eski
Agent tanımı (`.claude/agents/mcpbase-service-dev.md:39`), takım dosyası
(`backend-core-team.json:62`) ve `AGENTS.md:250` `ApproveTool` HITL kapısını bu
modülün "temel invariant"ı olarak gösteriyor. Kaynakta bu modülde `approve`
geçen **tek bir satır bile yok**. Gerçek yer: `services/embassy-service/
mcpbridge/infer.go:253` + `handler.go:148` + `router.go:30`.

Bu, servisin `casebridge`/connector-tunnel yığınından "elçilik" modeline
geçmesiyle oluşmuş bir doküman kayması (bkz. `service.go` paket yorumu:
"no WS tunnel, no A/B bridge pair, **no consensus gate**"). `router.go:6-7` de
aynı şeyi açıkça yazıyor.

### 2. Buna karşılık, insan onayı fiilen korunuyor — ama farklı bir mekanizmayla
Keşif sonucu hiçbir şey otomatik kaydedilmiyor:
- `POST /mcp-bases/:id/discover` → `Service.Discover` yalnız
  `[]discovery.Candidate` **döndürür**; hiçbir yazma yapmaz.
- `models.McpBase` yaratan tek yol `Service.CreateBase`, o da yalnız
  `POST /mcp-bases` handler'ından çağrılıyor.
- `discovery.Candidate.Suggested` sadece bir **öneri** alanı ("mcp_base" |
  "toolset"), yürütmeyi yönlendirmiyor.

Yani kapı "pending→approve" değil, "auto-register yok" biçiminde.
**Kapandı (E9 #12, 2026-10-20):** `TestDiscover_NeverWritesToDB`
(`mcpbase/discover_test.go`) Discover sırasında GORM create/update/delete/raw
callback'lerine hiç uğranmadığını ve `mcp_bases` satır sayısının değişmediğini
doğruluyor.

### 3. `discover/engine.go:167` — korumasız liveness GET'i — **KAPANDI (E9 #12, 2026-10-20)**
Düzeltme: liveness ve OpenAPI adımları artık `guard.Do` (redirect yeniden
kontrolü + dial anında doğrulanan IP'ye sabitleme), TCP sweep
`guard.DialContext`. Regresyon testleri `pathfinder/ssrf_test.go`; test için
`netguard.Guard.WithLookup` (katkısal test dikişi) eklendi. Orijinal bulgu:
Probe zincirinin 3. adımı:
```go
if e.guard.Check(baseURL) == nil {
    if resp, err := e.http.Get(baseURL); err == nil {
```
`guard.Check` yalnız ilk URL'i doğruluyor; ardından **ham** `e.http` client'ı
kullanılıyor. `guard.Fetch`/`guard.Do` ise `guardedClient` üzerinden
`CheckRedirect` kuruyor (`shared/pkg/netguard/netguard.go:167-168`). Sonuç:
bu tek çağrıda redirect'ler doğrulanmıyor ve `Check` ile `Get` arasında DNS
yeniden çözüldüğü için TOCTOU açığı var.

Etki sınırlı — bu kod on-prem embassy binary'sinde, operatörün açıkça
opt-in ettiği CIDR/Docker aralıklarında çalışıyor ve dönen tek şey
`Kind: "http"` etiketi. Yine de modülün "her probe netguard'dan geçer"
kuralının tek istisnası. Düzeltme küçük: `e.guard.Do(e.http, req, smallLimit)`.
(2026-08-13 denetiminde salt-okunur olduğu için düzeltilmemişti; E9 #12'de
düzeltildi.)

### 4. Test süreleri şüpheli derecede uzun
`mcpbase` 36,4s, `discover` 20,5s. Muhtemel sebep: erişilemeyen host'lara
yapılan probe'ların gerçek timeout'lara (`http.Client{Timeout: 15s}`,
`dialTimeout 2s`) takılması. Test başına timeout enjekte edilebilir olsaydı
paket saniyeler içinde koşardı. Ölçülmedi, yalnız gözlem.

### 5. Örtülmeyen probe hata modları
Mevcut testler MCP başarısı, OpenAPI fallback, ikisinin de erişilemez olması ve
SSRF bloğunu kapsıyor (`TestProbe_SSRFBlocked`). E9 #12 ile dahili adrese
redirect ve DNS rebinding eklendi (`pathfinder/ssrf_test.go`). Hâlâ
kapsanmayanlar: boyut limitini aşan gövde, bozuk JSON, geçerli-ama-boş tool
listesi, yavaş/asılı sunucu.

### 6. Küçük notlar
- `models.McpBase` ve `models.CaseRun` `shared/testutil/db.go` `AutoMigrate`
  listesinde mevcut (satır 87-88) — bu kural karşılanıyor. ✅
- Loglarda credential veya tam probe gövdesi yok; `cmd/mcpbase/main.go`
  yalnız isim/tool sayısı/upstream logluyor. ✅
- `LastStatus` tek bir probe sonucuyla doğrudan `online`/`offline` yazılıyor
  (`service.go:224-232`) — **histerezis yok**. Health-check flapping'e karşı
  agent tanımının istediği koruma henüz uygulanmamış. Şu an check'ler manuel
  (operatör tetikliyor), zamanlanmış bir scheduler yok; otomatik periyodik
  kontrol eklenirse histerezis şart olacak.
