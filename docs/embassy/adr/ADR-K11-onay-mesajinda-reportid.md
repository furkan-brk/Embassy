# ADR-K11 — Onay imzasında reportId bulunur

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §7, plan §15 K-11, ADR-K02
Etkilenen  : EIP-712 ReportApproval tipi, F-DLV-02, F-CHN-09
```

## 1. Bağlam

SDD'deki onay tuple'ı `(contentHash, agreementId, decision, timestamp)` reportId içermiyor. Aynı içerikli iki rapor (aynı veri, iki çalıştırma) aynı imzayı yeniden kullanabilir.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Tuple olduğu gibi kalır |
| B | reportId imzalanan mesaja eklenir |

## 3. Karar

**B.** EIP-712 `ReportApproval(bytes32 agreementId, bytes32 reportId, bytes32 contentHash, uint256 deadline)` tipi kullanılır (plan §7). Yerel ret mesajında (EIP-191) da `Report: {reportId}` satırı bulunur.

## 4. Sonuçlar

- Bir onay imzası tek bir rapora bağlanır ve tekrar oynatılamaz.
- Go, JS ve Dart EIP-712 vektörleri bu tiple üretilir (F-CHN-01/09).

## 5. Belge güncellemeleri

- Plan §7 bu tipi zaten içeriyor; §15 K-11 → ✔.
