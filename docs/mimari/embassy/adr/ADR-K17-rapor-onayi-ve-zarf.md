# ADR-K17 — Rapor onay mesajı ve teslim zarfı

**Durum:** KABUL EDİLDİ — 1 Aralık 2026 (S0 varsayılan kuralı: K04–K14 gibi, ekip itirazı gelmediği için önerilen karar geçerli sayıldı — F-FND-09 §6; dalga 9’da kod bu karara göre yazıldı). Ekip itiraz ederse ADR güncellenir.
**İlgili:** F-DLV-02, F-DLV-03, F-DLV-04, F-DLV-07 · ADR-K02 (EIP-712), ADR-K16 (peer kimliği)

## Bağlam

Plan §7 iki şey öngörüyor:

- **APPROVAL mesajı:** `{reportId, reportHash, agreementId, decision, nonce, issued}`, imza EIP-191 ya da EIP-712.
- **Teslim zarfı:** X25519 → HKDF-SHA256 → AES-256-GCM. Gönderici zarf başlığını Ed25519 ile imzalar.

Kodda karşılaşılanlar:

- `EmbassyAgreements.anchorReport` officer imzasını zincirde doğruluyor. Kullandığı tip `ReportApproval(agreementId, reportId, contentHash, deadline)`.
- Mevcut zarf paketi `embassycrypto` XChaCha20-Poly1305 kullanıyor.
- Registry'de düğümün Ed25519 anahtarı yok (ADR-K16).

## Karar

1. **Onay:** Officer, sözleşmenin kendi tipi olan `ReportApproval`'ı imzalar.
   - Düğüm aynı imzayı önce yerelde doğrular. Signer, finalized officer projeksiyonunda yoksa `NOT_OFFICER`.
   - İmza sonra zincirde bir kez daha doğrulanır.
   - Mesajı düğüm kurar, istemciden alınmaz.
2. **Ret ve reddet-yeniden çalıştır:** Bunlar zincire gitmez. Aynı domain'de zincir dışı `ReportDecision` tipi kullanılır: `(agreementId, reportId, contentHash, decision, reasonHash, deadline)`.
   - `decision`: 2 = reject, 3 = reject_rerun.
   - `reasonHash` = keccak256(gerekçe).
   - Vektörler `contracts/test/vectors/eip712.json` içinde. Ethers, Go ve Dart aynı dosyayı kullanıyor.
3. **Nonce:** Ayrı bir nonce alanı yok. Tek kullanımı üç şey sağlıyor:
   - `deadline` (varsayılan 15 dk);
   - raporun tek karar CAS'ı;
   - zincirde aynı `reportId` için ikinci anchor'ın reddedilmesi (`ReportExists`).
4. **`reportId`:** = keccak256("agenttale-report:" ‖ düğüm rapor uid'i).
5. **Zarf v2:** v1 düzenine 65 baytlık gönderici imzası eklenir.
   - İmza, düğüm cüzdanının secp256k1 imzasıdır, Ed25519 değil (ADR-K16).
   - İmzalanan değer: keccak256("agenttale-embassy-envelope-v2" ‖ başlık ‖ şifreli metin ‖ AAD).
   - AAD: `chainId ‖ agreements ‖ agreementId ‖ reportId ‖ reportHash ‖ keyVersion ‖ "report"`.
   - AEAD XChaCha20-Poly1305 olarak kalır. Mevcut paket ve vektörler bunu kullanıyor; nonce'u 24 bayt olduğu için rastgele nonce çakışma riski yok.
   - v1 zarflar `Open` ile açılmaya devam eder.
6. **Teslim mesaj kimliği:** Her denemede yeni bir mesaj kimliği kullanılır.
   - Peer sunucusu ACK'yı mesaj kimliğine göre önbelleğe alıyor. Aynı kimlik kullanılsaydı "retry" reddi sonraki denemelere de dönerdi.
   - Alıcı tekrarları rapor kimliğiyle ayıklar.

## Sonuçlar

- Officer cüzdanı tek tip EIP-712 imzası atar. Dart tarafındaki `embassy_eip712.dart` bunu MetaMask'a `eth_signTypedData_v4` ile verir.
- Plandaki Ed25519 ve AES-GCM ifadeleri bu ADR ile değişiyor; F-DLV-04 açıklaması buna göre okunmalı.
- Zarfın Ed25519'a geçmesi, registry'ye Ed25519 anahtarı eklenmesine bağlı (ayrı karar).

## Ek — Rapor içeriğinin diskte şifrelenmesi (F-EXE-03)

- Kasaya ayrı bir anahtar amacı eklenmedi. Rapor anahtarı, kasanın HMAC anahtarından türetiliyor: `MAC(jwt-hmac, "embassy/report-seal/v1")`.
  - JWT HS256 anahtarı da aynı şekilde etiketle türetiliyor (ADR-K01 §5'teki "amaçlar anahtar paylaşmaz" kuralı alt anahtar etiketleriyle karşılanıyor).
  - Yeni bir amaç eklenseydi var olan kasaların yeniden oluşturulması gerekirdi.
- Şifreleme AES-256-GCM, AAD `embassy-report-content/v1`.
- Kasa kilitliyken çalıştırma atlanıyor ve şifreli raporlar açılmıyor (bilerek kapalı kalıyor).
