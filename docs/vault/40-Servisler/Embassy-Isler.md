---
tip: servis
katman: backend
durum: kod (canlı testnet doğrulaması yok)
etiketler: [servis, backend, federasyon, temporal, e9]
---
# Embassy İşleri (`embassy-jobs-tq`, E9 #17)

> [!info] [[Zincir-Federasyonu]]'nda bir düğümün başka bir düğümdeki tool'u çağırması. Kod:
> `services/embassy-service/embassyjobs/` + `cmd/embassyjobs`. Kurallar: `docs/mimari/rfc/zincir-federasyonu.md` §5.
> Veri katmanı: [[Elcilik-Sifreleme-ve-Blob]]. Zincir yazımı: [[Temporal-Orkestrasyon]] `chain-tq`.

## Web panelinin dili

Her iki web giriş noktası ortak `LocaleController` ile tarayıcı dilini izler.
Kullanıcı bir dil seçtiğinde `app_locale_v1` anahtarı aynı origin için saklanır.
Agent Tale kökündeki dil seçimi tüm modüllere uygulanır. Oturum ve canlı olay
akışı korunur. Terminalde her açık düğüm bundan sonraki isteklerde aynı
`Accept-Language` değerini gönderir. Bildirimlerin başlık ve metinleri
olay kodlarıyla yerel ARB kaynaklarından üretilir. Ayrıntılar için
[ön yüz kurallarına](../../rehber/genel/FRONTEND_RULES.md) bakın.

## Koşullu araç bağlantıları

`link_terms.go` v1 listelerini ve v2 belgelerini kapsam özetiyle doğrular. Güvenilir eşlerin desteklediği v2 teklifte araçlar, saatlik kota ve UTC bitiş anı birlikte onaylanır. Düğüm ve Temporal iş akışında sağlayıcının kabul ettiği benzersiz gelen işler yön başına kayan 60 dakikada sayılır. Ret, kabul öncesi iptal ve başarısız kabul sayılmaz. Ayrıntılar [federasyon kararında](../../mimari/rfc/zincir-federasyonu.md) ve [düğüm API tanımında](../../mimari/embassy/genel/api.yaml).

Ortak Flutter ekranları `apps/packages/agent_tale_embassy_ui` paketindedir. Agent Tale kendi menüsünü korur. Bağımsız sürüm masaüstünde bölümleri solda gösterir. Terminalde her ek düğüm kendi cüzdan oturumunu ve olay akışını kullanır. [Çalıştırma ayarları](../../../dev/embassy/README.md).

Rapor, kurum ve şablon adları kabuktaki `NodeNamesHost` ile bir kez yüklenir, ekranlar `NodeNames.of(context)` ile okur. Raporun çalıştırmadan teslimata yolu `reportPathSteps` ile tek yerde kurulur; İşler paneli ve çalıştırma ayrıntısı aynı adımları gösterir. Denemenin yolu doğrulamada biter. Dungeon Master balonunu `NodeShell` çizer, ikonu `DungeonMasterMark`tır (`brand_mark.dart`; marka kitinde değil, yalnız uygulamada; sohbet paneli ve ekranı da aynı ikonu kullanır); `PageFloat` sayfaya balon için alt boşluk bıraktırır ve sabit alt çubuğun yüksekliğini kabuğa bildirir. Türkçe rol adları Sahip, Operatör, Yetkili ve Denetçi'dir. Zamanlama UTC'dir; `nodeScheduleText` izleyenin yerel saatine çevirir.

## Düğüm paneli ve olaylar

Düğümde bağımsız panel `apps/embassy` ile derlenir. Cüzdan oturumu için `embassy_wallet_only` Google Identity betiğinin başlatılmasını önler. Yerel CanvasKit ile derlemeden sonra `dev/embassy/fingerprint-web.py` çalışır. Hanken varsayılan font olarak da kaydedilir. Betik `main.dart.js` ile ertelenmiş `.part.js` parçalarını da özet adıyla kaydeder.

