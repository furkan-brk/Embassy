# `toolgate`: düğümün araç kapısı

Kurumun kendi servislerini (OpenAPI veya MCP) ajanın çağırabileceği araçlara çevirir. Yönetici onaylamadan hiçbir araç açılmaz; her çağrıda adres, süre ve boyut denetlenir.

**Çağıran:** `services/mcpbase-service/cmd/mcpbase/tools.go` kurar. Ajan koşusu `caller.go`, panel `admin_port.go` üzerinden kullanır.

| Konu | Dosyalar |
| --- | --- |
| İçe aktarma: OpenAPI veya MCP'den araç üretme | `importer.go` |
| Katalog: veri sınıfı, ajan erişimi, bekleyen değişiklikler | `catalog.go` |
| Hepsini birleştiren kapı: içe aktar, onayla, eşitle, çağır | `gate.go` |
| Koşu için araç çağrısı; argümanların yalnız özeti kaydedilir | `caller.go` |
| İsteği gönderme: adres denetimi, zaman aşımı, boyut sınırı | `executor.go` |
| Servislerin şifreli kimlik bilgileri | `credentials.go` |
| Panelden deneme çağrısı, kişisel veri maskeli | `preview.go` |
| Panelin yönetim arayüzü | `admin_port.go` |
| Araçları MCP sunucusu olarak sunma | `server.go` |

**Testler:** `toolgate_test.go`, `multiservice_test.go`, `server_test.go`.
