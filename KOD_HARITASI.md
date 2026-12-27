# Kod haritası

Bir özelliğin kodunu bulmak için bu belgeye bakın. Her başlık bir özelliktir ve sırayla ekranı, API'yi, iş kuralını ve testi gösterir.

**Nasıl kullanılır:** özelliği burada bulun → klasörün `README.md` dosyasını açın → dosyanın ilk satırındaki yorumu okuyun. O satır dosyanın ne yaptığını söyler.

Klasörlerin genel listesi [servislerde](services/README.md) ve [uygulamalarda](apps/README.md).

## Embassy

Kurumların raporlarını yerel ajanla hazırlayıp birbirine doğrulanabilir biçimde gönderdiği düğüm. Bir raporun baştan sona yolu [sunum rehberinde](KOD_SUNUMU.md) anlatılır.

Panel ekranları [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node), API uçları [`services/mcpbase-service/gateway`](services/mcpbase-service/gateway) klasöründedir. Aşağıdaki uçların başında `/api/v1` vardır.

### Genel Bakış

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/topology/node_dashboard_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/topology/node_dashboard_screen.dart)
- **API:** `/node/overview` → [`services/mcpbase-service/gateway/routes_node.go`](services/mcpbase-service/gateway/routes_node.go)
- **İş kuralı:** [`services/mcpbase-service/cmd/mcpbase/node_overview.go`](services/mcpbase-service/cmd/mcpbase/node_overview.go)

### Kurulum ve giriş

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_setup_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_setup_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_login_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_login_screen.dart)
- **API:** `/setup/*`, `/auth/*` → [`services/mcpbase-service/gateway/routes_setup.go`](services/mcpbase-service/gateway/routes_setup.go)
- **İş kuralı:** kurulum adımları [`services/mcpbase-service/gateway/setup.go`](services/mcpbase-service/gateway/setup.go), cüzdanla giriş [`services/mcpbase-service/gateway/auth.go`](services/mcpbase-service/gateway/auth.go)
- **Test:** [`services/mcpbase-service/gateway/setup_test.go`](services/mcpbase-service/gateway/setup_test.go), [`services/mcpbase-service/gateway/auth_test.go`](services/mcpbase-service/gateway/auth_test.go)

### Roller ve yetkililer

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/settings/node_settings_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/settings/node_settings_screen.dart)
- **API:** `/officers` → [`services/mcpbase-service/gateway/routes_node.go`](services/mcpbase-service/gateway/routes_node.go)
- **İş kuralı:** izin tablosu [`services/mcpbase-service/gateway/rbac.go`](services/mcpbase-service/gateway/rbac.go), zincirdeki roller [`services/mcpbase-service/gateway/chainroles.go`](services/mcpbase-service/gateway/chainroles.go), yetkili ekleme [`services/mcpbase-service/cmd/mcpbase/node_dashboard_officers.go`](services/mcpbase-service/cmd/mcpbase/node_dashboard_officers.go)
- **Zincir:** `setOfficer` → [`contracts/contracts/EmbassyRegistry.sol`](contracts/contracts/EmbassyRegistry.sol)
- **Test:** [`services/mcpbase-service/gateway/rbac_test.go`](services/mcpbase-service/gateway/rbac_test.go), [`services/mcpbase-service/gateway/chainroles_test.go`](services/mcpbase-service/gateway/chainroles_test.go)

### Ortaklar (eşleşme)

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreements_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreements_screen.dart), parçaları [`apps/packages/agent_tale_embassy_ui/lib/view/widget/node/partners`](apps/packages/agent_tale_embassy_ui/lib/view/widget/node/partners)
- **API:** `/peers`, `/directory` → [`services/mcpbase-service/gateway/routes_federation.go`](services/mcpbase-service/gateway/routes_federation.go)
- **İş kuralı:** [`services/shared/pkg/embassyfed/pairing.go`](services/shared/pkg/embassyfed/pairing.go); düğümler arası ileti [`services/shared/pkg/embassyfed/client.go`](services/shared/pkg/embassyfed/client.go) ve [`services/shared/pkg/embassyfed/server.go`](services/shared/pkg/embassyfed/server.go)
- **Test:** [`services/shared/pkg/embassyfed/peer_test.go`](services/shared/pkg/embassyfed/peer_test.go), [`apps/embassy/test/embassy_node_partners_test.dart`](apps/embassy/test/embassy_node_partners_test.dart)

