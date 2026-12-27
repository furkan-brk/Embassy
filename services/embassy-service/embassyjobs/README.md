# `embassyjobs`: kurumlar arası araç işleri

Bir kurumun ajanı ortak kurumun aracını çağırdığında iş buradan geçer: önce iki düğüm arasında bağlantı (link) kurulur, sonra her çağrı şifreli bir iş olarak gider. Zincire yalnız özetler yazılır.

**Çağıran:** platformda `services/embassy-service/cmd/embassyjobs`, Embassy düğümünde `services/mcpbase-service/cmd/mcpbase/node_jobs.go`.

| Konu | Dosyalar |
| --- | --- |
| Bağlantı: öner, kabul et, karşı öner, iptal et | `links.go`, `link_terms.go`, `node_links.go` |
| İş: gönder, listele, onayla, iptal et | `service.go`, `handler.go` |
| İşin adımları: mühürle, getir, çöz, aracı çalıştır | `activities.go`, `content.go` |
| Yürütme: platformda Temporal, düğümde kendi motoru | `jobwf/`, `workflow_types.go`, `node_engine.go` |
| Gelen iş için kurallar ve yetkili imzası | `policy.go`, `policy_db.go`, `officer_decision.go` |
| Düğümün zincirdeki kaydı | `node.go`, `node_handler.go`, `node_owner.go`, `peers.go` |
| Ortağın araçlarını ajanlara sunma | `peer_toolsets.go` |
| Veri ucunu koruma, denetim ve saklama | `blobguard.go`, `audit.go`, `store.go`, `ports.go` |
