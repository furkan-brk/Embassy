# Ortak Go paketleri

Bütün servislerin kullandığı paketler, konuya göre. Her paketin ne yaptığı kendi içindeki `// Package …` yorumunda yazar.

## Embassy

| Paket | Görevi |
| --- | --- |
| `embassyfed` | Düğümler arası federasyon: eşleşme, anlaşma, rapor zarfı |
| `embassydb` | Düğümün veritabanı, özet zincirli denetim kaydı ve yedek |
| `embassyports` | Alt sistemler arasındaki arayüzler (SDD Bölüm 4) |
| `embassycrypto` | Düğümler arasında giden verinin şifrelenmesi |
| `embassyblob` | Şifreli veriyi ortağa sunma ve ortaktan alma |
| `keyring` | Düğümün anahtar kasası |
| `cryptox`, `atomicfs`, `filelock` | Şifreleme yapı taşları, güvenli dosya yazma ve kilit |
| `canon`, `eip712` | Özet alınacak tek biçim ve cüzdan imzaları |
| `egress` | Dışarı çıkan veride kişisel ve yasak alan denetimi |
| `elog` | Yapılandırılmış günlük |
| `nodelicense`, `nodeupgrade` | Düğüm lisansı ve sürüm yükseltme |

## Zincir

| Paket | Görevi |
| --- | --- |
| `chain` | Kontratların Go istemcileri |
| `chaintq` | Zincire yazma kuyruğu ve zincir olaylarını izleme |
| `walletauth` | Cüzdan imzasıyla giriş |

## Yapay zekâ ve araçlar

| Paket | Görevi |
| --- | --- |
| `llm`, `claude`, `embed` | Model sağlayıcıları ve metin vektörleri |
| `aiconfig`, `modelusage` | Hangi modelin kullanılacağı ve kullanım kaydı |
| `mcp`, `openapi`, `discovery` | MCP istemcisi ve sunucusu, OpenAPI isteği, keşif tipleri |

## Altyapı

| Paket | Görevi |
| --- | --- |
| `models`, `database`, `migrate`, `platformdb` | Tablolar, bağlantı ve şema göçleri |
| `config`, `httpserver`, `httpx`, `httputil`, `apperr`, `middleware` | Ayarlar, HTTP sunucusu, hata yanıtları ve ara katmanlar |
| `cache`, `cachex`, `redisx` | Önbellek |
| `outbox`, `temporalclient`, `safego` | Güvenilir iş başlatma ve arka plan işleri |
| `netguard`, `crypto`, `rbac` | Dış adres denetimi, saklanan sırlar ve roller |
| `notify`, `objstore` | Bildirimler ve nesne deposu |
