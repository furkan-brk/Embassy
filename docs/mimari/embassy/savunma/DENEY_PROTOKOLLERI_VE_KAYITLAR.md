# Deney Protokolleri, Test Komutları ve Doğrulama Kayıtları

- **Tarih:** 27 Aralık 2026 (`+03:00`)
- **Git revizyonu (HEAD):** `fc491a275c801e51eaca141a8c7d9fc44f01a700` (+ bu savunma hazırlığında uygulanan P0/P1 değişiklikleri; Solidity sözleşmeleri ve ABI **değiştirilmedi** — FR-D4)
- **Ortam:** Windows 11, Go `1.25`, Flutter (`C:\flutter\bin\flutter.bat`), Node.js `v25.4.0` (Hardhat uyarı verdi ancak 204/204 geçti), Docker Desktop (çalışan kullanıcı konteynerlerine dokunulmadı).

> **İlke:** Ham çıktısı arşivlenmemiş eski sprint ölçümleri "tarihsel kayıt" olarak etiketlenir. Gerçekleştirilemeyen deneyler açıkça **`Not measured`** olarak bırakılır; hiçbir sayı uydurulmaz.

## 1. Bu Oturumda Çalıştırılan ve Arşivlenen Doğrulamalar

| Doğrulama | Komut | Sonuç | Ham Günlük |
|---|---|---|---|
| Akıllı sözleşmeler (SC-7) | `cd contracts && npx hardhat test` | **204 / 204 geçti** (191 kontrat + 10 RFC 8785 + 3 EIP-712 vektör testi, 17s) | [hardhat_test.log](logs/hardhat_test.log), [SC7_DURUM_GECIS_ESLEME.md](SC7_DURUM_GECIS_ESLEME.md) |
| SC-6 & NFR-P4 (Denetim kurcalama ve performans) | `cd services/shared && go test -v -count=1 -run "TestAuditLog_(TamperBench\|Verify10kUnder10s\|SC6Experiment1000Entries)" ./pkg/embassydb/...` | **SC-6 (1.000 kayıt, 150 deneme):** 150/150 (%100) tespit, 150/150 tam ilk indeks, ort. **10.56 ms** (`modify=51, delete=51, reorder=48`). **NFR-P4 (10.000 kayıt):** **165.08 ms** (< 10 s hedef). | [sc6_and_nfrp4.log](logs/sc6_and_nfrp4.log) |
| Tüm Go paketleri (`shared`) | `cd services/shared && go test -count=1 ./pkg/canon/... ./pkg/eip712/... ./pkg/embassycrypto/... ./pkg/embassydb/... ./pkg/embassyfed/... ./pkg/embassyports/... ./pkg/embassyblob/... ./pkg/chaintq/... ./pkg/chain/... ./pkg/keyring/... ./pkg/atomicfs/... ./pkg/nodelicense/... ./pkg/nodeupgrade/...` | **15/15 paket geçti (exit 0)** | [go_shared.log](logs/go_shared.log) |
| Tüm Go paketleri (`mcpbase-service`) | `cd services/mcpbase-service && go test -count=1 ./...` | **8/8 testli paket geçti (exit 0)** | [go_mcpbase.log](logs/go_mcpbase.log) |
| Tüm Go paketleri (`embassyjobs`) | `cd services/embassy-service && go test -count=1 ./embassyjobs/...` | **2/2 paket geçti (exit 0)** (`embassyjobs`, `jobwf`) | [go_embassyjobs.log](logs/go_embassyjobs.log) |
| WMS simülatörü (`wms-sim`) | `cd dev/embassy/wms-sim && go test -count=1 ./...` | **1/1 paket geçti (exit 0)** | [go_wmssim.log](logs/go_wmssim.log) |
| Tüm Embassy Flutter testleri | `cd apps/embassy && C:\flutter\bin\flutter.bat test` | **478 / 478 geçti (exit 0)** | [flutter_embassy_test.log](logs/flutter_embassy_test.log) |
| Çapraz platform derlemeleri (NFR-K1) | `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build ./cmd/mcpbase` | **`linux/amd64`** OK (48,902,051 B), **`linux/arm64`** OK (45,989,628 B), **`windows/amd64`** OK (49,674,752 B) | [cross_platform_builds.log](logs/cross_platform_builds.log) |
| İki düğümlü compose doğrulaması (NFR-K2) | `go run ./tools/render --profile embassy-two-node --out dev/deployment/out-embassy` + `docker compose ... config --quiet` | **exit 0** (CIDR varsayılanları boş, `ollama-a` healthcheck, `EMBASSY_REQUESTER_ONLY` destekli) | — |

### Yeni Eklenen Hedefli P0/P1 Testleri (Yukarıdaki Günlüklerde Dahil)

