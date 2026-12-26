# Embassy Use Case'leri (25)

> Bitirme projesinin kapsamına (iki-node PoC, MCP, sözleşme iş akışı, yerel agent çalıştırma, insan onayı, denetim)
> giren **25 use case**. Kaynaklar: RAD (`RAD_Agent_Tale_Embassy.docx`) ve zincir federasyonu ADR'ı
> ([Zincir federasyonu RFC’si](../../mimari/rfc/zincir-federasyonu.md)). [Genel platform senaryoları](USE_CASES.md) ayrı bir belgede yer alır.
> Diyagramlar ve kaynakları: [`diagrams/embassy/`](../diagrams/embassy/README.md) (RAD'da Figure 2–4, 4a).

**Embassy** = bir kurumun kendi ağına kurduğu on-prem düğüm: iç servisleri MCP tool'una çevirir, agent'ı veriye yakın
çalıştırır, ham veri kurum dışına çıkmaz. İki düğüm arasında üst sunucu yoktur; haberleşme Monad üstündedir.
"Veriyi paylaşmak" yerine **veriden üretilen, onaylı sonucu** paylaşırız.

## Aktörler

| Aktör | Rol |
|---|---|
| Requester Officer | Raporu / tool sonucunu isteyen kurumun yetkilisi |
| Provider Officer (Approver) | Verinin sahibi kurumun onaylayıcısı |
| Embassy Administrator | Düğümü kurar ve işletir |
| Auditor | Denetim kaydını inceler ve bütünlüğünü doğrular |
| Embassy / Runner / Listener (sistem) | Çalıştırır, doğrular, teslim eder, zincir olaylarını işler |
| Düğüm **A** / düğüm **B** | A: işi gönderen (tool'u çağıran) · B: alıcı (tool'un sahibi) |
| Monad, LLM runtime, Lore, iç servisler, eş Embassy | Dış sistemler |

## 1. İki-node PoC ve MCP

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-01 | Embassy düğümünü kaydet ve yapılandır | Anahtar çiftlerini üretir, şirket adı/cüzdan/adres kaydeder, zincirdeki düğüm dizinine yazar | Yönetici | High |
| UC-02 | Cüzdan imzasıyla giriş | Nonce'u cüzdanla imzalar, kısa ömürlü oturum alır; parola yok | Tüm kullanıcılar | High |
| UC-03 | İç servisi MCP tool'u olarak kaydet | OpenAPI tanımından (veya otomatik keşifle) iç servisleri MCP tool'una çevirir | Yönetici | High |
| UC-04 | MCP tool'unu test et | Örnek argümanla dener; kısaltılmış önizleme görür, kaydedilmez | Yönetici | Medium |
| UC-05 | Eş Embassy'ye bağlan (eşleşme) | İki düğüm kimlik değişir; iki yönetici de onaylar | Yönetici | High |
| UC-24 | Birden çok Embassy'yi tek arayüzden yönet | Birden fazla elçilik tanımlıysa seçici ekranıyla düğüm seçilir | Yönetici | Low |

## 2. Sözleşme iş akışı

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-06 | Rapor şablonu ve formatı tanımla | İstenen raporun alanlarını, JSON/CSV biçimini, yasak alanlarını belirler | İstekçi yetkili | High |
| UC-07 | Rapor anlaşması öner | Şablon, süre, maksimum çalıştırma ve koşullarla anlaşmayı imzalayıp zincire kaydeder | İstekçi yetkili | High |
| UC-08 | Anlaşmayı incele; kabul veya ret | Hash'lerle doğrular, imzalı kabul/ret verir | Sağlayıcı yetkili | High |
| UC-09 | Anlaşmayı iptal et / süresi dolsun | İptal için iki tarafın onayı gerekir; süre dolunca anlaşma biter | İki taraf | Medium |
| UC-10 | Agent'ı anlaşmaya bağla | Prompt, izinli tool'lar, maksimum tur ve tetikleyiciyi bağlar | Yönetici | High |

## 3. Yerel agent çalıştırma

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-11 | Agent'ı yerelde çalıştır | Agent yerel LLM ile şirket içinde çalışır; ham veri dışarı çıkmaz | Zamanlayıcı / yönetici | High |
| UC-12 | Raporu şema ve egress politikasına karşı doğrula | Şema, yasak alan, kişisel veri deseni ve boyut kontrolü; bir kez otomatik düzeltme dener | Runner (sistem) | High |

## 4. İnsan onayı ve teslim

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-13 | Raporu incele ve onayla | İçeriği, tool izini ve hash'i görür; imzalı onay verir (web veya mobil) | Sağlayıcı yetkili | High |
| UC-14 | Raporu reddet / yeniden çalıştır iste | Reddeder ya da talimatla yeniden çalıştırır | Sağlayıcı yetkili | High |
| UC-15 | Raporu teslim et ve doğrula | Hash'i zincire çapalar, istekçi anahtarıyla şifreler, kalıcı kuyruktan gönderir; istekçi çözer, hash/şemayı doğrular, alındı onayı verir ya da itiraz açar | Embassy (sağlayıcı), istekçi yetkili | High |
| UC-25 | Raporu chunk'layıp Lore'a ekle | Doğrulanmış rapor agent'ların anlayacağı parçalara bölünür, metadata ile istekçinin Lore bilgi tabanına eklenir | İstekçi yetkili | Medium |

## 5. Denetim

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-16 | Denetim bütünlüğünü doğrula | Hash zincirinin kopmadığını ve zincirdeki olaylarla uyumunu kontrol eder | Denetçi | High |
| UC-17 | Denetim izini incele | Süzülebilir, değiştirilemez kaydı gösterir | Denetçi | Medium |
| UC-23 | Süresi dolan blob ve girdileri sil | İş bittikten 7 gün sonra şifreli veri silinir (KVKK); yalnız hash'ler kalır | Embassy (sistem) | Medium |

## 6. Federasyon (düğümler arası iş çağrısı)

| ID | Use case | Ne yapar? | Aktör | Öncelik |
|---|---|---|---|---|
| UC-18 | Eş Embassy'leri zincirden keşfet | Düğüm dizininden aktif düğümleri ve aktif linkleri listeler | Yönetici, istekçi yetkili | High |
| UC-19 | Tool linki öner, karşı öner, kabul et | A'nın B'nin hangi tool'larını çağırabileceği iki taraflı anlaşılır; zincirde yalnız kapsam hash'i durur | Yönetici | High |
| UC-20 | Ek yetki ver ve linki geri al | Sağlayıcı yeni görüşme olmadan ek tool açar ya da linki kapatır | Yönetici (sağlayıcı) | Medium |
| UC-21 | Agent'tan uzak Embassy tool'u çağır | Çağrı şifrelenip iş olarak gönderilir; zincire yalnız hash'ler gider | Agent / workflow / asistan | High |
| UC-22 | Gelen işi kontrol et, kabul veya reddet | Ucuz zincir kontrolleri, blob çekme, kapsam/politika kontrolü, gerekirse onay, sonra çalıştırma | Embassy (sağlayıcı) | High |

## Federasyon use case'leri — ayrıntı

Durum etiketi: **Planlı #n** = `vadededilen_mimariye_geçiş_planı.md` madde numarası; kod henüz yazılmadı
(ADR durumu: "Kabul edildi — tasarım").

### UC-18 — Eş Embassy'leri zincirden keşfet
- **Adımlar**: Kullanıcı "uzak düğüm" listesini açar → Embassy registry'deki aktif düğümleri okur (`displayName`, blob uç noktası, anahtar sürümü; `eth_call`) → Active linki olanlar işaretlenir → kullanıcı düğümü seçer.
- **Hata**: Düğüm `deregister` olduysa listeden düşer; RPC erişilemezse önbellek "bayat" uyarısıyla gösterilir.
- **Modül**: `EmbassyRegistry` · **Durum**: Planlı #15, #20, #21.

### UC-19 — Tool linki öner, karşı öner, kabul et
- **Ön koşul**: İki düğüm de registry'de aktif. Link **yönlüdür**: A→B ile B→A ayrıdır.
- **Akış**: A tool listesini (`<toolsetSlug>/<toolName>`) seçer → düğüm kapsamı kanonikleştirip `scopeHash` hesaplar → `proposeLink` → B kapsamı görür, `acceptLink(expectedScopeHash)` ile kabul eder → link `Active`.
- **Alternatif**: B `counterLink` ile daraltılmış kapsam önerir → A `acceptCounter`; ya da `rejectLink`.
- **Hata**: Hash eşleşmezse `ScopeMismatch` (front-run koruması); kendine link kurulamaz.
- **Modül**: `EmbassyJobs` · **Durum**: Planlı #15, #18.

### UC-21 — Agent'tan uzak Embassy tool'u çağır
- **Akış** (ADR §5.2): A, B'nin anahtarıyla tool adı + argümanları şifreler → blob'u kendi MinIO'suna yazar → `createJob` (A gas öder) → B işi kabul edip tool'u çalıştırır, sonucu A'nın anahtarıyla şifreler, `completeJob` yazar → A sonucu çeker, hash'i doğrular, çözer.
- **Gizlilik**: Payload zincire **hiç** gitmez; zincirde yalnız hash, blob kimliği, boyut vardır.
- **Hata**: B reddederse `reasonCode` döner; sonuç hash'i uyuşmazsa reddedilir.
- **Modül**: embassysvc, `embassy-jobs-tq`, `shared/pkg/embassycrypto` · **Durum**: Planlı #14, #16, #17, #21.

### UC-22 — Gelen işi kontrol et, kabul veya reddet
- **Akış**: `JobCreated(to=self)` → ucuz kontroller (link sürümü, boyut, hız limiti, tekrarlı blob, anahtar iptali) → blob çekilir (SSRF korumalı), hash doğrulanır, çözülür → tool kapsamda mı → politika (otomatik veya **operatör onayı**) → `acceptJob` finalize olunca tool çalışır → `completeJob`.
- **Ret kodları**: 1 kapsam · 2 kota · 3 boyut · 4 link · 5 operatör · 6 anahtar iptal · 7 blob alınamadı · 8 yinelenen blob.
- **Modül**: embassysvc, `chain-tq` listener · **Durum**: Planlı #17, #18.

### UC-25 — Raporu chunk'layıp Lore'a ekle (yeni)
- **Aktör**: İstekçi yetkili (istekçi tarafta); sistem: Requester Embassy, Lore.
- **Tetik**: Rapor "verified" olunca (UC-15, adım 9) ve anlaşmada Lore ekleme açıksa ya da yetkili "Add to Lore" seçince.
- **Akış**: rapor yapısına göre (bölüm, tablo, satır) chunk'lanır → her chunk'a metadata (anlaşma, rapor kimliği, `contentHash`, şablon sürümü, tarih) eklenir → istekçinin Lore bilgi tabanına yüklenir → `REPORT_LORE_ADDED` denetim kaydı.
- **Alternatif**: "Remove from Lore" chunk'ları rapor kimliğine göre siler.
- **Hata**: Rapor doğrulanmamış/itirazlıysa reddedilir; Lore erişilemezse chunk listesi tutulur, yeniden denenir (rapor etkilenmez).
- **FR**: FR-D7, FR-D8 · **Modül**: `lore-service` Belge KB (Track A) · **Durum**: Planlı.

## Eski numaralar

RAD'ın önceki sürümündeki 32'lik listeden geçiş: UC-16→UC-15'e katıldı · UC-18→UC-16 · UC-21…25→UC-18…22 · UC-28→UC-23 · UC-31→UC-24 · UC-25 yeni.
Çıkarılanlar: mobil onay (UC-19), düğüm sağlığı (UC-20), iş iptali (UC-26), anahtar rotasyonu (UC-27), olay yakalama (UC-29), yerel kota (UC-30), Lore bağlamı enjeksiyonu (UC-32).
Mobil onay uygulaması 26 Aralık 2026'da kapsamdan çıkarıldı. Sağlık görünümü RAD'da senaryo/mock-up olarak kalır (FR-N6); çıkarılan diğer use case'lerin FR'leri (FR-F6/F7/F9/F10 eski numaralarıyla) silindi.
