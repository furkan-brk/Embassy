# RAD ve SDD uyumu

24 Aralık 2026, `develop` 6dfee3511. RAD'daki 61 FR, 53 NFR, SC-1…12 ve 25 kullanım durumu ile SDD v3 bölüm 3–4, kodla karşılaştırıldı. Belgelere girecek metin: [RAD_SDD_DEGISIKLIKLER.md](RAD_SDD_DEGISIKLIKLER.md).

Drive'daki RAD ile repo kopyasının içeriği aynı. Yalnız başlık boşlukları ve sayfa altlığı farklı.

**Durumlar.** *Tamam*: kodu, ayrıca testi veya üretim betiği var. *Farklı*: istenen iş yapılıyor, yöntem belgedekinden başka. *Kısmi*: bir parçası yok. *Ölçülmedi*: kod hazır, belgenin istediği ölçüm veya deneme yapılmadı. *Yok*: kodu yok.

## 1. Özet

- İşlevsel gereksinimlerin kodu büyük ölçüde hazır: 61 FR'nin 48'i tamam, 9'u farklı, 4'ü kısmi.
- Asıl açık, başarı ölçütlerinde. 12 ölçütün yalnız SC-6 ve SC-7'si belgedeki yöntemle kanıtlandı.
- Rapor akışının tamamı Monad testnet'te hiç koşulmadı. Yerel zincirde uçtan uca geçti.
- RAD/SDD'de olmayan sekiz ek iş var (bölüm 6).

## 2. İşlevsel gereksinimler

| Grup | Tamam | Farklı | Kısmi |
|---|---|---|---|
| N (6) | N1, N2, N3, N6 | N4, N5 | — |
| M (7) | M1–M7 | — | — |
| A (8) | A1, A3, A4, A7, A8 | A2, A5, A6 | — |
| E (8) | E1–E8 | — | — |
| H (6) | H1, H2, H5, H6 | H3 | **H4** |
| D (8) | D1, D3, D4, D6, D7, D8 | D2, D5 | — |
| U (7) | U2, U3, U5, U6, U7 | — | **U1**, **U4** |
| W (5) | W1, W2, W3, W4 | — | **W5** |
| F (6) | F1, F2, F3, F4, F6 | F5 | — |

**Kısmi olanlar**

| Kod | Eksik | Yer |
|---|---|---|
| FR-H4 | Hatırlatma süresi 24 ve 72 saat olarak sabit; belge ayarlanabilir istiyor | `mcpbase-service/embassy/approval.go:59` |
| FR-U1 | Denetim kaydına erişim (`AUDIT_VIEWED`) yazılmıyor; aşağıdaki sekiz olay adı da eksik | Bölüm 3 |
| FR-U4 | Zincirle yalnız son denetim özeti karşılaştırılıyor. Teklif, kabul, sabitleme, alındı ve itiraz olayları tek tek karşılaştırılmıyor | `embassydb/audit.go`, `VerifyAgainstChain` |
| FR-W5 | Bildirim kanalı ayarı yalnız push açma/kapama | Düğüm ayarları |

**Farklı olanlar**

| Kod | Belge | Kod | Karar |
|---|---|---|---|
| FR-N4 | Tek Administrator rolü | Owner ve Operator; Officer kaydı zincirde | K01, K02 |
| FR-N5 | Açık anahtar üstüne imza | İstek, Registry'de etkin düğümün cüzdanıyla imzalı | K16, K19 |
| FR-A2, A5, H3 | EIP-191; A2'de şirket cüzdanı | Officer'ın kendi cüzdanı, EIP-712, kontrat doğrular | K02, K11, K17 |
| FR-A6 | Süresiz karşılıklı onay | İki istek 14 gün içinde olmalı | `CANCEL_WINDOW` |
| FR-D2 | Düğüm anahtarı (Ed25519) | Düğüm cüzdanı (secp256k1) | K16, K17 |
| FR-D5 | Yalnız otomatik itiraz | Elle, gerekçeli itiraz da var | v3.238.1 |
| FR-F5 | Politika otomatik kabul edebilir | Düğümde ret dışındaki her iş Officer imzası bekler | `dev/embassy/README.md` |

## 3. İşlevsel olmayan gereksinimler

