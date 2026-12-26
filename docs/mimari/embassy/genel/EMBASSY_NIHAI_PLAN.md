# AGENT TALE EMBASSY — NİHAİ UYGULAMA PLANI

> **26 Aralık 2026:** Mobil onay uygulaması (EPIC 9, F-MOB-01…04, F-GW-10, FR-H6, FR-W3, SCN-10) projeden ve koddan çıkarıldı. Onay yalnız düğüm panelinden, tarayıcı cüzdanıyla verilir. Aşağıdaki mobil satırları planın geçmiş hâlidir.

```
Belge        : Embassy Nihai Uygulama Planı (Implementation Master Plan)
Kapsam       : YALNIZCA Embassy düğümü (node), Embassy kontratları, Embassy UI'ları.
               Agent Tale marketplace / Guild / Legend / kredi özellikleri KAPSAM DIŞI.
Kaynaklar    : RAD (Requirements Analysis Document) — UC-01..UC-25, FR-*, NFR-*, SC-1..SC-12
               SDD v1.0 (Ekim 2026) — 8 alt sistem, 22 arayüz, 20 tablo, UC-B1..UC-B4
Ekip         : Furkan Berk (22SOFT1038), Arda Gül (21SOFT1005), Muhammed Yiğit Özgül (22SOFT1047)
Danışman     : Mustafa Taner Eskil
Tarih        : 3 Kasım 2026 (Salı) — Hedef final: 15 Ocak 2027
Durum        : v1.1 — K-01/K-02/K-03 kapatıldı (ADR); diğer kararlar ekip onayında
```

---

## İÇİNDEKİLER

```
 0. Bu belge nasıl okunur
 1. Embassy tek sayfada
 2. PoC kapsamı (içeride / dışarıda / basitleştirilmiş)
 3. MİMARİ (plaintext çizimler)
    3.1  Federasyon görünümü (2 node + Monad)
    3.2  Node iç mimarisi — katmanlar ve 8 alt sistem
    3.3  Bileşen ve arayüz haritası (ball/socket)
    3.4  Go paket yapısı ve import kuralı (ports)
    3.5  Deployment / port haritası / docker compose topolojisi
    3.6  Faz 1 akışı — Anlaşma (propose → accept)
    3.7  Faz 2 akışı — Çalıştırma → Doğrulama → Onay
    3.8  Faz 2 akışı — Anchor → Şifreli teslim → Doğrulama → Lore
    3.9  Federasyon akışı — Tool link ve Remote job
    3.10 Durum makineleri (Agreement, Report, Envelope, Run, Link, Job, ChainTask)
    3.11 Güvenlik — 5 savunma katmanı ve envelope yapısı
    3.12 Global kontrol — goroutine'ler, kuyruklar, kilitler
    3.13 Sınır koşulları — Cold start, Warm start, Shutdown, Arızalar
 4. Veri modeli (20 tablo, kolon seviyesinde)
 5. Akıllı kontratlar (EmbassyRegistry.sol, EmbassyJobs.sol)
 6. API spesifikasyonları (Dashboard REST, SSE, MCP, Admin MCP, Peer API, Blob)
 7. Kriptografi ve imza formatları (tek doğruluk kaynağı)
 8. ÖZELLİK DÖKÜMÜ — adım adım (Epic → Feature → Kabul kriteri)
 9. Ekip iş bölümü (3 kişi)
10. Sprint planı ve Gantt (3 Kas 2026 → 15 Oca 2027)
11. Bağımlılık grafiği ve kritik yol
12. Test planı (SC-1..SC-12, SCN-01..SCN-11)
13. Mühendislik kuralları (repo, branch, CI, DoD, lisans kapısı)
14. Riskler ve B planları (Embassy'ye özel)
15. RAD ↔ SDD tutarsızlıkları ve AÇIK KARARLAR (K-01..K-03 kapandı)
16. Ekler: hata kataloğu, audit event listesi, env değişkenleri, demo senaryosu
```

---

## 0. BU BELGE NASIL OKUNUR

- Her özellik bir **F-kodu** taşır (ör. `F-EXE-03`). F-kodları RAD'deki **FR/NFR** ve **UC** kimliklerine bağlıdır; böylece tez yazımında izlenebilirlik matrisi bu belgeden çıkarılabilir.
- Her özelliğin bir **sahibi** (Furkan / Arda / Yiğit), **sprinti** (S0..S10), **bağımlılıkları** ve **kabul kriteri** vardır.
- `[PoC-TAM]` = PoC'de tam yapılacak, `[PoC-BASİT]` = basitleştirilmiş, `[GELECEK]` = tez metninde "future work".
- "Karar gerekli" işaretli (⚠) maddeler Bölüm 15'te toplanmıştır; **S0 haftası bitmeden** kapatılmalıdır, aksi halde paralel geliştirme kilitlenir.
- Arayüz isimleri (IAgreement, IChainAnchorService, ...) SDD Bölüm 4 ile birebir aynıdır. Kod bu isimleri kullanmalıdır (tez ↔ kod tutarlılığı jüride sorulur).

> **v1.1 GÜNCELLEMESİ (3 Kas 2026):** K-01, K-02 ve K-03 kapatıldı → `docs/mimari/embassy/adr/ADR-K01..K03`.
> Repo incelemesinde **Embassy'nin önemli bir kısmının zaten yazılmış olduğu** görüldü:
> `services/embassy-service` (~25.400 satır Go, `embassyjobs` ~8.300 satır), `contracts/EmbassyRegistry.sol`
> (yalnız node dizini), `contracts/EmbassyJobs.sol` (link/job), `shared/pkg/chain`, `shared/pkg/embassyblob`.
> Bu belgedeki §3.4 "yeni `embassy-node` modülü" yerleşimi ve EPIC sahiplikleri **mevcut kodla eşleştirilmeli**
> (gap analizi: hangi F-kodu zaten var / kısmen var / yok). Gap analizi tamamlanana kadar §3.4 hedef mimari
> olarak okunmalı, yeni modül açılmamalıdır.
>
> **v1.2 GÜNCELLEMESİ (24 Kas 2026):** Gap analizi tamamlandı → `docs/mimari/embassy/genel/00-gap-analizi.md`.
> K-04..K-12 S0 varsayılan kuralıyla plan önerileri doğrultusunda kapatıldı; gap analizinden çıkan
> K-13 (yerleşim + veritabanı) ve K-14 (onay kimliği geçişi) eklendi → `docs/mimari/embassy/adr/ADR-K04..K14`.
> Uygulanan yerleşim ADR-K13'tür: §3.4 "hedef mimari" olarak kalır, kod mevcut servislerde büyür.

---

## 1. EMBASSY TEK SAYFADA

```
 SORUN                                   ÇÖZÜM (Embassy)
 ─────────────────────────────────       ───────────────────────────────────────────────
 "Şu raporu bizim formatımızda           Veriyi değil, veriden üretilmiş,
  gönderebilir misiniz?"                 İMZALI + ON-CHAIN ANCHOR'LI SONUCU paylaş.
  → manuel SQL, Excel, e-posta
  → ham veri şirketten çıkar             • Ham veri sadece provider node belleğinde
  → doğrulanamaz, kim onayladı belli değil • Yerel LLM (Ollama, Llama-3.1-8B)
                                          • Allow-list MCP tool'ları
                                          • JSON Schema + egress politikası
                                          • İnsan onayı (EIP-191 imza)
                                          • SHA-256 anchor (Monad testnet, 10143)
                                          • ECIES-X25519 şifreli, Ed25519 imzalı teslim
                                          • Hash-zincirli audit log

 FAZ 1: ANLAŞMA                           FAZ 2: YÖNETİŞİMLİ ÇALIŞTIRMA
 Requester şablon + şartlar önerir   →    Cron → yerel ajan → taslak → doğrula
 termsHash on-chain                       → Officer imzalar → anchor → şifrele
 Provider doğrular, tool bağlar,          → outbox → requester doğrular
 imzalar → acceptAgreement                → confirmReceipt / disputeReport → Lore
```

Rehber ilke: **"Raw data never leaves the provider."** Öncelik sırası (SDD 1.2): Gizlilik > Bütünlük/İnkâr edilemezlik > Güvenilir teslim > Officer kullanılabilirliği > Performans > Maliyet. Her tasarım çatışmasında bu sıra uygulanır.

---

## 2. PoC KAPSAMI

```
┌──────────────────────────────────────────────┬──────────┬──────────────┐
│ Özellik                                       │ RAD öncl.│ PoC          │
├──────────────────────────────────────────────┼──────────┼──────────────┤
│ Node kurulumu, wallet login, roller (UC-01,02)│ High     │ TAM          │
│ OpenAPI import, MCP tool (UC-03), test (UC-04)│ High/Med │ TAM          │
│ Servis keşfi (FR-M2)                          │ High(ops)│ BASİT: CIDR  │
│                                               │          │ tarama; Docker│
│                                               │          │ socket zaman │
│                                               │          │ kalırsa      │
│ Pairing, şablon, öneri, kabul (UC-05..08)     │ High     │ TAM          │
│ Geri çekme, iptal, süre dolumu (UC-09)        │ Medium   │ TAM          │
│ Ajan bağlama, yerel çalıştırma, doğrulama     │ High     │ TAM          │
│   (UC-10..12)                                 │          │              │
│ Web onay / ret / yeniden çalıştır (UC-13,14)  │ High     │ TAM          │
│ Mobil onay (FR-H6, FR-W3)                     │ —        │ BASİT: APK   │
│ Anchor, teslim, doğrulama, receipt/dispute    │ High     │ TAM          │
│   (UC-15)                                     │          │              │
│ Audit doğrulama + görüntüleyici (UC-16,17)    │ High/Med │ TAM          │
│ Node dizini, tool link, remote job (UC-18..22)│ High     │ TAM          │
│ Grant (UC-20), blob TTL (UC-23)               │ Medium   │ TAM          │
│ Lore ingestion (UC-25)                        │ Medium   │ BASİT: yerel │
│                                               │          │ chunk index  │
│ Çok-node TUI (UC-24)                          │ Low      │ GELECEK      │
│                                               │          │ (temel admin │
│                                               │          │  console var)│
│ Anahtar rotasyonu / ele geçirilme             │ Tasarım  │ GELECEK      │
│ Opsiyonel bulut LLM adaptörü (FR-E3)          │ Opsiyonel│ GELECEK      │
│                                               │          │ (eval için   │
│                                               │          │  bkz. ⚠K-09) │
│ Monad mainnet                                 │ —        │ GELECEK      │
└──────────────────────────────────────────────┴──────────┴──────────────┘
```

Kapsam dışı (RAD 1.2): >2 node üretim ağı, ödeme/token, ZK/TEE/HE/DP, kaynak kod/DB introspeksiyonu, LLM fine-tune, JSON/CSV dışı formatlar, HA/DR, Agent Tale marketplace/sosyal/kredi özellikleri, resmi güvenlik sertifikasyonu.

---

## 3. MİMARİ

### 3.1 Federasyon görünümü (operasyonel)

```
                         ┌──────────────────────────────────────────────┐
                         │          MONAD TESTNET  (Chain ID 10143)      │
                         │  ┌────────────────────┐ ┌──────────────────┐ │
                         │  │ EmbassyRegistry.sol│ │ EmbassyJobs.sol  │ │
                         │  │ • node directory   │ │ • tool links     │ │
                         │  │ • agreements       │ │ • scope hashes   │ │
                         │  │ • report anchors   │ │ • jobs (hash,    │ │
                         │  │ • receipts/disputes│ │   blobId, size)  │ │
                         │  │ • audit heads      │ │                  │ │
                         │  └────────────────────┘ └──────────────────┘ │
                         │   SADECE: hash, id, adres, zaman damgası      │
                         └──────▲───────────────────────────▲───────────┘
              JSON-RPC (tx +    │ finalized eth_getLogs     │  JSON-RPC
              finalized logs)   │                           │
┌───────────────────────────────┴──────┐        ┌───────────┴──────────────────────────┐
│  NODE A — NovaRetail (REQUESTER)      │        │  NODE B — Kuzey Logistics (PROVIDER) │
│  Şirket ağı (Docker network A)        │        │  Şirket ağı (Docker network B)       │
│                                       │        │                                      │
│  Requester Officer (Ayşe)             │        │  Provider Officer (Mehmet)           │
│   └─ Flutter Web / Mobile             │        │   └─ Flutter Web / Mobile (onay)     │
│  Embassy Node (Go, tek binary)        │ ①terms │  Embassy Node (Go, tek binary)       │
│   • TemplateRegistry                  ├───────►│   • AgreementLifecycleManager        │
│   • AgreementLifecycleManager         │        │   • MCPToolSubsystem ──► WMS API     │
│   • InboundEnvelopeVerifier           │◄───────┤   • LocalAgentRunner ──► Ollama      │
│   • LoreChunkIngester (yerel index)   │ ⑤env.  │   • Validator + Egress               │
│   • HashChainAuditLogger              │ (TLS1.3│   • ApprovalQueue                    │
│   • SQLite (WAL)                      │  +ECIES│   • Envelope/Outbox                  │
│                                       │  +Ed25519)  • HashChainAuditLogger           │
│                                       │        │   • SQLite (WAL)                     │
│  Ollama: GEREKMEZ (saf requester)     │        │  Ollama :11434 (yalnız iç ağ)        │
└───────────────────────────────────────┘        │  WMS (sentetik) :8080 (yalnız iç ağ) │
                                                 └──────────────────────────────────────┘
 ADIMLAR: ① propose (A: chain + peer API)  ② accept (B: officer EIP-191 → chain)
          ③ cron → yerel ajan (B)          ④ doğrula → officer imza → anchorReport (B)
          ⑤ ECIES envelope → outbox → A    ⑥ A: decrypt → hash = anchor? → confirmReceipt
                                              (eşleşmezse disputeReport) → Lore
 ROLLER SİMETRİKTİR: aynı binary her iki rolü de oynar (local_role sütunu).
```

### 3.2 Node iç mimarisi — katmanlar ve 8 alt sistem

