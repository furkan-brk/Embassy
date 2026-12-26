# Embassy

Kurumların yapay zekâ ajanlarını kendi sunucularında çalıştırıp birbirleriyle denetimli iş yapmasını sağlayan düğüm yazılımı. Her kurum kendi **Embassy düğümünü** çalıştırır. İki düğüm bir anlaşma imzalar; sağlayıcı düğüm anlaşmada izin verilen araçlarla raporu üretir, yetkili kişi onaylar, rapor şifreli olarak teslim edilir. Anlaşmalar ve denetim özetleri Monad testnet zincirine kaydedilir, ham veri zincire yazılmaz.

Bu depo bir bitirme projesidir.

- **Ekip:** Furkan Berk, Arda Gül, Muhammed Yiğit Özgül
- **Danışman:** Mustafa Taner Eskil

## Nasıl çalışır

1. **Anlaşma:** Talep eden kurum bir rapor şablonu, araç kapsamı ve süre önerir; iki tarafın yetkilisi EIP-712 imzasıyla kabul eder.
2. **Çalıştırma:** Sağlayıcı düğümdeki ajan yalnız izin verilen MCP araçlarını çağırır. Çıkış politikası kişisel veriyi süzer.
3. **Onay:** Yetkili, raporu cüzdanıyla imzalar. Raporun özeti zincire yazılır.
4. **Teslim:** Rapor alıcının anahtarıyla şifrelenip gönderilir; alıcı düğüm imzayı ve zincirdeki özeti doğrular.
5. **Denetim:** Her olay hash zincirli denetim günlüğüne yazılır ve günlük zincire sabitlenir.

## Klasörler

- `services/mcpbase-service`: düğümün kendisi (`cmd/mcpbase`), panel API'si, ajan çalıştırıcı ve `embassyctl`
- `services/embassy-service`: MCP araç köprüsü ve düğümler arası iş kuralları (`embassyjobs`)
- `services/shared`: ortak paketler; zincir istemcisi, şifreleme, anahtar kasası, veritabanı, federasyon
- `contracts`: `EmbassyRegistry`, `EmbassyJobs`, `EmbassyAgreements` (Solidity 0.8.24, Hardhat)
- `apps/embassy`: düğümün web paneli (Flutter); ekranlar `apps/packages/agent_tale_embassy_ui` içinde
- `dev/embassy`: demo ortamı, örnek veri servisleri (`wms-sim`, `retail-sim`), sertifika üretimi
- `dev/deployment`, `tools/render`: compose dosyasını üreten katalog ve araç
- `dev/tests/embassy_chain_e2e`: kontrat, Go ve Dart uçtan uca testleri
- `docs`: plan, kararlar (ADR), RAD ve SDD, diyagramlar, API ve veritabanı belgeleri

## Çalıştırma

Gerekenler: Docker, Go 1.25, Node.js 20, Flutter 3.32 veya üstü, isteğe bağlı [Task](https://taskfile.dev).

```bash
# 1. Derleyici imajı ve geliştirme sertifikaları
docker build -t agenttale/go-builder:latest -f services/builders/go-builder.Dockerfile services
bash dev/embassy/certs/gen.sh

# 2. İki düğümlü demo
go run ./tools/render --profile embassy-two-node --out dev/deployment/out-embassy
docker compose -f dev/deployment/out-embassy/compose.generated.yaml --env-file dev/embassy/example.env up -d --build
```

Düğümlerin panel API'si `https://localhost:8443` (sağlayıcı) ve `https://localhost:8444` (talep eden) adreslerinde açılır. Paneli geliştirme kipinde açmak için:

```bash
cd apps/embassy
flutter run -d chrome --dart-define=EMBASSY_NODE_URL=https://localhost:8443
```

Paneli düğüm imajının içine koymak için `dev/builders/flutter` ve `dev/embassy/Dockerfile.node` kullanılır. Ayrıntılar: [demo rehberi](dev/embassy/README.md).

## Testler

```bash
(cd services/shared && go test ./...)
(cd services/mcpbase-service && go test ./...)
(cd services/embassy-service && go test ./...)
(cd contracts && npm ci && npm test)
(cd apps/embassy && flutter pub get && flutter test)
```

## Belgeler

- [Uygulama planı ve mimari](docs/mimari/embassy/genel/EMBASSY_NIHAI_PLAN.md)
- [RAD ve SDD](docs/mimari/embassy/kaynak/README.md) · [Belgelerin kodla karşılaştırması](docs/mimari/embassy/genel/RAD_SDD_UYUM.md)
- [Mimari kararlar](docs/mimari/embassy/adr) · [Veritabanı şeması](docs/mimari/embassy/genel/schema.md) · [Panel API'si](docs/mimari/embassy/genel/api.yaml)
- [Diyagramlar](docs/urun/diagrams/embassy/README.md)

## Deponun geçmişi

Kod, Agent Tale deposundan commit geçmişiyle ayrıldı. Yazarlar ve tarihler korundu, commit kimlikleri değişti. Eski commit'lerde bu depoda olmayan Agent Tale parçalarına değinen mesajlar ve PR numaraları bulunabilir; bazı belgeler ve ortak paketler de bu yüzden Agent Tale adını taşır.

## Lisans

[Apache-2.0](LICENSE). Üçüncü taraf bildirimleri: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
