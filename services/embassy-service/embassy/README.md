# `embassy`: araç köprüsü

Dış API'leri ajanların çağırabileceği MCP araçlarına çevirir ve her çağrıyı yetki, kota ve harcama denetiminden geçirir. Embassy düğümünde ajan çalıştıran paket bu değildir; o `services/mcpbase-service/embassy` klasöründedir.

**Çağıran:** `services/embassy-service/cmd/embassysvc`. Asistan, ajan sohbeti ve Legend adımları araçlarını buradan çağırır.

| Konu | Dosyalar |
| --- | --- |
| Araç seti oluşturma ve listeleme | `service.go`, `handler.go`, `router.go` |
| OpenAPI bulma, okuma ve modelle taslak çıkarma | `openapi/`, `probe.go`, `infer.go` |
| Uzak MCP sunucusunu içe aktarma | `mcp_import.go`, `oauth.go` |
| Tek araç çağrısı | `executor.go` |
| Araç setini MCP sunucusu olarak sunma | `mcp_handler.go` |
| Yetki: kim hangi aracı çağırabilir | `authority.go`, `agent_grants.go` |
| Kota, harcama ve kullanım sayıları | `quota.go`, `spendgate.go`, `metrics.go` |
| Deneme çağrısı ve sağlık | `validate.go` |
| Özel araç setleri: düğüm, ortak kurum, Lore | `embassy_toolset.go`, `embassy_sync_handler.go`, `peer_toolset.go`, `lore_toolset.go`, `lore_http_client.go` |
| Legend bağlantısı | `legend_adapter.go`, `foreign_credentials.go` |
| Komut satırıyla başlayan MCP sunucuları (onaylı paketler) | `stdio_bridge.go`, `stdio_catalog.go`, `stdio_catalog_handler.go`, `stdio_import.go`, `stdiorunner/`, `egressproxy/` |
| Yalıtılmış kod çalıştırma | `sandbox/`, `foreignrunner/` |
| Tablolar | `migrate.go` |
