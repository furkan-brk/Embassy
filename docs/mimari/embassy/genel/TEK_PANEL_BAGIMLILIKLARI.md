# Embassy tek panel geçişinde backend bağımlılıkları

Agent Tale `/embassy` ve bağımsız Embassy uygulaması aynı düğüm ekranlarını kullanır. Flutter’daki eski platform panelinin kaldırılması iki ayrı API’nin tüketicileri açısından aşağıdaki sonuçları doğurur.

| Tüketici | Bağımlılık | Karar |
|---|---|---|
| [Düğüm iş motoru](../../../../services/mcpbase-service/cmd/mcpbase/node_jobs.go) | [embassyjobs](../../../../services/embassy-service/embassyjobs/) içindeki NodeEngine, Activities, LinksService, JobsService ve politika denetimleri | Go paketi ve ortak modeller korunur. Düğüm kendi işlem kuyruğunu ve yerel veritabanını kullanır. |
| [Rust TUI](../../../../apps/tui/src/api/embassy.rs) | Platform JWT’si ile `/api/v1/embassy/node`, `links` ve `jobs` çağrıları | [Gateway yönlendirmeleri](../../../../services/core-service/core/embassy_routes.go) ve platform HTTP uçları korunur. |
| [Uzak araç çağrıları](../../../../services/embassy-service/embassy/peer_toolset.go) | `EMBASSY_JOBS_SERVICE_URL` üzerinden platformda iş oluşturma ve sonuç sorgulama | Platform servisi, [Temporal iş akışları](../../../../services/embassy-service/embassyjobs/jobwf/) ve bunların tabloları korunur. |
| [Flutter düğüm istemcisi](../../../../apps/packages/agent_tale_embassy_ui/lib/service/node/node_api.dart) | Düğümün kendi oturumu, `/api/v1/jobs`, `links`, `policies`, `node` ve SSE | İstemci yalnızca seçilen düğümde işlem yapar. Rol denetimi düğümde uygulanır. |

Platform kayıtları otomatik olarak düğüm veritabanına kopyalanmaz. İş kimlikleri, cüzdan oturumları, şifreli içerik ve yetki bağlamları kurulumlara özgüdür. İleri yönlü `0012_node_jobs.sql` migration’ı sayfalama indekslerini ekler. Eski otomatik kuralların Officer onayına dönüşümü yalnızca düğüm iş motorunun başlangıcında yapılır.

[API sözleşmesi](api.yaml) ve [yerel test adımları](../../../../dev/embassy/README.md) düğüm tarafındaki doğrulamayı açıklar.