| Durum | Kodlar |
|---|---|
| Tamam | U4, U5, R1, R3, R6, P4, S1, S2, S3, S4, S5, S6, I1, I2, I3, I4, X1, X2, X4, X5, X7, X9, X10, E1–E6, K2, K3, K4, L2, L4, L5 |
| Farklı | R4 (onay sayısı yerine kesinleşmiş blok, K10), I5 (PostgreSQL, K13), I6 (LGPL-3.0 go-ethereum ve WalletConnect istisnaları, K03), X3 (cüzdan imzası, K17) |
| Kısmi | X8, K1, L1, L3 |
| Ölçülmedi | U1, U2, U3, R2, R5, P1, P2, P3, P5, X6 |

R1 ve X1'in birim ve uçtan uca testleri var; belgedeki asıl deneyleri SC-8 ve SC-2'dir.

| Kod | Eksik |
|---|---|
| NFR-X8 | Kullanıcı girişinde 5 hata / 10 dk → 15 dk engel var. Eş düğümün kimlik hatalarında yalnız istek hızı sınırı var |
| NFR-K1 | Yalnız Linux imajı üretiliyor. arm64 ve Windows derlemesi hiçbir betikte yok |
| NFR-L1 | Şablonlar kişisel veriyi varsayılan olarak yasaklıyor. Yasal dayanak notu için alan yok |
| NFR-L3 | Model lisansları yalnız ADR-K15'te. `THIRD_PARTY_NOTICES.md` içinde kayıt yok |

### Kodda yazılmayan denetim olayları (RAD Tablo 61)

| RAD adı | Bugünkü durum |
|---|---|
| `NODE_UPDATED` | Tanımlı, yazılmıyor. Yerine `NODE_SETTINGS_UPDATED` ve `NODE_ROTATION_*` |
| `ASSIGNMENT_CREATED` | Yok |
| `RUN_REQUESTED` | Yok |
| `TOOL_DENIED` | Yalnız hata kodu. Ret, koşu izinde duruyor |
| `VALIDATION_FAILED` | Tanımlı, yazılmıyor. Koşu `RUN_FAILED` ile bitiyor |
| `REPORT_SCHEMA_VIOLATION` | Tanımlı, yazılmıyor. İhlal sayısı alınan raporun kaydında |
| `ENVELOPE_REJECTED` | Yok. Gönderen tarafta `PEER_MESSAGE_REFUSED` var |
| `AUDIT_VIEWED` | Artık yazılmıyor; görüntüleme salt okunur yapıldı. UC-17 ve FR-U1 bu kaydı istiyor |

Bunlar için RAD zayıflatılmadı; kodda tamamlanacak iş olarak bırakıldı.

## 4. Başarı ölçütleri

| Ölçüt | Durum | Eldeki kanıt | Kalan |
|---|---|---|---|
| SC-1 uçtan uca 20/20 | Ölçülmedi | Yerel iki düğümde MetaMask'la akış `verified` oldu (v3.264) | 20 tekrar, ayrı ağlar, testnet |
| SC-2 ham veri sızmıyor | Ölçülmedi | İşaretli veriyle birim testi (`TestWMSSentinel…`) | 20 koşuda ağ trafiği kaydı |
| SC-3 istenen biçim | Ölçülmedi | Doğrulama ve tek onarım testleri | 10 zayıf istemli koşu |
| SC-4 onaysız teslim yok | Kısmi | `TestRBAC_AdminCannotApproveTwoLayers`, `TestDelivery_GuardTamperAndPeerRouting` | Üç saldırı yolunu birlikte deneyen tek test |
| SC-5 özet eşleşmesi | Kısmi | Değiştirilmiş zarf testleri | SC-1 koşularında ölçüm |
| SC-6 denetim kurcalama | **Tamam** | `TestAuditLog_TamperBench`, 150/150 | — |
| SC-7 kontrat geçişleri | **Tamam** | 191 Hardhat testi | — |
| SC-8 teslimat dayanıklılığı | Ölçülmedi | Çökme sonrası devam testi | Yeniden başlatma, 10 dk ağ kesintisi, 5 dk RPC kesintisi |
| SC-9 yerel/bulut model | Kısmi | Yerel model: 30/30 geçerli rapor, doğruluk 0,88 (31 Aralık 2026) | Aynı 30 görevin bulut koşusu |
| SC-10 kullanılabilirlik | Ölçülmedi | — | En az 5 katılımcı, SUS |
| SC-11 başarım | Kısmi | qwen3.5:9b ile koşu başına 1,5–2 dk (v3.272), sınır GPU'da 120 sn. Yerel zincirde p95 1,30 sn | 2.000 kayıt × 20 koşu, 1.000 raporlu kuyruk, testnet onay süresi |
| SC-12 kurulum | Ölçülmedi | README ve compose hazır | Üçüncü kişiyle 60 dakikalık deneme |

