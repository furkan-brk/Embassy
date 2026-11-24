# ADR-K07 — Audit zincir başı ayrı `audit_anchors` tablosunda

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §4, plan §15 K-07, F-STO-02, F-STO-08
Etkilenen  : 0001 migration şeması, F-STO-06..09
```

## 1. Bağlam

`audit_entries` tablosu değiştirilemez olmalı: `BEFORE UPDATE/DELETE` tetikleyicisi her değişikliği reddeder. Plan ise zincire yazılan özetin tx'ini (`anchor_tx`) aynı satıra sonradan yazmayı öngörüyor; bu, tetikleyiciyle çelişir.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Tetikleyiciye `anchor_tx` için istisna |
| B | Ayrı `audit_anchors(idx PK, head_hash, tx_hash, anchored_at)` tablosu |
| C | `chain_checkpoint` tablosuyla birleştir |

## 3. Karar

**B.** Zincire yazım kaydı ayrı `audit_anchors` tablosunda tutulur; `audit_entries` hiçbir koşulda güncellenmez. Tezdeki şema "20 tablo + audit_anchors (21.)" notuyla yazılır.

## 4. Sonuçlar

- Değiştirilemezlik kuralı istisnasız kalır, tetikleyici basit olur.
- Bir audit özeti birden çok kez yazılırsa (yeniden deneme) her deneme ayrı satırdır; bir `idx` için son başarılı kayıt geçerlidir.

## 5. Belge güncellemeleri

- Plan §4 tablo listesine `audit_anchors` notu, §15 K-07 → ✔.
- F-STO-02 açıklaması: 20 + 1 tablo.