```
╔═════════════════════════════════════════════════════════════════════════════════╗
║ KATMAN 0 — PRESENTATION (Flutter, Dart 3.x; ayrı build, node tarafından servis)   ║
║  ┌───────────────────────┐ ┌───────────────────────┐ ┌─────────────────────────┐ ║
║  │ FlutterWebDashboard   │ │ FlutterMobileApprover │ │ AdminConsole (TUI,basit)│ ║
║  │ Login, Dashboard, MCP │ │ push, biyometrik,     │ │ JSON-RPC /admin/mcp     │ ║
║  │ Tools, Peers, Agreem.,│ │ kompakt review, imza  │ │                         │ ║
║  │ Approvals, Audit, Set.│ │                       │ │                         │ ║
║  └──────────┬────────────┘ └──────────┬────────────┘ └───────────┬─────────────┘ ║
╚═════════════╪═════════════════════════╪══════════════════════════╪═══════════════╝
              │ HTTPS REST /api/v1 + SSE (JWT)                     │
╔═════════════╪═════════════════════════╪══════════════════════════╪═══════════════╗
║ KATMAN 1 — BOUNDARY                                                               ║
║ ┌───────────▼─────────────────────────▼──────────────────────────▼─────────────┐ ║
║ │ EmbassyAPIGateway  (package gateway)            :8443                         │ ║
║ │  EdgeReverseProxy (TLS1.3, rate-limit, 2MB) → WalletAuthGuard (nonce+EIP-191, │ ║
║ │  JWT 30dk/8sa) → RBACAuthorizer (Admin/Officer/Auditor) → Router              │ ║
║ │  SSEEventBroker   HealthMonitor   ErrorCatalogue                              │ ║
║ └──────────────────────────────────────────────────────────────────────────────┘ ║
║ ┌──────────────────────────────┐  ┌──────────────────────────┐ ┌───────────────┐ ║
║ │ PeerRestServer :9443 /peer/v1│  │ BlobStoreEndpoint :8098  │ │ MCPJsonRpc    │ ║
║ │ (federation paketinde)       │  │ /v1/blobs (EIP-712)      │ │ Server /mcp   │ ║
║ │ Ed25519 + ts±2dk + nonce     │  │ uniform 404              │ │ (iç ağ,bearer)│ ║
║ └──────────────────────────────┘  └──────────────────────────┘ └───────────────┘ ║
╚══════════════════════════════════════════════════════════════════════════════════╝
╔══════════════════════════════════════════════════════════════════════════════════╗
║ KATMAN 2 — APPLICATION (control nesneleri)                                         ║
║ ┌────────────────────┐ ┌──────────────────────┐ ┌───────────────────────────────┐ ║
║ │ MCPToolSubsystem   │ │ ContractAndFederation│ │ ExecutionAndValidation        │ ║
║ │ (mcptool)          │ │ (federation)         │ │ (execution)                   │ ║
║ │ OpenAPIImporter    │ │ TemplateRegistry     │ │ CronScheduler                 │ ║
║ │ PathfinderDiscovery│ │ AgreementLifecycleMgr│ │ LocalAgentRunner              │ ║
║ │ ToolCatalogueMgr   │ │ PeerPairingAndLinkMgr│ │ LLMAdapter (OpenAI-compat)    │ ║
║ │ UpstreamHttpExec.  │ │ RemoteJobOrchestrator│ │ SchemaAndEgressValidator      │ ║
║ │ SSRFNetGuard       │ │ PeerRestServer       │ │ LoreChunkIngester             │ ║
║ │ MCPJsonRpcServer   │ │ BlobStoreEndpoint    │ │                               │ ║
║ └────────────────────┘ └──────────────────────┘ └───────────────────────────────┘ ║
║ ┌──────────────────────────────────┐ ┌──────────────────────────────────────────┐ ║
║ │ ApprovalAndDelivery (delivery)   │ │ BlockchainSubsystem (chain)              │ ║
║ │ ApprovalQueueManager             │ │ SingleSignerChainWorker (concurrency=1)  │ ║
║ │ SignatureVerifier (EIP-191)      │ │ FinalizedEventListener (≤100 blok pencere)│ ║
║ │ EnvelopeCryptoEngine             │ │ EmbassySmartContractsABI                 │ ║
║ │ TransactionalOutboxPump          │ │  (EmbassyRegistry + EmbassyJobs binding) │ ║
║ │ InboundEnvelopeVerifier          │ │                                          │ ║
║ └──────────────────────────────────┘ └──────────────────────────────────────────┘ ║
╚══════════════════════════════════════════════════════════════════════════════════╝
╔══════════════════════════════════════════════════════════════════════════════════╗
║ KATMAN 3 — STORAGE / CROSS-CUTTING  (AuditAndStorageSubsystem, package storage)   ║
║  HashChainAuditLogger  AuditIntegrityVerifier  KeyringVault  TTLSweeper           ║
║  EmbeddedAndRelationalStore: SQLite3 (WAL, synchronous=FULL) + atomic FileStore   ║
║  Repositories: Agreement, Template, Assignment, Run, Report, Approval, Outbox,    ║
║                Inbound, Peer, ToolLink, Job, ChainTask, ChainEvent, Audit, ...    ║
╚══════════════════════════════════════════════════════════════════════════════════╝
 KURAL: Üst katman alttakini çağırır; kardeş alt sistemler SADECE ports.I* üzerinden.
        Hiçbir alt sistem başka alt sistemin tablosuna SQL atmaz.
```

### 3.3 Bileşen ve arayüz haritası (provided ●  / required ○)

```
                              IDashboardAPI ●  ISSEStream ●
 PresentationSubsystem ○───────────────────── EmbassyAPIGateway
                                                 │ ○IMCPAdminService ○IAgreement ○IFederation
                                                 │ ○IRunTrigger ○IApprovalQueue ○IOutboxService
                                                 │ ○IAuditLog(Query/Export/Subscribe) ○IKeyringVault
                                                 ▼
 ┌──────────────────────┐ IToolScopeVerifier ○ ┌─────────────────────────────────┐
 │ MCPToolSubsystem     │◄─────────────────────┤● ContractAndFederationSubsystem │
 │ ● IMCPAdminService   │                      │ ● IAgreement   ● IFederation    │
 │ ● IMCPToolCaller ────┼──┐                   │ ● IAgreementState               │
 └──────────────────────┘  │                   │ ● IToolScopeVerifier            │
                           │ ○                 │ ● IPeerAPI (remote node'lara)   │
 ┌─────────────────────────▼──────┐            │ ○ IChainRegistry ○ IInboundEnv. │
 │ ExecutionAndValidation         │○IAgreement │ ○ IFinalizedEvents ○IKeyringVault│
 │ ● IRunTrigger                  │ State ─────►                                │
 │ ● IDraftValidator              │            └──────────┬──────────────────────┘
 │ ● ILoreIngestion               │                       │ IInboundEnvelope ○
 │ ○ IApprovalQueue ──────────────┼──────┐                ▼
 └────────────────────────────────┘      │   ┌──────────────────────────────────┐
                ▲  ○IDraftValidator      └──►│ ApprovalAndDeliverySubsystem      │
                │  ○ILoreIngestion           │ ● IApprovalQueue ● IOutboxService │
                └────────────────────────────┤ ● IInboundEnvelope                │
                                             │ ○ IChainAnchorService ○IAgreementSt│
                                             │ ○ IKeyringVault ○ IFinalizedEvents│
                                             └──────────────┬───────────────────┘
                                                            ▼
 ┌──────────────────────────────────────────────────────────────────────────────┐
 │ BlockchainSubsystem  ● IChainRegistry ● IChainAnchorService ● IChainCheckpoints│
 │                      ● IFinalizedEvents          ○ IKeyringVault(SignTransaction)│
 └──────────────────────────────────────────────────────────────────────────────┘
 ┌──────────────────────────────────────────────────────────────────────────────┐
 │ AuditAndStorageSubsystem ● IAuditLog ● IRepository ● IKeyringVault (HERKES ○) │
 │                          ○ IChainCheckpoints ○ IFinalizedEvents               │
 └──────────────────────────────────────────────────────────────────────────────┘
```

Arayüz → sahip → tüketici tablosu (kod sahipliği de bu şekilde):

```
Arayüz               Sağlayan            Tüketen                         Kod sahibi
───────────────────  ──────────────────  ──────────────────────────────  ──────────
IDashboardAPI        gateway             presentation                    Arda
ISSEStream           gateway             presentation                    Arda
IMCPAdminService     mcptool             gateway                         Furkan
IMCPToolCaller       mcptool             execution, MCP client'lar       Furkan
IAgreement           federation          gateway                         Furkan
IFederation          federation          gateway                         Furkan
IAgreementState      federation          execution, delivery             Furkan
IToolScopeVerifier   federation          mcptool                         Furkan
IPeerAPI             federation          uzak node'lar                   Furkan
IRunTrigger          execution           gateway, scheduler(iç)          Yiğit
IDraftValidator      execution           delivery, runner(iç)            Yiğit
ILoreIngestion       execution           delivery                        Yiğit
IApprovalQueue       delivery            execution, gateway              Yiğit
IOutboxService       delivery            gateway                         Yiğit
IInboundEnvelope     delivery            federation(PeerRestServer)      Yiğit
IChainRegistry       chain               federation                      Furkan
IChainAnchorService  chain               delivery                        Furkan
IChainCheckpoints    chain               storage(audit)                  Furkan
IFinalizedEvents     chain               federation, delivery, storage   Furkan
IAuditLog            storage             herkes                          Yiğit
IRepository          storage             herkes                          Furkan
IKeyringVault        storage             federation,delivery,chain,gw    Yiğit
```

### 3.4 Go paket yapısı ve import kuralı

> **Uygulanan yerleşim: ADR-K13** (24 Kas 2026). Aşağıdaki yeni modül hedef mimari olarak okunur;
> kod `services/embassy-service` + `services/mcpbase-service` + `services/shared/pkg/{canon,cryptox,elog,embassyports}`
> içinde büyür, yeni Go modülü açılmaz.

Önerilen yeni modül (mevcut `services/` go.work düzenine eklenir):

```
services/
├── shared/                          (MEVCUT — MCP, LLM, OpenAPI paketleri yeniden kullanılır)
└── embassy-node/                    (YENİ go module: github.com/.../embassy-node)
    ├── cmd/
    │   ├── embassy/main.go          ← TEK wiring noktası (DI); config yükle, unseal, start
    │   └── embassyctl/main.go       ← basit admin console (TUI/CLI, /admin/mcp istemcisi)
    ├── internal/
    │   ├── ports/                   ← SADECE interface + DTO + typed error (Err*)
    │   │   ├── dashboard.go  sse.go  mcp.go  agreement.go  federation.go
    │   │   ├── execution.go  delivery.go  chain.go  audit.go  repository.go  keyring.go
    │   │   ├── dto/*.go             ← NodeHealthDTO, AgreementSummaryDTO, ...
    │   │   └── errors.go            ← ErrNotFound, ErrConflict, ErrSSRFBlocked, ...
    │   ├── gateway/                 ← edge, auth, rbac, router, sse, health, errcatalog
    │   ├── mcptool/                 ← openapi import, catalogue, ssrf, upstream, jsonrpc
    │   ├── federation/              ← templates, agreements, pairing, links, jobs,
    │   │                              peerserver, blobserver, scopeverifier
    │   ├── execution/               ← scheduler, runner, llm, validator, egress, lore
    │   ├── delivery/                ← approvals, sigverify, envelope, outbox, inbound
    │   ├── chain/                   ← worker, listener, abi bindings, rpc client
    │   ├── storage/                 ← sqlite, migrations/, repos/, filestore, audit,
    │   │                              keyring, ttlsweeper
    │   ├── canon/                   ← JCS (RFC 8785) + SHA-256 yardımcıları (ortak)
    │   ├── cryptox/                 ← x25519/hkdf/xchacha/ed25519/eip191/eip712 sarmalayıcı
    │   └── config/                  ← env + tek dosya config (NFR-S1)
    ├── migrations/0001_init.sql ... (forward-only)
    ├── testdata/                    ← sentetik WMS verisi, injection payload'ları
    └── e2e/                         ← iki node senaryo testleri (SCN-01..11)

contracts/embassy/
├── contracts/EmbassyRegistry.sol  contracts/EmbassyJobs.sol
├── test/*.ts (Hardhat, tüm geçişler)   scripts/deploy.ts (NFR-K3)

apps/embassy_app/                    (YENİ Flutter projesi — web + android, tek kod tabanı)
├── lib/core/ (api client, sse, auth, wallet)   lib/features/<ekran>/   lib/mobile/

dev/embassy/
├── docker-compose.two-node.yml      (NFR-K2: nodeA, nodeB, wms-sim, ollama, opsiyonel hardhat)
├── wms-sim/ (sentetik WMS + openapi.json)       certs/ (dev CA)
```