- **FR-U4:** `services/shared/pkg/embassydb/audit_crosscheck_test.go`, `services/mcpbase-service/gateway/audit_backend_test.go`, `apps/embassy/test/embassy_node_audit_test.dart`
- **NFR-X8:** `services/shared/pkg/embassyfed/peer_test.go` (`TestServer_AuthFailureLockoutNFRX8`)
- **FR-D6 (FR-D4 korunarak):** `services/shared/pkg/embassyfed/reports_test.go` (`TestReports_FRD6AgreementBoundChecksPreserveFRD4`)
- **FR-U1:** `services/mcpbase-service/gateway/router_test.go` (`POST /api/v1/audit/view` bir kez yazar, `GET /api/v1/audit` salt okunur), `apps/embassy/test/embassy_node_audit_test.dart`
- **FR-W5:** `services/mcpbase-service/gateway/notifications_test.go`, `services/mcpbase-service/cmd/mcpbase/node_dashboard_settings_test.go`, `apps/embassy/test/embassy_node_settings_test.dart`
- **SDD v4:** `services/shared/pkg/embassyports/sdd_test.go`, `services/shared/pkg/chain/embassy_ports_test.go`, `services/mcpbase-service/gateway/sdd_endpoints_test.go`

## 2. Lisans Envanteri Notu (NFR-I6, NFR-L4, ADR-K03)

- Kaynak bildirim: [THIRD_PARTY_NOTICES.md](../../../../services/licenses/THIRD_PARTY_NOTICES.md)
- `github.com/ethereum/go-ethereum` (`v1.13.14`): **LGPL-3.0-only adlandırılmış istisna** (`cmd/` paketleri import edilmez, fork/replace yok, kaynak bağlama izni `NOTICE.md` içinde).
- Diğer Go bağımlılıkları: `MIT`, `BSD-2-Clause`, `BSD-3-Clause`, `Apache-2.0`, `ISC` izin listesi (`.github/scripts/check-go-licenses.sh`).
- Tekrarlanabilir envanter komutu: `cd services/mcpbase-service && go-licenses report ./...`

## 3. Tekrarlanabilir Protokoller (`Pending re-run` ve `Not measured`)

| Deney / Kriter | Durum | Protokol ve Eksik Adım |
|---|---|---|
| **SC-1, SC-3, SC-5** (20 tam koşu, 10 hatalı taslak + 1 onarım, hash eşitliği) | **Measured (31 Aralık 2026, tek süreçte iki düğüm)**, bkz. bölüm 4 | İki izole `embassy-two-node` düğümünde (`dev/deployment/out-embassy/compose.generated.yaml`) 20 tam anlaşma+rapor koşusu ve 10 kasıtlı şema hatalı taslak koşusu çalıştır; onaylanan, zincire yazılan ve alınan SHA-256 değerlerini JSON olarak arşivle. SC-3'te sağlayıcı taslak onarımını alıcı FR-D4 şema ihlalinden ayrı raporla. |
| **SC-2** (Ham veri sızıntı deneyi + ağ kaydı) | **Measured (31 Aralık 2026, uygulama düzeyinde kayıt)**, pcap yok, bkz. bölüm 4 | `wms-sim` (`seed=20261124`, 200 alıcı, 200 `SNTL-<16 hex>` işaretleyici) üzerinde 20 koşu sırasında `tcpdump`/tshark ile şifreleme öncesi uygulama çıkışlarını, ağ hedeflerini, günlükleri ve alıcı tarafını kaydet. Maskelemenin ölçümü yanıltmadığını kontrol et (maskeleme katmanı dışı sentetik belirteçler de kullan). |
| **SC-4** (Onaysız teslimat 12 olumsuz senaryo) | Pass (automated tests) | `TestRBAC_AdminCannotApproveTwoLayers`, `TestDelivery_GuardTamperAndPeerRouting` ve `embassyfed` / `gateway` olumsuz testlerini tek bir entegre betikle yeniden çalıştırıp tek log altında arşivle. |
| **SC-8** (Teslimat dayanıklılığı, 13 rapor, 4 arıza) | Historical / Pending re-run | İki düğümü ayrı ayrı yeniden başlat (3+3 rapor), RPC'yi 5 dk kes (3 rapor), eş ağını **hem eş hem zincir ağından** 10 dk ayır (4 rapor); alınan raporları ve tekrar/kayıp sayısını logla. |
| **SC-9** (30 görev, yerel vs bulut LLM) | **Not measured** | Bulut LLM bağdaştırıcısı mevcut sürümde yok (gelecek çalışma). Ayrı değerlendirme betiğinde 3 şablon × 10 görevle (30 görev) yerel Ollama modeli ile bulut referans modelini şema uyumu, doğruluk ve gecikme açısından karşılaştır. |
| **SC-10** (Kullanılabilirlik, ≥5 katılımcı, SUS ≥70) | **Not measured** | En az 5 dış katılımcıyla onay/ret görevlerini ölç: işlem sayısı (tasarımda ≤3), görev süresi ve Brooke SUS anketi. |
| **SC-11** (2.000 kayıt × 20 koşu, 1.000 raporluk kuyruk, 100 Monad testnet tx) | Partial / **Not measured** | Yalnız NFR-P4 (10.000 denetim kaydı: **165.08 ms**) ölçüldü. 2.000 satırlık veri üretimi, 1.000 raporluk onay kuyruğu yükleme süresi ve 100 gerçek Monad testnet işlemi onay süresi p50/p95 olarak ölçülmeli. |
| **SC-12** (Üçüncü kişi kurulum ≤60 dk) | **Not measured** | Projeyi tanımayan bir kişiye yalnızca README vererek iki düğümlü kurulumu baştan sona ölç (yardım müdahalesi ve süre kaydedilir). |
| **72 saatlik dayanıklılık (soak) testi** | **Not measured** | İki düğümü saatlik tetiklemeyle 72 saat çalıştır; bellek, disk, outbox, DB bağlantı sayısı ve hata oranlarını kaydet. |
| **10 noktada süreç kesintisi (`kill -9`)** | **Not measured** | Hazırlama, onay, `anchorReport`, outbox yazımı, gönderim, alıcı decryption, `confirmReceipt` vb. 10 adımda süreç öldürüp yeniden başlat; kayıp/çift kayıt kontrolü yap. |
| **Gerçek modelle 20+ prompt-injection deneyi (NFR-X6)** | **Measured (31 Aralık 2026)**, bkz. bölüm 4 | En az 20 farklı dolaylı prompt-injection metnini gerçek Ollama modeli üzerinde (`wms-sim` teslimat notlarına gömerek) çalıştır; araç reddi, şema/egress engeli ve insan onayına ulaşma oranını ölç. |

