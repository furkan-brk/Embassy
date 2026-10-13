# Embassy Use Case'leri (High öncelikli)

> Bu belge **yalnız High öncelikli** Embassy use case'lerini gösterir (19 adet). Kaynaklar:
> bitirme projesi RAD'ı (`RAD_Agent_Tale_Embassy.docx`, UC-01…UC-20), zincir federasyonu ADR'ı
> ([`../rfc/zincir-federasyonu.md`](../rfc/zincir-federasyonu.md), UC-21…UC-32).
> Medium ve Low use case'ler (13 adet) RAD Table 12 ve UC tablolarında ayrıntılı durur; burada yalnız
> [sonraki sürüm listesi](#kapsam-dışı-medium-ve-low) olarak anılır. Genel platform senaryoları: [`USE_CASES.md`](USE_CASES.md).

**Embassy** = bir kurumun kendi ağına kurduğu on-prem düğüm: iç servisleri MCP tool'una çevirir, agent'ı veriye
yakın çalıştırır, ham veri kurum dışına çıkmaz. İki düğüm arasında üst sunucu yoktur; haberleşme Monad üstündedir.

Use case diyagramları ve kaynakları: [`diagrams/embassy/`](diagrams/embassy/README.md)
(RAD'daki Figure 2–4 ve 4a yalnız bu 19 use case'i çizer).

## İki akış

| Akış | Fikir | High use case'ler |
|---|---|---|
| **A — Sözleşmeli rapor** (RAD) | İstek yapan taraf rapor şablonu + anlaşma önerir; sağlayıcı agent'ı yerelde çalıştırır, insan onaylar, şifreli rapor teslim edilir. | UC-01, 02, 03, 05, 06, 07, 08, 10, 11, 12, 13, 14, 15, 16, 18 |
| **B — Federasyon / iş** (ADR) | İki düğüm arasında tool **linki** kurulur; A'nın agent'ı B'nin tool'unu **iş (job)** olarak çağırır. | UC-21, 22, 24, 25 |

## Aktörler

| Aktör | Rol |
|---|---|
| Requester Officer | Raporu / tool sonucunu isteyen kurumun yetkilisi |
| Provider Officer (Approver) | Verinin sahibi kurumun onaylayıcısı; neyin dışarı çıkacağından sorumlu |
| Embassy Administrator | Düğümü kurar ve işletir; servis kaydı, eşleşme, link |
| Auditor | Denetim kaydının bütünlüğünü doğrular |
| Embassy / Runner / Listener (sistem) | Çalıştırır, doğrular, teslim eder, zincir olaylarını işler |
| Düğüm **A** / düğüm **B** (ADR) | A: işi gönderen (tool'u çağıran) · B: alıcı (tool'un sahibi) |
| Monad, LLM runtime, iç servisler, eş Embassy | Dış sistemler |

---

## Akış A — RAD'daki High use case'ler

Ayrıntılı normal/alternatif akışlar RAD Table 13 ve sonrasındadır; burada özet.

| ID | Use case | Birincil aktör | FR |
|---|---|---|---|
| UC-01 | Embassy düğümünü kaydet ve yapılandır | Administrator | FR-N1, N2, N6 |
| UC-02 | Cüzdan imzasıyla giriş | Tüm kullanıcılar | FR-N3, N4 |
| UC-03 | İç servisi MCP tool'u olarak kaydet (OpenAPI / otomatik keşif) | Administrator | FR-M1–M4, M6 |
| UC-05 | Eş Embassy'ye bağlan (pairing) | Administrator | FR-N5 |
| UC-06 | Rapor şablonu ve formatı tanımla | Requester Officer | FR-A1 |
| UC-07 | Rapor anlaşması öner | Requester Officer | FR-A2–A4, W2 |
| UC-08 | Anlaşmayı incele; kabul veya ret | Provider Officer | FR-A4, A5 |
| UC-10 | Agent'ı anlaşmaya bağla | Administrator | FR-E1, E2 |
| UC-11 | Agent'ı yerelde çalıştır | Scheduler / Administrator | FR-E2–E5, M7 |
| UC-12 | Raporu şema ve egress politikasına karşı doğrula | Runner (sistem) | FR-E6–E8 |
| UC-13 | Raporu incele ve onayla | Provider Officer | FR-H1–H3 |
| UC-14 | Raporu reddet / yeniden çalıştır iste | Provider Officer | FR-H2, H3 |
| UC-15 | Raporu istekçiye teslim et | Embassy (sağlayıcı) | FR-D1–D3, D6 |
| UC-16 | Raporu al ve doğrula | Requester Officer / Embassy | FR-D4, D5 |
| UC-18 | Denetim bütünlüğünü doğrula | Auditor | FR-U3–U5 |

---

## Akış B — Federasyon use case'leri (High)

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
- **Modül**: `EmbassyRegistry` (ADR §3.1) · **Durum**: Planlı #15, #20, #21.

### UC-22 — Tool linki öner, karşı öner, kabul et
- **Aktör**: Administrator A ↔ Administrator B
- **Ön koşul**: İki düğüm de registry'de aktif. Link **yönlüdür**: A→B ile B→A ayrıdır.
- **Normal akış**: A, çağırmak istediği tool listesini (`<toolsetSlug>/<toolName>`) kapsam olarak seçer; düğüm kapsamı
  kanonikleştirip `scopeHash` hesaplar → `proposeLink` → B kapsamı görür ve `acceptLink(expectedScopeHash)` ile kabul eder →
  link `Active` olur, her iki taraf açık listeyi `linkVersion` ile saklar.
- **Alternatif**: B `counterLink` ile daraltılmış kapsam önerir → A `acceptCounter` ile kabul eder. B veya A `rejectLink` ile reddeder.
- **Hata**: Kabul sırasında hash eşleşmezse `ScopeMismatch` (front-run koruması); kendine link kurulamaz.
- **Son koşul**: Link Active; kapsam kanıtı (hash) zincirde, açık liste iki tarafın DB'sinde.
- **Modül**: `EmbassyJobs` (ADR §3.2, §4) · **Durum**: Planlı #15, #18.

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

### UC-25 — Gelen işi kontrol et, kabul veya reddet
- **Aktör**: Düğüm B (sistem), Provider Officer (politika gerektirirse)
- **Normal akış**: `JobCreated(to=self)` olayı → ucuz zincir kontrolleri (link sürümü, boyut, rate limit, tekrarlı blob,
  anahtar iptali) → blob çekilir (SSRF korumalı) → hash doğrulanır, çözülür → tool etkin kapsamda mı → politika:
  otomatik onay veya **operatör onayı** (çağrıyı görerek) → `acceptJob` finalize olunca tool çalışır → `completeJob`.
- **Alternatif**: Herhangi bir kontrol başarısızsa `rejectJob(reasonCode)`: 1 politika/kapsam · 2 kota · 3 boyut ·
  4 link · 5 operatör reddi · 6 anahtar iptal · 7 blob alınamadı · 8 yinelenen blob.
- **Son koşul**: Her karar denetim kaydına **hash'lerle** (içerik değil) yazılır.
- **Modül**: embassysvc, `chain-tq` listener · **Durum**: Planlı #17, #18.

---

## Kapsam dışı (Medium ve Low)

Bu use case'ler RAD Table 12 ve UC tablolarında tanımlıdır; diyagramlarda ve bu belgede gösterilmez.

| ID | Use case | Öncelik |
|---|---|---|
| UC-04 | MCP tool'unu test et | Medium |
| UC-09 | Anlaşmayı iptal et / süresi dolsun | Medium |
| UC-17 | Denetim izini incele | Medium |
| UC-19 | Raporu mobilde onayla | Medium |
| UC-23 | Ek yetki ver ve linki geri al | Medium |
| UC-26 | Açık işi iptal et / zaman aşımı | Medium |
| UC-27 | Şifreleme anahtarını döndür | Medium |
| UC-28 | Süresi dolan blob'ları sil (KVKK) | Medium |
| UC-29 | Kaçırılan zincir olaylarını yakala | Medium |
| UC-30 | Gelen işler için yerel kota | Medium |
| UC-20 | Düğüm sağlığını izle | Low |
| UC-31 | Birden çok Embassy'yi TUI'den yönet | Low |
| UC-32 | Çalıştırmayı Lore bağlamıyla zenginleştir | Low |

## İzlenebilirlik (federasyon)

| UC | Kaynak karar / madde | Geçiş planı |
|---|---|---|
| UC-21 | ADR §3.1 (Registry) | #15, #20, #21 |
| UC-22 | K1, K2, §3.2, §4 | #15, #18 |
| UC-24 | K3, K4, K6, §5, §6.1 | #14, #16, #17, #21 |
| UC-25 | §5.2 adım 4–8, §6.2 | #17, #18 |
