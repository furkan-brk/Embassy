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
| `mcp_import.go` | native-MCP import (v3.66) + dry-run önizleme + resync (v3.67) |
| `authority.go` / `agent_grants.go` | agent ↔ toolset yetki resolver'ı + grant CRUD (v3.67) |

> [!warning] v3.30: `connector_hub.go` / `connector_handler.go` ve `connector://` yönlendirmesi [[Connector]] ile birlikte silindi.

Endpoint prefix: `/api/v1/toolsets/*` + `/mcp/:slug` + `/api/v1/agents/:id/toolsets` (v3.67). Güvenlik katmanları: [[Guvenlik]].

## Agent ↔ ToolSet Yetkisi (v3.67)

Bir agent'ın çağırabileceği toolset kümesi artık cüzdan-geneli kuralla
(`published || owner`) SINIRLI DEĞİL — üstüne `models.AgentToolSetGrant`
ekleniyor. Tek resolver `authority.go`:

- `VisibleToolSets(wallet)` — bugünkü cüzdan-geneli kural (agentID=0 ile
  aynı sonucu verir, `ListToolSets`'in eski davranışı).
- `AgentToolSets(wallet, agentID)` — agentID>0 ise grant'lerle daraltılmış
  liste; grant TEK BAŞINA yetki vermez, toolset hâlâ `published||owner`
  olmalı (sonradan private'a çekilmiş bir toolset'in grant'i geçersizleşir).
- `EffectiveTools`/`CanCallTool` — `ToolSet.EnabledTools ∩ Grant.EnabledTools`
  kesişimi (ikisi de boş = hepsi). Bozuk JSON fail-closed.
- `Executor.Call`'daki agent kontrolü `toolEnabled`'dan hemen sonra, quota'dan
  ÖNCE — reddedilen çağrı hiçbir kotaya girmez.

Agent sahipliği modül sınırını aşıyor (mcpbridge, agent-service'i import
edemez) — `AgentOwnerLookup` bridge-interface: monolith'te in-process,
mikroserviste `agent-service`'in `GET /internal/agents/:id/owner`'ına HTTP.
Lookup yoksa fail-safe: yalnız toolset sahibi grant verebilir.

Tüketiciler: `assistant-service/bridge.go` (chat, opsiyonel `agent_id`),
`mcpbridge/legend_adapter.go` + `workspace.NodeToolRunner` (Legend — gerçek
node-bazlı agentID akışı henüz TODO, imza uyumu bu sprintte tamamlandı).
Sprint detayı: [[Sprint-Tarihi-MOC]] → v3.67.

## Kaynak Dosyalar (repo)

- `services/mcpbridge-service/mcpbridge/` · `cmd/mcpbridgesvc/` · sprint: [[v3.15-v3.20-MCP-Bridge-Cagi]]
