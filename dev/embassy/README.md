# Embassy iki düğümlü demo ortamı (F-FND-08)

Demo, katalogdan üretilen `embassy-two-node` profiliyle kalkar (`dev/deployment/catalog` → `tools/render` → `dev/deployment/out-embassy/compose.generated.yaml`; elle compose yazılmaz):

- **embassy-node-b** (Kuzey Logistics): WMS araçları ve yerel AI ile sağlayıcı düğüm.
- **embassy-node-a** (NovaRetail): yalnız istek yapan düğüm, yerel LLM yok (K-12).
- **wms-sim**: sentetik WMS (F-FND-07).
- **ollama**: yerel model. Hiçbir portu host'a açılmaz. Ollama varsayılan olarak araç çağrısını destekleyen `qwen2.5:1.5b` modelini indirir ve düğümün `EMBASSY_LLM_MODEL` takma adıyla sunar. `OLLAMA_PULL_MODEL` indirilecek modeli seçer.
- **hardhat** (isteğe bağlı): yerel zincir.

Düğümler ayrı iç ağlarda (`net-a`, `net-b`) çalışır ve birbirine `peer-net` üzerinden ulaşır.

## 1. Sertifikalar

Bütün düğüm dinleyicileri TLS 1.2+ ile açılır, bu yüzden önce dev CA üretilir:

```bash
bash dev/embassy/certs/gen.sh          # Windows: dev/embassy/certs/gen.ps1
```

Komut `dev/embassy/certs/` altına `ca.pem` ve her düğüm için `<düğüm>.pem` + `<düğüm>-key.pem` yazar.
- Yeniden çalıştırınca CA korunur, düğüm sertifikaları yenilenir.
- Sertifikalar `node-a`, `embassy-node-a`, `localhost`, `127.0.0.1` adlarını kapsar; node-b için aynısı.
- Ek ad veya IP için: `bash dev/embassy/certs/gen.sh -extra-hosts my-host,10.0.0.5`.
- Bu anahtarlar yalnız geliştirme içindir ve `.gitignore` ile depodan dışarıda tutulur.

## 2. Ayağa kaldırma

```bash
task demo:up                         # render + up; ya da elle:
go run ./tools/render --profile embassy-two-node --out dev/deployment/out-embassy
docker compose -f dev/deployment/out-embassy/compose.generated.yaml --env-file dev/embassy/example.env up -d --build
EMBASSY_CHAIN=local docker compose -f dev/deployment/out-embassy/compose.generated.yaml --profile chain up -d    # + yerel zincir
# hardhat konteyneri kontratları sabit adreslere kurar, adresleri paylaşılan
# volume'a yazar (/deployments/embassy-chain.json); düğümler EMBASSY_CHAIN=local ile
# zincir 31337 + http://hardhat:8545'e geçer ve adresleri o dosyadan okur.
# Zincir bellekte: hardhat yeniden başlarsa `down -v` ile düğüm durumunu da sıfırla.
```

Host portları yalnız `127.0.0.1`'e bağlanır:

| Port | Ne |
|---|---|
| 8090 / 8091 | node-b / node-a MCP JSON-RPC (`/mcp`, token: `EMBASSY_*_MCP_TOKEN`) |
| 8443 / 8444 | node-b / node-a dashboard API (`/api/v1/...`) |
| 8545 | Hardhat (`--profile chain`) |

### Agent Tale içinden bağlanma

1. Tarayıcının demo düğümünün TLS sertifikasına güvendiğini kontrol edin. Düğümün `EMBASSY_CORS_ORIGINS` listesinde web uygulamasının tam adresi olmalıdır. [Demo ayarları](example.env) yerel başlatıcıların kullandığı `http://localhost:3000` adresine izin verir. Portu değiştirirseniz bu listeyi de güncelleyin.
2. Repo kökünde Windows için `./dev/web-run.ps1`, macOS veya Linux için `./dev/web-run.sh` çalıştırın. Agent Tale'e giriş yapın ve yan menüden **Embassy** bölümünü açın.
3. `/embassy` ekranına B düğümü için `https://localhost:8443`, A için `https://localhost:8444` girin. Adrese `/api/v1` veya erişim anahtarı eklemeyin. Düğümde yetkili cüzdanla giriş yapın. Düğümün rolleri ve oturumu platformdan ayrıdır.

Adresi sabitlemek için başlatmadan önce `EMBASSY_NODE_URL=https://localhost:8443` değerini ortamda veya repo kökündeki `.env` dosyasında tanımlayın. Ortam değişkeni önceliklidir. Doğrudan Flutter kullanıyorsanız `--dart-define=EMBASSY_NODE_URL=https://localhost:8443` ekleyin. Yayın iş akışı aynı adlı GitHub Actions değişkenini kullanır. Bu değer web derlemesinde okunabilir ve değişiklikten sonra yeniden derleme gerekir.

