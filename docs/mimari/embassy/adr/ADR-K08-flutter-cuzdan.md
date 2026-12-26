# ADR-K08 — Flutter cüzdan: web EIP-1193

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Güncelleme : 26 Aralık 2026 — mobil onay uygulaması projeden çıkarıldı. Reown / WalletConnect
             paketleri ve lisans istisnası da kalktı; kararın yalnız web kısmı geçerlidir.
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §15 K-08, ADR-K02, F-FND-06
Etkilenen  : agent_tale_core WalletService, F-UI-02
```

## 1. Bağlam

Officer ve Owner imzaları (EIP-191 giriş, EIP-712 onay) tarayıcıda ve mobilde atılacak. Hangi kütüphanenin kullanılacağı ve lisansı açıktı.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Web: tarayıcı cüzdanı (EIP-1193, `window.ethereum`) JS interop; mobil: Reown AppKit |
| B | İki platformda tek bir üçüncü taraf Flutter SDK'sı |

## 3. Karar

**A.** Web'de EIP-1193 (`window.ethereum`) JS interop kullanılır, mobilde Reown AppKit (WalletConnect). Paketler lisans kapısından geçirilir; izinli lisans dışındaki bir paket alınmaz.

## 4. Sonuçlar

- Web'de ek paket gerekmez; bugünkü `WalletService` (personal_sign) bu yolu kullanıyor.
- Flutter paketlerinin lisansını `.github/scripts/check-flutter-licenses.py` denetler; bugün istisna yoktur.

## 5. Belge güncellemeleri

- Plan §15 K-08 → ✔.
