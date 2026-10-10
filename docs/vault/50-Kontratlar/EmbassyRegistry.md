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

## Yönetim

`Ownable2Step` + `Pausable`. `pause()` yalnız **`register`**'ı keser; güncelleme, rotasyon ve `deregister` her zaman açık. Proxy/yükseltme yok: yeni sürüm = yeni deploy.

## Backend

`services/shared/pkg/chain/embassy_registry.go` (ortak imzalayıcı `txSigner`, `EMBASSY_REGISTRY_ADDRESS`). Adres boşsa istemci kurulmaz.

## Kaynak Dosyalar (repo)

- `contracts/contracts/EmbassyRegistry.sol` · `IEmbassyRegistry.sol` · `contracts/test/EmbassyRegistry.test.js`
- Arayüz kararı: `docs/rfc/zincir-federasyonu.md` §3.1