Anlaşma ayrıntısında rapor tek karttır (`NodeAgreementReportCard`, İşler listesiyle ortak `NodeCardFrame`). Kart ve PDF aynı `NodeReportSheet` verisini çizer. PDF'i `service/node/node_report_pdf.dart` tarayıcıda üretir; bu kitaplık yalnız `deferred` içe aktarılır, düz import ya da barrel export `pdf` paketini ana pakete sokar. `pdf` değişken yazı tipini desteklemediği için `HankenPdf-Regular.ttf` ve `HankenPdf-SemiBold.ttf` ayrı durur. PDF indirme yalnız şablon düğümde varsa ve özeti anlaşmayla eşleşiyorsa görünür.

Çalıştırma olaylarının HTTP örneği `services/mcpbase-service/cmd/mcpbase/testdata/runner.sse` dosyasındadır. Go testi üretilen olayları bu örnekle karşılaştırır. Flutter testi parçalı akışı okuyarak son olay kimliğini doğrular. İmzalı ret ve tekrar çalıştırmada `report` eski raporu, `rerun` yeni çalıştırmayı gösterir.

## İşler sayfası ve arka plan denemesi

İşler sayfasında (`/jobs`) iki görünüm vardır. **Görevler** solda liste, sağda seçilen görevin panelidir (`NodeAssignmentTable`, `NodeAssignmentPanel`). Sıradaki adımı `nodeAssignmentStep` atamadan ve son çalıştırmalarından çıkarır; ilgi bekleyenler üstte durur, panelde tek ana düğme vardır. Çalışan veya yeni biten çalıştırma sayfa değişmeden panelde izlenir: raporun yolu ve son üç canlı olay. `NodeRunsScreen` olayları çalıştırma kimliğine göre tutar; kimliksiz olay hiçbir göreve yazılmaz. Başka görev seçilince izleme kapanır. **Geçmiş** (`?tab=history`, `NodeJobsBoard`) raporları, denemeleri ve gönderilen uzak işleri tek tabloda gösterir. `?assignment=` geçmişi tek göreve süzer. Görevleri yalnız Operatör okuyabildiği için diğer roller ve talep eden düğümler yalnız Geçmiş'i görür. Kendiliğinden süren durumlar mavi, birini bekleyenler sarıdır.

Panel deneme isteğine `background: true` ekler. Düğüm, çalıştırma kaydı oluşunca yanıt verir; panel sonucu `dryRunVerdict` ile `GET /runs/{id}` üzerinden izler. Alan gönderilmezse düğüm sonucu bekler. Eski düğüm alanı yok sayar, yeni panel iki yanıtı da okur. Deneme, isteğin iptalinden etkilenmez (`context.WithoutCancel`), ama düğüm yeniden başlarsa yarıda kalır.

`DELETE /api/v1/assignments/{id}` yalnız yerel görevi siler (Operatör). Süren çalıştırma veya onay bekleyen rapor varsa 409 döner. Olay `AGENT_UNBOUND`. Denemesi hiç geçmemiş görev varken aynı anlaşma yeniden bağlanırsa eski görevin yerine geçer; o sırada denemesi sürüyorsa 409 döner. Silinen görevin numarası, raporu durduğu sürece yeniden kullanılmaz.

## Araç testi penceresi

Araçlar sayfasındaki "Test et" `showNodeToolTestDialog` ile her genişlikte
pencere açar. Alanlar `input_schema`dan üretilir. Servisler tanımadıkları
parametreyi çoğu zaman yok saydığı için bilinmeyen adlar istemcide durdurulur
(`unknownToolArgs`; `additionalProperties` açıksa durdurulmaz). Düğüm en çok
2 KB maskeli önizleme döndürür. `ToolPreview` kesilen JSON'da son tam kayda
kadar okur, yarım kalan kaydı göstermez. `called: false` ve `invalid_args`,
servisin hiç çağrılmadığı anlamına gelir.

## Düğüm ayarları

`/settings` ve `/embassy/settings` aynı ekranı açar. `tab` değeri `model`, `data`, `notifications`, `identity`, `roles` veya `devices` olabilir. Dar alanda parametresiz adres bölüm listesini, geniş alanda dil modelini açar. Yetkiler bölümü (`?tab=roles`) sırayla Sahip cüzdanını, tek listede bekleyen değişiklikleri ve Yetkilileri, en altta düğüm dondurmayı gösterir; Yetkili ekleme pencerede açılır.

