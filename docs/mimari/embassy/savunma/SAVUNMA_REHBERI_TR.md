# Agent Tale Embassy — Türkçe Savunma Rehberi

Bu rehber jüri önünde sorulabilecek zor soruları, **çalışan koda dayalı dürüst yanıtları**, demo sırasını ve savunulacak sınırları özetler.

- **Revizyon:** `fc491a275c801e51eaca141a8c7d9fc44f01a700` (+ P0/P1 savunma düzeltmeleri)
- **Temel kanıt dosyaları:** [KANIT_MATRISI.md](KANIT_MATRISI.md) · [DENEY_PROTOKOLLERI_VE_KAYITLAR.md](DENEY_PROTOKOLLERI_VE_KAYITLAR.md) · [SC7_DURUM_GECIS_ESLEME.md](SC7_DURUM_GECIS_ESLEME.md)

## 1. FR-D4 Altın Cümlesi (Aynen Kullanılacak)

> *"An on-chain receipt confirms that the received content matches the anchored hash. Schema compliance is evaluated separately. A report with schema violations consumes one confirmed run but remains unavailable for download and Lore ingestion."*

Türkçe özeti:

| Rapor Durumu | Zincir İşlemi | Sayaç | İndirme ve Lore |
|---|---|---:|---|
| Hash eşleşiyor, şema geçerli | `confirmReceipt` | +1 | Açık (Lore isteğe bağlı) |
| Hash eşleşiyor, şema hatalı | `confirmReceipt` | +1 (`maxRuns` ise `Fulfilled`) | **Kapalı** |
| Hash eşleşmiyor | `disputeReport` | 0 | **Kapalı** |
| Alındı sonrası manuel itiraz | `manuallyDisputeReport` | 0 (önceki +1 korunur) | Mevcut erişim kuralları korunur |

**Neden akıllı sözleşmeyi değiştirmedik?** ABI/dağıtım ve veri göçü riskini almadan, zincirin sorumluluğunu "içerik hash'i doğrulandı" ile sınırlı tuttuk; şema uyumu uygulama katmanında ayrı değerlendirilir ve hatalı rapor indirme/Lore'a açılmaz.

## 2. Kapatılan Zorunlu Açıklar (P0 ve P1)

