# Embassy Use Case'leri

> Bu belgedeki **tüm** use case'ler Embassy düğümüyle ilgilidir. Kaynaklar:
> bitirme projesi RAD'ı (`RAD_Agent_Tale_Embassy.docx`, UC-01…UC-20), zincir federasyonu ADR'ı
> ([`../rfc/zincir-federasyonu.md`](../rfc/zincir-federasyonu.md), UC-21…UC-30) ve mevcut kod (UC-31, UC-32).
> Genel platform senaryoları için: [`USE_CASES.md`](USE_CASES.md).

**Embassy** = bir kurumun kendi ağına kurduğu on-prem düğüm: iç servisleri MCP tool'una çevirir, agent'ı veriye
yakın çalıştırır, ham veri kurum dışına çıkmaz. İki düğüm arasında üst sunucu yoktur; haberleşme Monad üstündedir.

## İki akış

| Akış | Fikir | Use case'ler |
|---|---|---|
| **A — Sözleşmeli rapor** (RAD) | İstek yapan taraf rapor şablonu + anlaşma önerir; sağlayıcı agent'ı yerelde çalıştırır, insan onaylar, şifreli rapor teslim edilir. | UC-01…UC-20 |
| **B — Federasyon / iş** (ADR) | İki düğüm arasında tool **linki** kurulur; A'nın agent'ı B'nin tool'unu **iş (job)** olarak çağırır. | UC-21…UC-30 |
| Operatör yetenekleri | Mevcut kodda olup RAD'de use case olmayan yönetim işleri. | UC-31, UC-32 |

## Aktörler

| Aktör | Rol |
|---|---|
| Requester Officer | Raporu / tool sonucunu isteyen kurumun yetkilisi |
| Provider Officer (Approver) | Verinin sahibi kurumun onaylayıcısı; neyin dışarı çıkacağından sorumlu |
| Embassy Administrator | Düğümü kurar ve işletir; servis kaydı, eşleşme, link, anahtar, kota |
| Auditor | Denetim kaydını ve bütünlüğünü inceler |
| Embassy / Runner / Listener (sistem) | Çalıştırır, doğrular, teslim eder, zincir olaylarını işler |
| Düğüm **A** / düğüm **B** (ADR) | A: işi gönderen (tool'u çağıran) · B: alıcı (tool'un sahibi) |
| Monad, LLM runtime, iç servisler, eş Embassy | Dış sistemler |

---

## Akış A — RAD'deki use case'ler (UC-01…UC-20)

Ayrıntılı normal/alternatif akışlar RAD Table 13 ve sonrasındadır; burada özet.

| ID | Use case | Birincil aktör | Öncelik | FR |
|---|---|---|---|---|
| UC-01 | Embassy düğümünü kaydet ve yapılandır | Administrator | High | FR-N1, N2, N6 |
| UC-02 | Cüzdan imzasıyla giriş | Tüm kullanıcılar | High | FR-N3, N4 |
| UC-03 | İç servisi MCP tool'u olarak kaydet (OpenAPI / otomatik keşif) | Administrator | High | FR-M1–M4, M6 |
| UC-04 | MCP tool'unu test et | Administrator | Medium | FR-M5, M7 |
| UC-05 | Eş Embassy'ye bağlan (pairing) | Administrator | High | FR-N5 |
| UC-06 | Rapor şablonu ve formatı tanımla | Requester Officer | High | FR-A1 |
| UC-07 | Rapor anlaşması öner | Requester Officer | High | FR-A2–A4, W2 |
| UC-08 | Anlaşmayı incele; kabul veya ret | Provider Officer | High | FR-A4, A5 |
| UC-09 | Anlaşmayı iptal et / süresi dolsun | Her iki Officer | Medium | FR-A6, A7 |
| UC-10 | Agent'ı anlaşmaya bağla | Administrator | High | FR-E1, E2 |
| UC-11 | Agent'ı yerelde çalıştır | Scheduler / Administrator | High | FR-E2–E5, M7 |
| UC-12 | Raporu şema ve egress politikasına karşı doğrula | Runner (sistem) | High | FR-E6–E8 |
| UC-13 | Raporu incele ve onayla | Provider Officer | High | FR-H1–H3 |
| UC-14 | Raporu reddet / yeniden çalıştır iste | Provider Officer | High | FR-H2, H3 |
| UC-15 | Raporu istekçiye teslim et | Embassy (sağlayıcı) | High | FR-D1–D3, D6 |
| UC-16 | Raporu al ve doğrula | Requester Officer / Embassy | High | FR-D4, D5 |
| UC-17 | Denetim izini incele | Auditor | Medium | FR-U1, U2, U6 |
| UC-18 | Denetim bütünlüğünü doğrula | Auditor | High | FR-U3–U5 |
| UC-19 | Raporu mobilde onayla | Provider Officer | Medium | FR-H4, H6, W3 |
| UC-20 | Düğüm sağlığını izle | Administrator | Low | FR-N6 |