**Platform işlemleri** bağlantısı eski paneli `/embassy/platform` adresinde açar. **Düğüm paneli** bağlantısıyla geri dönebilirsiniz. Elle girilen adres ve düğüm oturumu yalnızca bu bölüm açıkken bellekte tutulur. `lib/main_embassy.dart` ile bağımsız çalıştırılan panel ise adres belirtilmediğinde kendi sunucusuna bağlanır.

### Düğümün başlangıç ayarları

Dashboard girişi için `EMBASSY_B_NODE_ADDR`, `EMBASSY_B_OWNER_WALLET`, `EMBASSY_B_OFFICER_WALLETS` verilir.

Anahtarlar düğümün keyring kasasında (`/data/state/node/keyring.vault`, F-STO-05):
- Kasa ilk kez `POST /setup/init` ile kurulur; yeniden başlatmadan sonra `POST /setup/unlock` ile açılır.
- Demo kolaylığı için `EMBASSY_*_KEYRING_PASSPHRASE` verilirse kasa açılışta açılır. Bu yalnız `EMBASSY_DEV_KEYS=true` ile ve prod dışında çalışır (ADR-K01 §5).
- JWT anahtarı kasadan türetilir. `EMBASSY_*_JWT_SECRET` yalnız geliştirme içindir; prod'da reddedilir.

Audit kaydı (F-STO-06..09):
- `EMBASSY_*_DB_DSN` (Postgres) verilirse her audit olayı hash zincirli `embassy_audit_entries`'e yazılır.
  - `embassyctl audit verify` zinciri yeniden hesaplar ve ilk bozuk kaydı söyler.
  - `embassyctl audit export --format json|csv` düğümün Ed25519 anahtarıyla imzalı bir paket verir.
- DSN yoksa olaylar bellekte kalır, doğrulama ve dışa aktarım "kullanılamıyor" der. Prod'da DSN zorunludur.
- `EMBASSY_AGREEMENTS_ADDRESS` + `MONAD_RPC_URL` ile audit head her 100 kayıtta ya da 24 saatte bir zincire sabitlenir. `verify` sonucu zincirdeki `lastAuditHead` (finalized) ile karşılaştırılır.

## 3. Doğrulama

```bash
# TLS: 1.1 reddedilmeli, 1.3 kabul edilmeli
openssl s_client -connect 127.0.0.1:8443 -servername node-b -tls1_1 </dev/null    # handshake hatası
openssl s_client -connect 127.0.0.1:8443 -servername node-b -tls1_3 -CAfile dev/embassy/certs/ca.pem </dev/null | grep 'Verify return code: 0'

# Windows curl (schannel) dev CA'nın iptal listesini bulamaz; komutlara --ssl-no-revoke ekleyin.
curl --cacert dev/embassy/certs/ca.pem https://localhost:8443/api/v1/health
curl --cacert dev/embassy/certs/ca.pem -H 'Authorization: Bearer dev-mcp-token-b' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' https://localhost:8090/mcp

# Yerel AI duman testi (ayrı compose)
docker compose -f dev/embassy/docker-compose.local-ai.yml up -d --build && bash dev/embassy/smoke-local-ai.sh
```

## Sentetik WMS ve sızıntı testi

- `wms-sim` verisini `WMS_SEED`'den üretir; aynı tohum aynı veriyi verir.
- `/consignees` sahte kişisel veri döner (ad, telefon, `example.com` e-postası, kontrol hanesi geçerli TCKN ve IBAN). Çıkış politikası (F-EXE-06) bunları yakalamalıdır.
- Teslimat notlarına 200 sentinel (`SNTL-…`) gömülür ve `embassy_wms_data` volume'ündeki `/data/sentinels.txt`'e yazılır. Sızıntı testi (F-TST-03) bu değerleri düğümden çıkan trafikte ve loglarda arar:

```bash
docker compose -f dev/deployment/out-embassy/compose.generated.yaml exec wms-sim cat /data/sentinels.txt
```

wms-sim testleri: `cd dev/embassy/wms-sim && go test ./...` (Go stdlib, OAS 3.1; `-seed`, `-rows` bayrakları)


## Officer push notifications

Mount the Firebase service-account JSON as a read-only secret and set
`EMBASSY_FCM_CREDENTIALS_FILE` to its path inside the node. Enable Firebase
Cloud Messaging for the project in the JSON, and register a device token for
an Officer. The node sends only the notification type and count as FCM data.
The node API provides report details after the Officer authenticates.

`EMBASSY_FCM_ENDPOINT` and `EMBASSY_FCM_SERVER_KEY` can still configure an
existing compatible relay. The default Firebase endpoint uses HTTP v1 and OAuth.


## Dashboard node settings

Operators can save nonsecret overrides through `PUT /api/v1/settings`.
The response shows the running values and the saved overrides separately.
The overrides are stored in `STATE_DIR/dashboard-settings.json` and take
effect on the next node restart. LLM credentials and cloud opt-in remain
deployment configuration. If a deployment credential is configured, the
LLM provider and endpoint must also be configured by the deployment. The default data class is a minimum for future
automatically classified tools. Changing it does not reclassify all existing
tools. Officer and freeze writes return a transaction hash while pending.
