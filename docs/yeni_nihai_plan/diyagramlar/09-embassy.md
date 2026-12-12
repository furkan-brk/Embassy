# 09 · Embassy ve Network Marketplace

[Ana plan](../README.md) / [Dizin](README.md)

## 9.1 · Dağıtık kurum ağı

```text
    Kurum A / Üretici                           Kurum B / Tedarikçi
 +-------------------------+                +-------------------------+
 | Agent Tale              |                | Agent Tale              |
 | Guild, Party, Lore, ERP |                | Guild, Party, Lore, stok|
 |          |              |                |          |              |
 |       Embassy A         |<-------------->|       Embassy B         |
 +----------+--------------+                +----------+--------------+
            |                                          |
            +-------+                          +-------+
                    |                          |
                    v                          v
                +----------------------------------+
                | Embassy C / Agent Tale           |
                | Filo, depo, yerel ekip ve Lore   |
                | Kurum C / Lojistik               |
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
[ADR-K16](../../embassy/adr/ADR-K16-peer-kimligi-ve-dugum-zincir-yazimi.md)
imzalı eş iletişimini anlatır. [ADR-K19](../../embassy/adr/ADR-K19-peer-api-ve-dugumde-link-is.md)
uygulamadaki genişlemeleri anlatan öneridir. Platformdaki Temporal işlerini ve
bağımsız Embassy sürecinin yerel çalışmasını ayrı izle. Ham rapor zincire
yazılmaz. Kesinleşmiş olaylar gereken işlemlerde güncel durum doğrulanamazsa
yeni uzak çalışma başlatılmaz.

## 9.5 · Örnek — 10.000 parça için tedarik planı

```text
Satın alma      Dungeon Master    Embassy A      Tedarikçi B     Lojistik C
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

**Dayanaklar** — [Embassy planı](../../embassy/EMBASSY_NIHAI_PLAN.md),
[platform API](../../mimari/EMBASSY_API.md), [düğüm API](../../embassy/api.yaml),
[kullanım senaryoları](../../urun/EMBASSY_USE_CASES.md).

---

Önceki [Marketplace ve Library](08-marketplace.md) · Sonraki [Finter karar döngüsü](10-finter.md)