### Rapor şablonları

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreements_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreements_screen.dart)
- **API:** `/templates` → [`services/mcpbase-service/gateway/routes_agreements.go`](services/mcpbase-service/gateway/routes_agreements.go)
- **İş kuralı:** [`services/shared/pkg/embassyfed/templates.go`](services/shared/pkg/embassyfed/templates.go)
- **Test:** [`services/shared/pkg/embassyfed/fed_test.go`](services/shared/pkg/embassyfed/fed_test.go)

### Anlaşma

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_propose_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_propose_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreement_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_agreement_detail_screen.dart)
- **API:** `/agreements` → [`services/mcpbase-service/gateway/routes_agreements.go`](services/mcpbase-service/gateway/routes_agreements.go)
- **İş kuralı:** [`services/shared/pkg/embassyfed/agreements.go`](services/shared/pkg/embassyfed/agreements.go); anlaşma şu an koşuya veya teslime izin veriyor mu: [`services/shared/pkg/embassyfed/state.go`](services/shared/pkg/embassyfed/state.go)
- **Zincir:** `proposeAgreement`, `acceptAgreement` → [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol)
- **Test:** [`services/shared/pkg/embassyfed/fed_test.go`](services/shared/pkg/embassyfed/fed_test.go), [`contracts/test/EmbassyAgreements.test.js`](contracts/test/EmbassyAgreements.test.js), [`apps/embassy/test/embassy_node_agreements_test.dart`](apps/embassy/test/embassy_node_agreements_test.dart)

### Araçlar

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/tools/node_tools_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/tools/node_tools_screen.dart)
- **API:** `/mcp/services/*`, `/mcp/tools/*` → [`services/mcpbase-service/gateway/routes_tools.go`](services/mcpbase-service/gateway/routes_tools.go)
- **İş kuralı:** içe aktarma [`services/mcpbase-service/toolgate/importer.go`](services/mcpbase-service/toolgate/importer.go), onay ve katalog [`services/mcpbase-service/toolgate/gate.go`](services/mcpbase-service/toolgate/gate.go), çağrı [`services/mcpbase-service/toolgate/executor.go`](services/mcpbase-service/toolgate/executor.go)
- **Test:** [`services/mcpbase-service/toolgate/toolgate_test.go`](services/mcpbase-service/toolgate/toolgate_test.go), [`apps/embassy/test/embassy_node_tool_test_dialog_test.dart`](apps/embassy/test/embassy_node_tool_test_dialog_test.dart)

### Ajan çalıştırma

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_runs_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_runs_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_run_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_run_detail_screen.dart)
- **API:** `/agreements/{id}/assignments`, `/assignments`, `/runs` → [`services/mcpbase-service/gateway/routes_execution.go`](services/mcpbase-service/gateway/routes_execution.go)
- **İş kuralı:** ajanı anlaşmaya bağlama [`services/mcpbase-service/embassy/bind.go`](services/mcpbase-service/embassy/bind.go), koşu [`services/mcpbase-service/embassy/runner.go`](services/mcpbase-service/embassy/runner.go), zamanlama [`services/mcpbase-service/embassy/schedule.go`](services/mcpbase-service/embassy/schedule.go)
- **Test:** [`services/mcpbase-service/embassy/runner_test.go`](services/mcpbase-service/embassy/runner_test.go), [`services/mcpbase-service/embassy/runner_exec_test.go`](services/mcpbase-service/embassy/runner_exec_test.go), [`apps/embassy/test/embassy_node_runs_test.dart`](apps/embassy/test/embassy_node_runs_test.dart)

### Çıktı denetimi ve kişisel veri

- **İş kuralı:** şablon denetimi ve tek onarım [`services/mcpbase-service/embassy/runner_output.go`](services/mcpbase-service/embassy/runner_output.go); kişisel ve yasak veri taraması [`services/shared/pkg/egress/egress.go`](services/shared/pkg/egress/egress.go)
- **Test:** [`services/shared/pkg/egress/egress_test.go`](services/shared/pkg/egress/egress_test.go), [`services/mcpbase-service/embassy/runner_schema_test.go`](services/mcpbase-service/embassy/runner_schema_test.go)

### Rapor onayı

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approvals_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approvals_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approval_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approval_detail_screen.dart)
- **API:** `/approvals` → [`services/mcpbase-service/gateway/routes_delivery.go`](services/mcpbase-service/gateway/routes_delivery.go)
- **İş kuralı:** [`services/mcpbase-service/embassy/approval.go`](services/mcpbase-service/embassy/approval.go); imza denetimi [`services/shared/pkg/embassyfed/reports.go`](services/shared/pkg/embassyfed/reports.go)
- **Zincir:** `anchorReport` → [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol)
- **Test:** [`services/mcpbase-service/embassy/approval_test.go`](services/mcpbase-service/embassy/approval_test.go), [`apps/embassy/test/embassy_node_approvals_test.dart`](apps/embassy/test/embassy_node_approvals_test.dart)

