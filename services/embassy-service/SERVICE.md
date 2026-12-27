# Embassy Service (araç köprüsü)

Eski adı MCPBridge. Klasör haritası: [`embassy/README.md`](embassy/README.md) · [`embassyjobs/README.md`](embassyjobs/README.md).

Kayıtlı HTTP API'leri MCP toolset'lerine çeviren yürütme köprüsü: `/mcp/:slug`
JSON-RPC 2.0 yüzeyi, OpenAPI import, şifreli credential saklama, per-toolset
kredi kotası + spend gate ve Legend adaptörü.

## Sahiplik
- Agent: `embassy-service-dev` (`.claude/agents/embassy-service-dev.md`)
- Takım: `backend-core-team` (`.claude/teams/agent-tale/backend-core-team.json`)
- Vault notu: `docs/vault/40-Servisler/Embassy-Servisi.md`

## Hızlı Bilgiler
- Dil: Go 1.25
- go.work'te mi: evet (`services/go.work` → `./embassy-service`)
- Modül yolu: `github.com/agenttale/embassy-service`
- Dosya sayısı: 20 `.go` dosyası — 15 kaynak + 5 test dosyası
  (`infer_test.go`, `metrics_test.go`, `quota_test.go`, `service_test.go`,
  `openapi/parse_test.go`)
- Paketler: `embassy/` (ana), `embassy/openapi/` (spec çevirici),
  `cmd/embassysvc/` (tek binary, :8086)
- Bağımlılıklar: `replace` ile 8 kardeş modül — `shared`, `agent-service`,
  `aipipeline-service`, `auth-service`, `core-service`, `guild-service`,
  `mcpbase-service`, `workspace-service`. Doğrudan kullanılanlar:
  `shared/pkg/{netguard,crypto,mcp,models,database,cache,middleware,chain,claude}`,
  ayrıca `mcpbase` ve `aipipeline` (yalnız `cmd/`'de, aşağıdaki bulguya bakın).

## Sorumluluklar
- `/mcp/:slug` JSON-RPC 2.0 yüzeyi (`mcp_handler.go`) — initialize / tools/list
  herkese açık published toolset'lerde, `tools/call` kimlik doğrulaması ister.
- Dışa giden tool yürütmesi (`executor.go`) — SSRF guard, boyut ve süre sınırı,
  audit log yazımı.
- Per-toolset kredi kotası (`quota.go`) ve spend gate (`spendgate.go`) —
  on-chain `chain.CreditsClient` veya `LocalSpendGate` DB ledger fallback.
- Credential'ların AES-GCM ile şifreli saklanması ve yalnız yürütme anında
  çözülmesi (`service.go` + `executor.go:applyAuth`).
- OpenAPI/Swagger 2.0 → MCP tool çevirisi (`openapi/parse.go`) ve well-known
  spec keşfi (`probe.go`), LLM ile şema çıkarımı (`infer.go`).
- Legend DAG node'larının çağırdığı adaptör (`legend_adapter.go`) ve toolset
  sağlık kontrolü (`validate.go`), metrikler (`metrics.go`).
- **`Kind:"embassy"` toolset'leri (E9 #13, `embassy_toolset.go`)**: her
  McpBase (elçilik düğümü) bir embassy toolset'iyle aynalanır
  (`ToolSet.McpBaseID`, unique). Yürütme `native_mcp` ile aynı yol
  (`callNativeMCP` — kota, spend gate, audit aynı); satırı yalnız McpBase
  kaydı yaratır/günceller/siler (`SyncBase`/`RemoveBase`, mcpbase'in
  `ToolSetSync` arayüzünü yapısal olarak karşılar). Düğüm token'ının tek
  kaynağı `ToolSet.CredentialEnc`. `/toolsets/:slug` üzerinden silme 409
  (`ErrManagedByBase`). Aynı sahip + aynı `mcp_url` ile daha önce import
  edilmiş bir `native_mcp` toolset'i **sahiplenilir** (slug/grant/geçmiş
  korunur) — katalogda çift kayıt kalmaz. Bölünmüş mod için
  `POST|DELETE /internal/embassy-sync[/:baseID]` (`embassy_sync_handler.go`,
  `InternalServiceAuth`); bugün iki ikili de in-process wire ediyor.