---

## Akış B — Federasyon use case'leri (UC-21…UC-30)

Durum etiketi: **Planlı #n** = `vadededilen_mimariye_geçiş_planı.md` madde numarası; kod henüz yazılmadı
(ADR durumu: "Kabul edildi — tasarım").

### UC-21 — Uzak Embassy'yi zincirden keşfet
- **Aktör**: Administrator, Requester Officer · **Dış sistem**: Monad (`EmbassyRegistry`)
- **Ön koşul**: Kendi düğümümüz kayıtlı ve aktif.
- **Adımlar**: Kullanıcı "uzak düğüm" listesini açar → Embassy registry'deki aktif düğümleri okur
  (`displayName`, blob uç noktası, anahtar sürümü; ucuz `eth_call`) → Active linki olan düğümler işaretlenir →
  kullanıcı çağıracağı düğümü seçer.
- **Hata / alternatif**: Düğüm `deregister` olmuşsa listeden düşer; RPC erişilemezse önbellekteki liste "bayat" uyarısıyla gösterilir.
- **Son koşul**: Seçilen düğümün şifreleme anahtarı ve blob uç noktası bilinir.
- **Modül**: `EmbassyRegistry` (§3.1) · **Durum**: Planlı #15, #20, #21.

### UC-22 — Tool linki öner, karşı öner, kabul et
- **Aktör**: Administrator A ↔ Administrator B
- **Ön koşul**: İki düğüm de registry'de aktif. Link **yönlüdür**: A→B ile B→A ayrıdır.
- **Normal akış**: A, çağırmak istediği tool listesini (`<toolsetSlug>/<toolName>`) kapsam olarak seçer; düğüm kapsamı
  kanonikleştirip `scopeHash` hesaplar → `proposeLink` → B kapsamı görür ve `acceptLink(expectedScopeHash)` ile kabul eder →
  link `Active` olur, her iki taraf açık listeyi `linkVersion` ile saklar.
- **Alternatif**: B `counterLink` ile daraltılmış kapsam önerir → A `acceptCounter` ile kabul eder. B veya A `rejectLink` ile reddeder.
- **Hata**: Kabul sırasında hash eşleşmezse `ScopeMismatch` (front-run koruması); kendine link kurulamaz.
- **Son koşul**: Link Active; kapsam kanıtı (hash) zincirde, açık liste iki tarafın DB'sinde.
- **Modül**: `EmbassyJobs` (§3.2, §4) · **Durum**: Planlı #15, #18.

### UC-23 — Tek taraflı ek yetki ver ve linki geri al
- **Aktör**: Administrator B (sağlayıcı)
- **Normal akış**: Active linkte B `setGrant(from, grantScopeHash)` ile A'ya ek tool yetkisi verir (etkin kapsam =
  agreed ∪ grant); yetkiyi `0x0` ile kaldırır. B veya A `revokeLink` ile linki tamamen kapatır.
- **Kural**: B anlaşılmış kapsamı tek taraflı daraltamaz; yalnız kendi grant'ini kaldırır ya da linki kapatır.
  Revoke anında açık işler etkilenmez, kapatılabilir; yeni iş kabulü link Active ister.
- **Modül**: `EmbassyJobs` · **Durum**: Planlı #15, #18.

