# ADR-K04 — Süre bitimine yakın onaylanan rapor: grace yok

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : ADR-K02, plan §15 K-04, RAD UC-15
Etkilenen  : EmbassyAgreements.sol anchorReport, F-DLV-03, F-EXE-09, tez sınırlamalar bölümü
```

## 1. Bağlam

RAD UC-15 PRE-1, onay bitişten önce verildiyse raporun teslim edilebileceğini söylüyor. Plandaki `anchorReport` ise anlaşmanın o anda "Active and not expired" olmasını istiyor. Bitişe dakikalar kala onaylanan bir rapor, onay tx'i kesinleşmeden anlaşmanın süresi dolarsa zincire yazılamaz.

## 2. Seçenekler

| | Seçenek | Artı | Eksi |
|---|---|---|---|
| A | Grace yok: bitişten sonra anchor reddedilir, rapor `Void` olur | Kontrat basit, tek kural | Sınırdaki rapor kaybolur |
| B | `anchorReport`'a 24 sa grace | Sınırdaki rapor kurtulur | Kontratta ikinci zaman kuralı, test yüzeyi büyür |

## 3. Karar

**A — grace yok.** `anchorReport` yalnız `Active` ve `block.timestamp < validUntil` iken kabul edilir. Süresi geçmiş anlaşmanın raporu `Void` olur ve alıcıya teslim edilmez.

## 4. Sonuçlar

- Kontratta tek zaman kuralı var; F-CHN-09 testleri bunu sınar.
- Düğüm, bitişe yakın onayda kullanıcıyı uyarır (F-UI-13): "anlaşma X dk sonra bitiyor; onay zincire yetişmeyebilir".
- Tezde sınırlama olarak yazılır. İleride B'ye geçmek yeni bir kontrat sürümü gerektirir.

## 5. Belge güncellemeleri

- Plan §15 K-04 → ✔ (bu ADR).
- F-CHN-09 ve F-DLV-03 görev açıklamalarına "grace yok" notu.
