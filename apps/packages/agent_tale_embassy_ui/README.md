# `agent_tale_embassy_ui`: Embassy ekranları

Embassy düğümünün paneli. Aynı ekranlar iki yerden açılır: bağımsız panel (`apps/embassy`) ve Agent Tale'in Embassy sayfası.

Adresler `lib/view/node_routes.dart`, hangi rolün hangi sayfayı görebildiği `lib/view/node_app.dart` dosyasındadır.

## Ekranlar

`lib/view/screen/node/` altındaki klasörler panelin bölümleridir. Aynı adlı `lib/view/widget/node/` klasöründe o bölümün parçaları durur.

| Klasör | Panelde | Adres |
| --- | --- | --- |
| `sign_in/` | Düğüme bağlanma, cüzdanla giriş, ilk kurulum | `/login`, `/setup` |
| `topology/` | Genel Bakış ve düğüm terminali | `/dashboard`, `/terminal` |
| `agreements/` | Ortaklar, şablonlar ve anlaşmalar | `/agreements` |
| `jobs/` | İşler: koşular ve uzak işler | `/jobs` |
| `delivery/` | Onaylar, giden ve gelen raporlar | `/approvals`, `/delivery` |
| `tools/` | Araçlar ve Lore | `/tools`, `/lore` |
| `policies/` | Gelen işler için kurallar | `/policies` |
| `audit/` | Denetim kaydı | `/audit` |
| `settings/` | Ayarlar, yetkililer ve profil | `/settings`, `/profile` |
| `dungeon_master/` | Dungeon Master sohbeti | `/dungeon-master` |

Yalnız parça tutan klasörler: `lib/view/widget/node/partners/` (ortaklar), `lib/view/widget/node/shell/` (kenar çubuğu) ve `lib/view/widget/node/common/` (ortak parçalar).

## Diğer klasörler

| Klasör | İçeriği |
| --- | --- |
| `lib/service/node/` | Panel API istemcisi, konuya göre `node_api_*.dart`; oturum (`node_session.dart`), canlı olaylar (`node_event_stream.dart`), cüzdan (`node_wallet.dart`) |
| `lib/model/node/` | API yanıtlarının tipleri ve imza öncesi denetimler |
| `lib/controller/`, `lib/tokens/` | Ayar taslağı; panelin renk ve yazı tipleri |
| `lib/view/screen/settings/`, `lib/view/screen/reflexes/` | Agent Tale'in kendi sayfaları: araç setleri, MCP kayıtları, Reflexes |

**İmza güvenliği:** panel, imzalanacak iletinin özetini kendisi yeniden hesaplar ve düğümün verdiği özetle karşılaştırır (`lib/model/node/node_typed_data.dart`).
