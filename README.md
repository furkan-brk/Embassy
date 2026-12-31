# Embassy

**Kurumların yapay zekâ ajanlarını kendi sunucularında çalıştırıp birbirleriyle denetimli iş yapmasını sağlayan düğüm yazılımı.**

[![CI](https://github.com/furkan-brk/Embassy/actions/workflows/ci.yml/badge.svg)](https://github.com/furkan-brk/Embassy/actions/workflows/ci.yml)
[![Lisans: PolyForm Strict 1.0.0](https://img.shields.io/badge/lisans-PolyForm%20Strict%201.0.0-b3261e)](LICENSE)
![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Flutter 3.32+](https://img.shields.io/badge/Flutter-3.32%2B-02569B?logo=flutter&logoColor=white)
![Solidity 0.8.24](https://img.shields.io/badge/Solidity-0.8.24-363636?logo=solidity&logoColor=white)

Her kurum kendi **Embassy düğümünü** çalıştırır. İki düğüm bir anlaşma imzalar; sağlayıcı düğüm, anlaşmada izin verilen araçlarla raporu üretir, yetkili kişi onaylar ve rapor şifreli olarak teslim edilir. Anlaşmalar ve denetim özetleri Monad testnet zincirine kaydedilir, ham veri zincire yazılmaz.

[Neden Embassy](#neden-embassy) · [Panel](#panel) · [Nasıl çalışır](#nasıl-çalışır) · [Mimari](#mimari) · [Hızlı başlangıç](#hızlı-başlangıç) · [Testler](#testler) · [Belgeler](#belgeler) · [Lisans](#lisans)

## Neden Embassy

- **Veri kurumda kalır.** Ajan, verinin yanında ve yerel modelle çalışır; bulut modeli varsayılan olarak kapalıdır. Karşı tarafa yalnız onaylanan rapor gider.
- **Yetki anlaşmayla sınırlıdır.** Ajan yalnız izin verilen MCP araçlarını çağırabilir. Anlaşmanın süresi ve çalıştırma sayısı bellidir.
- **Çıkışta kişisel veri denetlenir.** Raporlar TCKN, IBAN, kart numarası, telefon ve e-posta için taranır.
- **Son karar insandadır.** Yetkili, raporu cüzdanından EIP-712 imzasıyla onaylar veya reddeder.
- **Kayıtlar doğrulanabilir.** Denetim günlüğü hash zinciriyle tutulur ve belirli aralıklarla zincire sabitlenir; sonradan yapılan değişiklik ortaya çıkar.

## Panel

![Rapor onay ekranı: kontroller, rapor içeriği, onay ve ret düğmeleri](docs/assets/panel-onay.png)

| Anlaşmalar | Denetim |
|---|---|
| ![Anlaşma listesi](docs/assets/panel-anlasmalar.png) | ![Denetim kayıtları ve bütünlük doğrulama](docs/assets/panel-denetim.png) |

*Ekranlar panelin kendisidir; içlerindeki kurumlar, adresler ve kayıtlar örnek veridir.*

## Nasıl çalışır

```mermaid
sequenceDiagram
    actor TY as Talep eden yetkili
    participant A as Düğüm A (talep eden)
    participant Z as Monad testnet
    participant B as Düğüm B (sağlayıcı)
    actor SY as Sağlayıcı yetkili

    TY->>A: Şablon, kapsam ve süreyi imzalar
    A->>Z: Anlaşma teklifi
    SY->>B: Teklifi inceler ve imzalar
    B->>Z: Anlaşma kabulü
    B->>B: Ajan izinli araçlarla raporu üretir
    B->>B: Şema ve çıkış politikası kontrolü
    SY->>B: Raporu imzayla onaylar
    B->>Z: Rapor özeti
    B->>A: Şifreli rapor
    A->>Z: Özeti doğrular, alındı kaydı yazar
```

1. **Anlaşma:** Talep eden kurum bir rapor şablonu, araç kapsamı ve süre önerir; iki tarafın yetkilisi EIP-712 imzasıyla kabul eder.
2. **Çalıştırma:** Sağlayıcı düğümdeki ajan yalnız izin verilen MCP araçlarını çağırır. Rapor şablona ve çıkış politikasına uymazsa ajan bir kez düzeltmeyi dener; yine uymazsa çalıştırma başarısız olur.
3. **Onay:** Yetkili, raporu cüzdanıyla imzalar. Raporun özeti zincire yazılır.
4. **Teslim:** Rapor alıcının anahtarıyla şifrelenip gönderilir; alıcı düğüm imzayı ve zincirdeki özeti doğrular.
5. **Denetim:** Her olay hash zincirli denetim günlüğüne yazılır ve günlük zincire sabitlenir.

## Mimari

```mermaid
flowchart LR
    subgraph KA["Kurum A · talep eden"]
        PA["Web paneli<br/>Flutter"] --> NA["Embassy düğümü<br/>Go"]
        NA --> DA[("PostgreSQL")]
    end
    subgraph KB["Kurum B · sağlayıcı"]
        PB["Web paneli<br/>Flutter"] --> NB["Embassy düğümü<br/>Go"]
        NB --> DB[("PostgreSQL")]
        NB --> LLM["Yerel model<br/>Ollama"]
        NB --> MCP["MCP araçları"]
        MCP --> SYS["Kurum sistemleri<br/>ör. WMS"]
    end
    NA <-->|"şifreli rapor"| NB
    NA -->|"imza ve özetler"| Z["Monad testnet<br/>Registry · Agreements · Jobs"]
    NB -->|"imza ve özetler"| Z
```

Raporlar X25519 anahtar değişimi ve XChaCha20-Poly1305 ile şifrelenir. Kurulu kontratların adresleri: [monad_testnet.json](contracts/deployments/monad_testnet.json).

### Klasörler

Ana klasörlerin her birinde ayrıca README var.

| Klasör | İçerik |
|---|---|
| `services/mcpbase-service` | Düğümün kendisi (`cmd/mcpbase`), panel API'si, ajan çalıştırıcı ve `embassyctl` |
| `services/embassy-service` | MCP araç köprüsü ve düğümler arası iş kuralları (`embassyjobs`) |
| `services/shared` | Ortak paketler: zincir istemcisi, şifreleme, anahtar kasası, veritabanı, federasyon |
| `contracts` | `EmbassyRegistry`, `EmbassyJobs`, `EmbassyAgreements` (Solidity, Hardhat) |
| `apps/embassy` | Web paneli (Flutter); ekranlar `apps/packages/agent_tale_embassy_ui` içinde |
| `dev/embassy` | Demo ortamı, örnek veri servisleri (`wms-sim`, `retail-sim`), sertifika üretimi |
| `dev/deployment`, `tools/render` | Compose dosyasını üreten katalog ve araç |
| `dev/tests/embassy_chain_e2e` | Kontrat, Go ve Dart uçtan uca testleri |
| `docs` | Plan, kararlar (ADR), RAD ve SDD, diyagramlar, API ve veritabanı belgeleri |

## Hızlı başlangıç

Codex, Claude Code ve Claude Desktop ile kullanım için [yerel dış MCP kurulum rehberini](dev/embassy/external-mcp/README.md) izleyin. Bu profil ayrı bir test düğümü çalıştırır. Seçtiğiniz araçların sonuçları ve izin verdiğiniz raporlar dış istemcinin model sağlayıcısına iletilebilir.

Gerekenler: Docker, Go 1.25, Node.js 20, Flutter 3.32 veya üstü, isteğe bağlı [Task](https://taskfile.dev).

**1. Derleyici imajını ve geliştirme sertifikalarını hazırlayın**

```bash
docker build -t agenttale/go-builder:latest -f services/builders/go-builder.Dockerfile services
bash dev/embassy/certs/gen.sh
```

Windows PowerShell'de ikinci satır yerine `powershell -ExecutionPolicy Bypass -File dev/embassy/certs/gen.ps1` çalıştırın.

**2. İki düğümlü demoyu başlatın**

```bash
go run ./tools/render --profile embassy-two-node --out dev/deployment/out-embassy
docker compose -f dev/deployment/out-embassy/compose.generated.yaml --env-file dev/embassy/example.env up -d --build
```

Panel API'si sağlayıcı düğümde `https://localhost:8443`, talep eden düğümde `https://localhost:8444` adresinde açılır.

`docker ps` çıktısında `embassy_node_a` ve `embassy_node_b` için `healthy` yazmalıdır. Yerel modeller (yaklaşık 2 × 1 GB) ilk açılışta arka planda iner; düğümler bu sırada açılır, ajan ise indirme bitince çalışır. İlerleme: `docker logs -f agent_tale_local_ai`.

**3. Paneli geliştirme kipinde açın**

```bash
cd apps/embassy
flutter run -d chrome --dart-define=EMBASSY_NODE_URL=https://localhost:8443
```

Tarayıcı, geliştirme sertifikasını tanımadığı için panel önce "Düğüme ulaşılamadı" der. **Açılan aynı Chrome penceresinde** yeni sekmede `https://localhost:8443/api/v1/health` adresine gidin, *Gelişmiş* > *localhost sitesine ilerle* seçin, `"status":"ok"` yanıtını görün. Panel sekmesine dönüp **Yeniden Dene**'ye basın. `flutter run` her seferinde temiz bir Chrome profili açar, bu yüzden adım her çalıştırmada tekrarlanır.

Yeni düğümde panel "Bu düğüm henüz hazır değil" der ve **Düğümü kur** düğmesini gösterir. Bu, iki düğümün çalıştığını ve panelin bağlandığını gösterir. Talep eden düğümü `https://localhost:8444/api/v1/health` adresinden aynı şekilde kontrol edin.

Demoyu durdurmak için: `docker compose -f dev/deployment/out-embassy/compose.generated.yaml --env-file dev/embassy/example.env down` (veriler kalır).

Paneli düğüm imajının içine koymak için `dev/builders/flutter` ve `dev/embassy/Dockerfile.node` kullanılır. Yerel zincir, üçüncü düğüm ve doğrulama adımları için [demo rehberine](dev/embassy/README.md) bakın.

## Testler

```bash
(cd services/shared && go test ./...)
(cd services/mcpbase-service && go test ./...)
(cd services/embassy-service && go test ./...)
(cd contracts && npm ci && npm test)
(cd apps/embassy && flutter pub get && flutter test)
```

## Belgeler

- **Başlangıç:** [Kullanım senaryoları](docs/urun/genel/EMBASSY_USE_CASES.md) · [Demo rehberi](dev/embassy/README.md)
- **Tasarım:** [Uygulama planı ve mimari](docs/mimari/embassy/genel/EMBASSY_NIHAI_PLAN.md) · [Mimari kararlar](docs/mimari/embassy/adr) · [Diyagramlar](docs/urun/diagrams/embassy/README.md)
- **Başvuru:** [Panel API'si](docs/mimari/embassy/genel/api.yaml) · [Veritabanı şeması](docs/mimari/embassy/genel/schema.md)
- **Proje belgeleri:** [RAD ve SDD](docs/mimari/embassy/kaynak/README.md) · [Belgelerin kodla karşılaştırması](docs/mimari/embassy/genel/RAD_SDD_UYUM.md)
- [Agent Tale’deki Embassy PR arşivi](docs/arsiv/pr-gecmisi/README.md)

## Lisans

© 2026 Furkan Berk, Arda Gül, Muhammed Yiğit Özgül. Embassy, [PolyForm Strict License 1.0.0](LICENSE) ile sunulur. **Ticari kullanım yasaktır.**

- **Serbest:** kişisel, eğitim, araştırma ve ticari olmayan diğer amaçlarla kullanmak.
- **Yasak:** ticari amaçla kullanmak, yazılımı dağıtmak, değiştirmek veya ondan yeni eser türetmek.
- **Diğer kullanımlar:** önceden yazılı izin gerekir.

Bu özet yalnız kolaylık içindir; bağlayıcı olan lisans metnidir. Ek izinler ve iletişim: [NOTICE.md](NOTICE.md). Üçüncü taraf bileşenler kendi lisanslarında kalır: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Ekip

Embassy bir bitirme projesidir.

- **Ekip:** Furkan Berk, Arda Gül, Muhammed Yiğit Özgül
- **Danışman:** Mustafa Taner Eskil

### Katkılar

Embassy, Agent Tale projesinin içinde geliştirildi ve sonra bu depoya ayrıldı. Kodun tamamını proje ekibi yazmadı:

- **Agent Tale'den gelen kod:** Ortak paketlerin ve Embassy'nin küçük bir bölümünün (başta düğüm lisansı ve sürüm yükseltme kodu) yazarları arasında Ali Kemal Çalak, Kerem Üçkardeş, Yusufcan Calisci ve GitHub'daki adlarıyla buraksal52, buzz ve Elitpeaper var.
- **Yapay zekâ kullanımı:** Geliştirme sırasında Anthropic'in Claude aracı kullanıldı. Aktarılan commit'lerin bir kısmının yazarı doğrudan Claude'du.

<details>
<summary>Deponun geçmişi</summary>

Bu depo yalnız Embassy ile ilgili commit'leri içerir. Agent Tale'den gelen ortak dosyalar ilk commit'te güncel halleriyle toplu olarak eklendi; bu yüzden ara commit'ler tek başına derlenmeyebilir. Ekip dışındaki yazarların Embassy dosyalarındaki değişiklikleri "Agent Tale'den aktarılan değişiklikler" başlıklı commit'lerde durur; o commit'lerdeki yazar adı kodu yazanı değil, aktaranı gösterir.

Ekibin kendi commit'lerinde tarihler ve mesajlar korundu, commit kimlikleri değişti. Eski mesajlarda geçen PR numaralarını [Agent Tale PR arşivinde](docs/arsiv/pr-gecmisi/README.md) arayabilirsiniz. Arşiv, özgün PR’ları bu depoda doğrulanabilen commit’lerle eşleştirir. Kaynak PR’ları GitHub’da açmak için Agent Tale deposuna erişim gerekir.

</details>