Import kuralı (CI'da `go list` ile denetlenir):

```
   ports  ◄── herkes import edebilir
   canon, cryptox, config  ◄── herkes import edebilir (saf yardımcı)
   gateway, mcptool, federation, execution, delivery, chain, storage
        └─► SADECE ports/canon/cryptox/config import eder. Birbirini IMPORT ETMEZ.
   cmd/embassy/main.go  ◄── tüm somut tipleri bilen TEK yer.
 Böylece execution ↔ delivery karşılıklı kullanımı import cycle üretmez (SDD 3.1).
```

### 3.5 Deployment ve port haritası

```
┌──────────────────────────── HOST B (Kuzey Logistics) — referans makine ─────────────────────────┐
│ 8 çekirdek CPU · 16 GB RAM · ops. GPU 8 GB VRAM · SSD                                            │
│                                                                                                  │
│  ┌────────────── container: embassy-node-b ───────────────┐   ┌──── container: ollama ────┐    │
│  │ :8443  TLS  /api/v1, SSE, /admin/mcp, Flutter web (/)   │──►│ :11434 (sadece net-b)     │    │
│  │ :9443  TLS  /peer/v1   (DIŞ — peer'lara açık)           │   │ llama3.1:8b (weights host'│    │
│  │ :8098  TLS  /v1/blobs  (DIŞ — job blob'ları)            │   │  ta Ollama tarafından     │    │
│  │ :8090  HTTP /mcp       (İÇ — bearer, opsiyonel dış MCP) │   │  indirilir, dağıtılmaz)   │    │
│  │ volume: /data  → embassy.db(+wal), blobs/, keyring.seal │   └───────────────────────────┘    │
│  └───────────────┬───────────────────────────────────────┘   ┌──── container: wms-sim ────┐    │
│                  └── SSRFNetGuard (ALLOWED_TOOL_CIDRS) ─────►│ :8080 /openapi.json (net-b)│    │
│                                                              └────────────────────────────┘    │
└────────────┬─────────────────────────────────────────────────────────────────┬──────────────────┘
             │ HTTPS 9443/8098 (peer)                                          │ HTTPS JSON-RPC
             ▼                                                                 ▼
┌──────── HOST A (NovaRetail) ─────────┐                           ┌── Monad testnet RPC ─────┐
│ embassy-node-a :8443 :9443 :8098     │──────────────────────────►│ primary + fallback URL   │
│ (Ollama yok)  volume /data           │                           │ chainId 10143            │
└──────────────────────────────────────┘                           └──────────────────────────┘
 Officer tarayıcı/telefon ──HTTPS 8443──► kendi şirketinin node'u (asla karşı node'a değil)
 Push: FCM (payload'da VERİ YOK, sadece "Report awaiting approval - ag-0007")
```

docker compose (NFR-K2) mantıksal topoloji:

```
networks:  net-a (internal)  net-b (internal)  peer-net (A↔B 9443/8098)  chain-net (dış)
services:  node-a[net-a,peer-net,chain-net]  node-b[net-b,peer-net,chain-net]
           ollama[net-b]  wms-sim[net-b]  hardhat[chain-net, profile: localchain]
```

### 3.6 Faz 1 — Anlaşma kurulumu (UC-06..UC-08)

```
Ayşe(ReqOfficer)  NodeA:gateway  NodeA:federation  NodeA:chain   MONAD   NodeB:peer/fed  NodeB:chain  Mehmet(ProvOfficer)
     │ şablon oluştur ─►│                │                 │          │            │              │            │
     │                  ├─CreateTemplate►│ schema 2020-12  │          │            │              │            │
     │                  │                │ templateHash=SHA256(JCS)   │            │              │            │
     │ wizard(4 adım) ─►│                │                 │          │            │              │            │
     │ EIP-191 imza ───►├ProposeAgreement►termsHash=SHA256(JCS(terms))│            │              │            │
     │                  │                ├SubmitProposal──►│chain_tasks│           │              │            │
     │                  │                │                 ├─proposeAgreement─────►│              │            │
     │                  │                │                 │◄─finalized AgreementProposed          │            │
     │                  │                ├──POST /peer/v1/agreements (outbox, imzalı)─►            │            │
     │                  │                │                 │          │  terms al  │              │            │
     │                  │                │                 │          │◄─GetAgreement (termsHash)─┤            │
     │                  │                │                 │          │  SHA256(JCS(terms))==onchain? ✗→TERMS_MISMATCH
     │                  │                │                 │          │            ├─bildirim────────────────►│
     │                  │                │                 │          │            │  feasibility(tool'lar)  │
     │                  │                │                 │          │            │◄────Accept + EIP-191────┤
     │                  │                │                 │          │            ├SubmitDecision►│           │
     │                  │                │                 │          │◄──acceptAgreement(id,sig)─┤            │
     │                  │                │                 │◄─finalized AgreementAccepted (iki node da dinler)│
     │                  │◄─SSE: ag Active│◄─status mesajı POST /peer/v1/agreements/{id}/status─────            │
     │                  │                │                 │          │  Admin(Selin): BindAgent + dry-run   │
 Durum değişikliği KAYNAĞI = finalized event. Peer mesajı sadece hızlandırıcı/bildirim; çelişkide chain kazanır.
```

### 3.7 Faz 2a — Çalıştırma → Doğrulama → Onay (UC-10..UC-14)

```
CronScheduler     LocalAgentRunner          LLMAdapter(Ollama)   MCPToolCaller+SSRF   WMS     Validator          ApprovalQueue   Mehmet
   │ tick(UTC)        │                          │                     │               │        │                   │            │
   ├─CheckRunAllowed (IAgreementState) ✓ Active, validUntil>now(block ts), used<max     │        │                   │            │
   ├─TriggerAssignment►│ RUN_STARTED (audit)     │                     │               │        │                   │            │
   │  (≤1 kuyrukta)    ├─ListAllowedTools────────┼────────────────────►│               │        │                   │            │
   │                   ├─chat(prompt,tools)─────►│                     │               │        │                   │            │
   │                   │◄─tool_call get_stock───┤ ctx.WithTimeout(120s)│               │        │                   │            │
   │                   ├─CallTool(runId,tool,args)────────────────────►├─IsToolInScope ✓       │                   │            │
   │                   │                         │                     ├─DNS pin, CIDR ✓──►GET │                   │            │
   │                   │◄────────── ham sonuç (SADECE bellekte) ────────┤◄──────────────┤        │                   │            │
   │                   │ TOOL_CALLED{name,argHash,resultDigest,err,ms} │               │        │                   │            │
   │                   ├─chat(..., tool_result)─►│  (≤5 tur; tur limiti → tool'suz final)│        │                   │            │
   │                   │◄─final answer (taslak)─┤                     │               │        │                   │            │
   │                   ├─ValidateDraft(draft,templateHash)────────────────────────────────────►│ schema + egress    │            │
   │                   │◄──────────── ihlal listesi (değer YOK, sadece path/kod) ───────────────┤                   │            │
   │                   ├─IRepairPrompt (TEK SEFER)►│                  │               │        │                   │            │
   │                   ├─ValidateDraft (2.) ───────────────────────────────────────────────────►│ ✓ / ✗→run failed   │            │
   │                   ├─CanonicalHash → contentHash                   │               │        │                   │            │
   │                   ├─EnqueueDraft(reportId)───────────────────────────────────────────────────────────────────►│ push+SSE──►│
   │                   │ RUN_FINISHED; ham veri referansları sıfırlanır │               │        │                   │◄─review────┤
   │                   │                                               │               │        │  (content, trace, │◄─Approve+──┤
   │                   │                                               │               │        │   egress, hash)   │  EIP-191   │
   │                   │                                               │               │        │ SubmitApprovalDecision ✓ sig  │
   │                   │                                               │               │        │ REPORT_APPROVED → Faz 2b      │
```

### 3.8 Faz 2b — Anchor → Şifreli teslim → Doğrulama → Lore (UC-15, UC-25)

```
 NODE B (provider)                                           │ NODE A (requester)
 ApprovalQueue   ChainAnchor   EnvelopeCrypto   OutboxPump    │ PeerRestServer  InboundVerifier  ChainAnchor   Lore
     │ approved    │               │                │          │      │               │              │          │
     ├pre-check: SHA256(JCS(stored))==contentHash? ✗→DELIVERY_BLOCKED (SCN-08)         │              │          │
     ├─AnchorReport►│ chain_tasks → anchorReport → finalized ReportAnchored             │              │          │
     │◄─anchored────┤               │                │          │      │               │              │          │
     ├─────────────Seal(report)────►│ eph X25519, HKDF, XChaCha20, pad 2^k, Ed25519 sig │              │          │
     ├─TX{report=delivering, outbox_envelopes INSERT(idem_key)} (tek ACID tx)          │              │          │
     │                              │                ├─POST /peer/v1/reports (signed)──►│ sig/ts/nonce ✓│              │          │
     │                              │                │  backoff 30s→30dk ±20%,12 deneme │──HandleInbound►│ idem_key? dup→eski ACK  │
     │                              │                │                                  │               ├CheckDeliveryAllowed      │
     │                              │                │                                  │               ├decrypt, unpad            │
     │                              │                │                                  │               ├ValidateDraft (schema)    │
     │                              │                │                                  │               ├CanonicalHash             │
     │                              │                │                                  │               ├GetAnchoredHash─►│        │
     │                              │                │                                  │               │ eşit?           │        │
     │                              │                │◄────── 200 ReceiptAck ───────────┤◄──────────────┤ ✓ verified      │        │
     │                              │                │ envelope=Acked, report=delivered │               ├ConfirmReceipt──►│ tx     │
     │ REPORT_DELIVERED             │                │                                  │               │ ✗ hash → DisputeReport  │
     │                              │                │                                  │               ├ChunkVerifiedReport (Lore açık ise)►│
 NOT: Hash eşleşmezse rapor KULLANICIYA GÖSTERİLMEZ; 422 dönülür ve dispute tx gönderilir.
```

### 3.9 Federasyon — Tool link ve Remote job (UC-18..UC-23)

```
LINK (A, B'nin tool'larını çağırmak istiyor; YÖNLÜ: A→B)
 AdminA ─ scope seç ─► NodeA: scopeList=JCS(sorted[{toolset,tool}]) ; scopeHash=SHA256
        NodeA ── proposeLink(B, scopeHash) ──► EmbassyJobs ──► LinkProposed
        NodeB ── GET scope listesi (peer API) ── hash kontrol ── AdminB karar:
            accept(linkId, expectedScopeHash)  |  counter(linkId, newScopeHash)  |  reject
        ── LinkActivated(version=1) ── her iki node scope listesini link_version ile saklar
 GRANT : B tek taraflı grantHash set eder → version++ ; effective = agreed ∪ granted
 REVOKE: A veya B → yeni job yok, açık joblar kapatılabilir

JOB (A'nın ajanı B'nin tool'unu çağırır)
 NodeA                         EmbassyJobs (chain)                 NodeB
  ├ enc(call) for B.x25519 (key_version)
  ├ blob A'nın FileStore'una; blobId, blobHash, size
  ├ createJob(linkId, ver, blobHash, blobId, size) ──► JobCreated ──► FinalizedEventListener
  │                                                                ├ ucuz kontroller: link ver, size,
  │                                                                │  rate, open-job, dup blob, key revoked
  │◄────────── GET /v1/blobs/{blobId} + EIP-712(jobId,blobId,exp) ──┤ (SSRF guard ile A:8098'e)
  ├ imza sahibi == on-chain job'daki B cüzdanı? değil→404           ├ hash ✓, decrypt, scope ✓ (IToolScopeVerifier)
  │                                                                ├ politika gerektirirse Officer onayı
  │                                      ◄── acceptJob ─────────────┤ finalized beklenir
  │                                                                ├ tool çağır → sonuç enc(A) → B blob
  │                                      ◄── completeJob(resultHash, resultBlobId)
  ├ GET B:/v1/blobs/{resultBlobId} (EIP-712) → hash ✓ → decrypt → ajana dön → JOB_COMPLETED
 RED kodları: 1 scope 2 quota 3 size 4 link 5 officer 6 key revoked 7 blob unavailable 8 duplicate
 TTL: terminal durumdan 7 gün sonra blob + decrypted inbound silinir (TTLSweeper) → BLOB_EXPIRED
```

### 3.10 Durum makineleri

```
REPORT AGREEMENT (on-chain + yerel ayna)
  ┌────────┐ proposeAgreement ┌──────────┐ acceptAgreement ┌────────┐ run limit doldu
  │ Draft  ├─────────────────►│ Proposed ├────────────────►│ Active ├─(confirmReceipt sayısı)─► Fulfilled
  │(yerel) │                  └─┬──┬───┬─┘                 └─┬──┬───┘
  └────────┘    rejectAgreement │  │   │ cancelAgreement      │  │ requestCancellation x2 (14 gün içinde)
                     ┌──────────┘  │   └──────────┐           │  └────────────────► Cancelled
                     ▼             │ validUntil   ▼           │ validUntil (block.timestamp)
                 Rejected          └──────────► Expired ◄─────┘
  Expired tx gerektirmez: isActive() view'ı block.timestamp ile hesaplar; node ilk gözlemde AGREEMENT_EXPIRED yazar.

REPORT — provider tarafı
  [run] ─► Validating ─✗(repair sonrası)─► Failed
              │✓
              ▼
        PendingApproval ──reject──► Rejected (──rejectRerun──► yeni Run)
              │ approve(sig)    └──agreement expired──► Void
              ▼
          Approved ──anchor fail x3──► Approved(alarm)      pre-check ✗ ──► Blocked
              │ ReportAnchored(finalized)
              ▼
          Delivering ──12 deneme fail──► Dead ──manual retry──► Delivering
              │ ACK
              ▼
          Delivered ──(ReceiptConfirmed event)──► Confirmed    (ReportDisputed) ──► Disputed

REPORT — requester tarafı (inbound_reports)
  Received ─► Decrypted ─► hash==anchor? ─✗─► Disputed
                              │✓
                              ▼ schema?
                    ┌─✓──────┴────✗──┐
                    ▼                ▼
                 Verified     VerifiedWithViolations (officer dispute açabilir)
                    │ confirmReceipt finalized
                    ▼
                 Confirmed ──(Lore açık)──► InLore ⇄ (remove) Confirmed

DELIVERY ENVELOPE (outbox)
  Pending ─send─► InFlight ─2xx─► Acked
     ▲              │ hata/timeout
     └──backoff─────┘   attempts==12 ─► Dead ─RetryEnvelope─► Pending(attempts=0)

AGENT RUN
  Queued ─► Running ─► Succeeded(→Validating) | Failed(reason) | Skipped(reason)
  crash/restart: Running ─► Failed(interrupted)   (UC-B3, NFR-R6)

TOOL LINK (yönlü)
  Proposed ─accept(expectedHash)─► Active(v1) ─grant/ungrant─► Active(v+1) ─revoke─► Revoked
     │ counter ─► CounterProposed ─accept─► Active      │ reject ─► Rejected

JOB
  Created ─► (B kontrol) ─► Accepted ─► Completed ─► (A doğrular) Closed
     │            └──reject(code)──► Rejected
     └──cancel (A, accept'ten önce)──► Cancelled         timeout ─► Expired

CHAIN TASK
  Queued ─► Sent(nonce,txHash) ─► Finalized | Reverted(reason)
     ▲         │ RPC hata
     └─retry ≤3 (yeni nonce/gas)┘ → Failed(alarm)
```

### 3.11 Güvenlik — 5 savunma katmanı ve envelope yapısı

```
          ┌──────────────────────── PROVIDER NODE ─────────────────────────────┐
 dış tool │ L1 SSRFNetGuard   : DNS çöz+pinle, ALLOWED_TOOL_CIDRS, redirect yok, │
 çağrısı  │                     169.254.0.0/16, loopback, link-local RED          │
          │ L2 Tool Gate      : assignment allow-list ∩ data class ≠ Confidential │
          │                     (IToolScopeVerifier = Protection Proxy)           │
          │ L3 Isolated Run   : ≤5 tur, 120s/tur, shell/dosya/ağ tool'u yok,      │
          │                     ham veri sadece RAM, log'a sadece digest          │
          │ L4 Schema + Egress: JSON Schema 2020-12, forbidden fields, PII regex  │
          │                     (e-posta, telefon, TCKN, IBAN), min group size,   │
          │                     max byte; 1 repair                                │
          │ L5 Human Approval : Officer EIP-191 (contentHash, agreementId,        │
          │                     reportId, decision, ts) — Admin ONAYLAYAMAZ       │
          └──────────────────────────────────────────────────────────────────────┘

 ENVELOPE v1 (ECIES-X25519 + HKDF-SHA256 + XChaCha20-Poly1305 + Ed25519)
 ┌───────────────────────────────────────────────────────────────────────────┐
 │ header (JSON, JCS):                                                        │
 │   v=1, alg="X25519-HKDF-SHA256-XCHACHA20POLY1305-ED25519"                   │
 │   sender_node_id, receiver_node_id, receiver_key_version                    │
 │   agreement_id, report_id, idempotency_key, content_hash, anchor_tx        │
 │   epk (32B, base64url), nonce (24B, base64url), padded_len                 │
 │ aad        = SHA256(JCS(header))                                            │
 │ shared     = X25519(eph_priv, receiver_x25519_pub)                          │
 │ key        = HKDF-SHA256(ikm=shared, salt=epk‖receiver_pub,                │
 │                          info="agenttale/embassy/envelope/v1", L=32)       │
 │ plaintext  = u32_be(len) ‖ JCS(report) ‖ 0x00…  → 2^k bayt (min 1 KiB)     │
 │ ciphertext = XChaCha20Poly1305.Seal(key, nonce, plaintext, aad)            │
 │ sig        = Ed25519(sender_sign_priv, SHA256("EMB-ENV-v1"‖aad‖SHA256(ct)))│
 └───────────────────────────────────────────────────────────────────────────┘
 Alıcı: sig doğrula → aad yeniden hesapla → open → unpad → JCS → SHA256 == content_hash == on-chain
```

### 3.12 Global kontrol — goroutine'ler, kuyruklar, kilitler

```
 ┌─ HTTP goroutine'leri (gateway :8443, peer :9443 bounded pool, blob :8098, mcp) ─┐
 │  istek → RBAC/sig → port çağrısı → (gerekirse) DB tx + audit append            │
 └──────────────────────────────────────────────────────────────────────────────────┘
        │ enqueue                        │ enqueue                    │ enqueue
        ▼                                ▼                            ▼
 ┌──────────────┐   tick 1s   ┌─────────────────┐   ┌──────────────────────────────┐
 │CronScheduler │────────────►│ run_queue (≤1/  │──►│ RunnerPool (N=1 GPU / 2 CPU) │
 │ (robfig/cron)│             │  assignment)    │   │ her tur: ctx.WithTimeout(120s)│
 └──────────────┘             └─────────────────┘   └──────────────────────────────┘
 ┌──────────────────────────┐   ┌───────────────────────────────┐
 │ OutboxPump (1 goroutine) │   │ SingleSignerChainWorker (=1)  │  nonce MUTEX altında
 │ due envelopes, jitter    │   │ chain_tasks FIFO              │  gas estimate +%20
 └──────────────────────────┘   └───────────────────────────────┘
 ┌──────────────────────────────┐ ┌───────────────────────┐ ┌──────────────────────────┐
 │ FinalizedEventListener       │ │ AuditWriter           │ │ Periyodik işler           │
 │ poll 2s, ≤100 blok, checkpoint│ │ write MUTEX + fsync   │ │ VoidExpired (1dk)         │
 │ exactly-once (chainId,tx,log)│ │ prevHash zinciri      │ │ AuditVerify (gece 02:00)  │
 │ → event bus (Go channel)     │ │ her 100 entry/24s →   │ │ AnchorAuditHead           │
 └──────────────────────────────┘ │ AnchorAuditHead       │ │ TTLSweeper (1sa)          │
                                  └───────────────────────┘ │ HealthMonitor (15s)       │
                                                            │ nonce purge (5dk)         │
                                                            └──────────────────────────┘
 Senkronizasyon noktaları: SQLite tx (+version kolonu), nonce mutex, audit mutex.
 Node'lar ARASI senkron çağrı YOK; koordinasyon = finalized chain state + idempotent peer mesajı.
```

### 3.13 Sınır koşulları

```
UC-B1 COLD START (ilk kurulum)
 [data dir yazılabilir?]─✗→ hata
 [passphrase ≥12?]──────✗→ hata
 Argon2id(passphrase, salt) → KEK → keygen{X25519, Ed25519, operator secp256k1 (ADR-K01), HMAC-JWT}
 → kayıt sihirbazı: Owner RegisterNode EIP-712 imzası (ADR-K01)
 → AES-256-GCM seal → keyring.seal (fsync, rename)
 → probe Ollama (opsiyonel) → probe RPC (chainId==10143?) → registerNode (chain task)
 → audit idx=0 NODE_REGISTERED (genesis prevHash=0x00..00)

UC-B3 WARM START / CRASH RECOVERY (hedef < 60 s)
 config → unseal (passphrase: env/dosya/prompt) → SQLite açılır (WAL replay)
 → migrations (DB sürümü > kod ise ÇIKIŞ) → key_version == on-chain? ✗→ alarm
 → UPDATE agent_runs SET status='failed', reason='interrupted' WHERE status='running'
 → outbox pump, chain worker, listener (checkpoint'ten) devam
 → audit head verify → scheduler start → /health = ready

UC-B2 GRACEFUL SHUTDOWN (SIGTERM/SIGINT, 30 s drain)
 yeni tetik yok, proxy 503 → istek/turn/tx drain (turn'ler iptal) → state persist
 → PRAGMA wal_checkpoint(TRUNCATE) → NODE_SHUTDOWN audit → keyring zeroize → SSE kapat → exit 0

UC-B4 BİLEŞEN ARIZALARI
 RPC yok        → chain worker durur, görevler kuyrukta, fallback RPC'ye geç
 Peer yok       → outbox backoff (12 deneme) → Dead → Admin alarmı
 LLM yok        → run failed(reason=llm_unavailable), sonraki tetikte tekrar
 >2 dk kesinti  → HealthMonitor → HEALTH_ALERT + SSE + push
```

---

## 4. VERİ MODELİ (SQLite 3, WAL, synchronous=FULL, foreign_keys=ON)

Ortak kurallar: Tüm zamanlar `INTEGER` unix ms UTC. Hash'ler `TEXT` hex (0x'siz, küçük harf). Düzenlenebilir satırlarda `version INTEGER` (optimistic concurrency). Ham tool çıktısı **hiçbir tabloda yok**.

