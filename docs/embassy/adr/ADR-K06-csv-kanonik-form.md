# ADR-K06 — CSV kanonik formu: satır nesneleri → JCS → SHA-256

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §7, plan §15 K-06, F-FND-05
Etkilenen  : shared/pkg/canon, shared/pkg/llm/csv.go, F-EXE-05, F-EXE-08, F-FED-04
```

## 1. Bağlam

Plan bütün hash'lerin "JCS over canonical form" olduğunu söylüyor ama CSV için kanonik form tanımlı değil. Aynı veriyi taşıyan iki CSV (farklı satır sonu, tırnaklama, ayırıcı) farklı bayt dizileri üretir; dosyanın doğrudan hash'i iki taraf arasında tutmaz.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | CSV dosyasının ham baytlarını hash'le |
| B | CSV'yi şablondaki kolon tiplerine göre satır nesnelerine çevir, nesne dizisini JCS ile kanonikleştir, SHA-256 al |

## 3. Karar

**B.** CSV önce şablonun kolon tanımına göre `[{kolon: tipliDeğer}, …]` satır dizisine çevrilir: int/number → JSON sayısı, bool → true/false, date → `YYYY-MM-DD` dizesi, boş hücre → `null`. Bu dizi RFC 8785 JCS ile kanonikleştirilir ve SHA-256'sı alınır. Teslim edilen dosya CSV olarak kalır; hash'lenen, onun JSON görünümüdür.

## 4. Sonuçlar

- Satır sonu, tırnaklama ve ayırıcı farkları hash'i değiştirmez; veri değişirse değişir.
- Kolon sırası doğrulayıcıda denetlenir (F-EXE-05 `ValidateCSV`, başlık sırası birebir), kanonik formda kaybolması sorun olmaz.
- Go, JS ve Dart aynı vektörlerle test edilir (`services/shared/pkg/canon/testdata/vectors.json`).

## 5. Bugünkü durum (24 Kasım 2026)

JCS ve hash tanımları `shared/pkg/canon`'da, üç dilde vektör testli (F-FND-05). CSV doğrulayıcı `shared/pkg/llm/csv.go`'da. CSV → satır nesnesi dönüştürücüsü F-EXE-08 (içerik hash'i) ile yazılacak.

## 6. Belge güncellemeleri

- Plan §7 ve §15 K-06 → ✔.
