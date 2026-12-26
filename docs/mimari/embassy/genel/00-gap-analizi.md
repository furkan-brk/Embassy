# Embassy — mevcut kod ↔ Nihai Plan gap analizi

**Kaynak:** `docs/mimari/embassy/genel/EMBASSY_NIHAI_PLAN.md` v1.1 (3 Kas 2026) + ADR-K01..K03.

**Sürümler:**
- İlk analiz: develop @ `71c3507e`, 6 Kasım 2026. Kod okunarak çıkarıldı, test koşulmadı; ClickUp'taki "Gap analizi" görevinin metni.
- Güncelleme: develop @ `d6602203`, 24 Kasım 2026. #116–#121 birleştikten sonra, bkz. §5.

Plan v1.1 notu (§0) "gap analizi bitene kadar yeni modül açılmasın" diyor. Bu belge o analizdir; her EPIC açıklamasının "Mevcut durum" bölümü buradan beslenir. Sonucunda verilen kararlar ADR-K13 (yerleşim + veritabanı) ve ADR-K14 (onay kimliği) olarak kayda geçti.

## 1. Bugün Embassy'yi oluşturan üç parça

| Parça | Yer | Ne yapıyor | Plandaki karşılığı |
|---|---|---|---|
| Platform köprüsü | `services/embassy-service/embassy/` (~7.000 satır) | OpenAPI → MCP toolset, `/mcp/:slug`, SSRF korumalı executor, kota/harcama, grant (`authority.go`), `Kind:"embassy"` aynalama | EPIC 4 (MCP) büyük ölçüde |
| Federasyon işçisi | `services/embassy-service/embassyjobs/` (~4.100 satır kaynak) + `shared/pkg/{chain,chaintq,embassyblob,embassycrypto}` | Düğüm kaydı / anahtar rotasyonu, link / grant, uzak iş (outbound / inbound Temporal workflow), imzalı blob ucu, audit tablosu | EPIC 2, EPIC 5 F-FED-11..17, EPIC 7 zarf şifreleme |
| On-prem düğüm | `services/mcpbase-service/` (`cmd/mcpbase`, `embassy/`, `pathfinder/`, ~5.900 satır) | Proje toolset'ini MCP ile sunar, platformdan atama çeker, yerel LLM ile çalıştırır, operatör onayı (admin MCP), rapor outbox'ı, keşif | EPIC 6 runner / scheduler, EPIC 7 kuyruk / outbox, F-MCP-08, F-GW-09 |

**En büyük boşluk:** Faz 1 anlaşma katmanı. Şablon, termsHash, propose / accept, `EmbassyAgreements.sol`, Officer EIP-712 imzası, anchor, doğrulayıcı (JSON Schema + egress / PII) ve hash zincirli audit kodda yok.

## 2. Mimari uyumsuzluklar (karara bağlandı)

