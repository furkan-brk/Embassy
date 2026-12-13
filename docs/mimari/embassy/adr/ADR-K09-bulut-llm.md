# ADR-K09 — Bulut LLM ürün özelliği değil, yalnız değerlendirme harness'ında

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §15 K-09, SC-9, F-EXE-01, F-EVL-02
Etkilenen  : shared/pkg/llm FromNodeEnv, eval/, tez değerlendirme bölümü
```

## 1. Bağlam

PoC'nin temel vaadi, verinin şirketten çıkmaması; bulut LLM "gelecek iş" olarak duruyor. Öte yandan SC-9 yerel ve bulut modellerin karşılaştırılmasını istiyor.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Düğümde bulut adaptörü açılabilir bir seçenek olarak ürüne girer |
| B | Ürün düğümünde bulut kapalı; karşılaştırma ayrı bir harness'ta, sentetik veriyle |

## 3. Karar

**B.** Düğümde bulut sağlayıcı varsayılan kapalıdır ve ürün özelliği olarak sunulmaz. SC-9 karşılaştırması `eval/` altındaki ayrı bir istemciyle, yalnız sentetik veriyle (wms-sim) yapılır. Tezde bu ayrım açıkça yazılır.

## 4. Sonuçlar

- Gerçek şirket verisi hiçbir koşulda bulut modele gitmez.
- Operatör `EMBASSY_LLM_CLOUD_ENABLED=true` verirse bu bilinçli bir istisnadır; anlaşma düzeyinde `cloud_llm` izni EPIC 5'te eklenir.

## 5. Bugünkü durum (24 Kasım 2026)

`llm.FromNodeEnv` (#119, #121) bulutu yalnız `EMBASSY_LLM_CLOUD_ENABLED=true` ile açıyor. Ortamda duran `CLAUDE_API_KEY` ve bulut adresine giden OpenAI uyumlu URL'ler de bu kapıdan geçemiyor. `eval/` harness'ı henüz yok (F-EVL-02).

## 6. Belge güncellemeleri

- Plan §15 K-09 → ✔. F-EVL-02 açıklamasına harness notu.
