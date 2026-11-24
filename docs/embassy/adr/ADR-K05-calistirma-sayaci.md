# ADR-K05 — Çalıştırma sayacı: zincirde confirmed, düğümde yerel hesap

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §15 K-05, RAD UC-14
Etkilenen  : EmbassyAgreements.sol confirmReceipt, F-EXE-04 CheckRunAllowed, F-EXE-09
```

## 1. Bağlam

Anlaşmanın `maxRuns` hakkının nerede sayıldığı belirsiz: kontrat `confirmReceipt`'i sayıyor, düğüm `CheckRunAllowed` ile "limitin altında mı" diye bakıyor, UC-14 ise yeniden çalıştırmanın yalnız onayda hak tükettiğini söylüyor. Tanım ayrışırsa iki taraf farklı sayılar görür.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Tek kaynak zincir: her çalıştırmadan önce kontrattan oku |
| B | Zincirde kesin sayı alıcının onayladığı (confirmed) teslimler; düğüm kendi ön kontrolünü yerel sayaçla yapar |

## 3. Karar

**B.** Zincirdeki tek doğru sayı **confirmed** teslimlerdir. Düğüm çalıştırmadan önce yerelde `runs_approved + runs_pending_delivery < maxRuns` koşulunu arar. Onaylanmamış, reddedilmiş ya da başarısız çalıştırmalar hak tüketmez.

## 4. Sonuçlar

- Çalıştırma öncesi zincire RPC çağrısı gerekmez; F-EXE-04 ağ olmadan çalışabilir.
- Yerel sayaç zincirdeki `confirmReceipt` event'leriyle uzlaştırılır (F-CHN-04); fark çıkarsa zincir kazanır.
- Başarısız çalıştırma hak tüketmediği için yeniden deneme kullanıcıyı cezalandırmaz.

## 5. Belge güncellemeleri

- Plan §15 K-05 → ✔.
- F-EXE-04 açıklamasında koşul bu ADR'ye bağlanır.
