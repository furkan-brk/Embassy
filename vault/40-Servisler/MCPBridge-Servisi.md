---
tip: servis
katman: backend
durum: aktif
etiketler: [servis, backend, mcp]
---
# MCP Bridge Servisi

> [!info] [[MCP-Bridge]] kavramının servis gerçeklemesi: OpenAPI import → araç kaydı, `/mcp/:slug` JSON-RPC 2.0 wire, kota, metrik, auto-discovery, connector hub. v3.16'da yeni servis olarak eklendi (`cmd/mcpbridgesvc/`).

| Dosya | Görev |
|---|---|
| `service.go` / `handler.go` | [[ToolSet]] CRUD + JSON-RPC yüzeyi |
| `executor.go` | araç çağrısı: SSRF guard + spend gate + `connector://` yönlendirme |
| `quota.go` | per-toolset günlük/aylık kredi kotası (v3.20) |
| `metrics.go` | çağrı/hata/harcama/kota metrikleri |
| `probe.go` / `infer.go` / `validate.go` | auto-discovery: well-known probe + LLM şema çıkarımı + doğrulama (v3.18) |
| `connector_hub.go` / `connector_handler.go` | [[Connector]] outbound WS hub'ı (v3.19) |
| `openapi/parse.go` | OpenAPI parser (leaf parser [[Case-Bridge]] introspection'da da kullanılır) |

Endpoint prefix: `/api/v1/toolsets/*` + `/mcp/:slug`. Güvenlik katmanları: [[Guvenlik]].

## Kaynak Dosyalar (repo)

- `services/core-service/services/mcpbridge/` · `cmd/mcpbridgesvc/` · sprint: [[v3.15-v3.20-MCP-Bridge-Cagi]]