```
-- (A) KİMLİK / ERİŞİM
node_identity_keys(key_version PK, node_id, x25519_pub, ed25519_pub, wallet_addr,
                   priv_sealed BLOB, kek_salt BLOB, status[active|retired|compromised],
                   created_at, retired_at)
officers_and_roles(wallet_addr PK, role[admin|officer|auditor], display_name,
                   failed_count, blocked_until, created_at, version)
auth_nonces(nonce PK, wallet_addr, expires_at, used_at)

-- (B) MCP TOOL
mcp_tools(tool_id PK, service_id, name UNIQUE, method, path, input_schema JSON,
          description, data_class[public|internal|confidential], agent_allowed BOOL,
          spec_hash, base_uri, auth_ref, enabled BOOL, created_at, version)

-- (C) PEER / FEDERASYON
peer_links(peer_wallet PK, peer_node_id, x25519_pub, ed25519_pub, key_version, endpoint,
           blob_endpoint, trust_state[pending|trusted|revoked|rejected], link_version,
           agreed_scope_hash, granted_scope_hash, paired_at, version)
peer_nonces(peer_wallet, nonce, expires_at, PK(peer_wallet, nonce))
tool_links(link_id PK, peer_wallet FK, direction[outbound|inbound], link_version,
           agreed_tools JSON, granted_tools JSON, scope_hash, grant_hash,
           status[proposed|countered|active|revoked|rejected], tx_hash, updated_at, version)
remote_jobs(job_id PK, link_id FK, link_version, direction, tool_name, blob_id, blob_hash,
            size, result_blob_id, result_hash, status, reason_code, created_tx, final_tx,
            terminal_at, expires_at)

-- (D) ŞABLON / ANLAŞMA
report_templates(template_id, version, name, purpose, format[json|csv], schema JSON,
                 csv_columns JSON, aggregation_rule JSON, forbidden_fields JSON,
                 min_group_size, max_bytes, template_hash UNIQUE, warning_flag,
                 created_at, PK(template_id, version))
report_agreements(agreement_id PK, local_role[requester|provider], counterparty_wallet FK→peer_links,
                  requester_wallet, provider_wallet, template_hash FK, terms JSON, terms_hash,
                  valid_from, valid_until, max_runs, runs_approved, runs_confirmed,
                  schedule_hint, cond_no_pii, cond_local_llm_only, cond_human_approval,
                  cond_max_bytes, lore_enabled, status, requester_sig, provider_sig,
                  propose_tx, decision_tx, cancel_tx, terms_delivered BOOL, version)

-- (E) ÇALIŞTIRMA (provider)
agent_assignments(assignment_id PK, agreement_id FK, prompt_version, prompt_text, prompt_hash,
                  tool_allowlist JSON, tool_list_hash, max_turns DEFAULT 5, cron_expr,
                  next_run_at, enabled, dry_run_result JSON, version)
agent_runs(run_id PK, assignment_id FK, mode[scheduled|manual|dryrun|rerun], rerun_note,
           model, status, reason, turns, repairs, started_at, ended_at, latency_ms,
           tool_trace JSON  -- [{seq,tool,arg_hash,result_digest,bytes,err,ms}] DİGEST ONLY)
reports(report_id PK, agreement_id FK, run_id FK, body_canonical BLOB, content_hash,
        validation JSON, egress_findings JSON  -- {field,pattern} DEĞER YOK
        status, anchor_tx, anchored_at, created_at, version)
approvals(approval_id PK, report_id FK, officer_wallet FK, decision[approve|reject|reject_rerun],
          reason_code, comment, signed_message, signature, device_id, decided_at)

-- (F) TESLİM
outbox_envelopes(envelope_id PK, report_id FK, idempotency_key UNIQUE, blob_path, attempts,
                 next_attempt_at, last_error, status[pending|inflight|acked|dead], expires_at)
inbound_reports(report_id PK, agreement_id FK, sender_node_id, idempotency_key UNIQUE,
                blob_path, received_hash, recomputed_hash, anchored_hash, schema_ok,
                status, ack_json, receipt_tx, dispute_tx, lore_status, received_at)

-- (G) CHAIN ALTYAPISI
chain_tasks(task_id PK, kind, ref_id, calldata BLOB, nonce, gas_limit, max_fee, tx_hash,
            attempts, status, error, created_at, UNIQUE(kind, ref_id))
chain_events(chain_id, tx_hash, log_index, block_number, contract, event_name, payload JSON,
             processed_at, PK(chain_id, tx_hash, log_index))
chain_checkpoint(chain_id PK, last_finalized_block, updated_at)

-- (H) AUDIT
audit_entries(idx PK, ts, event_type, actor, payload_refs JSON, payload_hash, prev_hash,
              entry_hash, format_version, anchor_tx)
  TRIGGER audit_no_update BEFORE UPDATE ON audit_entries BEGIN SELECT RAISE(ABORT,'append-only'); END;
  TRIGGER audit_no_delete BEFORE DELETE ON audit_entries BEGIN SELECT RAISE(ABORT,'append-only'); END;
  (anchor_tx sonradan yazılacağı için ⚠K-07: ayrı audit_anchors tablosu önerilir)
```

Toplam 20 tablo (SDD Şekil 12a/12b ile aynı). İndeksler: `report_agreements(status, valid_until)`, `reports(status, created_at)`, `outbox_envelopes(status, next_attempt_at)`, `chain_tasks(status, created_at)`, `audit_entries(event_type, ts)`, `agent_runs(assignment_id, started_at)` (NFR-P2).

Repository'ler (IRepository): `WithTx(ctx, fn)`, aggregate başına `Get/Save/List` (Save → `WHERE version=?`, 0 satır → `ErrConflict`), `BlobStore.Put/Get/Delete` (temp → fsync → rename).

---

## 5. AKILLI KONTRATLAR (Solidity 0.8.24, Hardhat, OpenZeppelin MIT)

> **v1.1 — ADR-K01/K02 sonrası nihai kontrat seti (bu bölümün aşağıdaki §5.1 taslağının YERİNE geçer):**
>
> ```
> EmbassyRegistry v2  (mevcut kontrat genişletilir, yeniden deploy; key = node(operator) adresi)
>   register(encPubKey, blobEndpoint, displayName, owner, deadline, ownerSig)   → NodeRegistered, NodeOwnerBound
>   setOfficer(officer, active, deadline, ownerSig)        msg.sender=node     → OfficerSet
>   freezeNode(node, deadline, ownerSig)                    herkes gönderebilir → NodeFrozen
>   rotateKey / updateEndpoint / updateDisplayName / deregister   (MEVCUT, değişmez)
>   views: isActive, keyVersionOf, ownerOf, isOfficer, ownerNonce
>   EIP-712 domain: EmbassyRegistry / "2"
>
> EmbassyAgreements v1 (YENİ; registry'yi IEmbassyRegistry ile okur)
>   proposeAgreement(id, provider, templateHash, termsHash, validUntil, maxRuns, deadline, officerSig)
>   acceptAgreement(id, deadline, officerSig) · rejectAgreement(id, reasonHash, deadline, officerSig)
>   cancelAgreement(id, deadline, officerSig) · requestCancellation(id, deadline, officerSig)
>   anchorReport(id, reportId, contentHash, deadline, approvalSig)   ← officer onayı ZİNCİRDE doğrulanır
>   confirmReceipt(id, reportId) · disputeReport(id, reportId, computedHash)   (node, imzasız)
>   anchorAuditHead(index, headHash) · isActive(id)
>   EIP-712 domain: EmbassyAgreements / "1"
>   Her imzalı çağrı: node aktif → doğru taraf → deadline → ECDSA.recover → isOfficer → durum
>
> EmbassyJobs (MEVCUT, değişiklik yok; yalnız yeni Registry adresine yeniden deploy)
> ```
>
> Aşağıdaki §5.1 tablosu, agreement/anchor fonksiyonlarının **anlamını** tanımlamak için korunmuştur;
> fonksiyon imzaları ve hangi kontratta oldukları için yukarıdaki blok ve ADR-K02 geçerlidir.

### 5.1 EmbassyRegistry.sol (v1.0 taslağı — semantik referans)

```
struct Node      { address wallet; bytes32 x25519Pub; bytes32 ed25519Pub; uint32 keyVersion;
                   string endpoint; string blobEndpoint; bool active; }
struct Agreement { bytes32 requesterNode; bytes32 providerNode; bytes32 templateHash;
                   bytes32 termsHash; uint64 validUntil; uint32 maxRuns; uint32 confirmed;
                   uint8 status; uint64 cancelReqA; uint64 cancelReqB; }
struct Anchor    { bytes32 contentHash; uint64 anchoredAt; uint8 state; /*0 none 1 anchored 2 confirmed 3 disputed*/ }

mapping(bytes32 => Node)                         nodes;       // nodeId
mapping(address => bytes32)                      nodeOfWallet;
mapping(bytes32 => Agreement)                    agreements;  // agreementId
mapping(bytes32 => mapping(bytes32 => Anchor))   anchors;     // agreementId => reportId
mapping(bytes32 => uint64)                       lastAuditIdx; mapping(bytes32 => bytes32) lastAuditHead;
```

```
Fonksiyon                                   Çağıran         Ön koşul (revert kodu)                     Event
──────────────────────────────────────────  ──────────────  ─────────────────────────────────────────  ─────────────────────────
registerNode(nodeId,x,ed,endpoint,blobEp)   şirket cüzdanı  nodeId boş; endpoint≠"" (E_NODE_EXISTS)    NodeRegistered
updateNode(nodeId,x,ed,endpoint,blobEp)     node sahibi     sahibi (E_NOT_OWNER); keyVersion++         NodeUpdated
deregisterNode(nodeId)                      node sahibi                                                 NodeDeregistered
proposeAgreement(id,providerNode,tH,trH,vu) requester node  iki node aktif; id kullanılmamış;          AgreementProposed
                                                            vu>now (E_BAD_VALIDITY)
acceptAgreement(id, officerSig)             provider node   Proposed; vu>now; officer sig (ADR-K02)    AgreementAccepted
rejectAgreement(id, reasonHash)             provider node   Proposed                                   AgreementRejected
cancelAgreement(id)                         requester node  Proposed (Active ise E_INVALID_STATE)      AgreementCancelled
requestCancellation(id)                     taraflardan biri Active; 14 gün pencere                     CancellationRequested
                                                            ikisi de (≤14g) → Cancelled                AgreementCancelled
anchorReport(id, reportId, contentHash)     provider node   isActive(id); reportId yeni                ReportAnchored
confirmReceipt(id, reportId)                requester node  anchored; confirmed++; ==maxRuns→Fulfilled ReceiptConfirmed
disputeReport(id, reportId, computedHash)   requester node  anchored; computed≠content                ReportDisputed
anchorAuditHead(nodeId, index, headHash)    node sahibi     index > last                               AuditHeadAnchored
views: getNode, getAgreement, getAnchor, isActive(id) (status==Active && now<validUntil), listNodes(offset,limit)
```

Event alanları NFR-E3'e göre: anlaşma ve rapor geçmişini yalnızca event'lerden yeniden kurmaya yetecek tüm değerler (id'ler, hash'ler, validUntil, maxRuns, txSender, blockTime).

### 5.2 EmbassyJobs.sol

```
proposeLink(toNode, scopeHash)                       → LinkProposed(linkId, from, to, scopeHash)
counterLink(linkId, scopeHash)          (alıcı)      → LinkCountered
acceptLink(linkId, expectedScopeHash)                → hash ≠ pending ise revert (E_SCOPE_MISMATCH); LinkActivated(version)
rejectLink(linkId)                                   → LinkRejected
setGrant(linkId, grantHash)             (provider)   → version++; LinkGrantSet
revokeLink(linkId)                      (iki taraf)  → LinkRevoked
createJob(linkId, version, blobHash, blobId, size, receiverKeyVersion)
                                                     → key ver eski ise revert (E_KEY_OUTDATED); JobCreated(jobId,...)
acceptJob(jobId) / rejectJob(jobId, code 1..8)       → JobAccepted / JobRejected
completeJob(jobId, resultHash, resultBlobId)         → JobCompleted
cancelJob(jobId)                        (gönderen, accept'ten önce) → JobCancelled
Kural: self-link yasak; inaktif node'a link yasak; payload ASLA on-chain değil (FR-F4).
```

### 5.3 Kontrat teslimatları

- Hardhat testleri: her fonksiyon için mutlu yol + yanlış çağıran + yanlış durum + süre dolumu + yeniden kullanım (SC-7: %100 geçiş).
- `scripts/deploy.ts`: deploy → verify → adresleri `deployments/monad-testnet.json` ve `.env` örneğine yazar (NFR-K3).
- Slither statik analizi CI'da (R11).
- Go binding: mevcut `services/shared/pkg/chain` istemcileri genişletilir (go-ethereum, ADR-K03).

---

## 6. API SPESİFİKASYONLARI

### 6.1 Dashboard REST — `https://node:8443/api/v1` (JWT Bearer; hata gövdesi: `{code, message, next_step, request_id}`)

```
AUTH
 POST /auth/nonce                {walletAddress}            → {nonce, message, expiresAt}        400,429
 POST /auth/verify               {wallet,nonce,signature}   → {token, role, expiresAt}           401,403,429
 POST /auth/refresh              —                          → {token} (8 sa tavan)               401
NODE
 GET  /health                    → NodeHealthDTO {mcp,llm,rpc,peers[],outbox,queue,lastAudit}
 GET  /node                      → kimlik, adresler, key_version, kontrat adresleri
 POST /node/register | /node/update                              (Admin)
SETTINGS (Admin)
 GET/PUT /settings               llm{provider,baseUrl,model}, defaultDataClass, notifications, cidrs
 GET/PUT /officers               rol atamaları
MCP TOOLS (Admin; Auditor GET)
 POST /mcp/services/import       {source|file, baseUri, auth}  → ImportResultDTO (preview)
 POST /mcp/services/import/confirm {selection[], classes{}}
 POST /mcp/services/discover     {cidrs[], useDocker}           → CandidateSpecDTO[]
 POST /mcp/services/{id}/resync
 GET  /mcp/tools                 ?class=&agent=
 PATCH /mcp/tools/{id}           {dataClass, agentAllowed}
 POST /mcp/tools/{id}/test       {args}                          → {status, ms, preview≤2KB}
PEERS (Admin)
 GET  /peers   POST /peers/pair {endpoint|wallet}   POST /peers/{w}/confirm   POST /peers/{w}/revoke
 GET  /directory                 (on-chain dizin + link işaretleri)
TEMPLATES (Officer)
 GET/POST /templates   GET /templates/{id}/versions   POST /templates/{id}/versions
AGREEMENTS
 GET  /agreements                ?status=&counterparty=&page=
 GET  /agreements/{id}
 POST /agreements/drafts         (wizard ara kayıt, chain yok)
 POST /agreements                {peerWallet, templateRef, terms, officerSig}   (Requester Officer)
 POST /agreements/{id}/decision  {decision, officerSig, reason?}               (Provider Officer)
 POST /agreements/{id}/withdraw | /cancel-request   {officerSig}
 POST /agreements/{id}/change-request {comment}
 PATCH /agreements/{id}/lore     {enabled}                                     (Requester Officer)
ASSIGNMENTS / RUNS (Admin)
 POST /agreements/{id}/assignments  {prompt, tools[], maxTurns, cron}
 POST /assignments/{id}/trigger     {mode: manual|dryrun}
 GET  /runs?assignment=   GET /runs/{id}   (trace = digest'ler)
APPROVALS (Officer)
 GET  /approvals                 → Page<ReportReviewDTO>
 GET  /approvals/{reportId}
 POST /approvals/{reportId}/decision {decision, reasonCode?, comment?, rerunNote?, signature, signedAt}
OUTBOX (Admin, Officer GET)
 GET  /outbox   POST /outbox/{id}/retry
INBOUND (Requester Officer)
 GET  /inbound   GET /inbound/{id}   GET /inbound/{id}/download   POST /inbound/{id}/dispute
 POST /inbound/{id}/lore | DELETE /inbound/{id}/lore
FEDERATION
 GET/POST /links  POST /links/{id}/decision  POST /links/{id}/grant  POST /links/{id}/revoke
 GET  /jobs   POST /jobs (test/demo için manuel dispatch)
AUDIT (Auditor, Admin)
 GET  /audit?type=&actor=&agreement=&from=&to=   POST /audit/verify {range}   POST /audit/export {range, format}
EVENTS
 GET  /events  (SSE, Last-Event-ID)
ADMIN JSON-RPC
 POST /admin/mcp  (methods: node.health, tools.list, assignments.list, runs.trigger,
                  approvals.list, outbox.retry ... — her biri REST karşılığına map, aynı RBAC)
```