Bölümler `node_settings_rows.dart` satırlarıyla kurulur: solda ad ve açıklama, sağda 360 piksellik alan; dar ekranda alan adın altına iner. Bölüm başlığının altında çalışan model ve sağlık durumu yazar. Yeniden başlatma bekleyen alanın altında hâlâ kullanılan değer görünür.

`NodeSettingsDraft` tek bölümün değişikliklerini tutar. Operator, `PUT /api/v1/settings` ile yalnız değişen alanları yazar. Owner yapılandırmayı okuyabilir. Düğüm yeniden başladığında `savedOverrides` diskte kalır. Panel bekleyen değişiklikleri bulmak için kayıtlı değerleri çalışan ayarlarla karşılaştırır. Kimlik, yetki ve cihaz işlemlerinin kendi istekleri ve onayları vardır.

## Düğümde bekleyen iş onayları

Panelde **İş onayları** (`/links-jobs?tab=inbox`) gelen araç işlerini, **Rapor onayları** (`/approvals`) rapor kararlarını gösterir. Politikalar sekmesini yalnız Operator görür. Denetçi tek başına Anlaşmalar ve Şablonlar bölümlerini açabilir. Eşler ve gelen rapor verileri için Operator veya Officer gerekir.

Mobil onay uygulaması v3.314'te kaldırıldı; onay yalnız panelden, tarayıcı cüzdanıyla verilir. 24. ve 72. saatte bekleyen rapor için `APPROVAL_REMINDER` denetim olayı yazılır ve Yetkili'nin zilinde görünür.

`GET /api/v1/jobs/approvals/pending` gelen araç işlerini sayfalama öncesinde süzer. Karar kaydı veya zincire iletilmek üzere ayrılmış işlem bulunan işler kuyruktan çıkar. `summary=true` yalnız toplamı döndürür. Operator ve Officer bu listeyi okuyabilir. İmzalı karar Officer yetkisi gerektirir. Rapor onayları ayrı kalır.

## Akış

- **Officer kararı:** Düğüm ve platform REST uçları aynı `JobDecision` EIP-712 mesajını üretir ve isteği oturumdaki cüzdanla eşler. Registry rolü kesinleşmiş blokta okunur. Web ve TUI karar kontrollerini Officer rolüyle açar. Temporal, bekleyen iş için ilk geçerli güncellemeyi kabul eder. Düğüm motoru geçişi veritabanında koşullu uygular. Araç çağrısı `JobAccepted` kesinleşince başlar.

