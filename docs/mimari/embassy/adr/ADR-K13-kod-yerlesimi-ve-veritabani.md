# ADR-K13 — Kod yerleşimi ve veritabanı: mevcut servisler genişler, Postgres kalır

```
Durum      : KABUL EDİLDİ — 24 Kasım 2026 (S0 varsayılan kuralı: S0 sonuna, 8 Kasım'a kadar
             karar çıkmadığı için plan §15 önerisi geçerli sayıldı — F-FND-09 §6)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : Gap analizi (docs/mimari/embassy/genel/00-gap-analizi.md), plan §0 ve §3.4, F-FND-01, F-STO-01..03
Etkilenen  : services/embassy-service, services/mcpbase-service, services/shared, apps/web, contracts/, dev/embassy
```

## 1. Bağlam

Plan §3.4 yeni `services/embassy-node`, `apps/embassy_app` ve `contracts/embassy` dizinleri ile SQLite + 20 tablo öneriyor. Repoda ise Embassy kodu üç yerde ve toplam yaklaşık 25.000 satır: platform köprüsü ve federasyon işçisi `services/embassy-service`'te (Postgres/GORM), on-prem düğüm `services/mcpbase-service`'te (veritabanı olmadan, dosya deposuyla). Plan v1.1 notu, gap analizi bitmeden yeni modül açılmamasını istiyor.

## 2. Seçenekler

| | Seçenek |
|---|---|
| A | Plandaki gibi yeni modüller ve SQLite |
| B | Mevcut servisler genişler; Postgres/GORM kalır, sürümlü SQL migration'a geçilir |

## 3. Karar

**B.**
- **Go:** yeni modül açılmaz. Federasyon ve anlaşma `embassy-service`'te, düğüm çalıştırıcısı ve dashboard API'si `mcpbase-service`'te büyür.
- **Ortak kod:** `services/shared/pkg/` altında: `canon`, `cryptox`, `elog` ve dalga 2'de `embassyports` (F-FND-02 arayüzleri; iki servis de kullanabilsin diye shared'da).
- **Veritabanı:** Postgres/GORM kalır. Embassy tablolarında AutoMigrate bırakılıp sürümlü SQL migration'a geçilir (F-STO-01). SQLite yalnız "tek düğümlü demo" seçeneği olarak not edilir, PoC'de yazılmaz.
- **Flutter:** ayrı uygulama yok; `agent_tale_embassy_ui` paketi ve `apps/web/lib/main_embassy.dart` giriş noktası. *(17 Aralık 2026'da değişti, bkz. §7.)*
- **Kontratlar:** `contracts/contracts/` altında kalır.
- **Demo:** `dev/embassy/` (sertifikalar, wms-sim, örnek yapılandırma); topoloji render kataloğunda (`embassy-two-node` profili).

## 4. Sonuçlar

- İkinci bir paralel uygulama riski yok; mevcut testler korunur.
- Plan §4'teki SQLite pragmaları yerine Postgres eşdeğerleri kullanılır (tek transaction'lı migration, `FOR UPDATE`).
- Tezde mimari diyagram "hedef mimari ↔ uygulanan yerleşim" eşlemesiyle verilir.

## 5. Bugünkü durum (24 Kasım 2026)

Dalga 1'de uygulandı: `shared/pkg/{canon,cryptox,elog}`, `main_embassy.dart`, `Taskfile.yml`, `embassy-two-node` render profili. Dalga 2'de: `shared/pkg/embassyports` (25 arayüz: SDD Bölüm 4’ün 22’si + 3 iç arayüz, mock’lar; 1 Ara 2026’da metot düzeyinde SDD’ye eşitlendi), `shared/pkg/embassydb` (migration koşucusu, `0001_init.sql`, repository), `shared/pkg/atomicfs`, `shared/pkg/keyring`; `embassyjobs` açılışta `embassydb.Migrate` koşuyor. Mevcut `models.Embassy*` tabloları henüz AutoMigrate'te.

## 6. Belge güncellemeleri

- Plan §3.4'e "uygulanan yerleşim: ADR-K13" notu, §15'e K-13 satırı.
- F-STO-01/02/03 açıklamaları Postgres'e göre.

## 7. Ek — bağımsız panel ayrı uygulamada (17 Aralık 2026)

- **Değişen:** Bağımsız düğüm paneli `apps/web/lib/main_embassy.dart` yerine `apps/embassy/` uygulamasında (`lib/main.dart`). Finter Tail'in `apps/finter` yapısıyla aynı: ekranlar ve rotalar `agent_tale_embassy_ui` paketinde kalır, uygulama yalnız başlatıcıdır. Agent Tale `/embassy` altında aynı paketi açmaya devam eder.
- **Gerekçe:** Düğüm imajı artık `apps/web`'in kaynağını ve bağımlılıklarını kopyalamıyor; panelin kendi `index.html`'i, başlığı ve manifesti var (Agent Tale SEO etiketleri düğümde sunulmuyor). İçe aktarma yasağı tek bir uygulama girişine bakıyor.
- **Değişmeyen:** "Yeni Go modülü yok" ve Postgres kararı. Paralel ekran kodu yazılmaz; ekranın tek kaynağı paket.
- **Etkilenen:** `dev/embassy/Dockerfile.node`, `Taskfile.yml` (`build`), `.github/scripts/check-embassy-import-ban.py` (`DART_ENTRY`), CI `embassy-ui` job'u ve `embassy-changes` yol süzgeci.
