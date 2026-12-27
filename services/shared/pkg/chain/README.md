# `chain`: kontratların Go istemcileri

Akıllı kontratları okur ve imzalı işlem gönderir. Kontratların kendisi `contracts/contracts` klasöründedir.

| Konu | Dosyalar |
| --- | --- |
| EmbassyRegistry | `embassy_registry.go`, `embassy_registry_v2.go`, `embassy_node_reader.go`, `rotation.go` |
| EmbassyAgreements | `embassy_agreements.go`, `embassy_agreements_events.go` |
| EmbassyJobs | `embassy_jobs.go`, `embassy_events.go` |
| Agent Tale kontratları: kredi, ajan kaydı, CaseBridge | `credits.go`, `registry.go`, `casebridge.go` |
| İşlem gönderme (cüzdan başına sıralı nonce) | `send.go` |
| Kesinleşmiş bloktan olay okuma | `logsource.go` |
| Kontrat hatalarını Go hatasına çevirme | `embassy_errors.go` |
| Arayüz karşılıkları | `embassy_ports.go` |
