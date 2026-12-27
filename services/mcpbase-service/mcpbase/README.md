# `mcpbase`: platformdaki düğüm kaydı

Agent Tale tarafında çalışır: kurumların MCP sunucularını ve düğümlerini kaydeder, düğüme görev verir ve raporlarını alır. Embassy düğümünün kendisi değildir; o program `services/mcpbase-service/cmd/mcpbase` klasöründedir.

| Konu | Dosyalar |
| --- | --- |
| Kayıt: ekle, listele, sına | `service.go`, `introspect.go` |
| HTTP uçları | `router.go`, `handler.go` |
| Kayıtlı sunucunun araçlarını çağırma | `proxy.go` |
| Düğüme görev verme ve rapor alma | `embassy.go`, `assignment.go`, `report.go` |
| Projeleri karşılaştırma (Case 1) ve uçlarını birleştirme (Case 2) | `case1_executor.go`, `case2_executor.go` |
| Diğer servislerle bağlantı | `toolset_sync.go`, `agent_owner_lookup.go`, `lore_http_client.go` |
| Model seçimi | `aiconfig_adapter.go`, `claude_adapter.go` |
| Tablolar | `migrate.go` |