### UC-24 — Agent'tan uzak Embassy tool'unu çağır (iş oluştur)
- **Aktör**: Requester (agent / Legend / assistant akışı) · **Sistem**: düğüm A
- **Ön koşul**: Link Active, çağrılan tool etkin kapsamda; A ve B aktif.
- **Normal akış** (ADR §5.2): A, B'nin anahtarıyla tool adı + argümanları şifreler → şifreli blob'u kendi MinIO'suna
  yazar → `createJob` (A gas öder) → Temporal async activity bekler → B işi kabul edip tool'u çalıştırır, sonucu A'nın
  anahtarıyla şifreler, `completeJob` yazar → A sonucu çeker, hash'i doğrular, çözer → agent akışı devam eder.
- **Hata**: B reddederse (`reasonCode`) akış hata alır; sonuç hash'i uyuşmazsa reddedilir; eski anahtar sürümüyle
  `createJob` zincirde revert eder.
- **Gizlilik**: Payload zincire **hiç** gitmez; zincirde yalnız hash, blob kimliği, boyut vardır. Çözülmüş içerik Temporal geçmişine girmez.
- **Modül**: embassysvc, `embassy-jobs-tq`, `shared/pkg/embassycrypto` · **Durum**: Planlı #14, #16, #17, #21.

### UC-25 — Gelen işi kontrol et ve kabul veya reddet
- **Aktör**: Düğüm B (sistem), Provider Officer (politika gerektirirse)
- **Normal akış**: `JobCreated(to=self)` olayı → ucuz zincir kontrolleri (link sürümü, boyut, rate limit, tekrarlı blob,
  anahtar iptali) → blob çekilir (SSRF korumalı) → hash doğrulanır, çözülür → tool etkin kapsamda mı → politika:
  otomatik onay veya **operatör onayı** (çağrıyı görerek) → `acceptJob` finalize olunca tool çalışır → `completeJob`.
- **Alternatif**: Herhangi bir kontrol başarısızsa `rejectJob(reasonCode)`: 1 politika/kapsam · 2 kota · 3 boyut ·
  4 link · 5 operatör reddi · 6 anahtar iptal · 7 blob alınamadı · 8 yinelenen blob.
- **Son koşul**: Her karar denetim kaydına **hash'lerle** (içerik değil) yazılır.
- **Modül**: embassysvc, `chain-tq` listener · **Durum**: Planlı #17, #18.

### UC-26 — Açık işi iptal et veya zaman aşımına uğrat
- **Aktör**: Düğüm A (sistem), Requester Officer
- **Normal akış**: Zincirde süre yoktur; A'nın workflow'u kendi süre politikasına göre `cancelJob` yazar. Yalnız `Open` işte geçerli.
- **Yarış**: `accept` ve `cancel` aynı anda gelirse yalnız biri kazanır. B aracı yalnız kendi `JobAccepted`'ı finalize olunca
  çalıştırır. Kabul edilmiş işi A iptal edemez; sonsuza kadar `Accepted` kalan iş A'da "süresi doldu", geç sonuç "geç sonuç" olarak işaretlenir.
- **Modül**: `EmbassyJobs` (§5.3), `embassy-jobs-tq` · **Durum**: Planlı #17, #21.

### UC-27 — Şifreleme anahtarını döndür
- **Aktör**: Administrator
- **Normal rotasyon**: `rotateKey(new, false)`; yeni işler yeni sürümle şifrelenir, eski sürümle açılmış işler
  `EMBASSY_KEY_GRACE` + blob TTL boyunca çözülebilir; sonra eski özel anahtar imha edilir.
- **Acil rotasyon** (anahtar ele geçirildi): `rotateKey(new, true)`; eski özel anahtar hemen imha, eski sürümlü açık işler `reject(6)`.
- **İzleme**: Düğüm kendi `NodeKeyRotated` olaylarını izler; zincirdeki anahtar yereldekiyle uyuşmazsa alarm (cüzdan çalınmış olabilir).
- **Modül**: `EmbassyRegistry`, `shared/pkg/crypto` (anahtar zarfı) · **Durum**: Planlı #16, #20.

### UC-28 — Süresi dolan blob ve girdileri sil (saklama / KVKK)
- **Aktör**: Embassy (sistem), Auditor (doğrular)
- **Normal akış**: İş terminal duruma (Completed / Rejected / Cancelled) geçince 7 gün sonra (`EMBASSY_BLOB_TTL`) şifreli blob silinir;
  B'de karşı taraftan gelen çözülmüş girdi 7 gün sonra (`EMBASSY_INBOUND_TTL`) silinir. Denetim kaydında yalnız hash kalır; zincirdeki hash kanıt olarak kalır.
