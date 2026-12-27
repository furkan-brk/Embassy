# Backend servisleri

Go modülleri (`services/go.work`). `cmd/` klasörleri çalıştırılabilir programları, diğer klasörler iş kodunu tutar.

| Klasör | Ne yapar | Kod |
| --- | --- | --- |
| `mcpbase-service` | Embassy düğümünün programı: panel API'si, araçlar, ajan çalıştırma, teslimat | `mcpbase-service/cmd/mcpbase` |
| `embassy-service` | Araç köprüsü ve kurumlar arası araç işleri | `embassy-service/embassy`, `embassy-service/embassyjobs` |
| `shared` | Ortak paketler: federasyon, zincir, veritabanı, şifreleme | `shared/pkg` |
| `builders`, `licenses` | Ortak derleme imajı ve lisans metinleri | |

## "embassy" adını taşıyan üç paket

| Paket | Görevi |
| --- | --- |
| `mcpbase-service/embassy` | Düğümde çalışan ajan: koşu, onay ve teslim |
| `embassy-service/embassy` | Araç köprüsü: dış API'leri MCP araçlarına çevirir |
| `shared/pkg/embassyfed` | Düğümler arası federasyon: eşleşme, anlaşma ve rapor zarfı |
