# ADR-K18 — Anahtar kasası: düğümde tek KeyringVault, platform işçisi env ile mühürlü kalır

```
Durum      : KABUL EDİLDİ — 1 Aralık 2026 (S0 varsayılan kuralı: K04–K14 gibi; gap analizindeki
             dördüncü uyumsuzluğun kaydı. Kod v3.210–v3.211'de bu karara göre yazıldı)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : Gap analizi §2 "Anahtar yönetimi", plan §3.4 ve §7, F-STO-05, F-FND-09; ADR-K01, ADR-K13, ADR-K16
Etkilenen  : shared/pkg/keyring, shared/pkg/cryptox, mcpbase-service (gateway/setup.go, cmd/mcpbase),
             embassy-service/embassyjobs, shared/pkg/chaintq
```

## 1. Bağlam

Plan tek bir KeyringVault istiyor: Argon2id ile türetilen KEK, tüm anahtarlar
tek mühürlü dosyada, anahtar kasadan çıkmaz, çağıran yalnız imza ya da
türetilmiş sır alır (SDD Tablo 35, NFR-X4).

6 Kasım'daki kodda anahtarlar üç yere dağılmıştı:

- `embassyjobs`: X25519 anahtarları `embassycrypto.Keyring` + `EMBASSY_KEY_ENCRYPTION_KEY` ile mühürlü.
- Zincir cüzdanı: ayrı chain worker'da (`chaintq`, `.env.chain`).
- Düğüm (`mcpbase-service`): veritabanısız dosya deposu; anahtar kasası yok.

Gap analizi bu uyumsuzluğu F-STO-05'e bağladı, ama ayrı bir karar kaydı
açmadı. Diğer üç uyumsuzluğun ADR'si var (K13, K14).

## 2. Karar

1. **Düğüm (on-prem Embassy, `mcpbase-service`) tek kasa kullanır:**
   `shared/pkg/keyring.Vault`.
   - Dosya: `StateDir/keyring.vault`, Argon2id KEK (`cryptox.SealWithPassphrase`).
   - Dört amaçlı anahtar tutar (ADR-K01: amaçlar anahtar paylaşmaz):
     - `peer-ed25519`: peer istekleri ve audit dışa aktarımı.
     - `envelope-x25519`: zarf açma.
     - `jwt-hmac`: oturum token'ı.
     - `wallet-secp256k1`: düğümün zincir yazımları (ADR-K16).
   - `embassyports.IKeyringVault`'u uygular. Anahtar dışarı verilmez, kilitlenince bellek sıfırlanır (v3.211 `zeroBig`).
2. **Platform federasyon işçisi (`embassyjobs`) düğüm değildir.** Kendi
   X25519 anahtarlarını `EMBASSY_KEY_ENCRYPTION_KEY` ile mühürlü tutmaya devam
   eder. Platform cüzdanı yalnız `chaintq` chain worker'ındadır (v3.101,
   `.env.chain`). Bu iki sır kümesi birleştirilmez: platformun operatörü ile
   düğümün sahibi farklı kişilerdir. Bir kasa ele geçirilirse öbürü açılmaz.
3. Gizli değerler yapılandırma dosyasına yazılmaz (F-FND-03, `embassy.yaml`
   sırları reddeder). Düğümde kasa parolası açılışta girilir; geliştirmede
   `EMBASSY_DEV_KEYS` geçerlidir (ADR-K14).
4. **Anahtar döndürme (`RotateKeys`, SDD Tablo 35) şimdilik yok.**
   - Yeni anahtarları mühürlemek parola ister, kasa parolayı tutmaz.
   - Yeni anahtar sürümü `updateNode` zincir görevi olarak kuyruğa girmeli.
   - Metot imzası `ErrNotImplemented` döner. Döndürme, F-CHN düğüm yazımları
     chain_tasks kuyruğuna bağlanınca açılır.
   - O zamana kadar döndürme yolu: düğümü yeniden başlatmak
     (`ChangePassphrase` yalnız parolayı değiştirir).

## 3. Sonuçlar

- SDD'nin "tek KeyringVault" tarifi düğüm için birebir sağlanır. Platform
  tarafındaki ayrım bilinçli bir karar olarak kayda geçer.
- Düğümde tek bir parola kaybı tüm anahtarları kaybettirir. Yedek ve
  kurtarma F-STO-11'de ele alınır.
- `embassyjobs` için ileride kasaya geçiş istenirse bu ADR yeniden açılır.