### 6.2 SSE event tipleri (`/api/v1/events`)

```
run.started run.turn run.finished run.failed  report.validated report.pending report.decided
report.anchored delivery.attempt delivery.acked delivery.dead  inbound.verified inbound.disputed
agreement.status  peer.status  link.status job.status  health.alert  audit.integrity
Payload: id'ler + durum + sayılar. ASLA rapor içeriği değil.
```

### 6.3 MCP endpoint — `/mcp` (JSON-RPC 2.0, revision 2025-06-18, Bearer)

`initialize`, `tools/list` (yalnız enabled + istemcinin yetkili olduğu sınıflar), `tools/call`, `ping`. Hata: JSON-RPC `-32602` (şema), `-32001` (ErrToolDenied), `-32002` (ErrSSRFBlocked), `-32003` (ErrUpstreamTimeout).

### 6.4 Peer API — `https://node:9443/peer/v1` (NFR-X2, NFR-E2)

> **Uygulanan biçim ADR-K16 + ADR-K19'dur (1–2 Ara 2026):** imza düğüm cüzdanıyla (secp256k1, `\x19Embassy Peer Request v1`), başlıklar `X-Peer-Node / X-Peer-Ts (ms) / X-Peer-Nonce / X-Peer-Sig`, mesajlar tek `POST /peer/v1/messages` üzerinden `kind` ile (`pair.*`, `agreement.terms`, `agreement.change_request`, `agreement.terms_mismatch`, `report.deliver`), ayrıca imzasız `GET /health` ve imzalı `GET /links/{from}/{to}/scope?hash=`. 409 `TERMS_MISMATCH`, 400 `UNSUPPORTED_VERSION`, 2 MiB gövde ve 10 dk nonce aşağıdaki gibi uygulanır. Aşağıdaki blok özgün tasarım olarak kalıyor.

Zorunlu başlıklar:

```
X-Embassy-Node:        <sender nodeId hex>
X-Embassy-KeyVersion:  <uint32>
X-Embassy-Timestamp:   <unix seconds>     (|now - ts| ≤ 120 s)
X-Embassy-Nonce:       <16B base64url>    (peer_nonces; 10 dk saklanır)
X-Embassy-Signature:   base64(Ed25519(SHA256("EMB-PEER-v1\n"+METHOD+"\n"+PATH+"\n"+TS+"\n"+NONCE+"\n"+hex(SHA256(body)))))
Content-Type: application/json   (body ≤ 2 MB)
```

```
POST /pairing/request                 signed node record                 → 202 Ack | 401 | 409
POST /pairing/accept                  signed acceptance                  → 200
POST /agreements                      {agreementId, terms, template, requesterSig} → 200 | 409 TERMS_MISMATCH
POST /agreements/{id}/status          {status, txHash, reason?}          → 200 | 404
POST /reports                         EnvelopeV1 + Idempotency-Key       → 200 ReceiptAck | 401 | 409 | 413 | 422
POST /messages                        {agreementId, code}                → 200   (veri içermez)
GET  /links/{id}/scope                → kanonik scope listesi (hash kontrolü için)
GET  /health                          → {nodeId, version, apiVersion:"v1"}
Desteklenmeyen sürüm → 400 {code:"UNSUPPORTED_VERSION"} (NFR-S5)
```

### 6.5 Blob endpoint — `https://node:8098/v1/blobs/{blobId}`

> **Uygulanan tip ADR-K19 §2.3:** domain `AgentTaleEmbassy`, `BlobFetch(jobId, blobId, kind, ts)`, `?job=` + `X-Embassy-Ts` / `X-Embassy-Sig`, ±300 s ve tek kullanımlık imza; platform ve düğüm aynı tipi kullanır. Uniform 404 aynen.

İstek: `?jobId=…&exp=…` + `X-Embassy-EIP712-Signature`. Domain: `{name:"EmbassyJobs", version:"1", chainId:10143, verifyingContract:<EmbassyJobs>}`, type `BlobRequest(bytes32 jobId, bytes32 blobId, uint64 expiresAt)`. Kurtarılan imzacı == on-chain job'daki karşı taraf cüzdanı olmalı. **Her hata → 404** (varlık sızdırmaz).

---

## 7. KRİPTOGRAFİ VE İMZA FORMATLARI (tek doğruluk kaynağı — `internal/cryptox`)

```
Kanonik form      : RFC 8785 JCS (UTF-8, sıralı anahtarlar, ES6 sayı biçimi)
                    CSV → önce satır nesnelerine çevrilir, sonra JCS (⚠K-06)
templateHash      : SHA256(JCS(templateDefinition))
termsHash         : SHA256(JCS(terms))   terms = {agreementId, requesterNode, providerNode,
                    templateHash, validFrom, validUntil, maxRuns, schedule, conditions{...}, version:1}
contentHash       : SHA256(JCS(report))
scopeHash         : SHA256(JCS(sorted(toolList)))
audit entryHash   : SHA256(prevHash ‖ payloadHash ‖ SHA256(JCS({idx,ts,type,actor,format_version})))
                    payloadHash = SHA256(JCS(payload_refs)); genesis prevHash = 32×0x00

İMZA STANDARTLARI (ADR-K02):
 Zincir dışı — EIP-191 personal_sign (0x45), insan-okunur:
  LOGIN    : "Agent Tale Embassy login\nNode: {nodeAddr}\nWallet: {addr}\nNonce: {nonce}\nIssued: {iso8601}"
  REJECT   : "Agent Tale Embassy: report decision\nAgreement: {agreementId}\nReport: {reportId}\n
              Content: 0x{contentHash}\nDecision: {reject|reject_rerun}\nTime: {unix}"   (yalnız yerel audit)

 Zincirde doğrulanan — EIP-712 (= EIP-191 v0x01), eth_signTypedData_v4:
  Domain R = {name:"EmbassyRegistry",   version:"2", chainId:10143, verifyingContract:<Registry>}
  Domain A = {name:"EmbassyAgreements", version:"1", chainId:10143, verifyingContract:<Agreements>}
  [R] RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)   ← Owner
  [R] SetOfficer(address node,address officer,bool active,uint256 nonce,uint256 deadline)         ← Owner
  [R] FreezeNode(address node,uint256 nonce,uint256 deadline)                                     ← Owner
  [A] ProposeAgreement(bytes32 agreementId,address requester,address provider,bytes32 templateHash,
                       bytes32 termsHash,uint64 validUntil,uint32 maxRuns,uint256 deadline)        ← Req. Officer
  [A] AgreementDecision(bytes32 agreementId,bytes32 termsHash,uint8 decision,uint256 deadline)     ← Officer
       decision: 1 accept · 2 reject · 3 cancel · 4 requestCancellation
  [A] ReportApproval(bytes32 agreementId,bytes32 reportId,bytes32 contentHash,uint256 deadline)    ← Prov. Officer
 Test vektörleri: contracts/test/vectors/eip712.json (Hardhat/ethers üretir; Go + Dart aynı dosyayla test)
 Cüzdan ağı: officer/owner cüzdanında Monad testnet tanımlı olmalı (fon GEREKMEZ)
Anahtar saklama   : Argon2id(t=3, m=64MiB, p=2, 16B salt) → KEK → AES-256-GCM (12B nonce)
Oturum            : JWT HS256, HMAC anahtarı keyring'de; 30 dk, refresh ≤ 8 sa
Kütüphaneler      : golang.org/x/crypto (curve25519, hkdf, chacha20poly1305, argon2, sha3) BSD-3,
                    crypto/ed25519, crypto/aes (stdlib), secp256k1/keccak/tx/ABI → go-ethereum v1.13.14
                    (LGPL-3.0, adlandırılmış istisna — ADR-K03), OpenZeppelin EIP712+ECDSA (MIT)
Ekip KENDİ algoritma YAZMAZ; yalnızca bu primitifleri birleştirir (SDD Tablo 9).
Test vektörleri   : cryptox/testdata/*.json — her format için sabit vektör; Dart tarafı (EIP-191
                    mesaj üretimi) aynı vektörlerle test edilir.
```

---

## 8. ÖZELLİK DÖKÜMÜ — ADIM ADIM

Format: `F-kodu  Başlık  [kapsam]  — Sahip — Sprint — Bağımlılık`  ardından *Yapılacaklar* ve *Kabul*.
Sahip kısaltmaları: **FB** Furkan Berk · **AG** Arda Gül · **MY** Muhammed Yiğit Özgül.

### EPIC 0 — TEMEL / İSKELET (herkesin önünü açar)

```
F-FND-01  Monorepo modülü + go.work + Flutter projesi iskeleti [PoC-TAM] — FB — S0 — —
          Yap: services/embassy-node, apps/embassy_app, contracts/embassy, dev/embassy dizinleri;
               Makefile/Taskfile; .env.example.
          Kabul: `go build ./...`, `flutter build web`, `npx hardhat test` boş da olsa CI'da yeşil.

F-FND-02  ports paketi — 22 arayüz + DTO + typed error İMZALARI [PoC-TAM] — FB(+MY,AG review) — S0 — F-FND-01
          Yap: SDD Bölüm 4 tablolarını birebir Go interface'e dök; her biri için mockgen/elle mock.
          Kabul: 3 kişi imzaları onayladı (PR approve x2); interface değişikliği artık PR + 2 onay ister.

F-FND-03  Config (env + tek YAML dosyası) [PoC-TAM] — FB — S0 — F-FND-01        (NFR-S1)
F-FND-04  Structured JSON log + request/trace id + redaction filtresi [PoC-TAM] — MY — S0  (NFR-S2)
          Kabul: sentinel string içeren bir struct loglandığında çıktıda sentinel YOK (unit test).
F-FND-05  canon (JCS+SHA256) ve cryptox (sarmalayıcılar + test vektörleri) [PoC-TAM] — MY — S0–S1
F-FND-06  CI: go vet, go test -race, coverage ≥70% (çekirdek), flutter analyze/test, hardhat test,
          slither, lisans kapısı (go-licenses / license_checker) [PoC-TAM] — FB — S0–S1  (NFR-I6, S4)
          Lisans kapısı ADR-K03 §4.2'ye göre: go-ethereum adlandırılmış istisna; go-ethereum/cmd import'u,
          go-ethereum `replace` direktifi ve eksik THIRD_PARTY_NOTICES.md → FAIL.
          + THIRD_PARTY_NOTICES.md ve Dockerfile'lara /licenses/ kopyalama (ADR-K03 L3–L4).
F-FND-07  Sentetik WMS servisi (shipments, stock, consignee[fake PII]) + openapi.json + veri
          üreteci + 200 sentinel string [PoC-TAM] — MY — S1 — F-FND-01   (NFR-L5, SC-2)
F-FND-08  docker-compose.two-node.yml (node-a, node-b, ollama, wms-sim, opsiyonel hardhat),
          dev CA ile TLS sertifikaları [PoC-TAM] — FB — S1→S6 (kademeli) — F-FND-07  (NFR-K2)
F-FND-09  ⚠ Bölüm 15'teki AÇIK KARARLARIN kapatılması (karar kaydı docs/mimari/embassy/ADR-*.md) — HERKES — S0
```

### EPIC 1 — DEPOLAMA, AUDIT, KEYRING (AuditAndStorageSubsystem)

```
F-STO-01  SQLite açılışı: WAL, synchronous=FULL, foreign_keys, busy_timeout; migration runner
          (forward-only, sürüm tablosu, "DB kodu aşıyorsa başlama") [PoC-TAM] — FB — S1   (NFR-R2, I5)
F-STO-02  20 tablonun 0001_init.sql'i + indeksler + audit triggerları [PoC-TAM] — FB — S1
F-STO-03  IRepository: WithTx + aggregate repo'ları + optimistic version [PoC-TAM] — FB — S1–S2
F-STO-04  FileStore (temp→fsync→rename) + BlobStore Put/Get/Delete [PoC-TAM] — FB — S1
F-STO-05  KeyringVault: Argon2id KEK, AES-GCM seal/unseal, Sign(purpose), SharedSecret,
          SignTransaction, zeroize; anahtarlar API'den asla dönmez [PoC-TAM] — MY — S1   (FR-N1, NFR-X4)
          Kabul: yanlış passphrase → ErrPassphraseIncorrect; log/heap dump'ta özel anahtar yok (test).
F-STO-06  HashChainAuditLogger: AppendAuditEntry (mutex+fsync), Subscribe [PoC-TAM] — MY — S1  (FR-U1,U2,U7)
F-STO-07  AuditIntegrityVerifier: streaming verify, ilk kırık idx; on-chain cross-check;
          gece işi [PoC-TAM] — MY — S5 — F-CHN-04   (FR-U3,U4, NFR-P4: 10k entry <10s)
F-STO-08  Audit head anchoring (100 entry / 24 sa) [PoC-TAM] — MY — S5 — F-CHN-02   (FR-U5)
F-STO-09  Audit QueryEntries + ExportSigned (JSON/CSV, Ed25519 imzalı) [PoC-TAM] — MY — S5  (FR-U6)
F-STO-10  TTLSweeper (blob + decrypted inbound, 7 gün) [PoC-TAM] — FB — S6   (FR-F6, UC-23)
F-STO-11  Online backup komutu (SQLite backup API) + restore sonrası gap raporu [PoC-BASİT] — FB — S8
```

### EPIC 2 — BLOCKCHAIN (kontratlar + BlockchainSubsystem)

```
F-CHN-01  EmbassyRegistry v2 (MEVCUT kontratın genişletilmesi): owner bağlama (register'a ownerSig),
          setOfficer, freezeNode, isOfficer/ownerOf view'ları, IEmbassyRegistry güncellemesi +
          Hardhat testleri [PoC-TAM] — FB — S0–S2  (SC-7, ADR-K01/K02)
F-CHN-02  SingleSignerChainWorker: chain_tasks FIFO, nonce mutex, gas estimate+marj, 3 retry,
          fallback RPC [PoC-TAM] — FB — S1–S2   (NFR-R4, P3)
F-CHN-03  ABI binding'leri: mevcut shared/pkg/chain istemcileri (go-ethereum, ADR-K03) Registry v2 ve
          EmbassyAgreements için genişletilir [PoC-TAM] — FB — S2
F-CHN-04  FinalizedEventListener: `finalized` tag, ≤100 blok pencere, checkpoint, exactly-once,
          Go channel event bus [PoC-TAM] — FB — S2   (NFR-E3)
          Kabul: entegrasyon testi Monad testnet'te eth_getLogs + finalized çalışıyor (SDD notu).
F-CHN-05  IChainRegistry / IChainAnchorService / IChainCheckpoints implementasyonları [PoC-TAM] — FB — S2–S3
F-CHN-06  Deploy scripti + adres çıktısı + verify [PoC-TAM] — FB — S2   (NFR-K3)
F-CHN-07  EmbassyJobs.sol + testler [PoC-TAM] — FB — S4–S5   (FR-F2..F5)
F-CHN-08  Yerel Hardhat zinciri fallback profili (R2 B planı) [PoC-TAM] — FB — S3
F-CHN-09  EmbassyAgreements.sol (YENİ): propose/accept/reject/cancel/requestCancellation (officer EIP-712),
          anchorReport(approvalSig), confirmReceipt, disputeReport, anchorAuditHead, isActive;
          contracts/test/vectors/eip712.json üretimi; shared/pkg/eip712 (embassyblob/eip712.go'dan
          genelleştirme) + node tarafı ön doğrulama; OfficerSet → officers_and_roles senkronu
          [PoC-TAM] — FB (kontrat) + MY (Go eip712 + senkron) — S1–S3  (ADR-K02)
```

### EPIC 3 — GATEWAY VE KİMLİK (EmbassyAPIGateway)

