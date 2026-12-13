# 09 · Embassy ve Network Marketplace

[Ana plan](../README.md) / [Dizin](README.md) / [Üç kurumun ilk çizimi](../TUM_MIMARI.md#kurum-agi) / [Atlas Logistics ekranı](../TUM_MIMARI.md#atlas)

## 9.1 · Dağıtık kurum ağı

```text
    Kurum A / Üretici                           Kurum B / Lojistik
 +-------------------------+                +-------------------------+
 | Agent Tale              |                | Agent Tale              |
 | Agents, Guild, Legend   |                | Agents, Guild, Legend   |
 | Party                   |                | Party                   |
 | Lore, ERP ve CRM        |                | Lore, filo ve depo      |
 |          |              |                |          |              |
 |       Embassy A         |<-------------->|       Embassy B         |
 +----------+--------------+                +----------+--------------+
            |                                          |
            +-------+                          +-------+
                    |                          |
                    v                          v
                +----------------------------------+
                | Embassy C / Agent Tale           |
                | Agents, Guild, Legend ve Party   |
                | Lore, stok ve üretim             |
                | Kurum C / Tedarikçi              |
                +----------------------------------+

 Embassy A -----+             +----------------------------------------+
 Embassy B -----+------------>| Monad: Registry, anlaşma ve iş olayları|
 Embassy C -----+             +----------------------------------------+
```

Her kurum kendi verisini ve çalıştırma ortamını yönetir. Guild kurum içi
iş birliği alanıdır. Bir başka kurumun agent’ı doğrudan yerel Party üyesi
yapılmaz. Yetki verilen sonuçlar Embassy aracılığıyla alınır. Hosted kurulum da
aynı federasyon kurallarına tabi bir eş olabilir.

## 9.2 · Kurum kataloğu ve keşif

```text
                       Network Marketplace
                      /         |          \
              Kurum profili  Hizmetler    My Network
                 |              |               |
         Registry kimliği       |        Bağlantı ve anlaşmalar
                                |
      +---------------+---------+----------+----------------+
      v               v                    v                v
  Uzak araç        Rapor             Agent hizmeti    Workflow hizmeti
  İlk kapsam       İlk kapsam        Genişleme        Genişleme

  Embassy A --- yayımlanmış tanım ---+
  Embassy B --- yayımlanmış tanım ---+--> Arama indeksi -> yerel katalog
  Embassy C --- yayımlanmış tanım ---+         |
                                       Dungeon Master keşfi
```

**Öneri.** Kurum kendi kataloğunu yönetir. Ortak indeks yalnızca ilan edilen
bilgileri taşır. Hizmetin adı, sağlayıcısı, sürümü, girdi ve çıktı tanımı,
görünürlük, onay koşulu, kota ve durumu listelenir. İndeks kesintisi önceden
kurulmuş doğrudan bağlantıyı kesmez. Tarafların ve zincirin erişilebilirliği
işlem için ayrıca gerekir.

**Katalog nerede durur?** **Karar** hibrit model.

| | Merkezi | Tam dağıtık | Hibrit |
| --- | --- | --- | --- |
| Hizmet kataloğu | Agent Tale sunucusu | Düğümler | Düğümler + ortak indeks |
| Keşif performansı | Yüksek | Ağ koşullarına bağlı | Yüksek |
| Merkeze bağımlılık | Yüksek | Düşük | Düşük tutulabilir |
| Arama ve filtreleme | Kolay | Karmaşık | Kolay |
| Kurum bağımsızlığı | Sınırlı | Yüksek | Yüksek |
| Uygulama maliyeti | Düşük | Yüksek | Orta |

```text
             Network Marketplace (arama ve indeks) ---> Monad Registry
               ^            ^            ^               (düğüm kimlikleri)
     ilan edilen|  ilan edilen|  ilan edilen|
               |            |            |
          Embassy A <---> Embassy B <---> Embassy C
               ^                              ^
               +---------- doğrudan ----------+
```

**Hizmet kaydı örneği** — Hizmetin arkasında bir agent, iş akışı veya birkaç
araç olabilir. Talep eden kurum yalnızca sözleşmeyi ve izinli sonucu görür.
Değerler temsilidir.

| Alan | Örnek |
| --- | --- |
| Ad / sağlayıcı | Teslim kapasitesi analizi / Atlas Logistics |
| Kategori / tür | Lojistik / Rapor (diğerleri: Araç, Agent, İş akışı) |
| Sürüm | 1.2 |
| Girdi / çıktı | Tarih, lokasyon, ağırlık / Uygunluk, tahmini süre |
| Görünürlük | Ağ |
| Onay | Officer gerekli |
| Kullanım sınırı | Günde 100 |
| Ücret | İlk sürümde ücretsiz |
| Durum | Etkin |

## 9.3 · Görmek, bağlanmak ve çalıştırmak

```text
Görünürlük [öneri]    Kurum içi | Onaylı ortaklar | Ağ üyeleri
                                          |
Hizmeti keşfet -> bağlantı talebi -> koşulları görüş -> anlaşmayı onayla
                                                           |
                         +---------------------------------+
                         v
             Anlaşma etkin, kota ve araç yetkisi uygun mu?
                         |                            |
                       evet                         hayır -> dur
                         v
          Zorunlu Officer kararı varsa bekle -> kesinleşmeyi doğrula
                         |
                         v
        Kurum içinde çalıştır -> içerik denetimi -> gerekiyorsa rapor onayı
                         |
               şifreli teslim -> doğrula -> alındı -> denetim
                                   |
                            ihlal varsa indirmeyi engelle
                            ve izinli itiraz akışını aç
```

İlk sürümde kurumlar arası hizmet bedeli yoktur. Ağ işlem maliyeti, model
maliyeti ve ürün lisansı ayrı izlenir. Operatör veya Workspace yöneticisi
sıfatı Officer imzası yerine geçmez. Proje onayı anlaşma oluşturmaz.
Hizmetin görünür olması çalıştırma yetkisi vermez.

**İlişkinin yaşam döngüsü**

```text
Keşif -> Bağlantı -> Görüşme -> Anlaşma -> Çalıştırma -> Doğrulama -> Teslim -> Denetim
                                             ^                                    |
                                             +------ anlaşma sürdükçe tekrar -----+
```

| Aşama | İşlem |
| --- | --- |
| Keşif | Kurum veya hizmet bulunur |
| Bağlantı | İki Embassy arasında bağlantı talebi oluşur |
| Görüşme | Erişim kapsamı, süre ve limitler belirlenir |
| Anlaşma | Taraflar ve gerekli Officer’lar onaylar |
| Çalıştırma | Yetki verilen hizmet sağlayıcıda çalışır |
| Doğrulama | Sonuç ve paylaşım politikaları denetlenir |
| Teslim | İzin verilen sonuç şifreli teslim edilir |
| Denetim | İşlemin kaydı iki tarafta da tutulur |

**Network Marketplace menüsü [Öneri]** — İşlemler ve etkinlik mevcut Embassy
altyapısını kullanır. Aynı işlev ikinci kez geliştirilmez.

```text
NETWORK
 +-- Keşfet        Kurumlar, hizmetler, kategoriler
 +-- My Network    Bağlı kurumlar, gelen ve giden talepler, anlaşmalar
 +-- Kurumum       Kurum profili, yayımlanan hizmetler, erişim politikaları, sürümler
 +-- İşlemler      Gelen ve giden işler, onaylar, teslimler
 +-- Etkinlik      Çalıştırma geçmişi, denetim kayıtları, kullanım istatistikleri
```

**Ağa kim katılabilir?** Açık karar. Seçenekler: yalnız doğrulanmış kurumlar,
herkese açık ağ veya kimlik doğrulama düzeyine göre yetkileri ayrılan katmanlı
ağ. Konuşmada katmanlı ağ önerildi, karar verilmedi. Bkz. [14.5](14-gecis.md).

## 9.4 · Taşıma ve güven sınırı

```text
Yerel istemci -> kendi Node API'si -> Embassy
                                        |
              +-------------------------+-----------------------+
              |                         |                       |
              v                         v                       v
      İmzalı Peer API          Şifreli içerik            Zincir işlemi
      eşleşme, anlaşma,        alıcıya özel zarf         kimlik, karar,
      bildirim ve alındı       ve kontrollü indirme      kanıt ve durum
              |                         |                       |
              +-------------------------+-----------------------+
                                        v
                   Karşı Embassy -> doğrulama -> izinli yerel kayıt
```

**Durum ayrımı.** Eski E9 şeması zincir ve blob odaklıdır.
[ADR-K16](../../mimari/embassy/adr/ADR-K16-peer-kimligi-ve-dugum-zincir-yazimi.md)
imzalı eş iletişimini anlatır. [ADR-K19](../../mimari/embassy/adr/ADR-K19-peer-api-ve-dugumde-link-is.md)
uygulamadaki genişlemeleri anlatan öneridir. Platformdaki Temporal işlerini ve
bağımsız Embassy sürecinin yerel çalışmasını ayrı izle. Ham rapor zincire
yazılmaz. Kesinleşmiş olaylar gereken işlemlerde güncel durum doğrulanamazsa
yeni uzak çalışma başlatılmaz.

## 9.5 · Örnek — 10.000 parça için tedarik planı

```text
Satın alma      Dungeon Master    Embassy A      Tedarikçi C     Lojistik B
    |                 |               |               |               |
    |-- hedef ------->|               |               |               |
    |                 | yerel katalog ve eski sonuçlar                |
    |<-- plan + ekip -|               |               |               |
    |-- onay -------->|               |               |               |
    |                 |-- talep ----->|-- kapasite -->|               |
    |                 |               |<-- izinli özet|               |
    |                 |               |-- teslim zamanı ------------->|
    |                 |               |<-- izinli seçenekler ---------|
    |                 |<-- sonuçlar --|               |               |
    |<-- karşılaştırma|               |               |               |
```

Sağlayıcı stok ve müşteri listelerini kendi ortamında tutar. Her talep için
anlaşma ve gerekli Officer kararları ayrıca kontrol edilir. Teklif önerisi
satın alma işlemi başlatmaz.

**Dayanaklar** — [Embassy planı](../../mimari/embassy/EMBASSY_NIHAI_PLAN.md),
[platform API](../../mimari/EMBASSY_API.md), [düğüm API](../../mimari/embassy/api.yaml),
[kullanım senaryoları](../../urun/EMBASSY_USE_CASES.md).

---

Önceki [Marketplace ve Library](08-marketplace.md) · Sonraki [Finter karar döngüsü](10-finter.md)