- **Tek istek kurucu (`openapi/request.go`)**: `openapi.BuildRequest` —
  executor ile on-prem düğüm (`mcpbase-service/cmd/mcpbase`) aynı saf
  fonksiyonu çağırır (path/query/body/required/auth applier); SSRF guard
  çağıranda kalır.

## Komutlar
```bash
cd services/embassy-service && go vet ./...
cd services/embassy-service && go test ./...
cd services/embassy-service && go test ./... -race
cd services/embassy-service && go test ./embassy/... -run TestExecutorQuotaGate -v
cd services/embassy-service && go run ./cmd/embassysvc   # standalone :8086
```
Bağımlılık eklerken **bare `go mod tidy` YASAK** — `go get <paket>@<sürüm>`
kullan, `cloud.google.com/go@v0.115.1` + `google.golang.org/genproto`
pinlerini doğrula, `go.sum`'ı kardeş modüllere kopyala.

## Denetim Durumu (Audit Status)
**Son denetim**: 2026-08-13 (v3.63 servis denetim turu)

| Kontrol | Sonuç | Not |
|---|---|---|
| `go vet ./...` | ✅ | Çıkış kodu 0, uyarı yok. |
| `go test ./...` | ✅ | `mcpbridge` 28.2s, `openapi` 5.7s, `cmd` test dosyası yok. **`-race` KOŞULMADI.** Windows'ta lokal olarak koştu — Smart App Control bu turda engellemedi. |
| Credential şifreleme / log sızıntısı yok | ⚠️ | Saklama ve serileştirme temiz; bir koşullu sızıntı yolu var (aşağıdaki B1). |
| Kota/spend-gate mantığı sağlam | ✅ | Kota outbound çağrıdan önce, spend'den önce; düşüm transactional. Bir yarış penceresi var (B2). |

### Doğrulanan güvenlik davranışları
- Her dışa giden çağrı `netguard` üzerinden: tool yürütmesi `guard.Do`
  (`executor.go:114`), spec indirme `guard.Fetch` (`service.go:226`), import'ta
  `base_url` önce `guard.Check` ile reddediliyor (`service.go:98`).
- Boyut/süre sınırları mevcut: upstream body 256 KiB, modele dönen metin
  10 000 karakter, JSON-RPC gövdesi 1 MiB, router gövde sınırı 2 MiB,
  HTTP client timeout 30s (executor) / 20s (spec fetch), sağlık taramasında
  toolset başına `context.WithTimeout` 2 dk.
- `models.ToolSet.CredentialEnc` ve `SpecJSON` alanları `json:"-"` — REST
  yanıtlarında şifreli metin bile dönmüyor (`shared/pkg/models/toolset.go:28,35`).
- Kod tabanının hiçbir yerinde credential veya `encKey` loglanmıyor; decrypt
  hatası yalnızca "credential decrypt failed (key changed?)" diyor.
- Kota reddi upstream'e hiç dokunmuyor ve kredi düşmüyor —
  `TestExecutorQuotaGate` bunu upstream hit sayacı + bakiye ile doğruluyor.
- OpenAPI çevirici `header`/`cookie` parametrelerini kasıtlı olarak atıyor
  (`openapi/parse.go:230`), böylece tool argümanından header enjeksiyonu yok.
- `buildRequest` şemada tanımlı olmayan argümanları query'ye yazmıyor
  (`executor.go:204`) — model uydurma `?admin=true` ekleyemiyor.

## Bilinen Boşluklar / Bulgular

