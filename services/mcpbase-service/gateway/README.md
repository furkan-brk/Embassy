# `gateway`: panel API'si

Embassy düğümünün HTTP kapısı. Web panelinin konuştuğu her adres buradadır: giriş, roller, iş uçları, canlı olaylar ve panelin dosyaları. İş kuralı içermez; isteği denetler ve `ports.go` içindeki arayüzlere verir.

**Çağıran:** `services/mcpbase-service/cmd/mcpbase/node_api.go` paketi kurar. Uçların tanımı: `docs/mimari/embassy/genel/api.yaml`.

| Konu | Dosyalar |
| --- | --- |
| Ön kapı ve yönlendirme | `edge.go`, `router.go`, `ratelimit.go` |
| Uçlar, konuya göre | `routes_setup.go`, `routes_node.go`, `routes_tools.go`, `routes_agreements.go`, `routes_execution.go`, `routes_delivery.go`, `routes_federation.go`, `routes_audit.go` |
| İş koduna bağlanan arayüzler | `ports.go`, `embassy_ports.go`, `embassy_exec_ports.go` |
| Cüzdanla giriş ve oturum | `auth.go` |
| CSV veya Excel'den şablon taslağı | `template_file.go` |
| Raporun Excel hali ve ONLYOFFICE sayfası | `office.go`, `office.html` |
| Roller ve izin tablosu, zincirdeki yetkililer | `rbac.go`, `chainroles.go` |
| Lisansın kapsadığı modüller | `module_rights.go` |
| İlk kurulum sihirbazı | `setup.go`, `setup_http.go`, `setup_store.go`, `setup_typed_data.go` |
| Denetim kaydı | `audit.go`, `audit_backend.go` |
| Canlı olaylar, bildirimler ve sağlık | `sse.go`, `notifications.go`, `health.go` |
| Dungeon Master sayfası ve sohbet balonu | `dungeonmaster.go`, `assistant.go`, `assistant_catalog.go`, `assistant_guide.go`, `assistant_intent.go` |
| Hata kodları | `errcatalog.go` |
| Yönetim ucu, sürüm ve panel dosyaları | `admin_mcp.go`, `version.go`, `webui.go`, `doc.go` |