### Teslimat: giden ve gelen

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_delivery_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_delivery_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_inbound_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_inbound_detail_screen.dart)
- **API:** `/outbox`, `/inbound` → [`services/mcpbase-service/gateway/routes_delivery.go`](services/mcpbase-service/gateway/routes_delivery.go)
- **İş kuralı:** gönderme [`services/mcpbase-service/embassy/deliver.go`](services/mcpbase-service/embassy/deliver.go); zarf, alıcı denetimi ve alındı [`services/shared/pkg/embassyfed/reports.go`](services/shared/pkg/embassyfed/reports.go); indirme [`services/shared/pkg/embassyfed/inbound_download.go`](services/shared/pkg/embassyfed/inbound_download.go); itiraz [`services/shared/pkg/embassyfed/manual_dispute.go`](services/shared/pkg/embassyfed/manual_dispute.go)
- **Zincir:** `confirmReceipt`, `disputeReport` → [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol)
- **Test:** [`services/mcpbase-service/embassy/deliver_test.go`](services/mcpbase-service/embassy/deliver_test.go), [`services/shared/pkg/embassyfed/reports_test.go`](services/shared/pkg/embassyfed/reports_test.go), [`apps/embassy/test/embassy_node_delivery_test.dart`](apps/embassy/test/embassy_node_delivery_test.dart)

### Denetim kaydı

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/audit/node_audit_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/audit/node_audit_screen.dart)
- **API:** `/audit`, `/audit/verify`, `/audit/export` → [`services/mcpbase-service/gateway/routes_audit.go`](services/mcpbase-service/gateway/routes_audit.go)
- **İş kuralı:** özet zinciri [`services/shared/pkg/embassydb/audit.go`](services/shared/pkg/embassydb/audit.go), zincire yazma [`services/shared/pkg/embassydb/audit_anchor.go`](services/shared/pkg/embassydb/audit_anchor.go)
- **Zincir:** `anchorAuditHead` → [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol)
- **Test:** [`services/shared/pkg/embassydb/audit_test.go`](services/shared/pkg/embassydb/audit_test.go), [`services/shared/pkg/embassydb/audit_tamper_test.go`](services/shared/pkg/embassydb/audit_tamper_test.go), [`apps/embassy/test/embassy_node_audit_test.dart`](apps/embassy/test/embassy_node_audit_test.dart)

### Anahtar kasası ve şifreleme

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_setup_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/sign_in/node_setup_screen.dart)
- **API:** `/setup/unlock`, `/node/rotate-key` → [`services/mcpbase-service/gateway/routes_setup.go`](services/mcpbase-service/gateway/routes_setup.go), [`services/mcpbase-service/gateway/routes_node.go`](services/mcpbase-service/gateway/routes_node.go)
- **İş kuralı:** kasa [`services/shared/pkg/keyring/keyring.go`](services/shared/pkg/keyring/keyring.go), zarf [`services/shared/pkg/embassycrypto/envelope_v2.go`](services/shared/pkg/embassycrypto/envelope_v2.go), anahtar değişimi [`services/mcpbase-service/cmd/mcpbase/node_rotation.go`](services/mcpbase-service/cmd/mcpbase/node_rotation.go)
- **Test:** [`services/shared/pkg/keyring/keyring_test.go`](services/shared/pkg/keyring/keyring_test.go), [`services/shared/pkg/embassycrypto/envelope_v2_test.go`](services/shared/pkg/embassycrypto/envelope_v2_test.go)

### Zincir bağlantısı

- **İş kuralı:** yazma kuyruğu [`services/shared/pkg/chaintq/anchor_port.go`](services/shared/pkg/chaintq/anchor_port.go), olayları izleme [`services/shared/pkg/chaintq/listener.go`](services/shared/pkg/chaintq/listener.go), yerel tablolara yazma [`services/shared/pkg/chaintq/projection.go`](services/shared/pkg/chaintq/projection.go), kontrat istemcisi [`services/shared/pkg/chain/embassy_agreements.go`](services/shared/pkg/chain/embassy_agreements.go)
- **Zincir:** [`contracts/contracts`](contracts/contracts)
- **Test:** [`services/shared/pkg/chaintq/listener_test.go`](services/shared/pkg/chaintq/listener_test.go), [`services/mcpbase-service/cmd/mcpbase/node_fed_hardhat_test.go`](services/mcpbase-service/cmd/mcpbase/node_fed_hardhat_test.go), [`dev/tests/embassy_chain_e2e`](dev/tests/embassy_chain_e2e)