SC-11'de risk var: ölçülen süreler GPU sınırına çok yakın.

## 5. SDD

22 arayüzün hepsi `embassyports` içinde; metot adları `sdd_test.go` ile kilitli. Bilinen sapmalar `services/shared/pkg/embassyports/README.md` içinde.

| Konu | SDD | Kod |
|---|---|---|
| Veritabanı | Gömülü SQLite, 20 tablo | PostgreSQL 16 (K13) |
| Officer imzası | EIP-191 | EIP-712 (K02, K11, K17) |
| Eş isteği ve zarf imzası | Ed25519 | Düğüm cüzdanı, secp256k1 (K16, K17) |
| Kontratlar | Registry ve Jobs | Registry, **Agreements** ve Jobs |
| Eş API'si | Beş ayrı adres | Tek `POST /peer/v1/messages` (K19) |
| Yerel model | Llama 3.1 8B | Varsayılan Phi-3.5-mini, demoda qwen3.5:9b (K15) |
| Tablo 5 "ileride" | Link ve işler, Lore, terminal istemcisi, anahtar yenileme | Yapıldı |
| **Yedek RPC adresi** | UC-B4: yedek adrese geçer | **Yok.** `EMBASSY_RPC_URLS` yalnız tarayıcı güvenlik başlığında (CSP) kullanılıyor |

## 6. Belgelerde olmayan ek işler

| İş | Öneri |
|---|---|
| Planlı ve acil anahtar yenileme | RAD'a FR-N7 olarak eklendi |
| Elle yedek ve boş veritabanına geri yükleme | RAD'a FR-N8 olarak eklendi |
| Çoklu düğüm terminali | UC-24 zaten var; SDD Tablo 5 güncellenmeli |
| Elle itiraz | FR-D5'e eklendi |
| Türkçe arayüz | RAD kapsamına eklendi |
| Dungeon Master, modül lisansları | "Ek iş" olarak tek cümle |
| Acil dondurma | Tablo 59 ve 61'e eklendi. Mobil cihaz eşleştirme v3.314'te koddan ve belgelerden çıkarıldı |
| Bildirim merkezi, link kotaları, retail-sim | Belgeye gerek yok; uygulama ayrıntısı |

## 7. 15 Ocak demosu için sıra

1. Monad testnet'te tam rapor akışı.
2. SC-1, SC-2 ve SC-8 ölçümleri.
3. En az 20 zararlı içerik denemesi (NFR-X6).
4. SC-9 model karşılaştırması.
5. SC-10 kullanıcı denemesi.
6. SC-12 kurulum denemesi.

## 8. Görevler