**B1 — `api_key` + `query` yerleşiminde koşullu credential sızıntısı (en ciddi
bulgu).** `applyAuth`, `AuthLocation == "query"` olduğunda düz metin
credential'ı URL query string'ine yazıyor (`executor.go:257-260`). Transport
hatası olduğunda (timeout, DNS, TLS) `netguard.Guard.Do` Go'nun `*url.Error`
değerini olduğu gibi döndürüyor (`shared/pkg/netguard/netguard.go:114-116`) ve
bu hatanın `Error()` metni **tam URL'i, dolayısıyla credential'ı** içeriyor. Bu
metin iki yere gidiyor: `writeLog(... err.Error() ...)` ile `ToolCallLog.Error`
sütununa kalıcı yazılıyor (`executor.go:116`) ve
`mcp.TextResult("upstream call failed: "+err.Error(), true)` ile **çağırana**
dönüyor (`executor.go:117`). Çağıran toolset sahibi olmak zorunda değil — yani
published bir toolset'te bir üçüncü taraf, upstream'i zaman aşımına düşürerek
sahibin API anahtarını okuyabilir. Aynı desen `service.go:228`'deki spec
fetch hatasında da var ama orada URL kullanıcının kendi verdiği spec URL'i.
Önerilen düzeltme: `Do` hatasını çağırana/loga vermeden önce redakte etmek
(URL'i `req.URL.Redacted()` benzeri bir biçimle değiştirmek veya query
credential'ını maskelemek). Bu düzeltme kısmen `shared/pkg/netguard` sahibiyle
(`shared-platform-dev`) koordinasyon ister.

**B2 — Kota kontrolünde yarış penceresi.** `quotaExceeded` kullanılan krediyi
`ToolCallLog` üzerinden `SUM` ile okuyor (`quota.go:29`), ama satır ancak
çağrı tamamlandıktan sonra yazılıyor (`executor.go:143`). Aynı toolset'e
eşzamanlı N çağrı hepsi kotayı okuyup hepsi geçebilir; kota kilit veya
rezervasyon ile korunmuyor. Aşım, eşzamanlılık derecesi kadar (rate limiter
`mcp-call` dakikada 120 çağrıya izin veriyor). Kredi *kullanıcı bakiyesi*
tarafı güvende — `LocalSpendGate.Spend` satır kilitli transaction içinde ve
negatif bakiyeyi reddediyor; risk yalnızca toolset bütçe tavanının aşılması.

**B3 — `required` şema alanı yürütmede zorlanmıyor.** `openapi/parse.go` doğru
bir `required` listesi üretiyor (satır 260-263) ama `buildRequest` yalnızca
doldurulmamış `{path}` token'ını kontrol ediyor (`executor.go:179`). Eksik
zorunlu *query* parametresi veya yanlış tip (her değer `fmt.Sprintf("%v")` ile
yazılıyor) sunucu tarafında yakalanmıyor; istek upstream'e gidiyor, 4xx
dönüyor ve çağıran bu başarısız çağrı için ücretlendiriliyor (ücretlendirme
`statusCode < 500` koşuluyla yapılıyor). MCP istemcileri genelde şemaya göre
doğrular ama kötü niyetli bir istemci doğrulamaz. Dosya adı `validate.go`
yanıltıcı: o dosya parametre doğrulaması değil, periyodik sağlık probu içeriyor
— modülde şemaya karşı parametre doğrulaması yapan bir katman yok.

**B4 — `-race` bu turda koşulmadı.** B2'deki eşzamanlılık penceresi göz önüne
alındığında, `go test ./... -race` bir sonraki turda koşulmalı. Mevcut testler
tek iş parçacıklı olduğu için race detector'ın bu pencereyi zaten yakalaması
beklenmez; B2 için ayrı bir eşzamanlı test gerekir.

**B5 — Binary iki modülün yüzeyini birlikte servis ediyor.**
`cmd/embassysvc/main.go` yalnız mcpbridge'i değil, `mcpbase` rotalarını ve
`aipipeline.GeminiService`'i de kuruyor (satır 55-81). Modül sınırı açısından
meşru (cross-service iş mantığı importu değil, `cmd/` içinde wiring), ama
`mcpbase-service-dev`'in sahip olduğu bir yüzey bu modülün binary'sinde
yaşıyor — mcpbase rotalarında değişiklik bu modülün Dockerfile/deploy'unu da
etkiler. Ayrıca agent tanımındaki "connector entrypoint family" ifadesi güncel
değil: `cmd/` altında yalnızca `embassysvc` var.

**B6 — Spend, outbound çağrıdan *sonra* gerçekleşiyor (kasıtlı).**
`HasEnough` çağrıdan önce, `Spend` çağrıdan sonra
(`executor.go:125-136`) — 5xx ve transport hatalarında ücret alınmıyor.
Bakiye kontrolü ile düşüm arasında kalan pencerede bakiye başka bir yerden
tükenirse `Spend` başarısız oluyor; çağrı geri alınmıyor, satır
`spend_tx_ref="spend-failed"` ile işaretlenip mutabakata bırakılıyor ve
`GET /toolsets/:slug/calls?status=spend-failed` ile listelenebiliyor. Bu
bilinçli bir tasarım kararı ve dokümante edilmiş; bir kusur olarak değil,
mutabakat gerektiren bir operasyonel yük olarak kaydedildi.

## Sandbox runner'lar — `embassy/sandbox`, `cmd/foreignrunner` (v3.157-v3.158, 2026-10-27)

`embassy/sandbox`: Docker Engine istemcisi + sertleştirilmiş `Create` (stdiorunner ile ortak). `cmd/foreignrunner`:
Legend `python` düğümü ve içe aktarılan Langflow bileşenleri için çağrı başına tek seferlik, **ağsız** konteyner;
runtime tablosu `foreignrunner/runtimes.go`. Langflow runtime'ı `FOREIGN_LANGFLOW_IMAGE` ile açılır
(`docs/rehber/deploy/LFX_RUNNER.md`). Credential'lar: `embassy/foreign_credentials.go`. Komutlar:
`go test ./embassy/sandbox ./embassy/foreignrunner`; gerçek Docker: `DOCKER_INTEGRATION=1 go test ./embassy/foreignrunner -run Integration`
(+ `FOREIGN_LANGFLOW_IMAGE=agenttale/lfx-runner:dev` ile `LangflowIntegration`).

## Embassy işleri — `embassyjobs` + `cmd/embassyjobs` (E9 #17, 2026-10-20)

Kurumlar arası iş akışı (ADR `docs/mimari/rfc/zincir-federasyonu.md` §5). Aynı modülde,
ayrı paket + ayrı binary; `embassy/` paketinin içine dokunmaz, yalnız
`Executor.Call`'ı `LocalToolRunner` adaptörüyle çağırır (`cmd/embassyjobs/runner.go`).
Vault: `docs/vault/40-Servisler/Embassy-Isler.md`.

- **Binary:** `cmd/embassyjobs` — `embassy-jobs-tq` worker'ı (3 workflow + aktiviteler),
  outbox relay'i (`embassy.job.submit`), iç iş API'si `:8097` (`X-Wallet-Address`'e güvenir,
  yayımlanmaz) ve **ayrı dinleyicide** imzalı blob uç noktası `:8098` (`GET /v1/blobs/{id}`,
  sitelerarası tek rota). `-genkey <ver>` X25519 anahtarı üretip açık anahtarı yazar.
  Docker: `embassy-service/embassyjobs.Dockerfile`; compose bileşeni `embassyjobs` (opt-in, hiçbir profilde yok).
- **Workflow'lar:** `OutboundJobWorkflow` (`embassy-job-sub-<row>-<nonce>`) → createJob sonrası çocuk
  `OutboundWatchWorkflow` (`embassy-job-out-<jobId>`); `InboundJobWorkflow` (`embassy-job-in-<jobId>`,
  chainworker Dispatcher'ı adıyla başlatır: `chaintq.InboundJobWorkflowName`).
- **Zincir:** bütün yazımlar ve BlobFetch imzası `chain-tq`'da (`chaintq.Activities.CreateJob…CompleteJob`,
  `EmbassyNode`, `EmbassyLink`, `SignBlobFetch`); bu süreç cüzdan anahtarı tutmaz.
- **HTTP:** `POST/GET /api/v1/embassy/jobs`, `GET /api/v1/embassy/jobs/:id`, `POST …/:id/cancel`,
  operatör (admin): `POST …/:id/approve|reject`. Cüzdan yalnız kendi giden işlerini görür; gelen işler admin'e.
- **Gerekli env:** `USE_TEMPORAL=true`, `EMBASSY_JOBS_ADDRESS`, `EMBASSY_REGISTRY_ADDRESS`,
  `EMBASSY_NODE_ADDRESS` (açık adres), `EMBASSY_KEY_ENCRYPTION_KEY` (KEK — DB'de durmaz).
  Ayarlar: `EMBASSY_JOB_OPEN_TIMEOUT` (1sa), `EMBASSY_JOB_TIMEOUT` (24sa), `EMBASSY_APPROVAL_TIMEOUT` (24sa),
  `EMBASSY_INBOUND_TTL`, `EMBASSY_BLOB_TTL`, `EMBASSY_MAX_BLOB_BYTES`, `EMBASSY_BLOB_DIR` (MinIO yoksa).
- **Testler:** `embassyjobs/` — iki düğümlü simülasyon gerçek Temporal dev sunucusuna karşı
  (`testsuite.StartDevServer`, önbellekteki CLI; açılamazsa skip), sahte EmbassyJobs/Registry,
  gerçek şifreleme/blob/HTTP/Dispatcher; kayıtlı geçmişler `testdata/histories/` (replay testi).
  `EMBASSY_SKIP_DEVSERVER=1` simülasyonu atlar, `EMBASSY_DUMP_HISTORIES=1` geçmişleri yeniden yazar.
- **Denetim (2026-10-20):** `go build ./...`, `go vet ./embassyjobs/ ./cmd/embassyjobs/` temiz;
  `go test ./embassyjobs/` yeşil (aşağıdaki rapora bakın). `-race` koşulmadı.

### Link yönetimi, onay/politika, kötüye kullanım sınırları (E9 #18/#19, 2026-10-20)

Sözleşme: `docs/mimari/genel/EMBASSY_API.md` (Links / Inbound tool policy / Audit / Inbound limits).

- **Linkler (`links.go`):** `GET/POST /api/v1/embassy/links`, `POST …/links/:peer/{accept,counter,accept-counter,reject,revoke,grant,scope}`.
  Yazım `chaintq.LinkWorkflow` (embassy-jobs-tq, anahtarsız) → `chain-tq` link aktiviteleri (`chaintq/links.go`,
  tek deneme, tipli hata). Durum chainworker'ın **finalize olay aynası** `embassy_links`'ten okunur
  (`chaintq.RecordLinkEvents`, Dispatcher.OnLink); aktive olan her sürüm için bilinen listeler
  `embassy_link_scopes`'a (agreed ∪ grant) kopyalanır. Liste sözlüğü `embassy_scope_lists` (hash → liste).
  Karşı tarafın listesi operatörce girilir ve aynadaki pending hash ile birebir eşleşmezse `409 scope_mismatch` (zincire gidilmez).
- **Onay (#18):** `GET …/jobs?direction=in&state=waiting_approval` operatöre çözülmüş `call`'u (tool + args) istek başına
  mühürlü satırdan çözerek döner; `approve/reject {reason_code (vars. 5), note}`; politika `embassy_tool_policies`
  (`DBPolicy`: deny > peer > wildcard > operatör onayı); denetim `embassy_audit` (içeriksiz), `GET …/audit`.
- **Sınırlar (#19, `policy_db.go` `DBLimiter`):** fetch'ten önce link (zincir **ve** ayna) → boyut → `EMBASSY_LINK_RPM` /
  `EMBASSY_MAX_OPEN_PER_PEER` / `EMBASSY_MAX_OPEN_INBOUND` / `EMBASSY_PEER_BYTES_PER_HOUR` → reject(2); açık iş/bayt yalnız
  `admitted_at` olan satırları sayar. Worker `WorkerOptions` (`EMBASSY_JOBS_MAX_ACTIVITIES` / `_MAX_WORKFLOW_TASKS`).
  Blob uç noktası: `EMBASSY_BLOB_GUARD=memory|db|redis` (`blobguard.go`; replay fail-closed, rate limit in-process'e düşer).
- **Testler:** `links_policy_test.go` (politika önceliği tablo testi, ayna + sürümlü kapsam, hash doğrulama, REST yetki/
  cüzdan izolasyonu/çağrı görünürlüğü/içeriksiz denetim, limiter, blob guard'lar), `sim_links_test.go` (dev sunucuda:
  öner→yanlış liste 409→kabul→v1 kapsamı→auto politika işi; deny; rate limit fetch'siz reject(2); 200 düşmanca
  JobCreated yük testi + meşru gönderen hizmet alır).

## Düğüm kaydı — `embassyjobs/node.go` + `node_handler.go` (E9 #20, 2026-10-20)

API sözleşmesi: `docs/mimari/genel/EMBASSY_API.md` "## Node (#20)". Vault: `Embassy-Isler.md` "Düğüm kaydı".

- **HTTP (`:8097`, core-service arkasında):** `GET /api/v1/embassy/node` (oturumlu her cüzdan) ·
  operatör (`ADMIN_WALLETS`): `POST /node/register {displayName, blobEndpoint}`, `PUT /node`,
  `POST /node/rotate-key {compromised}`, `DELETE /node {confirm: <düğüm adresi>}`.
- **Zincir:** yazımlar `chaintq.RegistryWorkflow` (bu worker'ın kuyruğunda, `RegisterNodeWorkflows`) →
  `chain-tq`'da `RegistrySelf` (imzalayan = `EMBASSY_NODE_ADDRESS` mı?) + tek `Registry*` yazımı, yeniden
  denenmez. Okumalar anahtarsız RPC (`chain.EmbassyNodeReader`: kayıt, bakiye, gas fiyatı) — `MONAD_RPC_URL` şart.
- **İdempotent:** her yazım önce zinciri okur; yerel anahtar zincir yazımından ÖNCE kurulur, `chain+1` sürümlü
  yerel anahtar tekrar kullanılır; aktif kayıt + bizim anahtar = `converged` (tx yok).
- **Gas:** yazımdan önce `bakiye < gasPrice × gasLimit` ise `409 insufficient_gas` (anahtar kurulmaz, tx yok);
  RPC "insufficient funds" da aynı koda eşlenir. Eşikler `EMBASSY_GAS_LOW_WEI` / `EMBASSY_GAS_CRITICAL_WEI`.
- **Alarm:** `EMBASSY_KEY_CHECK_INTERVAL` (10 dk) zincirdeki anahtarı yereldekiyle karşılaştırır, uyuşmazlıkta
  yüksek sesle loglar (yalnız sürüm numaraları) ve `GET /node`'da `keyMismatch` gösterir.
- **Kayıt defteri:** `embassy_node_ops` (`models.EmbassyNodeOp`) — op, operatör, anahtar sürümü, tx, sonuç tipi.
- **Testler:** `embassyjobs/node_test.go` 16 test (sahte okuyucu/yazıcı + gerçek keyring/sqlite).