```
F-GW-01   EdgeReverseProxy: TLS1.3 (min 1.2), body 2MB, per-IP rate limit, iç rota koruması [PoC-TAM] — AG — S1
F-GW-02   WalletAuthGuard: nonce (5dk, tek kullanım), EIP-191 recover, JWT 30dk/8sa,
          5 hata/10dk → 15dk blok [PoC-TAM] — AG — S1–S2   (FR-N3, NFR-X8, UC-02)
F-GW-03   RBACAuthorizer: rota→rol matrisi (Bölüm 9 Tablo 11'den), gelen cüzdan header'larını
          sil, Admin approve edemez [PoC-TAM] — AG — S2   (FR-N4, NFR-X9)
          Kabul: otomatik "yetki matrisi testi" — her rota × her rol → beklenen 200/403.
F-GW-04   Router + REST handler'ları (Bölüm 6.1) — port'lara ince facade [PoC-TAM] — AG — S2→S6
F-GW-05   SSEEventBroker (IAuditLog.Subscribe'dan beslenir, Last-Event-ID) [PoC-TAM] — AG — S3  (FR-W4)
F-GW-06   HealthMonitor (/health, 15s probe, >2dk alarm) [PoC-TAM] — AG — S3   (FR-N6, NFR-S3)
F-GW-07   ErrorCatalogue: Err* → {code, message, next_step}; stack trace yok [PoC-TAM] — AG — S2  (NFR-U4)
F-GW-08   Node init/register akışı (UC-01 / UC-B1) — setup endpoint'leri [PoC-TAM] — AG+MY — S2
F-GW-09   /admin/mcp JSON-RPC façade + embassyctl basit CLI [PoC-BASİT] — AG — S7
F-GW-10   Push bildirim göndericisi (FCM, veri içermez) [PoC-BASİT] — AG — S6   (FR-H4)
```

### EPIC 4 — MCP TOOL KATMANI (MCPToolSubsystem)

```
F-MCP-01  SSRFNetGuard: custom Dialer, DNS çöz→IP pinle, ALLOWED_TOOL_CIDRS, metadata/link-local
          red, redirect kapalı, max yanıt boyutu [PoC-TAM] — FB — S1   (FR-M6, NFR-X7)
          Kabul: 15+ negatif test (169.254.169.254, DNS rebinding, 302→iç IP, IPv6 ::1, decimal IP).
F-MCP-02  OpenAPIImporter: OAS 3.x + Swagger 2.0 (dosya/URL, ≤10MB) → tool+inputSchema;
          shared OpenAPI paketi yeniden kullanılır [PoC-TAM] — FB — S1–S2   (FR-M1, NFR-E5)
F-MCP-03  ToolCatalogueManager: data class, agent flag, Confidential default-deny, resync diff [PoC-TAM] — FB — S2  (FR-M4)
F-MCP-04  UpstreamHttpExecutor: BuildRequest, servis başına static header/bearer, 10s timeout [PoC-TAM] — FB — S2
F-MCP-05  TestTool: 2KB önizleme, hassas alan maskeleme, kalıcılaştırma yok [PoC-TAM] — FB — S2  (FR-M5, UC-04)
F-MCP-06  MCPJsonRpcServer /mcp (initialize, tools/list, tools/call, ping; bearer;
          rev 2025-06-18) [PoC-TAM] — FB — S2   (FR-M3, NFR-I4, E1)
          Kabul: referans MCP istemcisi (ör. MCP Inspector) ile bağlanıp tool çağrılıyor.
F-MCP-07  IMCPToolCaller.CallTool: IsToolInScope + trace digest (argHash, resultDigest) [PoC-TAM] — FB — S3  (FR-M7, E4)
F-MCP-08  PathfinderDiscovery: onaylı CIDR tarama, well-known path'ler; Docker socket opsiyonel [PoC-BASİT] — FB — S6  (FR-M2)
```

### EPIC 5 — ANLAŞMA VE FEDERASYON (ContractAndFederationSubsystem)

```
F-FED-01  PeerRestServer iskeleti: Ed25519 imza doğrulama, ts ±2dk, nonce replay, bounded pool,
          per-peer rate limit, /peer/v1 sürümleme [PoC-TAM] — FB — S2   (NFR-X2, P5, S5)
F-FED-02  Peer HTTP istemcisi (aynı imza şemasını üretir) + outbox tabanlı mesaj gönderimi [PoC-TAM] — FB — S2
F-FED-03  Pairing: dizinden kayıt oku → imzalı istek → karşı Admin onayı → trusted; revoke
          (aktif anlaşmalar askıya) [PoC-TAM] — FB — S2–S3   (FR-N5, UC-05)
F-FED-04  TemplateRegistry: JSON Schema 2020-12 doğrulama, CSV kolon spec → row schema,
          örnek kayıt doğrulama, sürümleme, templateHash [PoC-TAM] — FB — S2   (FR-A1, UC-06)
F-FED-05  ProposeAgreement: termsHash, officer EIP-712 (ADR-K02), chain task, peer'e terms [PoC-TAM] — FB — S3  (FR-A2..A4, UC-07)
F-FED-06  Inbound terms: on-chain termsHash ile doğrulama (TERMS_MISMATCH), feasibility check [PoC-TAM] — FB — S3  (UC-08)
F-FED-07  DecideAgreement (accept/reject/change-request) [PoC-TAM] — FB — S3   (FR-A5)
F-FED-08  WithdrawOrCancel + 14 gün içinde karşılıklı iptal (tek taraflı istek süresi dolunca düşer, otomatik iptal yok — ADR-K16 §2.5) + Expiry gözlemi (blok zamanı) [PoC-TAM] — FB — S4  (FR-A6, A7, UC-09)
F-FED-09  IAgreementState: GetAgreement, CheckRunAllowed, CheckDeliveryAllowed [PoC-TAM] — FB — S3
F-FED-10  Event→durum projeksiyonu: finalized event'lerden report_agreements güncelleme [PoC-TAM] — FB — S3
F-FED-11  Node dizini listeleme (cache + "stale" işareti) [PoC-TAM] — FB — S4   (FR-F1, UC-18)
F-FED-12  Tool link: propose/counter/accept(expectedHash)/reject; scope listesi saklama [PoC-TAM] — FB — S5  (FR-F2, UC-19)
F-FED-13  Grant / ungrant / revoke, effective scope = agreed ∪ granted [PoC-TAM] — FB — S5  (FR-F3, UC-20)
F-FED-14  RemoteJobOrchestrator — gönderen: encrypt, blob, createJob, sonuç çek/doğrula [PoC-TAM] — FB — S5–S6  (FR-F4, UC-21)
F-FED-15  RemoteJobOrchestrator — alıcı: 8 adımlı kontrol sırası, officer onayı opsiyonel,
          accept finalized → çalıştır → completeJob [PoC-TAM] — FB — S6   (FR-F5, UC-22)
F-FED-16  BlobStoreEndpoint :8098, EIP-712 doğrulama, uniform 404 [PoC-TAM] — FB — S5
F-FED-17  IToolScopeVerifier (run ve job bağlamı) [PoC-TAM] — FB — S3 (run), S5 (job)
```

### EPIC 6 — ÇALIŞTIRMA VE DOĞRULAMA (ExecutionAndValidationSubsystem)

```
F-EXE-01  LLMAdapter: OpenAI-compat /v1/chat/completions + tools; Ollama varsayılan; shared LLM
          paketi; cloud adaptör flag'i (varsayılan kapalı, agreement+Admin izni) [PoC-TAM] — MY — S2  (FR-E3, NFR-E4)
F-EXE-02  BindAgent: template'ten prompt üretimi, allow-list (Confidential red), maxTurns,
          cron parse, prompt versiyonlama, zorunlu dry-run [PoC-TAM] — MY — S3   (FR-E1, UC-10)
F-EXE-03  LocalAgentRunner: ≤5 tur, 120s/tur (1 retry), 3 ardışık tool hatası → fail,
          tur limitinde tool'suz final; ham veri sadece RAM; trace digest [PoC-TAM] — MY — S3  (FR-E4,E5, UC-11)
F-EXE-04  CronScheduler: 5 alan UTC (robfig/cron), CheckRunAllowed, assignment başına ≤1 kuyruk,
          skipped kaydı [PoC-TAM] — MY — S3   (FR-E2, NFR-P5)
F-EXE-05  SchemaAndEgressValidator — şema: JSON (santhosh-tekuri/jsonschema, 2020-12) ve CSV
          (kolon sırası, tip, delimiter) [PoC-TAM] — MY — S3   (FR-E6, UC-12)
F-EXE-06  Egress: forbidden fields, PII regex (e-posta, TR telefon, TCKN + checksum, TR IBAN
          + mod-97), min group size, max bytes; bulgu = {path, kind} DEĞER YOK [PoC-TAM] — MY — S3  (FR-E7, NFR-L1)
F-EXE-07  Repair adımı (tek sefer, ihlal yolları LLM'e), ikinci başarısızlıkta run failed [PoC-TAM] — MY — S3
F-EXE-08  CanonicalHash (canon paketinden) [PoC-TAM] — MY — S3   (FR-E8)
F-EXE-09  Reject-rerun: officer notunu prompt'a versiyonlu ek, run hakkı sadece onayda düşer [PoC-TAM] — MY — S4  (UC-14)
F-EXE-10  LoreChunkIngester: yapıya göre chunk (bölüm/tablo/satır grubu), metadata
          {agreementId, reportId, contentHash, templateVersion, date}, yerel index (SQLite FTS5),
          remove [PoC-BASİT] — MY — S6   (FR-D7, D8, UC-25)
F-EXE-11  Startup sweep: running → failed(interrupted) [PoC-TAM] — MY — S4   (NFR-R6)
```

### EPIC 7 — ONAY VE TESLİM (ApprovalAndDeliverySubsystem)

```
F-DLV-01  ApprovalQueueManager: EnqueueDraft, GetPendingDrafts (sayfalı), hatırlatma, VoidExpired [PoC-TAM] — MY — S3  (FR-H1,H4,H5)
F-DLV-02  SignatureVerifier: APPROVAL mesajını yeniden üret → recover → rolü Officer mı? [PoC-TAM] — MY — S3  (FR-H3)
F-DLV-03  SubmitApprovalDecision: approve/reject/reject_rerun + reason; approve → AnchorReport kuyruğu [PoC-TAM] — MY — S3–S4  (UC-13, UC-14)
F-DLV-04  EnvelopeCryptoEngine: Seal/Open (Bölüm 3.11/7), padding, AAD, imza; test vektörleri [PoC-TAM] — MY — S2–S3  (FR-D2, NFR-X3)
F-DLV-05  Pre-delivery check: stored hash == approved hash, template/version/size [PoC-TAM] — MY — S4  (FR-D6, SCN-08)
F-DLV-06  TransactionalOutboxPump: aynı tx'te state+envelope, backoff 30s→30dk ±%20, 12 → Dead,
          RetryEnvelope, restart sonrası devam [PoC-TAM] — MY — S4   (FR-D3, NFR-R1, R3)
F-DLV-07  InboundEnvelopeVerifier: dup→eski ACK, decrypt, CheckDeliveryAllowed, schema, hash vs
          anchor, verified / verified-with-violations / disputed; ConfirmReceipt / DisputeReport [PoC-TAM] — MY — S4  (FR-D4, D5)
F-DLV-08  IOutboxService (ListEnvelopes, RetryEnvelope) [PoC-TAM] — MY — S4
F-DLV-09  Requester tarafı indirme (yalnız verified) + manuel dispute [PoC-TAM] — MY — S5
```

### EPIC 8 — FLUTTER WEB DASHBOARD (PresentationSubsystem)

```
F-UI-01   Uygulama iskeleti: routing (go_router), tema (WCAG AA token'ları), API client, SSE client,
          hata kataloğu gösterimi, responsive 360→1920 [PoC-TAM] — AG — S1–S2   (NFR-U4, U5)
F-UI-02   Wallet bağlantısı (web: MetaMask/EIP-1193; mobil: WalletConnect/Reown) + EIP-191 mesaj
          üreticisi (Bölüm 7 ile aynı vektör testleri) [PoC-TAM] — AG — S2 — ⚠K-08
F-UI-03   Login ekranı + rol bazlı yönlendirme (Fig 17) [PoC-TAM] — AG — S2
F-UI-04   Kurulum sihirbazı (UC-01) [PoC-TAM] — AG — S3
F-UI-05   Dashboard: health kartları + son aktivite (Fig 18) [PoC-TAM] — AG — S3
F-UI-06   MCP Tools: import akışı, sınıflandırma, test çağrısı (Fig 19) [PoC-TAM] — AG — S3
F-UI-07   Peers + node dizini + pairing onayı [PoC-TAM] — AG — S4
F-UI-08   Templates: alan editörü, JSON Schema import, örnek doğrulama [PoC-TAM] — AG — S4
F-UI-09   Agreements listesi + detay (tx linkleri, runs used) (Fig 20) [PoC-TAM] — AG — S4
F-UI-10   4 adımlı Propose wizard: template → terms → review(hash'ler) → sign (Fig 21) [PoC-TAM] — AG — S4  (FR-W2, NFR-U2)
F-UI-11   Agreement karar ekranı (feasibility, accept/reject/change) [PoC-TAM] — AG — S4
F-UI-12   Assignment bağlama + dry-run sonucu + run listesi/trace [PoC-TAM] — AG — S5
F-UI-13   Approval Queue + Report Review: içerik, şablon kapsama diff'i, validation/egress rozetleri,
          trace, hash, approve/reject/rerun → imza (≤3 aksiyon) (Fig 22) [PoC-TAM] — AG — S5  (NFR-U1)
F-UI-14   Outbox + Inbound (verified raporlar, indirme, dispute, Lore toggle) [PoC-TAM] — AG — S5–S6
F-UI-15   Audit Trail: filtre, entry detayı, Verify integrity, export (Fig 23) [PoC-TAM] — AG — S6
F-UI-16   Links & Jobs ekranları [PoC-TAM] — AG — S6
F-UI-17   Settings (LLM, varsayılan sınıf, bildirim kanalları, officer rolleri) [PoC-TAM] — AG — S6  (FR-W5)
F-UI-18   Canlı ilerleme (SSE) tüm ilgili ekranlarda [PoC-TAM] — AG — S5   (FR-W4)
F-UI-19   Node tarafından web build servis edilmesi (/ altında, CSP başlıkları) [PoC-TAM] — AG+FB — S6  (NFR-K4)
F-UI-20   Owner & Officer yönetimi: kayıtta owner imzası (RegisterNode), officer ekle/çıkar (Admin önerir →
          Owner EIP-712 imzalar → pending → OfficerSet ile aktif), acil "Freeze node"; "Monad testnet'i
          cüzdana ekle" adımı; tüm kararlar eth_signTypedData_v4 + imza öncesi alan özeti; Dart typed-data
          builder eip712.json vektörleriyle test [PoC-TAM] — AG — S2 (imza katmanı), S4 (ekranlar)  (ADR-K01/K02)
```

### EPIC 9 — MOBİL ONAYLAYICI

```
F-MOB-01  Android hedefi (aynı Flutter kod tabanı), node URL eşleştirme (QR) [PoC-BASİT] — AG — S6
F-MOB-02  FCM push (veri yok), biyometrik kilit (local_auth) [PoC-BASİT] — AG — S6
F-MOB-03  Kompakt review + Approve&Sign (WalletConnect) — 3 aksiyon; device_id kaydı (Fig 24) [PoC-BASİT] — AG — S6–S7  (FR-H6, SCN-10)
F-MOB-04  APK release build; iOS sadece hesap varsa [PoC-BASİT] — AG — S7
```

### EPIC 10 — ENTEGRASYON, TEST, DEĞERLENDİRME

```
F-TST-01  e2e harness: compose'u ayağa kaldır, iki node'u scriptle kur (SCN-01..02) — MY — S5
F-TST-02  SCN-01..SCN-11 otomatik e2e testleri — MY (sahip), herkes katkı — S5–S8
F-TST-03  SC-2 sentinel testi: tüm çıkış trafiğini (tcpdump/proxy) + logları tara — FB — S7
F-TST-04  Prompt injection payload seti (≥20) + raporu — FB — S7   (NFR-X6)
F-TST-05  Failure injection: kill -9 (10 nokta), 10dk partition, 5dk RPC kesintisi — MY — S7  (SC-8, NFR-R2)
F-TST-06  Performans: run süresi (GPU/CPU), kuyruk 1000 rapor <2s, 100 tx p95<30s, audit 10k<10s,
          peer 20 rps — MY — S7   (SC-11)
F-TST-07  72 saat soak testi (10 dk'da bir run) — MY — S7–S8 (başlat ve izle)   (NFR-R5)
F-TST-08  Audit tamper deneyleri: 1/2/10 entry × 50 deneme — MY — S7   (SC-6)
F-EVL-01  30 görevlik değerlendirme seti + referans hesaplamalar — AG — S6
F-EVL-02  Yerel vs bulut LLM karşılaştırması (sadece sentetik veri) — AG — S7–S8   (SC-9, ⚠K-09)
F-EVL-03  Kullanılabilirlik testi ≥5 katılımcı, SUS — AG — S8   (SC-10)
F-EVL-04  İstatistik analiz + sınırlılıklar — AG — S8
F-DOC-01  README + operator runbook (kurulum, anahtar yedeği, restore, sorun giderme) — FB — S8  (NFR-S6, SC-12)
F-DOC-02  Üçüncü kişi kurulum denemesi (≤60 dk) — HERKES — S8   (SC-12)
F-DOC-03  Tez bölümleri (rolling) — FB lider — S3→S9
F-DOC-04  Demo scripti + yedek video + poster + slaytlar — AG lider — S9–S10
```