### Kurumlar arası araç işleri

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_remote_job_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/jobs/node_remote_job_screen.dart), [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/policies/node_policies_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/policies/node_policies_screen.dart)
- **API:** `/links`, `/jobs`, `/policies` → [`services/mcpbase-service/gateway/routes_federation.go`](services/mcpbase-service/gateway/routes_federation.go)
- **İş kuralı:** [`services/embassy-service/embassyjobs/links.go`](services/embassy-service/embassyjobs/links.go), [`services/embassy-service/embassyjobs/service.go`](services/embassy-service/embassyjobs/service.go), [`services/embassy-service/embassyjobs/policy.go`](services/embassy-service/embassyjobs/policy.go)
- **Zincir:** [`contracts/contracts/EmbassyJobs.sol`](contracts/contracts/EmbassyJobs.sol)
- **Test:** [`services/embassy-service/embassyjobs/jobwf/node_engine_test.go`](services/embassy-service/embassyjobs/jobwf/node_engine_test.go), [`apps/embassy/test/embassy_node_links_jobs_test.dart`](apps/embassy/test/embassy_node_links_jobs_test.dart)

### Dungeon Master ve bildirimler

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/dungeon_master/node_dungeon_master_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/dungeon_master/node_dungeon_master_screen.dart), parçaları [`apps/packages/agent_tale_embassy_ui/lib/view/widget/node/dungeon_master`](apps/packages/agent_tale_embassy_ui/lib/view/widget/node/dungeon_master)
- **API:** `/dungeon-master/*`, `/assistant/chat`, `/notifications` → [`services/mcpbase-service/gateway/routes_audit.go`](services/mcpbase-service/gateway/routes_audit.go)
- **İş kuralı:** [`services/mcpbase-service/gateway/dungeonmaster.go`](services/mcpbase-service/gateway/dungeonmaster.go), [`services/mcpbase-service/gateway/assistant.go`](services/mcpbase-service/gateway/assistant.go), [`services/mcpbase-service/gateway/notifications.go`](services/mcpbase-service/gateway/notifications.go)
- **Test:** [`services/mcpbase-service/gateway/dungeonmaster_test.go`](services/mcpbase-service/gateway/dungeonmaster_test.go), [`services/mcpbase-service/gateway/assistant_test.go`](services/mcpbase-service/gateway/assistant_test.go)

### Ayarlar

- **Ekran:** [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/settings/node_settings_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/settings/node_settings_screen.dart)
- **API:** `/settings` → [`services/mcpbase-service/gateway/routes_node.go`](services/mcpbase-service/gateway/routes_node.go)
- **İş kuralı:** [`services/mcpbase-service/cmd/mcpbase/node_dashboard_settings.go`](services/mcpbase-service/cmd/mcpbase/node_dashboard_settings.go)
- **Test:** [`services/mcpbase-service/cmd/mcpbase/node_dashboard_settings_test.go`](services/mcpbase-service/cmd/mcpbase/node_dashboard_settings_test.go), [`apps/embassy/test/embassy_node_settings_test.dart`](apps/embassy/test/embassy_node_settings_test.dart)

### Demo ortamı

- **İki düğümü başlatma:** [`dev/embassy/README.md`](dev/embassy/README.md)
- **Örnek kurum sistemleri:** [`dev/embassy/wms-sim`](dev/embassy/wms-sim) (depo), [`dev/embassy/retail-sim`](dev/embassy/retail-sim) (mağaza)
- **Örnek şablonlar:** [`dev/embassy/demo-templates`](dev/embassy/demo-templates)
- **Denetim kaydını bilerek bozma:** [`dev/embassy/demo-audit-tamper.sh`](dev/embassy/demo-audit-tamper.sh)


## Aynı adı taşıyan "embassy" klasörleri

| Klasör | Ne |
| --- | --- |
| [`services/mcpbase-service/embassy`](services/mcpbase-service/embassy) | Düğümde çalışan ajan: koşu, onay, teslim |
| [`services/embassy-service/embassy`](services/embassy-service/embassy) | Araç köprüsü: dış API'leri MCP araçlarına çevirir |
| [`services/shared/pkg/embassyfed`](services/shared/pkg/embassyfed) | Düğümler arası federasyon: eşleşme, anlaşma, zarf |
| [`apps/embassy`](apps/embassy) | Panelin başlangıç uygulaması |
| [`dev/embassy`](dev/embassy) | Demo ortamı |

Go paketlerinin adı değiştirilmedi; değişiklik bütün servislerin içe aktarma yollarını etkilerdi.