- **Giden (A):** `JobsService.Submit` → satır + outbox olayı tek transaction'da (çağrı içeriği satırda KEK +
  satır anahtarıyla mühürlü, outbox'ta yalnız id) → relay → `OutboundJobWorkflow`
  (`embassy-job-sub-<row>-<nonce>`): registry oku → payload'ı B'nin güncel anahtarına mühürle → `createJob`
  (`chain-tq`; `StaleKeyVersion`'da bir kez yeniden oku/mühürle) → **çocuk** `OutboundWatchWorkflow`
  (`embassy-job-out-<jobId>`): `accepted` / `rejected` / `cancelled` / `completed` olayları; `completed`'da imzalı
  çekme → hash → çözme → sonuç satırda mühürlü. `EMBASSY_JOB_OPEN_TIMEOUT`'ta hâlâ `Open` ise `cancelJob`;
  kaybederse (B önce kabul etti) beklemeye devam eder. `EMBASSY_JOB_TIMEOUT`'ta yerelde `expired`.
- **Gelen (B):** chainworker Dispatcher'ı `JobCreated(to=self)`'te `InboundJobWorkflow`'u **adıyla** başlatır
  (`embassy-job-in-<jobId>`): link → boyut → rate limit (#19 kancası) → yinelenen blob → iptal anahtar
  (reject 4/3/2/8/6) → imzalı çekme (reject 7) → çözme → kapsam (reject 1) → politika / operatör onayı
  (`embassy-approve` sinyali, reject 5) → `acceptJob` → **finalize `JobAccepted` gelince** çalıştır → sonucu
  A'nın güncel anahtarına mühürle → `completeJob`.

## Kararlar

- **Workflow kimliği:** `jobId` ancak `createJob` makbuzundan sonra kesin; `senderNonce`'tan önceden hesaplamak
  aynı cüzdanın başka bir `createJob`'uyla yarışır ve bir revert'ten sonra kalıcı olarak kayar. Bu yüzden
  ebeveyn `embassy-job-sub-…`, kimlik bilinince çocuk `embassy-job-out-<jobId>` (Dispatcher'ın sinyallediği ad).
- **Olay indeksi:** Dispatcher her olayı önce `embassy_job_events`'e yazar, sonra sinyaller. Çalışmayan workflow'a
  giden sinyal düşer; workflow'lar başta ve her `finalizeRecheck`'te (10 dk) indeksten yetişir. Çocuk başlamadan
  finalize olan olay ve dinleyicinin "indeksledi ama sinyallemedi" çöküşü böyle kaybolmaz.
- **Finalize kabul kapısı:** B tool'u `JobAccepted` sinyali (ya da indeksteki finalize olay) olmadan çalıştırmaz;
  `RunInboundTool` aktivitesi de indekste finalize `accepted` yoksa reddeder. `acceptJob` `JobNotOpen` ile
  dönerse (iptal kazandı) iş `cancelled`, tool hiç çalışmaz.
- **İçerik Temporal'a girmez:** workflow/aktivite girdi-çıktıları yalnız satır id'si, zincir referansları ve kararlar;
  şifre çözme, tool çağrısı ve sonuç yazımı aktivite içinde. Testler gerçek geçmiş JSON'unda gizli işaretçi arar.
- **Anahtarlar:** X25519 keyring bu süreçte, `embassy_node_keys`'te `SealPrivateKey` ile mühürlü (KEK env'de);
  acil rotasyonla imha edilen sürüm "tombstone" satırıyla yeniden başlatmada da reject(6). Cüzdan anahtarı yok:
  `SignBlobFetch` chainworker'da, özeti **kendisi** kurar (genel imza servisi değil).
- **İki dinleyici:** iç iş API'si `:8097` (gateway başlığına güvenir) ve sitelerarası blob uç noktası `:8098` ayrı
  portlarda — yanlış kapsamlı bir edge rotası kimlik atlatmaya dönüşmesin.
- **TTL:** `Sweeper` (10 dk) süresi dolan satır içeriğini crypto-shred eder (satır anahtarını siler), blob'ları
  `EMBASSY_BLOB_TTL` sonrası siler, emekli anahtarları budar.

## Link, onay ve sınırlar (E9 #18/#19)

- **Kapsam listeleri zincirde yok** ([[Zincir-Federasyonu]] §4): düğümün kendi önerdiği liste, yazım gönderilmeden
  `embassy_scope_lists`'e hash'iyle yazılır; karşı tarafın listesi kanal dışından gelir, operatör kabulde girer ve
  aynadaki pending hash'e eşit değilse yerelde `scope_mismatch` (kontrat da `expectedScopeHash` ile reddeder).
- **Ayna:** chainworker finalize link olaylarını `embassy_links`'e yazar; aktive olan/grant değişen her sürüm için
  bilinen listeleri `embassy_link_scopes`'a kopyalar (gelen işin kapsamı kendi `linkVersion`'ından). Listesi
  bilinmeyen hash altında hiçbir şeye izin yok, `POST /links/:peer/scope` ile sonradan eklenir.
- **Yetki:** gelen iş hem zincirde hem aynada Active link ister (yoksa reject 4, fetch yok).
- **Politika:** `embassy_tool_policies` — deny > peer > wildcard > operatör onayı; operatör çözülmüş çağrıyı istek
  başına görür; her karar `embassy_audit`'e (içeriksiz).
- **Sınırlar:** RPM / açık iş (peer + düğüm) / saatlik bayt → reject(2), fetch'ten önce; açık iş ve bayt yalnız
  kabul edilmiş (`admitted_at`) satırları sayar → kötü bir peer başkasının kotasını dolduramaz. Worker eşzamanlılığı
  sınırlı (geri basınç), blob uç noktası replay/rate için `memory|db|redis`.

## Açık

- Canlı Monad testnet / iki gerçek düğüm doğrulaması yok. Gateway (`core-service`) ve APISIX yönlendirmesi #20'de eklendi (aşağıda "Düğüm kaydı").
- #18/#19 backend'i var (aşağıda); TUI/web link + onay ekranları ve #21 TUI/web gönderim yüzeyi yok. Agent/Legend/assistant için `JobsService.CallRemote` var, köprü arayüzleri yok.
- `EMBASSY_JOB_TIMEOUT` sonrası gelen "geç sonuç" çekilmez (workflow bitmiştir).

## İlişkiler

[[Embassy-Servisi]] · [[EmbassyJobs]] · [[EmbassyRegistry]] · [[Claim-Check]] · [[Outbox]] · [[Shared-Kutuphanesi]]

## Düğüm kaydı (E9 #20)

- **Yüzey:** `GET/PUT/DELETE /api/v1/embassy/node`, `POST …/node/register`, `POST …/node/rotate-key`
  (yazımlar operatör). Sözleşme: `docs/mimari/genel/EMBASSY_API.md`. **Yalnız mikroservis kipinde:** core-service
  `/api/v1/embassy/{jobs,links,policies,audit,node}`'u `EMBASSY_JOBS_SERVICE_URL`'e (`embassyjobs:8097`)
  JWT→`X-Wallet-Address` ile yönlendirir; monolith bu rotaları mount etmez (iş API'si başlığa güvenir, KEK +
  Temporal + iki dinleyici ister). Catalog: `embassyjobs requires core-service` → monolith ile birlikte seçilemez;
  opt-in profil `federation` (= microservices + embassyjobs).
- **Yazım yolu:** `chaintq.RegistryWorkflow` (embassy-jobs-tq) → `RegistrySelf` okuması (imzalayan ≠
  `EMBASSY_NODE_ADDRESS` ise `EmbassySignerMismatch`, hiçbir şey gönderilmez) → tek `Registry*` aktivitesi
  (`chain-tq`, tek deneme). Temporal geçmişine yalnız açık anahtar/uç nokta/ad girer.
- **Çökme yakınsaması:** yerel anahtar zincirden önce kurulur (tersi, zincirin kimsenin tutmadığı anahtarı ilan
  etmesine yol açardı); yeniden koşturma zinciri okur, `chain+1` yerel anahtarı yeniden kullanır, aktif + bizim
  anahtar = `converged`. Yarıda kalmış rotasyon `keyMismatchReason: rotation_incomplete`; başka anahtar = `key_mismatch`
  (§6.3 alarmı, cüzdan çalınmış olabilir → `compromised=true` ile döndür).
- **Rotasyon:** normal = eski anahtar `EMBASSY_KEY_GRACE + EMBASSY_BLOB_TTL` tutulur; acil = hemen imha + tombstone.
  Normal rotasyon yerelde kurulup zincire ulaşmadıysa ve acil olarak yeniden koşturulursa aynı yeni anahtar kullanılır,
  emekliye ayrılan eski anahtar `Keyring.Revoke` ile hemen imha edilir. Karşı düğümler sonucu her işte registry'yi
  taze okuyarak yeni sürüme mühürler.
- **Gas:** eşikler ölçülen gas LİMİTLERİNDEN (Monad limiti ücretlendirir): kritik = `fiyat × register`, düşük =
  `fiyat × (register + 50 × createJob)`; `EMBASSY_GAS_*_WEI` ile ezilir. Yazımdan önce kontrol, `insufficient_gas`.
- **Blob uç noktası doğrulaması:** https, çıplak köken (`https://host[:port]` — APISIX yalnız `/v1/blobs/*`'ı
  yayımlar), kimlik/sorgu/parça yok, kontrol baytı yok, ≤256 bayt, netguard ile çözülür ve özel/link-local/metadata
  adresi reddedilir (çekenlerle aynı `ALLOWED_TOOL_CIDRS` istisnası).
- **Açık (#20):** canlı testnet doğrulaması yok; Monad'ın "insufficient funds" metni doğrulanmadı (iki yazım eşleniyor);
  embassyjobs tek replika varsayar (yazımlar süreç içi mutex ile sıralı); TUI/web ekranları sonraki iş.

## Agent / Legend / asistan → uzak düğüm (E9 #A1)

Aktif **giden** her link, embassyjobs worker'ı tarafından 30 sn'de bir `ToolSet{Kind:"embassy_peer"}` olarak aynalanır
(`embassyjobs/peer_toolsets.go`; slug `peer-<adresin tamamı>`, `published`, `SpendCost` 0 — kurumlar arası ücret yok).
Uzak düğümün araç şemaları görünmediği için iki genel araç vardır: **`call_remote_tool {tool, args}`** ve
**`get_remote_job {job_id}`**. Yürütme `embassy/peer_toolset.go`: çağıran cüzdan olarak embassyjobs'un iç API'sine
`POST /embassy/jobs` (`wait_seconds` 25) atar; uzak operatör onayı dakikalar sürebildiğinden süre dolarsa job id döner
ve model `get_remote_job` ile sorar. Link kapsamı, operatör politikası ve karşı tarafın onayı TUI/web gönderimiyle **aynen** işler.
- **Yetki:** agent yine `AgentToolSetGrant` ister (grant'siz çağrı reddedilir); görünürlük `published`, yani düğümün her cüzdanı toolset'i görür.
- **Röle yasağı:** gelen federasyon işi (`source = embassy-inbound`) bir peer toolset'ine ulaşamaz (`ErrPeerRelay`) — aksi halde
  bir peer bu düğümü başka bir düğüme röle olarak kullanırdı. embassyjobs sürecinde `PeerCaller` de yoktur.
- **Link kalkınca:** toolset ve araçlar `inactive` olur (jobs API zaten reddeder); yeniden bağlanınca döner.
- **Sağlık denetimi** peer toolset'lerini atlar (yoklama başka kuruma iş göndermek olurdu; durumu sync yönetir).
- **Tuzak:** `ToolSet.SpendCost` `default:1` taşır — GORM sıfır değeri `1` yazar. Sync `Create`'ten sonra `spend_cost = 0` yazar; yeni kod aynısını yapmalı.
- **Açık:** Legend'de çağrı 25 sn'den uzun beklemez (HITL pause ile iş bitene kadar bekleme yapılmadı); agent sohbetinden
  uçtan uca doğrulama canlı yığında koşulmadı.

## Depolama katmanı (dalga 2: F-FND-02, F-STO-01..05)

- **Sözleşmeler:** `shared/pkg/embassyports` — SDD Bölüm 4'ün 22 arayüzü metot adı ve parametresiyle birebir
  (`docs/mimari/embassy/kaynak/SDD_Embassy_v3.pdf`, Tablo 13–35) + 3 iç arayüz (IRepairPrompt, IFileStore, IBlobStore),
  DTO + typed hata (SDD tablo sırasıyla). `sdd_test.go` metot kümelerini SDD'ye kilitler; sapmalar README
  "SDD'den sapmalar"da. `mocks/` `go generate` ile üretilir, eskiyse test kırılır. Uygulayanlar: `embassydb.AuditPort`,
  `embassyfed.StatePort`, `chain.RegistryPort`, `chaintq.EventBus`, `keyring.Vault`, `embassy.OutboxPort`,
  `embassyjobs.ScopeVerifier`, `embassydb.Repository`; bağlanmamış SDD metotları `ErrNotImplemented` (EPIC 0 kapanışı, v3.213).
- **Şema:** `shared/pkg/embassydb/migrations/0001_init.sql` — plan §4'ün 20 tablosu + `embassy_audit_anchors` (ADR-K07),
  hepsi `embassy_` önekli. Sahibi SQL; bu tablolar AutoMigrate'e **eklenmez**. Audit tabloları tetikleyiciyle append-only
  (Postgres'te TRUNCATE dahil).
- **Koşucu:** `embassydb.Migrate` — ileri yönlü, sürüm + checksum tablosu (`embassy_schema_migrations`), her migration kendi
  transaction'ında, Postgres advisory lock. DB binary'den yeniyse `ErrSchemaTooNew` → `embassyjobs` açılmaz.
- **Repository:** `embassydb.Repository.WithTx` + aggregate repo'ları; `Save` `version=0` → insert, aksi halde
  `WHERE version=?` → 0 satır `ErrConflict`.
- **Dosya:** `shared/pkg/atomicfs` — temp → fsync → rename → dizin fsync. `embassyblob.DirStore` daha önce fsync'siz
  yazıyordu (düzeldi); mcpbase `FileStore` da buradan yazıyor.
- **Anahtarlar:** `shared/pkg/keyring.Vault` — amaç başına ayrı 32 B anahtar (Ed25519, X25519, HMAC, secp256k1),
  Argon2id → AES-GCM, `Lock` sıfırlar, hiçbir biçimde (fmt/JSON/slog/elog) anahtar basmaz.
- **Açık:** mevcut 12 `models.Embassy*` tablosu hâlâ AutoMigrate'te (baseline'a alınmadı); `embassyjobs` servisleri
  repository'ye taşınmadı; gateway `SetupWizard` JWT sırrını kendi mühürlüyor (F-GW-08'de keyring'e).

## Düğümde link ve iş (EPIC 5 kapanışı, ADR-K19)

Kurum düğümü (`mcpbase`) link, grant ve uzak işi platforma gerek kalmadan kendisi yürütür. Kurallar aynı paketten gelir (`embassyjobs`): `LinksService`, `Activities`, kapsam ve politika. Temporal yerine:

- **Yazım:** link/iş yazımları düğümün tek imzacı kuyruğunda (`chaintq.AnchorPort.SubmitLinkOrJob`, `embassy_chain_tasks` kind `jobs:<op>`), kasayla imzalanır.
- **Olay:** ikinci dinleyici (`embassy-node-jobs`) iş olaylarını ve link aynasını kaydeder (`Dispatcher` Temporal'sız).
- **Akış:** `NodeEngine.Step` her açık işi bir adım ilerletir; beklenen görev satırda (`workflow_id = node-task:…`). Çalışırken kesilen iş tekrar koşulmaz, `failed`.
- **Anahtar:** X25519 kasada kalır; zarf `embassycrypto.OpenECDH` ile açılır (`Activities.Keys`).
- **Dizin:** Registry olaylarından `embassy_chain_nodes`; dinleyici 5 dk'dan eskiyse `stale`, yeni iş reddedilir.
- **Paket ayrımı:** platformun Temporal iş akışları `embassyjobs/jobwf`'te; düğüm yalnız `embassyjobs`'u kullanır. CI import yasağı `jobwf`'i ve Temporal `worker`'ı yasaklar.
- **Peer API:** `GET /peer/v1/health` (imzasız), `GET /peer/v1/links/{from}/{to}/scope?hash=` (karşı taraf teklif edilen listeyi buradan çeker, hash'i kendisi doğrular).

İlgili: [[Embassy-Servisi]], [[Edge-APISIX]].

## Tek panel (v3.254)

[[MCPBase-Binary]] düğümündeki `NodeEngine` iş durumunu yerel satır ve zincir kuyruğundan sürdürür. Giden işler oturum cüzdanına göre süzülür. `before` önceki sayfanın `next_before` değeridir. İptal, zincirde kabulden önce mümkündür. Gelen işte eşleşen ret önceliklidir. Diğerlerinde alıcı Officer imzası gerekir. Düğüm açılışında eski `auto` kuralları `approve` olur.

Platformdaki Temporal iş akışları, Rust istemcisi ve uzak araç çağrıları için korunur. [Bağımlılık incelemesi](../../mimari/embassy/genel/TEK_PANEL_BAGIMLILIKLARI.md) iki API’nin veri sınırını açıklar.


## Savunma Güncellemesi (27 Aralık 2026)

- **FR-F5 (zorunlu Officer onayı):** `services/mcpbase-service/cmd/mcpbase/node_jobs.go:203` başlangıçta legacy `auto` politika modunu `approve` değerine çevirir; reddedilmeyen her gelen iş Officer EIP-712 imzası bekler.
- **Doğrulama:** `embassyjobs` ve `jobwf` Go testleri geçti (`docs/mimari/embassy/savunma-kayitlari/go_embassyjobs.log`).
