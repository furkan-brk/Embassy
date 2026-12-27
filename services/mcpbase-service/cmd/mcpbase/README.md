# `mcpbase`: Embassy düğümünün programı

Kurumun sunucusunda çalışan tek dosyalık program. İş kuralları başka paketlerdedir; buradaki `node_*.go` dosyaları o paketleri kurar ve birbirine bağlar. Bir özelliğin nasıl bağlandığını merak ediyorsanız buradan başlayın.

| Konu | Dosyalar | Bağladığı paket |
| --- | --- | --- |
| Açılış | `main.go` | |
| Panel API'si ve genel bakış | `node_api.go`, `node_overview.go` | `services/mcpbase-service/gateway` |
| Araçlar | `tools.go`, `tools_port.go` | `services/mcpbase-service/toolgate` |
| Ajan çalıştırma | `node_exec.go` | `services/mcpbase-service/embassy` |
| Onay ve teslim | `node_dlv.go` | `services/mcpbase-service/embassy` |
| Eşleşme ve anlaşmalar | `node_fed.go`, `node_fed_ports.go`, `node_federation_port.go`, `node_ttl.go` | `services/shared/pkg/embassyfed` |
| Kurumlar arası araç işleri | `node_jobs.go`, `node_jobs_ports.go` | `services/embassy-service/embassyjobs` |
| Zincir ayarları ve kayıt | `chainenv.go`, `node_chain.go` | `services/shared/pkg/chain`, `services/shared/pkg/chaintq` |
| Anahtar değiştirme | `node_rotation.go` | `services/shared/pkg/keyring` |
| Denetim kaydı | `node_audit.go` | `services/shared/pkg/embassydb` |
| Panelin düğüm, yetkili ve ayar işlemleri | `node_dashboard_ports.go`, `node_dashboard_officers.go`, `node_dashboard_settings.go` | `services/mcpbase-service/gateway` |
| Sağlık yoklamaları | `node_health.go` | |

Yanındaki komutlar: `services/mcpbase-service/cmd/embassyctl` (bakım), `services/mcpbase-service/cmd/embassyrestore` (yedekten dönme), `services/mcpbase-service/cmd/embassy-devca` (geliştirme sertifikası).
