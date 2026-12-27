# `chaintq`: zincir kuyruğu ve dinleyici

Zincire yazan her işlem buradaki kuyruktan sırayla geçer; böylece tek cüzdanın işlemleri çakışmaz ve yeniden başlatmada kaybolmaz. Dinleyici de zincirde kesinleşen olayları yerel tablolara taşır.

| Konu | Dosyalar |
| --- | --- |
| Paketin girişi ve diğer servislerin istemcisi | `chaintq.go`, `client.go` |
| Anlaşma ve rapor kaydı kuyruğu (düğüm) | `anchor_port.go`, `agreement_writes.go` |
| Registry yazımları ve anahtar değişimi | `registry_writes.go`, `rotation.go` |
| Bağlantı ve iş yazımları | `links.go`, `embassy.go`, `jobs_port.go` |
| Zinciri izleme ve yerel tablolara yazma | `listener.go`, `projection.go`, `eventbus.go` |
| İş olaylarını bekleyen iş akışına iletme | `dispatch.go`, `jobevents.go` |
| Platformdaki kredi işlemleri (Temporal) | `workflows.go`, `activities.go`, `reconcile.go` |
