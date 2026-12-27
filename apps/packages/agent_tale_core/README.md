# `agent_tale_core`: ortak Flutter paketi

Bütün web uygulamalarının kullandığı temel: widget'lar, tema, giriş ve API istemcisi. Ekran içermez.

| Klasör | İçeriği |
| --- | --- |
| `lib/widgets/` | Ortak düğme, alan, pencere, liste ve kart widget'ları |
| `lib/tokens/`, `lib/theme/` | Renk, boşluk, yazı ve hareket değerleri; açık ve koyu tema |
| `lib/auth/` | Cüzdan ve Google ile giriş |
| `lib/network/` | API istemcisi, hata çevirisi ve canlı olaylar |
| `lib/embassy/` | Embassy imzaları (EIP-712), rapor özeti ve hata kataloğu |
| `lib/dungeon_master/` | Dungeon Master sohbetinin ortak parçaları |
| `lib/models/`, `lib/storage/`, `lib/utils/` | Veri tipleri, tarayıcı deposu ve yardımcılar |
| `lib/workspace/` | Çalışma alanı erişimi |
| `lib/l10n/` | Türkçe ve İngilizce metinler |

`lib/embassy/` aynı hesabı Go ve Solidity ile birebir yapar. Üçü de `contracts/test/vectors` klasöründeki örneklerle sınanır.