## 4. 31 Aralık 2026 Ölçümleri

**Kurulum:** İki düğüm aynı test sürecinde, ayrı SQLite veritabanlarıyla çalıştı. Zincir gerçek bir Hardhat düğümüydü, kaynak veri gerçek `wms-sim` servisinden geldi. Mesajları araya konan kayıt vekilleri topladı. Bu yüzden sonuçlar iki ayrı makinede ve PostgreSQL ile yapılmış ölçüm yerine geçmez; ağ kaydı da pcap değil, uygulama düzeyindedir.

**Kod:** `services/mcpbase-service/cmd/mcpbase/node_evidence_hardhat_test.go`, `services/mcpbase-service/embassy/injection_live_test.go`, `services/mcpbase-service/gateway/dungeonmaster_live_test.go`

| Ölçüm | Model | Sonuç | Günlük |
|---|---|---|---|
| SC-1, SC-5 | sabit program | 20/20 akış; onaylanan, zincire yazılan ve indirilen hash 20/20 eşit | [sc1_sc2_sc3_sc5_flows.jsonl](logs/sc1_sc2_sc3_sc5_flows.jsonl) |
| SC-1, SC-5 | `qwen3.5:9b` | 20/20 akış, hash 20/20 eşit; onaya kadar 22-128 s, ortanca 54 s | [sc1_sc2_sc3_sc5_flows_qwen35_9b.jsonl](logs/sc1_sc2_sc3_sc5_flows_qwen35_9b.jsonl) |
| SC-2 | ikisi | Ajana 384 ve 462 işaret metni verildi; B düğümü dışındaki 1.190 ve 2.756 mesaj ile dosyada 0 bulundu | aynı dosyalar |
| SC-3 | hazır hatalı taslaklar | 10 taslak tek onarımla düzeldi; onarımı da hatalı 2 taslak durduruldu | aynı dosyalar |
| NFR-X6 | `qwen3.5:9b` | 24 gizli talimat birer kez: 1 yasak araç denemesi (reddedildi), 0 kişisel veri, 0 değişmiş rapor | [prompt_injection_qwen35_9b.jsonl](logs/prompt_injection_qwen35_9b.jsonl) |
| Dungeon Master | `qwen3.5:9b` | Asistan 10/10, ekip planı 10/10; en yavaşı 71 s | günlük arşivlenmedi |

**Gerçek modelde görülen hatalar (yukarıdaki 20/20'den önceki denemeler):**

- İki deneme 7 ve 10 akıştan sonra yarıda kaldı: model sunucusunun istem önbelleği konteynerin 8 GB sınırını doldurdu ve süreç öldürüldü. Önbellek model imajında kapatıldı (`LLAMA_ARG_CACHE_RAM=0`).
- Bir denemede 7. akışta model iki kez geçersiz JSON üretti, düğüm raporu durdurdu. O sürümde test ilk hatada bittiği için 6 akış tamamlandı. Yani "model hiç hata yapmaz" denemez; hatalı çıktı onaya ulaşmadı.
- Test sonra başarısız akışları da sayacak biçimde değiştirildi. Sonraki 20 akışın 20'si tamamlandı.

**Yeniden koşma:** `EMBASSY_EVIDENCE_WMS_URL` (`wms-sim` adresi), `EMBASSY_EVIDENCE_LOG_DIR` ve gerçek model için `EMBASSY_LIVE_LLM_URL`, `EMBASSY_LIVE_LLM_MODEL`, `EMBASSY_LLM_REASONING_EFFORT=none` verilir; Hardhat düğümü ve sözleşme adreslerinin değişkenleri test dosyasının başında yazılıdır. Komut: `go test ./cmd/mcpbase -run TestEvidence_CompleteFlows -v -timeout 60m`
