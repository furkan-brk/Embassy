# `embassyfed`: düğümler arası federasyon

İki kurumun düğümü birbiriyle bu paket üzerinden konuşur: eşleşir, anlaşma yapar, raporu imzalı ve şifreli zarfla taşır.

**Çağıran:** `services/mcpbase-service/cmd/mcpbase/node_fed.go`.

| Konu | Dosyalar |
| --- | --- |
| Servisin kurulumu ve gelen iletilerin girişi | `service.go`, `store.go` |
| Diğer düğümlerin çağırdığı uç: imza, nonce ve boyut denetimi | `server.go` |
| Ortağa imzalı ileti gönderme ve bekleyen iletiler | `client.go`, `sign.go`, `peer_outbox.go` |
| Eşleşme ve kayıtlı düğümler | `pairing.go`, `directory.go`, `network.go` |
| Rapor şablonları | `templates.go` |
| Anlaşma: taslak, öneri, karar, iptal | `agreements.go`, `agreement_port.go`, `state.go` |
| Zincire yazma ve zincirle eşitleme | `chaintasks.go`, `reconcile.go` |
| Rapor: onay imzası, zincir kaydı, zarf, alıcı denetimi, alındı | `reports.go` |
| Gelen raporu açma, itiraz ve silme | `inbound_download.go`, `manual_dispute.go`, `ttl.go` |
| Gelen raporlarda yerel arama | `local_lore.go` |

## Gelen rapor nasıl denetlenir

`onReportDeliver` (`reports.go`) sırayla şunlara bakar: rapor daha önce geldi mi, gönderen bu anlaşmanın sağlayıcısı mı, zarfın imzası ve şifresi doğru mu, anlaşma teslime izin veriyor mu, içerik şablona uyuyor mu, içeriğin özeti zincirdeki kayıtla aynı mı. Özet tutmazsa rapor itiraza düşer.

**Testler:** `fed_test.go`, `reports_test.go`, `peer_test.go`.