- **Sonuç**: TTL dolan blob'a gelen çekme isteği, diğer tüm hatalar gibi aynı 404'ü alır.
- **Modül**: embassysvc silme işi · **Durum**: Planlı #16.

### UC-29 — Kaçırılan zincir olaylarını yakala
- **Aktör**: Embassy listener (sistem)
- **Normal akış**: Listener yalnız `finalized` bloğa kadar `eth_getLogs` okur (RPC penceresi ≤ 100 blok, parça parça);
  son işlenen blok checkpoint olarak DB'de tutulur; olaylar `(chainId, txHash, logIndex)` ile idempotent işlenir.
  Düğüm kapalı kaldıysa açılışta checkpoint'ten devam edilir; olay Temporal workflow'una iletilir.
- **Hata**: RPC hatasında backoff; çift işleme UNIQUE ile engellenir. Reorg mantığı yazılmaz (finalized).
- **Modül**: `chain-tq` listener · **Durum**: Planlı #9, #17.

### UC-30 — Gelen işler için yerel kota ve limit belirle
- **Aktör**: Administrator B
- **Normal akış**: Link başına rate limit, açık iş üst sınırı, blob boyut sınırı (`EMBASSY_MAX_BLOB_BYTES`, varsayılan 8 MiB) ve tool bazında
  otomatik/operatör onayı tanımlanır; aşım `reject(2)` / `reject(3)`; ısrarlı kötüye kullanımda `revokeLink` (UC-23).
- **Not**: Ret de gas harcar (B öder); kurumlar arası ücret ilk sürümde yoktur.
- **Modül**: embassysvc politika, grant/kota/spend (embassy ToolSet) · **Durum**: Planlı #14, #19.

---

## Operatör yetenekleri (mevcut kod)

### UC-31 — Birden çok Embassy'yi tek TUI'den yönet
- **Aktör**: Administrator
- **Akış**: TUI kayıt defterinde birden çok `EmbassyConnection` tanımlıdır; 1'den fazlaysa **elçilik seçici** ekranı açılır; seçilen düğümün
  görev atamaları, bekleyen raporları ve zamanlanmış tetikleri yönetilir (zamanlama: tam cron ifadesi, UTC; `NextRunAt`/`LastRunAt` yalnız Embassy'de yerel).
- **Modül**: `apps/tui` (`config.rs`, `Screen::EmbassyPicker`) · **Durum**: Var (v3.65.2, v3.65.1).

### UC-32 — Embassy çalıştırmasını Lore bağlamıyla zenginleştir
- **Aktör**: Administrator, Runner
- **Akış**: Platform tarafı `EmbassySync`, çalıştırma öncesi ilgili Lore (belge KB + katmanlı hafıza) bağlamını girdinin önüne ekler;
  `EmbassySubmitReport` raporun özetini hafızaya yazar (kapsamlı `mem-…` anahtarıyla). Lore servisi çökerse çalıştırma bağlamsız devam eder.
- **Modül**: `lore-service` köprü arayüzü + `mcpbase-service` · **Durum**: Var (v3.78).

---

## İzlenebilirlik

| UC | Kaynak karar / madde | Geçiş planı |
|---|---|---|
| UC-21 | ADR §3.1 (Registry) | #15, #20, #21 |
| UC-22 | K1, K2, §3.2, §4 | #15, #18 |
| UC-23 | K1, K8 | #15, #18 |
| UC-24 | K3, K4, K6, §5, §6.1 | #14, #16, #17, #21 |
| UC-25 | §5.2 adım 4–8, §6.2 | #17, #18 |
| UC-26 | K10, §5.3 | #17, #21 |
| UC-27 | K9, §6.3 | #16, #20 |
| UC-28 | K5, §10 | #16 |
| UC-29 | K11, §7 | #9, #17 |
| UC-30 | K13, §8 | #14, #19 |
| UC-31 | — (kod: v3.65.2) | — |
| UC-32 | — (kod: v3.78) | — |

Kapsam dışı: kontrat sahibinin acil durdurması (`pause`) ve testnet sıfırlama runbook'u — ADR K8, §9.
