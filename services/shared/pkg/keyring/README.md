# `keyring`: anahtar kasası

Düğümün özel anahtarlarını parolayla şifrelenmiş tek dosyada tutar. Kasa açılmadan düğüm imza atamaz ve veri çözemez.

| Konu | Dosyalar |
| --- | --- |
| Kasa oluşturma, açma, imzalama ve çözme | `keyring.go` |
| Anahtar değiştirme; eski anahtarlar aynı dosyada kalır | `rotation.go` |

**Kullanan:** kurulum sihirbazı (`services/mcpbase-service/gateway/setup_http.go`) ve `services/mcpbase-service/cmd/mcpbase`. Karar belgesi: `docs/mimari/embassy/adr/ADR-K18-anahtar-kasasi.md`.