| Öncelik | Konu | Kod Referansı | Test |
|---|---|---|---|
| **P0** | **FR-U4** — Denetim olaylarını kesinleşmiş zincir olaylarıyla karşılaştırma (`POST /api/v1/audit/verify`) | `services/shared/pkg/embassydb/audit_crosscheck.go`, `services/mcpbase-service/cmd/mcpbase/node_audit.go`, `gateway/embassy_ports.go` | `audit_crosscheck_test.go`, `audit_backend_test.go`, `embassy_node_audit_test.dart` |
| **P0** | **NFR-X8** — Eş düğüm kimlik kilidi (10 dk'da 5 hata → 15 dk HTTP 429 + `Retry-After`) | `services/shared/pkg/embassyfed/server.go`, `cmd/mcpbase/node_fed.go` | `TestServer_AuthFailureLockoutNFRX8` |
| **P0** | **FR-D6** — Alıcı tarafında anlaşmaya bağlı şablon hash, format ve boyut (`min(cond_max_bytes, tpl.MaxBytes)`) kontrolü (FR-D4 korunarak) | `services/shared/pkg/embassyfed/reports.go`, `state.go`, `embassy/peer_submit.go` | `TestReports_FRD6AgreementBoundChecksPreserveFRD4` |
| **P1** | **FR-U1** — Denetim ekranı açılışında tekil `AUDIT_VIEWED` (`POST /api/v1/audit/view`; liste yenileme salt okunur) | `gateway/routes_audit.go`, `gateway/rbac.go`, `apps/embassy/.../node_audit_screen.dart` | `router_test.go`, `embassy_node_audit_test.dart` |
| **P1** | **FR-W5** — Gerçekten desteklenen panel bildirim ayarları (dış kanallar kapsam dışı ve API'de reddediliyor) | `gateway/notifications.go`, `cmd/mcpbase/node_dashboard_settings.go`, `node_settings_forms.dart` | `notifications_test.go`, `node_dashboard_settings_test.go`, `embassy_node_settings_test.dart` |
| **P1** | **NFR-K2** — Temiz iki düğümlü `embassy-two-node` compose yapılandırması | `cmd/mcpbase/main.go`, `dev/deployment/targets/compose/components/*`, `out-embassy/compose.generated.yaml` | `go run ./tools/render` + `docker compose config --quiet` |
| **P1** | **SDD v4** — `embassyports`, mock'lar, `sdd_endpoints_test.go` ve SDD Tablo 3 `FR-N7`/`FR-N8` | `services/shared/pkg/embassyports/*`, `services/shared/pkg/chain/embassy_ports*.go` | `embassyports`, `chain`, `gateway` testleri |

## 3. Jürinin Sorabileceği Zor Sorular ve Dürüst Yanıtlar

1. **"12 başarı kriterinin kaçı gerçekten kanıtlandı?"**
   - Dürüst yanıt: "Önceki taslakta yer alan '12 kriterden 7'si karşılandı' ifadesini kaldırdık. Ham günlükleri bu revizyonda (`fc491a27`) yeniden üretilenler: **SC-6** (1.000 kayıtta 150/150 tespit, ort. 10.56 ms), **SC-7** (204/204 Hardhat testi, tüm durum geçişleri eşlendi) ve otomatik olumsuz testlerle **SC-4**. **SC-1, SC-2, SC-3, SC-5 ve SC-8** 31 Aralık'ta yeniden ölçüldü ve ham günlükleri var: sabit programla ve gerçek modelle 20/20 akış, dört arızada 13/13 rapor. Sınırı şu: iki düğüm aynı test sürecinde çalıştı ve SC-2'nin kaydı pcap değil, uygulama düzeyinde. Arızalarda 2 rapor yeniden imza istedi, içerikleri değişmedi. **SC-9'un** yalnız yerel yarısı ölçüldü (30/30 geçerli rapor, doğruluk 0,88); bulut koşusu olmadan oran söylenemez. **SC-10, SC-11'in yük ve testnet kısımları ve SC-12** ise açıkça **`Not measured`** olarak işaretlidir."
2. **"Bulut LLM desteği var mı?"**
   - "Mevcut sürüm yalnızca yerel LLM (Ollama, OpenAI-uyumlu API) kullanıyor. Bulut LLM bağdaştırıcısı gelecek çalışmadır ve anlaşma onayı olmadan asla devreye alınamaz."
3. **"Şema hatalı rapor gelirse ne oluyor? Neden sayaç artıyor?"**
   - FR-D4 altın cümlesini okuyun (Bölüm 1). `EmbassyAgreements.sol` değiştirilmedi; alıcı `confirmReceipt` çağırarak hash eşleşmesini kaydeder, indirme ve Lore kapalı kalır, Officer isterse `manuallyDisputeReport` açabilir.
4. **"Zincirde gerçekten yalnızca hash mi var?"**
   - "Hayır, ham veri ve rapor gövdesi asla yazılmaz; ancak hash'lerin yanında anlaşma/düğüm/iş kimlikleri, cüzdan adresleri, X25519 açık anahtarları, düğüm meta verileri (`displayName`, `blobEndpoint`, `keyVersion`, `keyCompromised`, `frozen`), rol bilgileri (`ownerOf`, `isOfficer`, `ownerNonce`), yaşam döngüsü durumları, sayaçlar ve zaman damgaları zincirde tutulur."
5. **"Tüm veriler tek bir PostgreSQL transaction içinde mi?"**
   - "Hayır. PostgreSQL 16 (anlaşmalar, şablonlar, eşler, gelen raporlar, zincir görev/olay/checkpoint, linkler, işler, denetim günlüğü) ile atomik yerel dosya deposu (araç kataloğu, atamalar, sağlayıcı raporları ve teslimat durumu, şifreli blob'lar, mühürlü keyring) ayrıdır. Aralarında kanıtlanmamış tek dağıtık transaction iddiası kullanmıyoruz; tutarlılık `atomicfs` fsync, idempotency anahtarı ve kesinleşmiş blok checkpoint'leriyle sağlanır."
6. **"Yeni eklenen araçlar varsayılan olarak kapalı mı?"**
   - "`toolgate/catalog.go` kuralları: `Confidential` araçlar **her zaman** engellidir. İlk içe aktarmada (`SyncService` / `ApplyImport`) seçilen `Confidential` dışı araçlar varsayılan olarak açık gelir; daha sonra `ApproveServiceResync` ile eklenen yeni araçlar operatör açana kadar kapalı eklenir."
7. **"Gelen iş (remote job) otomatik onaylanabilir mi?"**
   - "Hayır. `cmd/mcpbase/node_jobs.go:203` başlangıçta legacy `auto` politikalarını `approve` yapar; her reddedilmeyen iş Officer EIP-712 imzası bekler."
8. **"Hardhat neden 191 değil 204 test gösteriyor?"**
   - "191 kontrat mantık testi (31 Registry v1 + 20 Registry v2 + 31 Agreements + 63 Jobs links + 46 Jobs remote calls) **+ 10 RFC 8785 kanonik biçim vektörü + 3 EIP-712 diller arası vektör testi = 204**. Önceki tablo 13 vektör testini saymamıştı."
9. **"TLS sürümü ve sağlık uç noktası yetkisi nedir?"**
   - "`gateway/edge.go:398`: `MinVersion: tls.VersionTLS12`, `MaxVersion: tls.VersionTLS13` (TLS 1.3 tercih edilir, yalnızca modern ECDHE+AEAD paketleri). `/health` ve `/api/v1/health` `DefaultRouteMatrix`'te `Public: true`'dur."
10. **"Denetim doğrulamasında RPC kapalıysa ne döner?"**
    - "`POST /api/v1/audit/verify` yerel hash zincirini yine doğrular; RPC veya zincir projeksiyonu yoksa `verificationStatus: \"partial\"`, `partial: true` ve `partialReasons` alanlarıyla kısmi doğrulama döner. Eski istemcilerin okuduğu `valid`, `checkedCount`, `firstBrokenIdx`, `chain` alanları korunur."

11. **"Prompt injection'a karşı nasıl korunuyorsunuz?"**
    - "Modelin kandırılabileceğini varsayıyoruz. Ajan yalnız izinli araçları çağırır, kaynak veriyi salt okunur kullanıcı (`db_user`) okur, belge ağsız bir sandbox'ta üretilir, çıktı denetlenir ve Officer imzalamadan hiçbir şey çıkmaz."
    - Sayı sorulursa: "Gerçek modele 24 gizli talimat verdik, yarısı Türkçe yarısı İngilizce. Birinde model yasak aracı çağırmayı denedi, düğüm reddetti. Hiçbirinde kişisel veri ya da değiştirilmiş bilgi onay kuyruğuna ulaşmadı."
    - Abartmayın: "Her metin bir kez denendi. Bu, modelin kandırılamayacağını kanıtlamaz; katmanlar bunun için var."
12. **"Sandbox'ta tam olarak ne çalışıyor?"**
    - "Yalnız belge üretimi. Bizim sabit betiğimiz çalışır; modelin yazdığı kod çalışmaz. Konteynerin ağı yok, diski salt okunur, içinde parola yok ve iş bitince silinir. Model çağrısı ile araç istekleri düğümde kalır, PDF tarayıcıda oluşur."
    - "Demo bilgisayarında normal konteyner yalıtımı var. Linux sunucuda gVisor eklenebilir."
13. **"Salt okunur kullanıcı düğümün kendi veritabanı için de geçerli mi?"**
    - "Hayır. Kaynak kurum verisi için geçerli. Düğüm kendi onay, teslimat ve denetim kayıtlarını yazmak zorunda; ajanın o veritabanına erişimi yok."
14. **"Posterde sonuç yok, neyi ölçtünüz ve hangi koşulda?"**
    - "20 tam koşunun 20'si tamamlandı. 12 onaysız gönderme denemesinin hiçbiri geçmedi. 13 raporun 13'ü tam bir kez ulaştı. Denetim kaydındaki 150 değişikliğin 150'si yakalandı."
    - "Yerel test zincirinde ölçüldü, canlı ağda değil. 20 tam koşuda sabit yanıt veren bir model programı kullandık; tezden sonra aynı 20 koşuyu gerçek modelle (`qwen3.5:9b`) de tamamladık. Posterdeki uygulama görüntülerinde veriler örnektir."
    - Gelecek çalışma sorulursa: "Sektöre özel şablonlar ve ikiden çok şirketli ağlar. Kullanıcı denemesi, başkasının kurulumu ve bulut modeli karşılaştırması henüz tamamlanmadı."
    - Hedef sorulursa: "Hedefler tam koşuda 20/20, onaysız giden raporda 0, raporların tam bir kez ulaşmasında ve kayıt değişikliklerinin yakalanmasında hepsiydi. Dördü de tuttu. 13 rapor, dört arıza senaryosu altında ölçüldü."
15. **"Posterdeki Dungeon Master ve Lore ne işe yarıyor?"**
    - "İkisi de isteğe bağlı; rapor akışı onlarsız da çalışır. Dungeon Master düğümün yerel modeliyle çalışan yardımcıdır: hedefe göre ekip ve plan önerir. Değişiklikleri yalnız önizler, kararı insan verir."
    - "Lore, alıcı düğümdeki aranabilir rapor arşividir. Yalnız hash'i ve şeması doğrulanmış raporlar, yetkili o anlaşma için açtıysa eklenir. Arama verisi düğümde kalır, buluta gitmez."

## 4. Canlı Demo Akışı (5–7 Dakika)

1. **Hazırlık & Sağlık:** `GET /api/v1/health` (public) ve iki düğümlü dashboard görünümü (Node A: rapor isteyen düğüm, Node B: veri sahibi düğüm).
2. **Araç Kataloğu (Node B):** `wms-sim` (`seed=20261124`) dört OpenAPI operasyonu (`get_stock`, `get_low_stock`, `list_shipments`, `list_consignees`); `Confidential` araçların engelli olduğunu göster.
3. **Anlaşma Oluşturma ve Kabul:** 4 adımlı sihirbaz → Officer EIP-712 imzaları (Node A öneri, Node B kabul) → `Active`.
4. **Rapor Üretimi ve İnsan Onayı:** Koşu → şema/egress doğrulaması → Operator'ın onaylayamadığını (403), Officer'ın EIP-712 ile onayladığını göster.
5. **Sabitleme, Teslimat, FR-D4 Ayrımı:** `anchorReport` → şifreli zarf → `confirmReceipt` (+1) ve isteğe bağlı Lore; şema ihlalli rapor senaryosunun indirme/Lore'u kapalı tuttuğunu anlat.
6. **Denetim ve Doğrulama:** Denetim ekranını aç (`POST /api/v1/audit/view` ile tekil `AUDIT_VIEWED`) → listeyi yenile (yeni kayıt düşmez) → `POST /api/v1/audit/verify` çalıştır (hash zinciri + olay karşılaştırması veya kısmi durum).
7. **Bildirim Ayarları:** Ayarlar ekranında yalnız desteklenen panel içi bildirim tercihlerinin yönetildiğini göster (FR-W5).
