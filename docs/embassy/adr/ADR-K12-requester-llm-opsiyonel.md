# ADR-K12 — Saf requester düğümde LLM opsiyonel; `llm: disabled` sağlıklı durumdur

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §15 K-12, UC-01 2b, F-GW-06
Etkilenen  : mcpbase-service gateway HealthMonitor, cmd/mcpbase/node_api.go
```

## 1. Bağlam

Yalnız istek gönderen bir düğüm (requester) yerel model çalıştırmaz. Sağlık izleme LLM'i zorunlu sayarsa bu düğüm sürekli "down" görünür.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Requester düğüm de LLM çalıştırmak zorunda |
| B | LLM opsiyonel; LLM'siz düğümde sağlık raporu `llm: disabled` der ve bu sağlıklı sayılır |

## 3. Karar

**B.** LLM sağlayıcısı yapılandırılmamış düğümde `/health` `llm: disabled` döner; alarm üretmez, genel durum `ok` kalır.

## 4. Sonuçlar

- İki düğümlü demoda node-a (NovaRetail) LLM'siz çalışır.

## 5. Bugünkü durum (24 Kasım 2026)

Uygulandı: `nodeHealthProbes` LLM yoksa `LLMDisabled` ayarlıyor (#119); test `TestDashboardEdgeHealthReportsDisabledSubsystems`.

## 6. Belge güncellemeleri

- Plan §15 K-12 → ✔.
