# ADR-K14 — Onay kimliği: admin/token yolu yalnız geliştirmede, hedef Officer EIP-712 imzası

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : ADR-K01, ADR-K02, plan §15, F-GW-03, F-GW-09, F-DLV-02
Etkilenen  : mcpbase-service embassy/admin.go, gateway RBAC, embassy-service embassyjobs
```

## 1. Bağlam

Plan, raporların ve gelen işlerin zincirde kayıtlı Officer'ın EIP-712 imzasıyla onaylanmasını istiyor; Admin/Operator onay veremez. Bugün ise iki yol var: platform tarafında `embassyjobs` gelen işi `ADMIN_WALLETS` operatörüne onaylatıyor, düğümde rapor `MCP_ADMIN_TOKEN` ile admin MCP aracından (`approve_report`) onaylanıyor. İmza yok.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Mevcut yolları hemen kaldır |
| B | Mevcut yollar yalnız geliştirme modunda kalır; Officer imzası geldikçe yerlerini alır |

## 3. Karar

**B — kademeli geçiş.**
1. `approve_report` admin aracı üretimde kapalıdır ve listelenmez (`EMBASSY_ENV`/`APP_ENV=prod`). `ADMIN_WALLETS` geri dönüşü yalnız `EMBASSY_DEV_KEYS=true` iken geçerlidir.
2. Dashboard API'de onay uçları yalnız Officer rolüne açıktır (RBAC). Karar ucu, Officer EIP-712 imzası doğrulanana kadar (F-DLV-02) gerçek depoya bağlanmaz.
3. Platform tarafındaki `embassyjobs` operatör onayı, Officer kavramı platforma taşınınca değişir (ayrı görev: F-GW-03b).
4. F-DLV-02 tamamlanınca admin onay yolu kaldırılır.

## 4. Sonuçlar

- Geliştirme ve demo bugünkü araçlarla sürer; üretim yapılandırmasında Admin onay veremez.
- Geçişin her adımı ayrı PR'da ve testli yapılır.

## 5. Bugünkü durum (24 Kasım 2026)

1. ve 2. adımlar uygulandı (#117, #119, #120: `IsProductionMode`, `EMBASSY_DEV_KEYS`, RBAC matrisi, mock karar ucu). 3. adım ayrı ClickUp görevinde (F-GW-03b). 4. adım F-DLV-02'ye bağlı.

## 6. Belge güncellemeleri

- Plan §15'e K-14 satırı.
- F-GW-03b ve F-DLV-02 açıklamalarına bağlantı.
