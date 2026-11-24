# Embassy iki düğümlü demo ortamı (F-FND-08)

`docker-compose.two-node.yml` şunları kaldırır:

- **embassy-node-b** (Kuzey Logistics): WMS araçları ve yerel AI ile sağlayıcı düğüm.
- **embassy-node-a** (NovaRetail): yalnız istek yapan düğüm, yerel LLM yok (K-12).
- **wms-sim**: sentetik WMS (F-FND-07).
- **ollama**: yerel model. Hiçbir portu host'a açılmaz.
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
docker compose -f dev/embassy/docker-compose.two-node.yml --env-file dev/embassy/example.env up -d --build
docker compose -f dev/embassy/docker-compose.two-node.yml --profile chain up -d    # + yerel zincir
```

Host portları yalnız `127.0.0.1`'e bağlanır:

| Port | Ne |
|---|---|
| 8090 / 8091 | node-b / node-a MCP JSON-RPC (`/mcp`, token: `EMBASSY_*_MCP_TOKEN`) |
| 8443 / 8444 | node-b / node-a dashboard API (`/api/v1/...`) |
| 8545 | Hardhat (`--profile chain`) |

Dashboard girişi için `EMBASSY_B_NODE_ADDR`, `EMBASSY_B_OWNER_WALLET`, `EMBASSY_B_OFFICER_WALLETS` ve kalıcı oturum için en az 32 baytlık `EMBASSY_B_JWT_SECRET` verilir.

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
docker compose -f dev/embassy/docker-compose.two-node.yml exec wms-sim cat /data/sentinels.txt
```

wms-sim testleri: `cd dev/embassy/wms-sim && go test ./...` (Go stdlib, OAS 3.1; `-seed`, `-rows` bayrakları)
