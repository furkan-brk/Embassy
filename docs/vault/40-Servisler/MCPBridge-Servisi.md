---
tip: servis
katman: backend
durum: aktif
etiketler: [servis, backend, mcp]
---
# MCP Bridge Servisi

> [!info] [[MCP-Bridge]] kavramının servis gerçeklemesi: OpenAPI import → araç kaydı, `/mcp/:slug` JSON-RPC 2.0 wire, kota, metrik, auto-discovery. v3.16'da yeni servis olarak eklendi (`cmd/mcpbridgesvc/`); connector hub'ı v3.30'da kaldırıldı.

| Dosya | Görev |
|---|---|
| `service.go` / `handler.go` | [[ToolSet]] CRUD + JSON-RPC yüzeyi |
| `executor.go` | araç çağrısı: [[SSRF-Guard|SSRF guard]] + spend gate |
| `quota.go` | per-toolset günlük/aylık kredi kotası (v3.20) |
| `metrics.go` | çağrı/hata/harcama/kota metrikleri |
| `probe.go` / `infer.go` / `validate.go` | auto-discovery: well-known probe + LLM şema çıkarımı + doğrulama (v3.18) |
| `openapi/parse.go` | OpenAPI parser (leaf parser [[MCP-Base]] introspection'da da kullanılır) |

> [!warning] v3.30: `connector_hub.go` / `connector_handler.go` ve `connector://` yönlendirmesi [[Connector]] ile birlikte silindi.

Endpoint prefix: `/api/v1/toolsets/*` + `/mcp/:slug`. Güvenlik katmanları: [[Guvenlik]].

## Kaynak Dosyalar (repo)

- `services/mcpbridge-service/mcpbridge/` · `cmd/mcpbridgesvc/` · sprint: [[v3.15-v3.20-MCP-Bridge-Cagi]]