Yeni açılanlar: [FR-U4](https://app.clickup.com/90182820499/t/z8tj1jbnjy) · [denetim olayları](https://app.clickup.com/90182820499/t/z8tj1jbnjz) · [FR-H4](https://app.clickup.com/90182820499/t/z8tj1jbnk0) · [NFR-X8](https://app.clickup.com/90182820499/t/z8tj1jbnk1) · [NFR-K1](https://app.clickup.com/90182820499/t/z8tj1jbnk2) · [NFR-L1](https://app.clickup.com/90182820499/t/z8tj1jbnk3) · [NFR-L3](https://app.clickup.com/90182820499/t/z8tj1jbnk4) · [yedek RPC](https://app.clickup.com/90182820499/t/z8tj1jbnk6) · [SDD ve şekiller](https://app.clickup.com/90182820499/t/z8tj1jbnk5)

Ölçümler zaten [EPIC 10](https://app.clickup.com/90182820499/t/z8tj1huhqr) altında kayıtlı (F-TST-01…08, F-EVL-01…04, F-DOC-01).

## 9. Bu turda koşulan testler

Windows'ta, yerel olarak:

- `services/shared/pkg`: embassyfed, embassydb, chaintq, netguard, embassyblob, embassyports, openapi, egress, keyring, canon, embassycrypto geçti.
- `services/mcpbase-service`: embassy, gateway, toolgate, pathfinder geçti.
- `services/embassy-service/embassyjobs`: geçti. Alt paketi `jobwf`, makine yük altındayken bir tam koşuda düştü, sonraki beş koşuda geçti; düşen testin adı bilinmiyor.
- `contracts`: beş Embassy test dosyası, 191 test geçti.

Koşulmadı: `-race`, Postgres ile entegrasyon testleri, Flutter testleri, testnet, gerçek telefon. Matristeki arayüz satırları önceki sprintlerin test kayıtlarına dayanıyor.


---

## 10. Savunma Hazırlığı Güncellemesi (27 Aralık 2026 — rev `fc491a27` + P0/P1)

Yukarıdaki 24 Aralık tablosunda **kısmi** görünen aşağıdaki maddeler kod ve testlerle kapatılmış, üç belge (`Thesis_Agent_Tale_Embassy`, `RAD_Agent_Tale_Embassy_v3`, `SDD_Embassy_v4`) güncellenip yeniden PDF olarak dışa aktarılmıştır.

| Gereksinim | Yeni Durum | Özet ve Kanıt |
|---|---|---|
| **FR-U4** | **Tamam (P0)** | `POST /api/v1/audit/verify` kesinleşmiş zincir olaylarını (`AgreementProposed`, `AgreementAccepted`, `ReportAnchored`, `ReceiptConfirmed`, `ReportDisputed`) karşılaştırır; RPC/projeksiyon yoksa `partial: true` döner. |
| **NFR-X8** | **Tamam (P0)** | Eş düğüm kimlik doğrulamasında 10 dk içinde 5 hata → 15 dk HTTP 429 + `Retry-After` engeli (`embassyfed/server.go`, `TestServer_AuthFailureLockoutNFRX8`). |
| **FR-D6** | **Tamam (P0)** | Alıcı teslimat yolunda (`onReportDeliver`) anlaşmaya bağlı şablon hash, format ve etkin boyut (`min(cond_max_bytes, tpl.MaxBytes)`) kontrolü; FR-D4 korunmuştur. |
| **FR-U1** | **Tamam (P1)** | `POST /api/v1/audit/view` denetim ekranı açılışında tekil `AUDIT_VIEWED` yazar; `GET /api/v1/audit` salt okunur kalır. |
| **FR-W5** | **Tamam (P1)** | Panel içi bildirim ayarları kalıcı ve canlı filtreli; `email`, `slack`, `webhook`, `mobile_push` kapsam dışı olarak API'de reddedilir. |
| **NFR-K1** | **Tamam (P1)** | `linux/amd64`, `linux/arm64`, `windows/amd64` Go derlemeleri doğrulandı ([cross_platform_builds.log](../savunma-kayitlari/cross_platform_builds.log)). |
| **NFR-K2** | **Tamam (P1)** | `embassy-two-node` compose profili temizlendi, `ollama-a` healthcheck ve boş CIDR varsayılanları eklendi. |
| **SDD v4** | **Tamam (P1)** | `embassyports`, mock'lar, `sdd_endpoints_test.go` ve SDD Tablo 3 `FR-N7`/`FR-N8` eşlendi; Tablo 5 dürüst kanıt durumlarıyla yeniden yazıldı. |
| **SC-6 / NFR-P4** | **Tamam (Ölçüldü)** | 1.000 kayıt × 150 deneme: **150/150 (%100)** tespit ve tam ilk indeks (ort. **10.56 ms**). 10.000 kayıt doğrulaması: **165.08 ms**. |
| **SC-7** | **Tamam (Ölçüldü)** | `npx hardhat test`: **204/204** geçti (191 kontrat + 10 RFC 8785 + 3 EIP-712 vektör testi). |
| **SC-1..SC-3, SC-5, SC-8** | **Tarihsel / Kısmi** | Temiz tekrar koşusu ve ağ trafiği kaydı (SC-2 pcap) bekleniyor. |
| **SC-9 (bulut yarısı), SC-10, SC-11 (yük/testnet), SC-12** | **Not measured** | Gerçek deneyler yapılana kadar dürüstçe açık bırakıldı. |

Ayrıntılı kanıtlar: [KANIT_MATRISI.md](../savunma/KANIT_MATRISI.md) · [DENEY_PROTOKOLLERI_VE_KAYITLAR.md](../savunma/DENEY_PROTOKOLLERI_VE_KAYITLAR.md) · [SAVUNMA_REHBERI_TR.md](../savunma/SAVUNMA_REHBERI_TR.md) · [SC7_DURUM_GECIS_ESLEME.md](../savunma/SC7_DURUM_GECIS_ESLEME.md).
