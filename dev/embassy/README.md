# Embassy iki düğümlü demo ortamı (F-FND-08)

**İçindekiler**

- [1. Sertifikalar](#1-sertifikalar)
- [2. Ayağa kaldırma](#2-ayağa-kaldırma)
- [3. Doğrulama](#3-doğrulama)
- [Sentetik WMS ve sızıntı testi](#sentetik-wms-ve-sızıntı-testi)
- [Yetkili bildirimleri](#yetkili-bildirimleri)
- [Panelden düğüm ayarları](#panelden-düğüm-ayarları)
- [Embassy ekranlarına erişim](#embassy-ekranlarına-erişim)
- [Demo için denetim kaydını bozma](#demo-için-denetim-kaydını-bozma)
- [Çoklu düğüm terminali](#çoklu-düğüm-terminali)

Demo, katalogdan üretilen `embassy-two-node` profiliyle kalkar (`dev/deployment/catalog` → `tools/render` → `dev/deployment/out-embassy/compose.generated.yaml`; elle compose yazılmaz):

- **embassy-node-b** (Node B): WMS araçları ve yerel AI ile veri sahibi/sağlayıcı düğüm.
- **embassy-node-a** (Node A): yalnız rapor isteyen düğüm, yerel LLM yok (K-12).
- **wms-sim**: sentetik WMS (F-FND-07). Verisini `wms-db` içinden, yalnız `SELECT` yetkisi olan `embassy_reader` kullanıcısıyla okur.
- **wms-db**, **wms-db-init**: kaynak verinin Postgres'i ve onu bir kez dolduran, okuyucu kullanıcıyı açan iş. `WMS_DB_OWNER_PASSWORD` yalnız bu ikisinde bulunur.
- **embassy-sandbox**, **embassy-sandbox-proxy**: rapor belgesini her seferinde yeni, ağsız ve salt okunur bir konteynerde üretir. Yanıt vermezse çalıştırma `sandbox` nedeniyle durur; korumasız yola dönülmez.
- **ollama**: yerel model. Hiçbir portu host'a açılmaz. Ollama varsayılan olarak araç çağrısını destekleyen `qwen2.5:1.5b` modelini indirir ve düğümün `EMBASSY_LLM_MODEL` takma adıyla sunar. `OLLAMA_PULL_MODEL` indirilecek modeli seçer.
- **hardhat** (isteğe bağlı): yerel zincir.

### Klasörde ne var

| Dosya veya klasör | Görevi |
| --- | --- |
| `Dockerfile.node` | Düğüm imajı (program ve panel birlikte) |
| `embassy.example.yaml`, `example.env`, `prod.example.env` | Örnek ayarlar |
| `certs/` | Geliştirme sertifikaları |
| `wms-sim/`, `retail-sim/` | Örnek kurum sistemleri: depo ve mağaza |
| `demo-templates/` | Örnek rapor şablonları |
| `local-ai/`, `docker-compose.local-ai.yml`, `smoke-local-ai.sh` | Yerel model ve denemesi |
| `cloudflared/` | Düğümleri internete açan tünel örnekleri |
| `demo-audit-tamper.sh` | Denetim kaydını bilerek bozar |
| `testnet-check.sh`, `verify/` | Testnet ve MCP uyum denemeleri |
| `l10n/` | Çeviri denetimi |

### Üçüncü düğüm (node-c)

`embassy-node-c-prod`, modelsiz ve araçsız ikinci bir talep düğümüdür (Ege Market). Kendi veritabanı, tüneli ve eş portu (9445) vardır; A ile aynı sunucuda ayrı bir compose projesi olarak çalışır.

1. `go run ./tools/render --profile embassy-node-c-prod --out dev/deployment/out-embassy-c`
2. Sertifikayı A ve B ile aynı CA'dan üretin: `EMBASSY_DEVCA_NODES=node-c bash dev/embassy/certs/gen.sh -extra-hosts <sunucu-ip>`. Sunucuya yalnız `ca.pem`, `node-c.pem` ve `node-c-key.pem` gider; `ca-key.pem` gitmez.
3. `prod.example.env` içindeki `EMBASSY_C_*` alanlarını ayrı bir env dosyasında doldurun. `EMBASSY_DEV_DIR`, `certs/` klasörünü içeren dizindir.
4. `cloudflared tunnel create embassy-node-c` ile tüneli açın ve ayarı `cloudflared/node-c.example.yml` dosyasından üretin.
5. DNS kayıtlarını açın. `~/.cloudflared/config.yml` içinde başka bir `tunnel:` varsa `route dns` komut satırındaki adı değil onu kullanır ve adres 1033 verir. Bu yüzden yalnız `tunnel: <c-tünel-id>` yazan bir dosyayı `--config` ile verin.
6. Panelden kasayı kurun, anahtarları oluşturun ve düğümü bir kez yeniden başlatın; eş bağlantısı ancak bundan sonra açılır.
7. İlk yeniden başlatmadan sonra düğüm, zinciri `EMBASSY_LISTENER_START_BLOCK` değerinden bugüne 100 blokluk adımlarla okur. Genel RPC adresleri IP başına sınır koyduğu için aynı sunucudaki diğer düğüm de RPC'ye ulaşamayabilir. `/health` içindeki `rpc` ve `listener_lag` alanlarını her düğümde izleyin; gerekirse yeni düğümü durdurun.

### Excel görüntüleyici (node-b)

Raporların Excel dosyası her düğümde indirilebilir. **Excel'de aç** düğmesi için B'de ONLYOFFICE çalışmalıdır; boşta yaklaşık 1 GB bellek kullanır.

1. Env dosyasında `EMBASSY_B_OFFICE_URL` (ör. `https://office-b.agenttale.com.tr`) ve `EMBASSY_B_OFFICE_JWT_SECRET` (`openssl rand -hex 32`) değerlerini doldurun.
2. Tünel ayarına `cloudflared/node-b.example.yml` içindeki `office-b` satırını ekleyin ve DNS kaydını açın.
3. Compose'u `--profile office` ile çalıştırın. Düğüm yeniden başlar, kasayı panelden açın.

Kapatmak için `EMBASSY_B_OFFICE_URL` değerini boşaltın; panel yalnız indirmeyi gösterir.

### Çalıştırmalar ekranını doğrulama

Operatör oturumunda `GET /api/v1/runs` ve `GET /api/v1/assignments` iki
düğümde de 200 döner. A profilindeki `EMBASSY_REQUESTER_ONLY=true` ile
yanıtlarda `executionEnabled=false` ve boş diziler bulunur. Panel, gelen
raporlar için Teslimat bağlantısı gösterir. B profilinde yerel model ve
`EMBASSY_AGREEMENT_RUNNER=true` ile `executionEnabled=true` beklenir.
MCP portundaki `/health` yanıtında B için `runner` alanını kontrol edin.
Oturumsuz istekler iki düğümde de 401 döner. Üretimde yeniden başlatma
sonrasında kasayı panelden açın.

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

> Bu bölüm Agent Tale web uygulamasını anlatır; o uygulama bu depoda yoktur. Bu depoda bağımsız panel (`apps/embassy`) kullanılır.

1. Tarayıcının demo düğümünün TLS sertifikasına güvendiğini kontrol edin. Düğümün `EMBASSY_CORS_ORIGINS` listesinde web uygulamasının tam adresi olmalıdır. [Demo ayarları](example.env) yerel başlatıcıların kullandığı `http://localhost:3000` adresine izin verir. Portu değiştirirseniz bu listeyi de güncelleyin.
2. Repo kökünde Windows için `./dev/web-run.ps1`, macOS veya Linux için `./dev/web-run.sh` çalıştırın. Agent Tale'e giriş yapın ve yan menüden **Embassy** bölümünü açın.
3. `/embassy` ekranına B düğümü için `https://localhost:8443`, A için `https://localhost:8444` girin. Adrese `/api/v1` veya erişim anahtarı eklemeyin. Düğümde yetkili cüzdanla giriş yapın. Düğümün rolleri ve oturumu platformdan ayrıdır.

Adresi sabitlemek için başlatmadan önce `EMBASSY_NODE_URL=https://localhost:8443` değerini ortamda veya repo kökündeki `.env` dosyasında tanımlayın. Ortam değişkeni önceliklidir. Doğrudan Flutter kullanıyorsanız `--dart-define=EMBASSY_NODE_URL=https://localhost:8443` ekleyin. Yayın iş akışı aynı adlı GitHub Actions değişkenini kullanır. Bu değer web derlemesinde okunabilir ve değişiklikten sonra yeniden derleme gerekir.

Elle girilen adres ve düğüm oturumu sekme kapsamlı `sessionStorage` içinde saklanır: Agent Tale içinde başka bir menüye geçildiğinde canlı SSE akışı duraklatılır ancak oturum ve adres korunur; sayfa yenilendiğinde (F5) oturum geri yüklenir ve arka planda `POST /api/v1/auth/refresh` ile doğrulanır. **Düğümden çık** düğüm JWT'sini temizler, **Düğümü değiştir** hem adresi hem oturumu siler; platform hesabından çıkış, hesap değişimi veya tarayıcı sekmesinin kapanması tüm düğüm oturum kayıtlarını temizler. Bağımsız panel (`apps/embassy`) düğüm imajıyla birlikte `:8443`'te sunulur, adres belirtilmediğinde kendi sunucusuna bağlanır ve aynı sekme kapsamlı oturum kalıcılığını kullanır. Geliştirmede `cd apps/embassy && flutter run -d chrome --dart-define=EMBASSY_NODE_URL=https://localhost:8443` ile `http://localhost:3002`'de açılır; bu adres düğümün `EMBASSY_CORS_ORIGINS` listesinde olmalıdır.

### Bağlantılar, işler ve ayarlar

Düğümde uzak işleri açmak için federasyon ayarlarına ek olarak `EMBASSY_JOBS_ADDRESS` ve düğüme özel, kalıcı `EMBASSY_KEY_ENCRYPTION_KEY` gerekir. Anahtarı gizli tutun ve tarayıcı derlemesine eklemeyin. Platform iş geçmişi düğüme aktarılmaz.

1. **Bağlantılar ve İşler** içinde Operator olarak eşleşmiş düğüme araç kapsamı önerin. Eksik kapsamı tamamlarken doğru yönü ve kapsam türünü seçin. Düğüm, araç listesinin özetini zincir kaydıyla karşılaştırır ve eşleşmeyen listeyi reddeder.
2. **Politikalar** sekmesinde eş adresini ve `araç_seti/araç` adını girin. `*` tüm eşleri veya araçları kapsar. Eşleşen herhangi bir ret kuralı önceliklidir. Diğer işler Officer imzasını bekler. Düğüm iş motoru açılırken eski `auto` kayıtları `approve` olur.
3. Gönderilen işin ayrıntısından sonucu okuyun veya henüz kabul edilmemiş işi iptal edin. Yalnızca kendi cüzdanınızla gönderdiğiniz işler gösterilir. Daha eski işlere liste sonundan erişebilirsiniz. Gelen işi kabul etmek veya reddetmek için alıcı düğümün yetkili Officer cüzdanıyla kararı imzalayın.
4. **Ayarlar** içinde Operator olarak kayıt durumunu, bakiyeyi ve anahtar sürümünü kontrol edin. Kurum adını veya HTTPS blob adresini güncelleyebilirsiniz. Kaydı sonlandırmak için düğüm adresini doğrulayın. Officer yönetimi ve acil dondurma Owner yetkisindedir. İşlemleri denetim günlüğünden takip edin.

Kasa, veritabanı ve gelen rapor dizinini birlikte yedekleyin. Normal yenileme eski X25519 anahtarını `EMBASSY_KEY_GRACE` (varsayılan 24 saat) ve `EMBASSY_BLOB_TTL` (varsayılan 168 saat) toplamı boyunca saklar. Acil yenileme kullanılan sürümü hemen iptal eder. Cüzdan ve bağlantılar korunur. Doğrulanmış raporlar ayrı arşiv anahtarıyla şifrelenir. Eski raporun saklama süresi ilk gelişinden itibaren hesaplanır. Yeniden başlatma sonrasında kasayı açın ve bekleyen işlemi denetim günlüğünden izleyin.

### Teslimat kuyruğunu kontrol etme

Her iki düğümde Operatör veya Officer oturumuyla **Teslimat → Giden kuyruğu** bölümünü açın. Federasyon, düğümün kendi veritabanındaki `embassy.peer.send` iletilerini gösterir. A düğümünde bunun için model gerekmez. B düğümü ayrıca yerel raporları gösterir. B profillerinde `EMBASSY_AGREEMENT_RUNNER=true` varsayılandır. `:8090/health` yanıtındaki `runner` alanı rapor deposunun bağlandığını gösterir.

- `GET /api/v1/outbox` boş kuyruk için HTTP 200 ve `{"envelopes":[],"total":0}` döner. Bir 503 durumunda federasyonun açılış kaydını, B için ayrıca rapor deposunu kontrol edin. `GET /api/v1/inbound` federasyonun aldığı raporları listeler.
- Eş iletilerinde `peer:<id>` aynı düğümdeki outbox kaydını belirtir. `kind` iletinin türünü, varsa `agreementId` ilgili anlaşmayı gösterir. İleti gövdesi ve hedef URL listelenmez. Rapor satırında teslimatı `state`, çalıştırma sonucunu `status` gösterir.
- Yalnız Operatör, `dead` satırı yeniden deneyebilir. Düğüm mevcut ileti kimliğini korur. Çalışan bir düğümde deneme yapmak için gerçek bir ileti göndermeyin.

### İki düğümlü yerel kabul testi

Bağımlılıkları kurulu `contracts` dizininde temiz bir yerel zincir başlatın.

```powershell
npx hardhat node --hostname 127.0.0.1 --port 18675
```

İkinci terminalde yine `contracts` dizininden çalıştırın. Betik 31337 numaralı yerel zincire sözleşmeleri kurar. Testler geçici kasalar ve geçici veritabanları kullanır.

```powershell
$env:HARDHAT_RPC_URL = 'http://127.0.0.1:18675'
npx hardhat run scripts/deploy-embassy-local.js --network localhost
Set-Location ../services
$env:EMBASSY_HARDHAT_RPC = $env:HARDHAT_RPC_URL
$env:EMBASSY_REGISTRY_ADDRESS = '0x5FbDB2315678afecb367f032d93F642f64180aa3'
$env:EMBASSY_JOBS_ADDRESS = '0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512'
$env:EMBASSY_AGREEMENTS_ADDRESS = '0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0'
go test ./mcpbase-service/cmd/mcpbase -run 'TestHardhat_(NodeJobsAndRotation|FederationAgreementLifecycle)' -count=1 -v
```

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

- `wms-db-init` veriyi `WMS_SEED`'den üretip `wms-db`'ye yazar; aynı tohum aynı veriyi verir. `WMS_DB_DSN` verilmezse `wms-sim` aynı veriyi bellekten sunar.
- `/consignees` sahte kişisel veri döner (ad, telefon, `example.com` e-postası, kontrol hanesi geçerli TCKN ve IBAN). Çıkış politikası (F-EXE-06) bunları yakalamalıdır.
- Teslimat notlarına 200 sentinel (`SNTL-…`) gömülür ve `embassy_wms_data` volume'ündeki `/data/sentinels.txt`'e yazılır. Sızıntı testi (F-TST-03) bu değerleri düğümden çıkan trafikte ve loglarda arar:

```bash
docker compose -f dev/deployment/out-embassy/compose.generated.yaml exec wms-sim cat /data/sentinels.txt
```

wms-sim testleri: `cd dev/embassy/wms-sim && go test ./...` (Go stdlib, OAS 3.1; `-seed`, `-rows` bayrakları)

## Panelden düğüm ayarları

Operatörler gizli olmayan ayarları `PUT /api/v1/settings` ile değiştirebilir.

- Yanıt, çalışan değerleri ve kaydedilen değişiklikleri ayrı ayrı gösterir.
- Değişiklikler `STATE_DIR/dashboard-settings.json` dosyasında saklanır ve düğüm yeniden başlatılınca geçerli olur.
- LLM kimlik bilgileri ve bulut izni dağıtım yapılandırmasında kalır. Dağıtımda bir kimlik bilgisi tanımlıysa LLM sağlayıcısı ve uç noktası da dağıtımda tanımlanmalıdır.
- Varsayılan veri sınıfı, ileride otomatik sınıflandırılacak araçlar için alt sınırdır. Bu değeri değiştirmek var olan araçların tümünü yeniden sınıflandırmaz.
- Yetkili ve dondurma işlemleri, zincirde beklerken işlem hash'ini döndürür.

## Embassy ekranlarına erişim

Agent Tale içinde aşağıdaki adreslerin başına `/embassy` ekleyin. Bağımsız panelde adresleri olduğu gibi kullanın. Bazı işlemler, aynı ekranda açılan bir adım veya iletişim kutusudur. Menü ve işlemler cüzdanın düğümdeki rollerine göre görünür.

| Referans | Ekran | Adres veya işlem |
| --- | --- | --- |
| 01 | Cüzdanla giriş | `/login` |
| 02 | Düğüm kurulumu | `/setup` |
| 03 | Genel bakış ve sağlık | `/dashboard` |
| 04 | Düğüm eşleştirme | `/agreements?tab=partners` üzerinden eş seçimi |
| 05 | Rapor şablonları | `/agreements?tab=templates` |
| 06 | Şablon oluşturma | Şablonlar içindeki yeni şablon veya sürüm işlemi |
| 07 | Anlaşmalar | `/agreements` |
| 08 | Teklif ve koşullar | `/agreements/new` |
| 09 | Gelen anlaşma incelemesi | `/agreements/{id}` |
| 10 | MCP araçları | `/tools` |
| 11 | Ajan çalıştırma | `/runs` |
| 12 | Rapor onayları | `/approvals` |
| 13 | Onay ayrıntısı | `/approvals/{id}` |
| 14 | Teslimat ve gelen raporlar | `/delivery` ve `/delivery?tab=inbound` |
| 15 | Eşler ve uzak işler | `/links-jobs` |
| 16 | Araç bağlantısı teklifi | Bağlantı ve İşler içinde eş adresi, araçlar ve koşul seçimi |
| 17 | Denetim | `/audit` |
| 18 | Yerel bilgi tabanı | `/lore` |
| 19 | Çoklu düğüm terminali | `/terminal` |

## Demo için denetim kaydını bozma

Yalnızca demo düğümünde kullanın. Betik Postgres'teki bir denetim kaydını değiştirir, `restore` eski değeri geri yazar.

```sh
dev/embassy/demo-audit-tamper.sh break <postgres-konteyneri> <veritabanı> [idx]
dev/embassy/demo-audit-tamper.sh restore <postgres-konteyneri> <veritabanı>
```

Panelde **Denetim → Bütünlüğü doğrula → Bozuk kayda git** ile gösterilir.

## Çoklu düğüm terminali

Agent Tale veya bağımsız panel için ek HTTPS adreslerini Flutter derlemesinde virgülle ayırarak verin.

```sh
flutter build web --dart-define=EMBASSY_NODE_ORIGINS=https://a.example:8443,https://b.example:9443
```

- Mevcut düğüm her zaman listelenir. Ek adreslerde yol, sorgu, kullanıcı bilgisi ve parça tanımlayıcısı kabul edilmez. Yalnızca operatörün yönettiği sunucuları ekleyin. Bu adresler derlenmiş uygulamada görünür.
- Her hedefte `EMBASSY_CORS_ORIGINS` panelin tam adresini içermelidir. Paneli sunan düğümün `EMBASSY_CSP_CONNECT_SRC` listesine de hedef adreslerini ekleyin. Ters vekil veya platform CSP kullanıyorsa aynı adreslere `connect-src` izni verin.
- Her ek düğüm için cüzdanla ayrı giriş yapın. Terminalden ayrılınca ek oturumlar ve olay abonelikleri kapatılır. Ana oturum korunur. Atama çalıştırma, teslimatı yeniden deneme ve denetim doğrulama seçilen düğümdeki yetkilere göre açılır. İşlemi onaylamadan önce gösterilen adresi kontrol edin.
- Koşullu bağlantılar için her iki düğümü güncelleyin. Başlangıçta `0013_link_quota` ve `0014_template_workspace` geçişlerinin uygulandığını doğrulayın. V1 bağlantılar çalışmaya devam eder.

## Panelde Google ile giriş

Google ile giren kişiye Agent Tale sunucusu bir Circle cüzdanı (EOA) açar. Düğüm girişini ve onayları bu cüzdan imzalar; MetaMask girişi olduğu gibi durur. Sunucu yalnız düğüm giriş metnini ve Embassy sözleşmelerinin kendi iletilerini imzalar (`services/auth-service/auth/embassy_wallet.go`). Aynı Google hesabı her düğümde aynı adresi kullanır; adrese yetkiyi düğüm sahibi verir.

1. Circle ayarları: `cd services/ops-tools && go run ./cmd/circlesetup -env <env dosyası>`. Eksik değerleri dosyaya yazar ve imzayı dener. Kurtarma dosyası `~/.agenttale-circle` altındadır.
2. Agent Tale sunucusu: `EMBASSY_WALLET_ORIGINS` ve `ALLOWED_ORIGINS` içine her panelin adresi (`https://node-a.agenttale.com.tr` gibi), ayrıca `GOOGLE_CLIENT_ID`; üç `EMBASSY_*_ADDRESS` ise `AUTH_ENV_FILE` ile verilen ayrı dosyaya (`.env.auth`), çünkü ortak `.env` içinde `chainworker`'ı da açarlar.
3. Google Cloud: aynı adresler istemcinin "Authorized JavaScript origins" listesine.
4. Düğüm imajı: `--build-arg GOOGLE_CLIENT_ID=… --build-arg EMBASSY_WALLET_API_URL=https://<api>`. İkisi verilmezse panel yalnız cüzdanla çalışır ve Google'a hiç bağlanmaz.

Sınır: panelin kodunu düğüm sunar. İzinli listeye yalnız güvenilen düğümleri ekleyin; kötü niyetli bir panel, oturum açık kullanıcı adına Embassy imzası isteyebilir.
