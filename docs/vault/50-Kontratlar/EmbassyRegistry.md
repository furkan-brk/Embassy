---
tip: kontrat
katman: blockchain
durum: kodlandi-deploy-bekliyor
etiketler: [kontrat, blockchain, federasyon, e9]
---
# EmbassyRegistry.sol

> [!info] [[Zincir-Federasyonu]]'nun **rehberi**: her Agent Tale düğümü (kurum) cüzdan adresiyle buraya kaydolur; X25519 şifreleme açık anahtarı, blob uç noktası ve kurum adı zincirden okunur. [[EmbassyJobs]] bu kontratı `immutable` olarak tutar. E9 #15.

## Ne tutar

| Alan | Not |
|---|---|
| `encPubKey` | X25519 açık anahtar (≠ 0) |
| `keyVersion` | Her `rotateKey`'de artar, `deregister`/`register`'da **sıfırlanmaz** |
| `blobEndpoint` | https adresi, 1–256 bayt; yalnız blob GET için |
| `displayName` | 1–64 bayt; kişisel veri sayılabilir (şahıs şirketi) |
| `active`, `keyCompromised`, `updatedAt` | Aktiflik, son rotasyon acil mi, zaman damgası |

## Fonksiyonlar

`register` · `rotateKey(newKey, compromised)` · `updateEndpoint` · `updateDisplayName` · `deregister` · view: `isActive`, `keyVersionOf`, `nodes`.
Her düğüm yalnız **kendi** kaydını değiştirir. Aktif düğümün tekrar `register` çağrısı revert eder. Owner kayıtlara müdahale edemez.

## v2 — Owner / Operator / Officer (ADR-K01, ADR-K02)

Üç kimlik: **Owner** (kurumun dış cüzdanı; gas ödemez, yalnız EIP-712 imza atar), **Operator** (= kayıttaki node adresi, tüm tx'leri gönderir), **Officer** (owner'ın yetkilendirdiği karar imzacıları). EIP-712 domain: `EmbassyRegistry` / `2`.

| Fonksiyon | Kim gönderir | Kim imzalar |
|---|---|---|
| `register(encPubKey, endpoint, name, owner, deadline, ownerSig)` | node | owner — `RegisterNode(node, owner, encPubKey, nonce, deadline)` |
| `setOfficer(officer, active, deadline, ownerSig)` | node | owner — `SetOfficer(node, officer, active, nonce, deadline)` |
| `freezeNode(node, deadline, ownerSig)` | herkes (owner'ın gas'ı yok) | owner — `FreezeNode(node, nonce, deadline)` |

Kurallar: owner ilk kayıtta bağlanır ve bir daha değişmez (çalınan operator anahtarı kendi owner'ını bağlayamaz); `owner ≠ operator`; operator officer olamaz; her imza `ownerNonce[node]` tüketir ve deadline taşır; dondurulan node bir daha kaydolamaz, `freezeNode` pause'da da çalışır. View: `ownerOf`, `ownerNonce`, `isOfficer`, `frozen`. [[EmbassyAgreements]] imzacının officer olduğunu `isOfficer` ile doğrular.

Flutter, operatör oturumunda RegisterNode mesajını alır ve MetaMask'i owner hesabıyla imzalamaya çağırır. TUI, aynı mesaj için node ve owner adreslerini doğrular ve imzayı yerelde üretir. İki istemci de imzayı operatör oturumundan gönderir.

## Yönetim

`Ownable2Step` + `Pausable`. `pause()` yalnız **`register`**'ı keser; güncelleme, rotasyon ve `deregister` her zaman açık. Proxy/yükseltme yok: yeni sürüm = yeni deploy.

## Backend

`services/shared/pkg/chain/embassy_registry.go` + `embassy_registry_v2.go` (ortak imzalayıcı `txSigner`, `EMBASSY_REGISTRY_ADDRESS`). Adres boşsa istemci kurulmaz. EIP-712 özetleri `shared/pkg/eip712` (vektörler `contracts/test/vectors/eip712.json`). Roller gateway'de `RegistryChainRoles` ile kesinleşmiş blokta okunur; olaylar `embassy_chain_node_owners` / `embassy_chain_officers` tablolarına yansıtılır.

Düğüm API’si, zincir kesinleşene kadar node yazımlarını `pending` olarak gösterir. Officer listesi kesinleşmiş olay projeksiyonunu kullanır. Officer düzenleme ve dondurma, Registry’ye ve düğüme bağlı EIP-712 Owner challenge’ı ile imzalanır.

Panelde Owner imzası öncesinde dondurmanın kalıcı olduğu gösterilir. Yerel Hardhat senaryosu `TestHardhat_SetupWizardRegistersWithVaultWallet` aynı test düğümünde Officer ekleme, yetkiyi kaldırma ve son olarak dondurma adımlarını doğrular.

## Kaynak Dosyalar (repo)

- `contracts/contracts/EmbassyRegistry.sol` · `IEmbassyRegistry.sol` · `contracts/test/EmbassyRegistry.test.js` · `EmbassyRegistry.v2.test.js`
- Arayüz kararı: `docs/mimari/rfc/zincir-federasyonu.md` §3.1


## Savunma Güncellemesi (27 Aralık 2026)

- **Zincir kapsamı (hash dışı meta veri):** Düğüm/cüzdan adresleri, X25519 açık anahtarı, `displayName`, `blobEndpoint`, `keyVersion`, `keyCompromised`, `frozen`, `ownerOf`, `isOfficer`, `ownerNonce` zincirde tutulur; ham iş verisi tutulmaz.
- **Hardhat (rev `fc491a27`):** `EmbassyRegistry` v1 **31/31** + v2 **20/20** = **51/51** geçti ([SC7_DURUM_GECIS_ESLEME.md](../../mimari/embassy/savunma/SC7_DURUM_GECIS_ESLEME.md)).
