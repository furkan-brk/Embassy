# `embassy`: düğümde çalışan ajan

Bir göreve (assignment) bağlı ajanı çalıştırır, çıktısını denetler, yetkiliye onaylatır ve teslim eder. Bütün iş kurumun kendi makinesinde yapılır.

Adı benzeyen iki paketle karıştırmayın: `services/embassy-service/embassy` araç köprüsü, `services/shared/pkg/embassyfed` ise düğümler arası iletişimdir.

**Çağıran:** `services/mcpbase-service/cmd/mcpbase/node_exec.go` (çalıştırma) ve `services/mcpbase-service/cmd/mcpbase/node_dlv.go` (onay, teslim). Panel istekleri `services/mcpbase-service/gateway/embassy_exec_ports.go` üzerinden gelir.

| Konu | Dosyalar |
| --- | --- |
| Ajanı anlaşmaya bağlama, prompt'u dondurma | `bind.go` |
| Zamanlama (cron) | `schedule.go` |
| Koşu döngüsü: model ve araçlar, tur tur | `runner.go` |
| Aynı anda kaç koşu olabileceği | `runner_slots.go` |
| Araç çağrısı ve izin listesi | `runner_tools.go`, `scope.go` |
| Çıktıyı şablona ve veri kurallarına göre denetleme, tek onarım hakkı | `runner_output.go` |
| Yetkili kararı: imzalanacak ileti, imza denetimi, onay ve ret | `approval.go` |
| Teslim, yeniden deneme ve gönderilenler listesi | `deliver.go`, `peer_submit.go`, `outbox_port.go` |
| Diskte saklama ve şifreleme | `store.go`, `seal.go`, `types.go` |
| Ayarlar | `config.go`, `config_file.go` |
| Agent Tale platformuyla eşitleme | `client.go`, `runner_sync.go` |
| Bakım: MCP yönetim araçları ve `embassyctl` komutu | `admin.go`, `ctl.go` |
| JSON Schema'ya uyan model çıktısı veren uç | `structured_http.go` |

## Bir koşunun adımları

`RunAssignment` → `execute` (`runner.go`) → `callTool` (`runner_tools.go`) → `checkOutput` ve gerekirse `repair` (`runner_output.go`) → rapor onay bekler → `Decide` (`approval.go`) → `Deliverer` (`deliver.go`).

**Testler:** `runner_test.go`, `runner_exec_test.go`, `approval_test.go`, `deliver_test.go`, `schedule_test.go`, `scope_test.go`.
