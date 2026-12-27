# `embassydb`: düğümün veritabanı

Embassy düğümünün tabloları, denetim kaydı ve yedeği. Şema `migrations/` klasöründeki SQL dosyalarıyla kurulur.

| Konu | Dosyalar |
| --- | --- |
| Şema göçleri | `migrate.go`, `migrations/` |
| Denetim kaydı: her satır öncekinin özetini taşır | `audit.go`, `audit_port.go` |
| Kaydın başını zincire yazma ve dışa aktarma | `audit_anchor.go`, `audit_export.go` |
| Anlaşma, rapor, koşu ve yetkili tabloları | `repo.go` |
| Ortaklarla işler ve bağlantılar | `federation.go` |
| Zincir kuyruğu ve son okunan blok | `chain_tasks.go`, `checkpoints.go` |
| Yedek alma ve geri yükleme | `backup.go` |
| Bildirimler ve Dungeon Master sohbetleri | `notifications.go`, `dungeonmaster.go` |

**Kayıt değiştirilirse ne olur?** `Verify` bozuk ilk satırı bulur, `VerifyAgainstChain` ise kaydı zincirdeki özetle karşılaştırır (ikisi de `audit.go`). Testi: `audit_tamper_test.go`.
