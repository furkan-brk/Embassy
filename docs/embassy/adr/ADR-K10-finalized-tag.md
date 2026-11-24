# ADR-K10 — Zincir kesinliği: finalized tag, onay sayısı değil

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §15 K-10, RAD NFR-R4, SDD
Etkilenen  : shared/pkg/chaintq/listener.go, F-CHN-04
```

## 1. Bağlam

RAD NFR-R4 "configured number of confirmations" diyor; SDD ise `finalized` blok etiketini kullanıyor. Monad'da kesinlik bu etiketle sağlanıyor.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | N onay bekle (RAD) |
| B | `eth_getBlockByNumber("finalized")` ile kesinleşmiş blokları oku (SDD) |

## 3. Karar

**B — SDD geçerli.** Event'ler yalnız kesinleşmiş bloklardan okunur. RAD'ın sonraki sürümüne düzeltme notu düşülür.

## 4. Sonuçlar

- Onay sayısı ayarı gerekmez; zincirin kendi kesinlik kuralı kullanılır.
- Monad'ın finalized davranışı değişirse F-CHN-04'teki yedek yol ("son N blok") devreye girer.

## 5. Bugünkü durum (24 Kasım 2026)

`chaintq.Listener` zaten `FinalizedBlock` ile çalışıyor (F-CHN-04).

## 6. Belge güncellemeleri

- Plan §15 K-10 → ✔. RAD düzeltme notu.