| Konu | Plan | Kod (6 Kas) | Karar |
|---|---|---|---|
| Depolama | SQLite + 20 tablo (§4) | Federasyon işçisi Postgres/GORM (`EmbassyJob`, `EmbassyLink`, `EmbassyAudit`, `EmbassyNodeKey`); on-prem düğüm veritabanısız dosya deposu (`mcpbase-service/embassy/store.go` `NewFileStore`, atomik `writeJSONAtomic`); SQLite yalnız test bağımlılığı | **ADR-K13:** Postgres/GORM kalır, sürümlü SQL migration |
| Modül yerleşimi | `services/embassy-node` + `ports` paketi (§3.4) | İki servise bölünmüş (embassyjobs platformda, runner mcpbase'de) | **ADR-K13:** mevcut servisler genişler; `ports` → `shared/pkg/embassyports` |
| Anahtar yönetimi | Tek KeyringVault (Argon2id KEK) | X25519 anahtarları `embassycrypto.Keyring` + `EMBASSY_KEY_ENCRYPTION_KEY` ile mühürlü (`SealPrivateKey`); cüzdan anahtarı ayrı chain worker'da (`chaintq`, `.env.chain`) | **ADR-K18:** düğümde tek `keyring.Vault` (F-STO-05, v3.210–v3.211); platform işçisi env ile mühürlü kalır |
| Onay kimliği | Officer EIP-191 / EIP-712 imzası | Inbound iş onayı `ADMIN_WALLETS` operatörü (`embassyjobs/handler.go`); rapor onayı `MCP_ADMIN_TOKEN` ile admin MCP aracı (`approveReport`); imza yok | **ADR-K14:** kademeli geçiş |

## 3. F-kodu → durum (6 Kasım 2026)

Durum: **VAR** = kod var, kabul kriterine yakın · **KISMEN** · **YOK**.

| EPIC | VAR | KISMEN | YOK |
|---|---|---|---|
| 0 Temel | F-FND-06 (CI + lisans kapısı v3.89b) | F-FND-03 config, F-FND-05 JCS (`chain/embassy_jobs.go`), F-FND-08 (`mcpbase1/2` + `federation` profili) | F-FND-01 yeni iskelet, F-FND-02 ports, F-FND-04 redaction testi, F-FND-07 WMS sim |
| 1 Depolama | F-STO-04 FileStore + BlobStore | F-STO-03 repo (GORM), F-STO-05 keyring, F-STO-10 blob TTL | F-STO-01/02 SQLite, F-STO-06..09 hash zincirli audit, F-STO-11 yedek |
| 2 Blockchain | F-CHN-02 worker (`chaintq`), F-CHN-04 listener, F-CHN-07 `EmbassyJobs.sol` + 2 test dosyası | F-CHN-01 Registry v1 (owner / officer yok), F-CHN-03 binding'ler, F-CHN-05, F-CHN-06 | F-CHN-08 yerel Hardhat profili, F-CHN-09 `EmbassyAgreements.sol` + `shared/pkg/eip712` |
| 3 Gateway | F-GW-02 nonce + personal_sign + JWT (auth-service) | F-GW-01 (APISIX edge), F-GW-03 (yalnız admin / operator ayrımı), F-GW-04, F-GW-09 (admin MCP var, CLI yok) | F-GW-05 audit SSE, F-GW-06 health monitor, F-GW-07 hata kataloğu, F-GW-08 node init sihirbazı, F-GW-10 FCM |
| 4 MCP | F-MCP-01 (`netguard`), F-MCP-02 (`openapi/parse.go`), F-MCP-04, F-MCP-06 (`mcp_handler.go`), F-MCP-08 (`pathfinder/`) | F-MCP-03 (veri sınıfı / Confidential yok), F-MCP-05, F-MCP-07 (trace digest yok) | — |
| 5 Federasyon | F-FED-12 link, F-FED-13 grant, F-FED-14/15 uzak iş, F-FED-16 blob ucu | F-FED-11 dizin (adres araması var, listeleme yok), F-FED-17 | F-FED-01..10 (peer REST, pairing, şablon, anlaşma) |
| 6 Çalıştırma | F-EXE-03 runner, F-EXE-04 cron | F-EXE-01 LLM (`shared/pkg/llm`), F-EXE-02 bağlama (atama var, dry-run yok), F-EXE-10 Lore | F-EXE-05/06 doğrulayıcı + egress, F-EXE-07 onarım, F-EXE-08, F-EXE-09, F-EXE-11 |
| 7 Onay / Teslim | F-DLV-04 zarf (`embassycrypto/envelope.go`), F-DLV-06 outbox (`deliver.go`, `shared/pkg/outbox`) | F-DLV-01 kuyruk (admin MCP), F-DLV-03, F-DLV-08 | F-DLV-02 imza doğrulama, F-DLV-05, F-DLV-07 inbound rapor doğrulama, F-DLV-09 |
| 8 Web UI | F-UI-16 Links & Jobs, F-UI-06 MCP tools | F-UI-01/02/03 (Agent Tale web içinde), F-UI-07, F-UI-12, F-UI-13 | F-UI-04, F-UI-08..11, F-UI-14, F-UI-15, F-UI-17..20 |
| 9 Mobil | — | — | Kapsamdan çıkarıldı (26 Aralık 2026) |
| 10 Test / Değ. | — | F-TST-01 (`federation` profili), TUI federasyon testleri | geri kalanı |

Not: TUI tarafında federasyon konsolu var (`apps/tui/src/ui/federation.rs`, `apps/tui/src/api/embassy.rs`); plan UC-24'ü GELECEK sayıyor, bu kod "temel admin console var" maddesini karşılıyor.

## 4. Öneri (6 Kasım) ve sonucu

Öneri: yeni modül açmadan önce §2'deki dört maddeyi F-FND-09 kapsamında ADR'ye bağla. Önerilenler: Postgres kalsın, SQLite "tek düğüm demo" profili olarak değerlendirilsin, runner mcpbase'de kalsın, ports paketi mevcut arayüzleri adlandırarak başlasın.

**Sonuç (24 Kas):** öneri ADR-K13 ve ADR-K14 olarak kabul edildi (S0 varsayılan kuralı).

## 5. Güncelleme — 24 Kasım 2026 (develop @ `d6602203` + dalga 1)

6 Kasım'dan bu yana değişen F-kodları. Ayrıntılı "yapılan / eksik / koşulmadı" her görevin ClickUp yorumunda.

| F-kodu | 6 Kas | 24 Kas | Nerede |
|---|---|---|---|
| F-FND-01 iskelet | YOK | KISMEN — ADR-K13, `Taskfile.yml`, `dev/embassy/.env.example`, `main_embassy.dart`; ekip onayı (2 onay) yok | dalga 1 |
| F-FND-03 yapılandırma | KISMEN | VAR — düğüm için `EMBASSY_CONFIG` YAML, env > YAML > varsayılan, sırlar reddedilir; platform işçisi (`embassysvc`, `embassyjobs`) yalnız env (bilinçli: ortak `shared/pkg/config`) | dalga 1 |
| F-FND-04 log | KISMEN | VAR — `shared/pkg/elog`, sentinel testi | dalga 1 |
| F-FND-05 kanonik form | KISMEN | VAR — `shared/pkg/canon` + `cryptox`, Go / JS / Dart vektörleri | dalga 1 |
| F-FND-06 CI | VAR | VAR+ — coverage tabanı, slither job'u, ADR-K03 kuralları, NOTICES + `/licenses/` | dalga 1 |
| F-FND-07 WMS sim | YOK | VAR — Go stdlib, OAS 3.1, sahte PII, 200 sentinel | #116, #121, dalga 1 |
| F-FND-08 iki düğüm | KISMEN | KISMEN+ — `embassy-two-node` render profili, dev CA, TLS; canlı kalkış denenmedi | #121, dalga 1 |
| F-FND-09 ADR'ler | KISMEN | VAR — ADR-K04..K18 (K15–K17 ve K18 1 Ara 2026’da S0 kuralıyla kabul) | dalga 1, EPIC 0 kapanışı |
| F-GW-01..10 gateway | YOK / KISMEN | KISMEN — `mcpbase-service/gateway` + binary bağlantısı; zincir rolü, KeyringVault, hash audit bekliyor | #117, #119, #120 |
| F-EXE-01 LLM | KISMEN | KISMEN+ — `FromNodeEnv` bulut kapısı | #116, #119, #121 |
| F-EXE-05 doğrulayıcı | YOK | KISMEN — JSON Schema 2020-12 + CSV | #116, #121 |
| F-EXE-07 onarım | YOK | KISMEN — tek onarım, başarısız rapor onaylanamaz | #116, #121 |
| F-MCP-02 OpenAPI | VAR | VAR — wms-sim spec içe aktarma testi | dalga 1 |

Hâlâ en büyük boşluk aynı: anlaşma katmanı (EPIC 5 F-FED-01..10, F-CHN-09), Officer imzası (F-DLV-02), hash zincirli audit (F-STO-06..09) ve KeyringVault (F-STO-05). Dalga 2–5 planı bunları sırayla ele alıyor.

## 6. Güncelleme — 25 Kasım 2026 (dalga 3, zincir)

| F-kodu | Önce | 25 Kas | Nerede |
|---|---|---|---|
| F-CHN-01 Registry v2 | KISMEN (v1) | VAR (kod + test) — owner imzalı `register`, `setOfficer`, `freezeNode`, `ownerOf` / `isOfficer` / `ownerNonce` / `frozen`; testnet deploy yok | `contracts/contracts/EmbassyRegistry.sol` |
| F-CHN-09 EmbassyAgreements | YOK | VAR (kod + test) — propose / accept / reject / cancel / requestCancellation, anchorReport (officer onayı zincirde), confirmReceipt, disputeReport, anchorAuditHead; `eip712.json` vektörleri; testnet deploy yok | `EmbassyAgreements.sol`, `shared/pkg/eip712` |
| F-CHN-03 istemciler | KISMEN | VAR — Registry v2 + Agreements istemcileri, typed revert'ler, Hardhat düğümüne karşı entegrasyon testi | `shared/pkg/chain` |
| F-CHN-04 dinleyici | VAR (Jobs) | VAR+ — Registry v2 + Agreements olayları `embassy_chain_*` okuma modeline tam bir kez, event bus; Monad testnet testi yok | `chaintq/projection.go`, migration `0002` |
| F-CHN-02 imzacı | VAR | VAR+ — `estimateGas × 1.2`, kesin gönderilmemiş işlemde 3 yeniden deneme, virgülle ayrılmış yedek RPC; 100 tx ölçümü yok | `chain/embassy_errors.go`, `chain/send.go` |
| F-CHN-06 deploy | KISMEN | KISMEN+ — üç kontrat, `deployments/<ağ>.json` + geçmiş, isteğe bağlı verify, smoke; testnet koşusu yok | `contracts/scripts/deploy-embassy.js` |
| F-GW-03 roller | KISMEN | KISMEN+ — `RegistryChainRoles` rolleri kesinleşmiş blokta kontrattan okuyor | `mcpbase-service/gateway/chainroles.go` |

## 7. Güncelleme — 25 Kasım 2026 (dalga 4, MCP araç katmanı)

| F-kodu | Önce | 25 Kas | Nerede |
|---|---|---|---|
| F-MCP-01 SSRF | VAR | VAR+ — 27 negatif vaka, rebinding, yönlendirme kapalı mod (düğümde varsayılan), sayısal IP yazımları reddi | `shared/pkg/netguard` |
| F-MCP-02 içe aktarma | VAR | VAR+ — 10 MiB sınırı (fazlası reddedilir), atlananlar raporu, WMS sim spec'i | `mcpbase-service/toolgate/importer.go` |
| F-MCP-03 katalog | KISMEN | VAR — üç sınıf, ajan bayrağı, Confidential varsayılan red, onay bekleyen resync farkı | `toolgate/catalog.go` |
| F-MCP-04 yürütücü | VAR | VAR+ — 10 sn / 30 sn, guard'lı ve yönlendirmesiz, 2 KiB hata gövdesi, kimlik bilgisi redaksiyonu; keyring deposu hazır, bağlı değil | `toolgate/executor.go`, `credentials.go` |
| F-MCP-05 test aracı | KISMEN | VAR — 2 KiB maskeli önizleme, kalıcılık yok (sentinel testi), Confidential onayı | `toolgate/preview.go` |
| F-MCP-06 MCP sunucusu | KISMEN | VAR — resmi SDK, 2025-06-18 müzakeresi, bearer 401; MCP Inspector koşulmadı | `toolgate/server.go`, `cmd/mcpbase` |

## 8. Güncelleme — 1 Aralık 2026 (EPIC 2 kapanış turu)

| F-kodu | Önce | 1 Ara | Nerede |
|---|---|---|---|
| F-CHN-02 imzacı | VAR+ | VAR — düğümde tek dispatcher, FIFO, aynı anda tek gönderim; başarısız görev yeniden istenince kuyruğa döner. 100 tx p95 yalnız Hardhat'te | `chaintq/anchor_port.go`, `embassydb/chain_tasks.go` |
| F-CHN-05 portlar | KISMEN | VAR — düğümün anlaşma/anchor/alındı/itiraz yazımları `IChainAnchorService` üzerinden; `IChainCheckpoints`, `IChainRegistry`, `IFinalizedEvents` gerçek adaptörler; OfficerSet → `embassy_officers_and_roles` (migration `0006`) | `embassyfed/chaintasks.go`, `cmd/mcpbase/node_fed.go`, `chaintq/projection.go` |
| F-CHN-07 Jobs ↔ Registry v2 | VAR | VAR+ — dondurulmuş düğüm regresyon testleri | `contracts/test/EmbassyJobs.*.test.js` |
| F-CHN-08 yerel zincir | KISMEN | VAR — `hardhat` servisi kurar + adresleri paylaşılan volume'a yayımlar; `EMBASSY_CHAIN=local\|monad`, `EMBASSY_CONTRACTS_FILE` | `contracts/scripts/deploy-embassy-local.js`, `cmd/mcpbase/chainenv.go` |
| F-CHN-06 deploy | KISMEN+ | KISMEN+ — smoke'ta yeniden kayıt; **Monad testnet deploy'u koşulmadı** | `contracts/scripts/smoke-embassy.js` |

## 9. Güncelleme — 1 Aralık 2026 (EPIC 4 kapanışı, MCP araç katmanı)

| F-kodu | Önce | 1 Ara | Nerede |
|---|---|---|---|
| F-MCP-01 SSRF | VAR+ | TAMAM — düğüm guard'ı katı: `ALLOWED_TOOL_CIDRS` (+ açılışta upstream adresleri) dışına, açık adres dahil, hiç bağlanmaz; her ret `netguard.ErrBlocked`; `WithBodyLimitError` taşan gövdeyi keserek değil hatayla reddeder | `shared/pkg/netguard` |
| F-MCP-02 içe aktarma | VAR+ | TAMAM — dosya yükleme (multipart, 10 MiB; rota gövde sınırı 15 MiB), `base_uri` SSRF kontrolü, parse hatasında satır/sütun (`SPEC_PARSE` + `detail`), işlem seçimi | `toolgate/gate.go`, `importer.go`, `gateway/router.go` |
| F-MCP-03 katalog | VAR | TAMAM — çok servis (servis başına base URL, spec hash, önek `<servis>__`), gerçek önizleme (onaya kadar yazılmaz), servis kapsamlı resync, açıklama farkı, `TOOLS_IMPORTED` / `TOOLS_RESYNCED` / `TOOL_CLASSIFIED`, v1 dosya göçü | `toolgate/catalog.go` |
| F-MCP-04 yürütücü | VAR+ | TAMAM — servis başına yürütücü ve keyring'de mühürlü kimlik bilgisi, `PUT /api/v1/mcp/services/{id}/auth` (yazma-tek-yönlü, `SERVICE_AUTH_SET`); tipli hatalar (SSRF / zaman aşımı / upstream) | `toolgate/gate.go`, `executor.go` |
| F-MCP-05 test aracı | VAR | TAMAM — argümanlar şemaya karşı doğrulanır (upstream çağrılmaz), durum + gecikme, `TOOL_TESTED{tool, arg_hash, status, latency_ms}` | `toolgate/preview.go` |
| F-MCP-06 MCP sunucusu | VAR | TAMAM — MCP Inspector 2.17.0 (CLI) bağlandı: 2025-06-18, tools/list, tools/call, ping, token'sız 401 (`dev/embassy/verify/mcp_inspector.sh`) | `toolgate/server.go` |
| F-MCP-07 CallTool | EKSİK | TAMAM — `toolgate.Caller` (`IMCPToolCaller`), her çağrıda `embassy.ScopeVerifier` (`IToolScopeVerifier`; anlaşmalı run'da boş allow-list hiçbir araca izin vermez, anlaşma çağrı anında yeniden kontrol edilir), `ToolTrace{seq, arg_hash, result_digest, bytes, ms, err}`; `/mcp` dış çağrıları `TOOL_CALLED` (yalnız digest) | `toolgate/caller.go`, `embassy/scope.go`, `embassy/runner.go` |
| F-MCP-08 Pathfinder | KISMEN | TAMAM — tarama aralığı `ALLOWED_TOOL_CIDRS` içinde olmalı (değilse `ErrRangeNotAllowed`, açılışta `CONFIG_INVALID`), allow-list'i artık genişletmiyor; Docker'a toptan RFC1918 izni kalktı; dashboard isteği `cidrs` / `use_docker` alıyor, `CandidateSpec` dönüyor | `pathfinder/engine.go`, `cmd/mcpbase/main.go` |

Kapsam dışı: Flutter "MCP Tools" ekranı (F-UI-06, EPIC 8) bu uç noktaları henüz kullanmıyor.

## 10. Güncelleme — 2 Aralık 2026 (EPIC 5 kapanışı, anlaşma ve federasyon)

Kararlar ADR-K19'da. Kodun hepsi düğümde (`mcpbase-service`) çalışıyor; platformdaki `embassyjobs` davranışı değişmedi.

| F-kodu | Önce | 2 Ara | Nerede |
|---|---|---|---|
| F-FED-01 peer sunucusu | KISMEN | VAR — 2 MiB, 10 dk nonce, `/peer/vN≠1` → 400 `UNSUPPORTED_VERSION`, imzasız `GET /peer/v1/health`; imza/başlık biçimi ADR-K16/K19 | `embassyfed/server.go`, `sign.go` |
| F-FED-02 istemci + outbox | VAR | VAR+ — peer reddi (`accepted=false`) artık kaybolmuyor: `OnAck` → `PEER_MESSAGE_REFUSED` | `embassyfed/agreements.go`, `cmd/mcpbase/node_fed.go` |
| F-FED-03 eşleştirme | KISMEN | VAR — 24 saatte yanıtsız giden istek düşer (`PEER_PAIR_EXPIRED`); `IFederation.PairPeer(endpoint)` cüzdanı `/health`'ten alıp Registry'ye karşı doğrular | `embassyfed/pairing.go`, `cmd/mcpbase/node_federation_port.go` |
| F-FED-04 şablon | KISMEN | VAR — `$schema` yalnız 2020-12; CSV kolon spec'inden türetilen satır şeması (`rowSchema`, hash'e girmez) | `embassyfed/templates.go` |
| F-FED-06 gelen terms | KISMEN | VAR — `TERMS_MISMATCH` öneren tarafa ulaşıyor (409 veya `agreement.terms_mismatch` mesajı) ve satıra yazılıyor; uygulanabilirlik `conditions.requiredTools`'u katalogda arıyor | `embassyfed/reconcile.go`, `cmd/mcpbase/node_fed.go` |
| F-FED-07 karar | VAR | VAR+ — değişiklik isteği öneren tarafta saklanıyor (`change_request`) | `embassyfed/agreements.go`, migration `0007` |
| F-FED-08 iptal / bitiş | KISMEN | VAR — bitiş kesinleşmiş blok zamanıyla; 14 günlük karşılıklı iptal penceresi görünümde (`cancel_requested_by`, `cancel_window_ends_at`) | `chaintq/listener.go`, `projection.go`, `embassyfed/reconcile.go` |
| F-FED-10 projeksiyon | VAR | VAR+ — `AGREEMENT_ACTIVATED/STATE_CHANGED/SUSPENDED/TERMS_MISMATCH/CHANGE_REQUESTED` SSE `agreement.status`'a bağlı; `Config.OnStatus` kancası | `gateway/sse.go` |
| F-FED-11 dizin | YOK | VAR — Registry olaylarından `embassy_chain_nodes` (migration `0008`), bağlantı yönü + eşleştirme işareti, 5 dk'dan eski dinleyicide `stale` ve yeni iş reddi | `embassyfed/directory.go`, `chaintq/projection.go` |
| F-FED-12/13 link / grant | KISMEN (platform) | VAR (düğüm) — `LinksService` + `NodeLinkChain` (düğüm kuyruğu); karşı taraf listesi `GET /peer/v1/links/…/scope`'tan çekilip hash'e karşı doğrulanıyor | `embassyjobs/node_links.go`, `cmd/mcpbase/node_jobs_ports.go` |
| F-FED-14/15 uzak iş | KISMEN (platform) | VAR (düğüm) — Temporal'sız `NodeEngine`, aynı `Activities`; anahtar kasada (`OpenECDH`); Officer onayı `POST /api/v1/jobs/{id}/decision` | `embassyjobs/node_engine.go`, `embassycrypto/envelope.go` |
| F-FED-16 blob ucu | VAR (platform) | VAR (düğüm) — `:8098` düğümün kendi blob deposu; saklama 7 gün (`EMBASSY_JOB_RETENTION`, `BLOB_EXPIRED`) | `cmd/mcpbase/node_jobs.go` |
| F-FED-17 kapsam doğrulayıcı | KISMEN | VAR — gelen iş yolu (platform + düğüm) `ScopeVerifier`'dan geçiyor; düğüm runner'ı iş bağlamını `lazyScope` ile yanıtlıyor | `embassyjobs/activities.go`, `cmd/mcpbase/tools_port.go` |

SDD portları: `IAgreement` (`embassyfed.AgreementPort`), `IFederation` (düğüm `federationPort`), `IChainAnchorService` (`chaintq.AnchorPort`) ve `IChainRegistry.SubmitLinkOrJob` (`chaintq.ChainRegistryPort`) bağlı. `IChainRegistry`'nin anlaşma/kayıt yazımları bilerek `ErrNotImplemented` (ADR-K19 §2.5).

**Koşulmadı:** iki Hardhat düğümünde link + iş uçtan uca (yalnız sahte zincirle iki düğüm simülasyonu), Monad testnet, dashboard ekranları (EPIC 8).

## 11. Güncelleme — 24 Aralık 2026

Yukarıdaki tablolar 24 Kasım – 2 Aralık durumunu gösterir ve artık güncellenmiyor. RAD ve SDD'ye göre güncel durum: [RAD_SDD_UYUM.md](RAD_SDD_UYUM.md).

2 Aralık'tan sonra kapananlar: düğüm paneli, doğrulanmış raporların Lore'a eklenmesi, anahtar yenileme, bağlantı ve iş ekranları, Monad testnet'e kontrat yayını (18 Aralık). Testnet'te tam rapor akışı ve başarı ölçütlerinin çoğu hâlâ açık.