### Özellik sayımı

```
EPIC 0 Temel ...........  9    EPIC 6 Çalıştırma ...... 11
EPIC 1 Depolama/Audit .. 11    EPIC 7 Onay/Teslim .....  9
EPIC 2 Blockchain ......  9    EPIC 8 Web UI .......... 20
EPIC 3 Gateway ......... 10    EPIC 9 Mobil ...........  4
EPIC 4 MCP ............  8    EPIC 10 Test/Eval/Doc .. 17
EPIC 5 Federasyon ...... 17    TOPLAM ................ 125
```

---

## 9. EKİP İŞ BÖLÜMÜ (3 KİŞİ)

SDD Tablo 6'daki 4 satır ve RAD iş paketi liderlikleri (WP4=Furkan, WP5=Yiğit, WP6=Arda) esas alınarak:

```
┌─────────────────────┬──────────────────────────────────────────────┬───────────────────────────┐
│ Kişi                │ Sahip olduğu alt sistemler / paketler         │ Yedek (review + bilgi)    │
├─────────────────────┼──────────────────────────────────────────────┼───────────────────────────┤
│ FURKAN BERK (FB)    │ storage (DB, migration, repo, FileStore,      │ Yiğit (chain + storage)   │
│ "Ağ ve zincir"      │   TTL) · mcptool · federation (peer API,       │                           │
│                     │   templates, agreements, links, jobs, blob) · │                           │
│                     │   chain (worker, listener, bindings) ·         │                           │
│                     │   Solidity kontratları · compose/CI · runbook │                           │
│                     │ WP: WP4 lider, WP3/WP9 lider                  │                           │
├─────────────────────┼──────────────────────────────────────────────┼───────────────────────────┤
│ M. YİĞİT ÖZGÜL (MY) │ execution (LLM, runner, scheduler, validator,  │ Furkan (federation ile    │
│ "Ajan, kripto,      │   egress, Lore) · delivery (approval, sig,     │   sınır: IAgreementState, │
│  güven"             │   envelope crypto, outbox, inbound) ·          │   IInboundEnvelope)       │
│                     │   storage/audit + keyring · canon/cryptox ·    │                           │
│                     │   WMS sim · e2e/failure/perf testleri          │                           │
│                     │ WP: WP5 lider, WP7 lider (WP2 tamamlandı)      │                           │
├─────────────────────┼──────────────────────────────────────────────┼───────────────────────────┤
│ ARDA GÜL (AG)       │ gateway (TLS, auth, RBAC, REST, SSE, health,   │ Yiğit (gateway güvenlik   │
│ "Arayüz ve deneyim" │   error catalogue, push) · Flutter web ·       │   review'u), Furkan (UI   │
│                     │   mobil · admin CLI · değerlendirme çalışması │   ↔ API sözleşmesi)       │
│                     │   (LLM karşılaştırma, SUS) · demo/poster/slayt│                           │
│                     │ WP: WP6 lider, WP8 lider, WP10 lider           │                           │
└─────────────────────┴──────────────────────────────────────────────┴───────────────────────────┘
```

Yük dengesi notu: Furkan'ın yükü en yüksek (federation + chain + kontratlar). Gerekirse **F-FED-11..17 (federasyon/job, UC-18..23)** S5–S6'da Yiğit'le eşli yapılır; **F-MCP-08 (discovery)** ilk kesilecek iştir (BASİT kapsam zaten).

Arayüz sözleşmesi kuralı ("contract-first"): Bir alt sistemin sahibi bitmeden tüketen kişi **mock** ile çalışır. Örn. Arda S2'de gateway'i `ports.IAgreement` mock'u ile geliştirir; Furkan S3'te gerçeğini bağlar. Entegrasyon `cmd/embassy/main.go`'da tek satırlık değişikliktir.

Haftalık ritim:

```
Pzt 20:00  Sprint planlama (30 dk) — Bu belgeden F-kodları sprint board'a
Per 20:00  Entegrasyon günü (60 dk) — main'e merge, iki node demo smoke testi
Paz        Danışmana kısa ilerleme notu (gerektiğinde)
Her PR     En az 1 review (ports/ değişikliğinde 2), CI yeşil
```

---

## 10. SPRİNT PLANI VE GANTT

RAD takvimine (WP3 bitiş 15 Kas, WP4 2–29 Kas, WP5 16 Kas–13 Ara, WP6 16 Kas–20 Ara, WP7 7 Ara–3 Oca, WP8 14 Ara–3 Oca, WP9 –8 Oca, WP10 4–15 Oca) uyumludur.

```
Sprint  Tarih                 Odak / Çıkış kriteri (Sprint sonu DEMO)
──────  ────────────────────  ───────────────────────────────────────────────────────────────────
S0      02–08 Kas 2026        İskelet, ports imzaları, ⚠kararlar, CI, kontrat taslağı.
                              DEMO: boş node açılıyor, /health 200, hardhat test koşuyor.
S1      09–15 Kas             DB+migration, keyring, audit append, SSRF guard, TLS edge, nonce login
                              backend, WMS sim, Flutter iskelet. (SDD teslimi 15 Kas)
                              DEMO: node init (UC-B1 local), wallet login API, WMS çağrısı guard'dan geçiyor.
S2      16–22 Kas             Registry kontrat testnet'te, chain worker+listener, OpenAPI import,
                              MCP endpoint, peer API imzaları, template registry, LLM adapter,
                              envelope crypto, RBAC, Login ekranı.
                              DEMO: SCN-01'in %80'i (register, import, tool test, MCP client).
S3      23–29 Kas             Pairing, propose/accept uçtan uca, runner+scheduler+validator+repair,
                              approval queue+sig, dashboard/MCP/setup ekranları, SSE, health.
                              DEMO: SCN-01 + SCN-02 tam; bir run → pending_approval (API ile onay).
S4      30 Kas–06 Ara         Anchor + outbox + inbound verify + receipt/dispute, iptal/expiry,
                              rerun, startup sweep; Peers/Agreements/Wizard UI.
                              DEMO: ★ SCN-03 HAPPY PATH UÇTAN UCA (iki ayrı Docker ağı). ★
S5      07–13 Ara             EmbassyJobs, link/grant, blob endpoint, audit verify+anchor+export,
                              Review/Approval UI, assignment UI, e2e harness.
                              DEMO: SCN-04, SCN-05, SCN-08, SCN-09; UI'dan onay.
S6      14–20 Ara             Remote job alıcı/gönderen, Lore, TTL, discovery(basit), mobil,
                              Audit/Links/Settings UI, web build node'dan, eval seti.
                              DEMO: UC-21/22 remote job; mobil onay (SCN-10). FEATURE FREEZE.
S7      21–27 Ara             SADECE test + düzeltme: failure injection, perf, sentinel, injection,
                              soak başlat, LLM karşılaştırma koşuları, admin CLI.
                              DEMO: SCN-06, SCN-07, SCN-11; SC tablosunun ilk ölçümleri.
S8      28 Ara–03 Oca 2027    Soak bitir, SUS testi, README/runbook, 3. kişi kurulum, analiz.
                              Tez taslağı danışmana (28 Ara hedef).  DEMO: SC-1..SC-12 sonuç tablosu.
S9      04–10 Oca             Danışman düzeltmeleri, tez final (8 Oca), demo script, yedek video.
S10     11–15 Oca             Poster, slayt, prova x2, son düzeltmeler. Final sunum.
```

```
GANTT (█ = aktif, ▒ = destek/düzeltme)          Kas                       Ara                       Oca
                                     H:  02  09  16  23  30 | 07  14  21  28 | 04  11
Epic0 Temel / iskelet  (FB,MY)          ███ ██▒ ▒
Epic1 Depolama/Audit/Keyring (FB,MY)    ▒▒  ███ ██▒ ▒   ▒   | ███ ▒   ▒   ▒
Epic2 Kontrat+Chain (FB)                ███ ███ ███ ██▒ ▒   | ███ ▒
Epic3 Gateway (AG)                          ███ ███ ███ ██  | ██  ██  ▒
Epic4 MCP katmanı (FB)                      ███ ███ ██  ▒   |     ██  ▒
Epic5 Anlaşma (FB)                              ██  ███ ███ |
Epic5 Federasyon/Job (FB+MY)                                | ███ ███ ▒
Epic6 Çalıştırma (MY)                           ██  ███ ███ | ▒   ██  ▒
Epic7 Onay/Teslim (MY)                          ██  ███ ███ | ██  ▒   ▒
Epic8 Web UI (AG)                           ██  ██  ███ ███ | ███ ███ ▒
Epic9 Mobil (AG)                                            |     ███ ██
Epic10 e2e/failure/perf (MY)                                | ██  ██  ███ ██
Epic10 Değerlendirme (AG)                                   |     ██  ███ ███
Dokümantasyon/Tez (FB lider)            ▒   ██▒ ▒   ▒   ▒   | ▒   ▒   ▒   ███  ███
Sunum/Poster (AG lider)                                     |              ▒   ███ ███
Kilometre taşları:  15 Kas SDD ✓ · 06 Ara ★Happy path · 20 Ara Feature freeze · 28 Ara Tez taslağı
                    · 08 Oca Tez final · 15 Oca Sunum
```

---

## 11. BAĞIMLILIK GRAFİĞİ VE KRİTİK YOL

```
F-FND-02 ports ──┬──────────────────────────────────────────────────────────────────┐
                 │                                                                  │
F-STO-01/02/03 DB ─┬─► F-STO-06 audit ─────────────────────────────┐               │
                   │                                               │               │
F-STO-05 keyring ──┼─► F-GW-08 node init ─► F-CHN-02 worker ─► F-CHN-01 Registry ──┤
                   │                           │                   (testnet)       │
                   │                           └─► F-CHN-04 listener ──┐           │
F-MCP-01 SSRF ─► F-MCP-02 import ─► F-MCP-06 /mcp ─► F-MCP-07 CallTool │           │
                                                       │               │           │
F-FED-01 peer srv ─► F-FED-03 pairing ─► F-FED-05 propose ─► F-FED-07 accept ◄──────┘
                                                                   │
F-EXE-01 LLM ─► F-EXE-03 runner ◄── F-MCP-07                       │
                     │                                             ▼
F-EXE-05/06 validator ─► F-EXE-07 repair ─► F-DLV-01 queue ─► F-DLV-03 approve
                                                                   │
F-DLV-04 envelope ─────────────────────────────────────► F-DLV-06 outbox ─► F-DLV-07 inbound
                                                                   │
                                     ★ SCN-03 HAPPY PATH (06 Ara) ◄┘
                                                │
              ┌─────────────────────────────────┼───────────────────────────────┐
              ▼                                 ▼                               ▼
     F-CHN-07 Jobs ─► F-FED-12..17      F-STO-07/08 audit verify        F-UI-13 review UI
              │                                 │                               │
              └──────────────► S6 FEATURE FREEZE ◄──────────────────────────────┘
                                                │
                              S7 test ─► S8 eval/doc ─► S9 tez ─► S10 sunum

KRİTİK YOL (gecikirse her şey kayar):
 ports → DB → keyring → chain worker → Registry testnet → propose/accept → runner → validator
 → approval → anchor → outbox → inbound → SCN-03
Kritik yol sahipleri: FB (chain/federation) ve MY (execution/delivery). Arda kritik yolda DEĞİL;
bu yüzden S3–S4'te API ile kırılmalarda Arda e2e smoke testlerini yazar.
```

---

## 12. TEST PLANI

### 12.1 Başarı kriterleri → test eşlemesi

```
SC     Hedef                                     Test / araç                               Sahip  Sprint
─────  ────────────────────────────────────────  ────────────────────────────────────────  ─────  ──────
SC-1   20/20 uçtan uca                           e2e/scn03_loop_test (20 tekrar)           MY     S7
SC-2   0 sentinel dışarıda                       mitm proxy + tcpdump + log grep (200 str)  FB     S7
SC-3   %100 geçerli (≤1 repair), 10 zayıf prompt e2e/format_test + weak_prompts/           MY     S7
SC-4   0 onaysız teslim                          negatif: API bypass, DB status edit,       AG     S7
                                                 replay → hepsi reddedilmeli
SC-5   %100 hash eşleşmesi, tamper tespiti       e2e/scn08_tamper                           MY     S5
SC-6   %100 audit tamper tespiti                 audit/tamper_bench (1/2/10 × 50)           MY     S7
SC-7   %100 kontrat geçişi                       hardhat coverage                           FB     S2/S5
SC-8   0 kayıp / 0 duplikasyon                   chaos: kill -9, partition 10dk, RPC 5dk    MY     S7
SC-9   ≥%85 bulut doğruluğu, ≥%95 şema           eval/run_eval.py (30 görev)                AG     S7–S8
SC-10  ≤3 aksiyon, SUS ≥70                       5+ katılımcı, ekran kaydı                  AG     S8
SC-11  120s GPU / 5dk CPU; 2s; p95 30s           perf/ scriptleri                           MY     S7
SC-12  3. kişi ≤60 dk kurulum                    gözlemli kurulum oturumu                   HERKES S8
```

### 12.2 Senaryo → e2e test

```
SCN-01 onboarding+pairing       e2e/scn01_test.go   S3      SCN-07 expiry+mutual cancel   S5
SCN-02 agreement+bind           e2e/scn02_test.go   S3      SCN-08 tamper → dispute        S5
SCN-03 happy path               e2e/scn03_test.go   S4      SCN-09 audit tamper            S5
SCN-04 repair                   e2e/scn04_test.go   S5      SCN-10 mobil onay (manuel)     S6
SCN-05 reject+rerun             e2e/scn05_test.go   S5      SCN-11 prompt injection        S7
SCN-06 offline peer+restart     e2e/scn06_test.go   S7
```

LLM non-determinizmi için: e2e testlerde **iki mod** — `LLM_MODE=stub` (scriptli yanıtlar, CI'da deterministik) ve `LLM_MODE=ollama` (gece/manuel). SCN-04 ve SCN-11 stub ile kesin tetiklenir.

### 12.3 Birim test hedefleri (NFR-S4, ≥%70 satır)

`canon`, `cryptox` (vektör testleri), `execution/validator`, `execution/egress` (TCKN/IBAN checksum), `delivery/envelope`, `delivery/outbox` (zaman sahte saatle), `storage/audit`, `federation/agreement` (durum makinesi), `gateway/rbac` (matris), `mcptool/ssrf`.

---

## 13. MÜHENDİSLİK KURALLARI

```
Branch     : main (korumalı) ← feat/<F-kodu>-kısa-ad  (örn. feat/F-DLV-06-outbox)
Commit     : "F-DLV-06: outbox backoff with jitter"  (tez izlenebilirliği için F-kodu zorunlu)
PR         : ≤400 satır hedef; ports/ değişikliği = 2 onay; CI yeşil olmadan merge yok
CI kapıları: go vet · go test -race · coverage(çekirdek) ≥70 · flutter analyze --fatal-infos ·
             flutter test · hardhat test + coverage · slither · lisans kapısı · import-kuralı kontrolü
Lisans     : İzinli: MIT, BSD-2/3, Apache-2.0, ISC. Diğer her şey ⚠ ADR gerektirir.
Gizlilik   : Gerçek şirket/kişisel veri YASAK (NFR-L5). Testnet anahtarları dahi repo'ya girmez.
Log        : Rapor içeriği, tool sonucu, anahtar, imza dışı secret LOGLANMAZ; review'da kontrol edilir.
DoD (bir F-kodu "bitti" sayılır ancak):
  ✓ Kabul kriteri sağlandı        ✓ Birim test + gerekiyorsa e2e
  ✓ Audit event'leri yazılıyor     ✓ Hata kodları ErrorCatalogue'da
  ✓ Gerekli FR/NFR kodu PR açıklamasında   ✓ Ekran ise 360px ve 1440px'te kontrol edildi
```

---

## 14. RİSKLER VE B PLANLARI (Embassy'ye özel kısa liste)

```
Risk                                         Olasılık  B planı
───────────────────────────────────────────  ────────  ───────────────────────────────────────────
R1 8B model şemaya uymuyor                   Yüksek    Agregasyonu MCP tool'larına taşı (model sadece
                                                       biçimlesin); Ollama `format` (JSON schema) ile
                                                       structured output; few-shot; 14B dene.
R2 Monad testnet / RPC / faucet sorunu       Orta      F-CHN-08 yerel Hardhat profili; 2+ RPC; erken fon.
R3 Prompt injection                           Orta      5 katman + 20 payload + kural sıkılaştırma.
R5 Takvim kayması                             Yüksek    Kesme sırası: F-MCP-08 → F-MOB-* → F-EXE-10
                                                       (Lore) → F-GW-09 → F-STO-11. Happy path 06 Ara
                                                       KAÇIRILAMAZ; kaçarsa S5 federasyon kapsamı daraltılır.
R7 Demo ağı (NAT/firewall)                    Orta      Tek host'ta compose ağları; yedek video.
R10 GPU yok                                   Orta      CPU quantized (5 dk limit), lab GPU.
R11 Kontrat hatası                            Düşük     Küçük kontrat, tam test, slither, redeploy.
R15 go-ethereum LGPL ↔ lisans kapısı          KAPANDI   ADR-K03: adlandırılmış istisna + L1–L5 uyum kuralları.
R16 Officer imzasının on-chain doğrulanması   KAPANDI   ADR-K02: Registry'de isOfficer + EIP-712.
YENİ R18 Registry v2 yeniden deploy             Kesin     Mevcut testnet kayıtları yeniden yapılır; deploy scripti
                                                         Registry→Agreements→Jobs sırasıyla adres yazar (S2).
YENİ R19 Cüzdanın EIP-712 + chainId uyumu       Orta      Onboarding'de wallet_addEthereumChain; vektör testleri.
YENİ R17 Ollama tool calling kararsızlığı      Orta      LLMAdapter'da tool-call JSON onarımı + stub mod.
```

---

## 15. RAD ↔ SDD TUTARSIZLIKLARI VE AÇIK KARARLAR (S0 içinde kapatılacak)

```
✔K-01  KİMLİK MODELİ — KAPANDI → ADR-K01
       Owner (dış cüzdan, gas yok, EIP-712 imza) / Operator (= Registry'deki node adresi, KeyringVault,
       TEK fonlu adres) / Officer (dış cüzdan, gas yok). owner ≠ operator kontratta zorlanır.
       Owner'ın tek doğrudan yetkisi: imzayla freezeNode. Operator rotasyonu PoC dışı (future work).

✔K-02  OFFICER İMZASI ON-CHAIN DOĞRULAMA — KAPANDI → ADR-K02
       Registry v2: isOfficer[node][officer], setOfficer(ownerSig). YENİ EmbassyAgreements.sol:
       propose/accept/reject/cancel/requestCancellation + anchorReport(approvalSig) EIP-712 ile doğrulanır.
       Login EIP-191 personal_sign olarak kalır. Officer rolünün tek kaynağı OfficerSet event'leri.

✔K-03  go-ethereum LİSANSI — KAPANDI → ADR-K03  (önceki "Seçenek A" önerisi DEĞİŞTİ)
       Repo incelemesi: go-ethereum 12 modülde doğrudan bağımlılık, embassy-service ~25k satır.
       A seçeneği "800 satır" değil, platform zincir katmanının değişimi → kritik yol riski.
       Karar: go-ethereum (LGPL-3.0, ÜCRETSİZ) kalır; NFR-I6'ya adlandırılmış istisna; cmd/ (GPL)
       yasak, değişiklik/replace yasak, THIRD_PARTY_NOTICES + image içi lisans dosyaları; CI kapısı.
       Yeniden açılma koşulu: kapalı kaynak ticari binary dağıtımı.

✔K-04  ONAY/RECEIPT SÜRESİ VS. BİTİŞ — KAPANDI → ADR-K04 (S0 varsayılan kuralı, 24 Kas 2026)
       RAD UC-15 PRE-1: "approval happened before expiry" ise teslim edilebilir; ama Registry
       anchorReport "Active and not expired" ister. Süre bitimine yakın onaylanan rapor anchor
       edilemez. ÖNERİ: kabul et (rapor Void olur) ve teze sınırlama olarak yaz; ya da
       anchorReport'a 24 sa grace ekle. PoC: grace YOK (basit).

✔K-05  ÇALIŞTIRMA SAYACI NEREDE SAYILIR? — KAPANDI → ADR-K05 (S0 varsayılan kuralı, 24 Kas 2026)
       Kontrat: confirmReceipt run limitine sayılır. Node: CheckRunAllowed "below run limit";
       UC-14: rerun sadece onayda hak tüketir. ÖNERİ: on-chain kaynak = confirmed; yerel kontrol =
       runs_approved + runs_pending_delivery < maxRuns (onaysız/başarısız run hak tüketmez).

✔K-06  CSV KANONİK FORMU — KAPANDI → ADR-K06 (S0 varsayılan kuralı, 24 Kas 2026)
       SDD/RAD "JCS over canonical form" der; CSV için tanım yok. ÖNERİ: CSV → [{col: typedValue}]
       satır dizisi → JCS → SHA256. Teslim edilen dosya CSV, hash'lenen JSON görünümü.

✔K-07  audit_entries.anchor_tx GÜNCELLEMESİ — KAPANDI → ADR-K07 (S0 varsayılan kuralı, 24 Kas 2026)
       BEFORE UPDATE trigger her güncellemeyi engeller; ama anchor_tx sonradan yazılır.
       ÖNERİ: ayrı `audit_anchors(idx PK, head_hash, tx_hash, anchored_at)` tablosu (20 tablo
       sayısı korunursa chain_checkpoint ile birleştirme ya da tez şemasında "21. tablo" notu).

✔K-08  FLUTTER CÜZDAN KÜTÜPHANESİ — KAPANDI → ADR-K08 (S0 varsayılan kuralı, 24 Kas 2026)
       Web: EIP-1193 (window.ethereum) JS interop; Mobil: Reown AppKit. Paket lisanslarını S0'da
       lisans kapısından geçirin.

✔K-09  BULUT LLM: PoC'de "GELECEK" ama SC-9 karşılaştırma ister. — KAPANDI → ADR-K09 (S0 varsayılan kuralı, 24 Kas 2026)
       ÖNERİ: Bulut adaptörü ÜRÜN olarak kapalı/yok; değerlendirme harness'ı (eval/) sentetik veri
       üzerinde ayrı bir istemciyle bulut modeli çağırır. Tezde net ayrım yazılır.

✔K-10  NFR-R4 "configured number of confirmations" (RAD) vs. SDD "finalized tag". — KAPANDI → ADR-K10 (S0 varsayılan kuralı, 24 Kas 2026)
       ÖNERİ: SDD geçerli; RAD'ın sonraki sürümünde düzeltme notu.

✔K-11  Approval imza mesajında reportId — KAPANDI → ADR-K11 (S0 varsayılan kuralı, 24 Kas 2026)
       SDD tuple'ı (contentHash, agreementId, decision, timestamp) — reportId yok. Aynı içerikli iki
       rapor imzayı yeniden kullanabilir. ÖNERİ: reportId mesaja eklenir (Bölüm 7).

✔K-12  Saf requester node'da LLM opsiyonel → health "llm: disabled" geçerli durum olmalı (UC-01 2b). — KAPANDI → ADR-K12 (S0 varsayılan kuralı, 24 Kas 2026)

✔K-13  KOD YERLEŞİMİ + VERİTABANI (gap analizinden) — KAPANDI → ADR-K13
       Yeni Go modülü yok: embassy-service (federasyon/anlaşma) + mcpbase-service (düğüm) genişler,
       ortak kod shared/pkg/{canon,cryptox,elog,embassyports}. Postgres/GORM kalır, sürümlü SQL
       migration; SQLite yalnız "tek düğüm demo" notu. Flutter: agent_tale_embassy_ui + main_embassy.dart.

✔K-14  ONAY KİMLİĞİ GEÇİŞİ (gap analizinden) — KAPANDI → ADR-K14
       ADMIN_WALLETS / MCP_ADMIN_TOKEN yolu yalnız geliştirmede (EMBASSY_DEV_KEYS, EMBASSY_ENV=prod'da
       approve_report kapalı); hedef Officer EIP-712 imzası (F-DLV-02); embassyjobs operatör onayı F-GW-03b.

✔K-15  DEMO / PoC YEREL MODELİ — KAPANDI → ADR-K15 (S0 varsayılan kuralı, 1 Ara 2026)
       Phi-3.5-mini varsayılan; Llama-3.1-8B isteğe bağlı (EMBASSY_LLM_MODEL).

✔K-16  PEER KİMLİĞİ + DÜĞÜM ZİNCİR YAZIMI — KAPANDI → ADR-K16 (S0 varsayılan kuralı, 1 Ara 2026)
       Peer istekleri düğüm cüzdanıyla doğrulanır; düğüm zincire kendi kasasındaki cüzdanla yazar.

✔K-17  RAPOR ONAY MESAJI VE TESLİM ZARFI — KAPANDI → ADR-K17 (S0 varsayılan kuralı, 1 Ara 2026)

✔K-18  ANAHTAR KASASI (gap analizinden) — KAPANDI → ADR-K18 (S0 varsayılan kuralı, 1 Ara 2026)
       Düğümde tek keyring.Vault (dört amaç); platform embassyjobs env ile mühürlü + chaintq cüzdanı
       ayrı kalır; RotateKeys F-CHN düğüm yazımları bağlanınca.
```

---

## 16. EKLER

### 16.1 Hata kataloğu (çekirdek)

```
Kod                     HTTP  Mesaj (kullanıcı)                                 Sonraki adım
──────────────────────  ────  ────────────────────────────────────────────────  ──────────────────────────
AUTH_FAILED             401   Authentication failed.                            Reconnect wallet and retry.
WALLET_BLOCKED          429   Too many attempts.                                Try again in 15 minutes.
ROLE_MISSING            403   This wallet has no role on this node.             Ask the Administrator.
RPC_UNREACHABLE         503   Blockchain RPC is unreachable.                    Check RPC URL in Settings.
LLM_UNREACHABLE         503   The local model did not respond.                  Stopped or out of memory; check Settings > LLM.
LLM_BAD_ANSWER          503   The local model gave no usable answer.            Send again; if it persists, word it differently.
SSRF_BLOCKED            400   Target address is not allow-listed.               Add the range in Settings.
SPEC_PARSE              422   Specification could not be parsed (line N).       Fix the spec and re-import.
PEER_UNTRUSTED          409   Peer is not trusted.                              Pair the peer first.
TERMS_MISMATCH          409   Terms do not match the on-chain record.           Reject the proposal.
AGREEMENT_NOT_ACTIVE    409   Agreement is not active.                          Check status/validity.
QUOTA_EXHAUSTED         409   Maximum number of runs reached.                   Propose a new agreement.
TOOL_DENIED             403   Tool is not allowed for agents.                   Reclassify or choose another tool.
SIGNATURE_INVALID       400   Signature could not be verified.                  Sign again with the officer wallet.
REPORT_VOID             409   Agreement expired before decision.                —
HASH_MISMATCH           422   Report does not match the anchored hash.          Dispute raised automatically.
STORAGE_FULL            507   Storage is full; operation refused.               Free disk space.
UNSUPPORTED_VERSION     400   Peer API version not supported.                   Upgrade the node.
```

### 16.2 Audit event tipleri (RAD Tablo 61 + SDD eklemeleri)

```
NODE_REGISTERED NODE_UPDATED NODE_SHUTDOWN · LOGIN LOGIN_FAILED LOGIN_DENIED ·
TOOLS_IMPORTED TOOLS_RESYNCED TOOL_TESTED · PEER_PAIRED PEER_REJECTED PEER_REVOKED ·
TEMPLATE_CREATED · AGREEMENT_PROPOSED/ACCEPTED/REJECTED/CANCELLED/EXPIRED TERMS_MISMATCH ·
ASSIGNMENT_CREATED · RUN_STARTED RUN_SKIPPED RUN_FINISHED RUN_REQUESTED RUN_FAILED ·
TOOL_CALLED TOOL_DENIED · REPORT_VALIDATED VALIDATION_FAILED · REPORT_APPROVED REPORT_REJECTED
REPORT_VOIDED · REPORT_ANCHORED · REPORT_DELIVERED DELIVERY_BLOCKED DELIVERY_DEAD ·
REPORT_VERIFIED REPORT_DISPUTED REPORT_SCHEMA_VIOLATION ENVELOPE_REJECTED ·
REPORT_LORE_ADDED REPORT_LORE_REMOVED · LINK_PROPOSED LINK_ACTIVATED LINK_GRANT_SET LINK_REVOKED ·
JOB_CREATED JOB_ACCEPTED JOB_REJECTED JOB_COMPLETED JOB_RESULT_INVALID BLOB_EXPIRED ·
AUDIT_VIEWED EXPORT_CREATED INTEGRITY_VERIFIED INTEGRITY_FAILURE ACCESS_DENIED ·
HEALTH_ALERT STATUS_MESSAGE_SENT
```

### 16.3 Ortam değişkenleri (NFR-S1)

```
EMBASSY_DATA_DIR=/data                EMBASSY_PASSPHRASE_FILE=/run/secrets/passphrase
EMBASSY_NODE_NAME="Kuzey Logistics"    EMBASSY_PUBLIC_ENDPOINT=https://embassy-b.kuzey.example:9443
EMBASSY_BLOB_ENDPOINT=https://...:8098 EMBASSY_LISTEN_API=:8443  EMBASSY_LISTEN_PEER=:9443
EMBASSY_LISTEN_BLOB=:8098              EMBASSY_LISTEN_MCP=:8090  EMBASSY_TLS_CERT / _KEY
EMBASSY_CHAIN_ID=10143                 EMBASSY_RPC_URLS=https://primary,https://fallback
EMBASSY_REGISTRY_ADDR=0x...            EMBASSY_JOBS_ADDR=0x...
EMBASSY_LLM_PROVIDER=ollama            EMBASSY_LLM_BASE_URL=http://ollama:11434/v1
EMBASSY_LLM_MODEL=llama3.1:8b          EMBASSY_LLM_CLOUD_ENABLED=false
EMBASSY_ALLOWED_TOOL_CIDRS=172.20.0.0/16   EMBASSY_MAX_TURNS=5   EMBASSY_TURN_TIMEOUT=120s
EMBASSY_OUTBOX_MAX_ATTEMPTS=12         EMBASSY_BLOB_TTL=168h     EMBASSY_AUDIT_ANCHOR_EVERY=100
EMBASSY_FCM_CREDENTIALS_FILE=...       EMBASSY_LOG_LEVEL=info    EMBASSY_LLM_MODE=ollama|stub
```

### 16.4 Final demo akışı (15 Oca, ~12 dk)

```
00:00  Problem (30 sn) — e-posta + Excel döngüsü
00:30  İki node'un dashboard'u yan yana (NovaRetail | Kuzey Logistics); Monad explorer sekmesi
01:30  [Faz 1] Ayşe: şablon + wizard + imza → explorer'da AgreementProposed
03:00  Mehmet: terms hash ✓, feasibility ✓, Accept + imza → Active
04:00  Selin: Bind agent + dry-run
05:00  [Faz 2] "Run now" → canlı SSE: tool çağrısı, validation, repair rozeti
06:30  Mehmet MOBİLDEN onaylar (3 dokunuş) → ReportAnchored
07:30  Ayşe: Verified ✓, hash = on-chain, ReceiptConfirmed; Lore'a eklendi
08:30  Saldırı 1: rapor kurcalama → DISPUTED (SCN-08)
09:30  Saldırı 2: prompt injection → TOOL_DENIED + PII temizlendi (SCN-11)
10:30  Saldırı 3: audit kaydı değiştirildi → INTEGRITY FAILURE idx=150 (SCN-09)
11:30  SC-1..SC-12 sonuç tablosu + kapanış
Yedek: kayıtlı video (R7), yerel Hardhat profili (R2).
```

---

```
SON — Bu belge sprint planlamasının tek kaynağıdır. Değişiklikler PR ile yapılır;
⚠ kararlar docs/mimari/embassy/ADR-K01..K12.md olarak kayda geçer.
```
