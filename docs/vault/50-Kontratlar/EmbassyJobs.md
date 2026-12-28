---
tip: kontrat
katman: blockchain
durum: kodlandi-deploy-bekliyor
etiketler: [kontrat, blockchain, federasyon, e9]
---
# EmbassyJobs.sol

> [!info] [[Zincir-Federasyonu]]'nun **iş kutusu**: kurumlar arası **ikili link** (anlaşma) ve bu linkler üzerinden akan işler. Zincirde yalnız hash + blob kimliği + boyut durur, **hiçbir payload yoktur**. E9 #15.

## Linkler (yönlü: `links[from][to]`)

A önerir (`proposeLink`) → B kabul eder (`acceptLink`), karşı öneri yapar (`counterLink`, A `acceptCounter` ile onaylar) ya da reddeder (`rejectLink`; teklif sahibi de kendi teklifini aynı fonksiyonla geri çekebilir).
B ayrıca tek taraflı **ek yetki** verebilir (`setGrant`). Kabul fonksiyonları **beklenen kapsam hash'ini** alır; uyuşmazsa `ScopeMismatch` ile revert (front-run koruması).
İki taraf da `revokeLink` çağırabilir. Kapsam = tool listesinin JCS + keccak256 hash'i (ADR §4).

## İşler

`createJob` (Active link + iki düğüm aktif + güncel `toKeyVersion` şart) → alıcı `acceptJob` / `rejectJob(reasonCode)` → gönderen `cancelJob` (yalnız `Open`) → alıcı `completeJob`.
`accept` ve `cancel` yalnız `Open`'da geçerli: yarışı tek işlem kazanır. Link revoke edilip yeniden kurulursa revoke'tan önce açılmış işler kabul edilemez (`revokedAtVersion`). Alıcı tool'u **finalized** `JobAccepted` görmeden çalıştırmaz.
`jobId = uint256(keccak256(abi.encode(chainId, address(this), from, nonce)))` (gönderen başına nonce).
Zincirde süre yok; zaman aşımı gönderenin Temporal workflow'unda, iptal zincirde.

## Yönetim

`Ownable2Step` + `Pausable`. `pause()` yalnız **yeni taahhütleri** keser (link önerme/kabul, `createJob`, `acceptJob`); `cancel`, `reject`, `complete`, `revoke`, `setGrant` açık. Runbook'ta **iki kontrat da** pause edilir.

## Backend

`services/shared/pkg/chain/embassy_jobs.go` · `embassy_events.go` · `embassy_errors.go` (ön simülasyon + tipli revert hataları) · `EMBASSY_JOBS_ADDRESS`.

## Kaynak Dosyalar (repo)

- `contracts/contracts/EmbassyJobs.sol` · `contracts/test/EmbassyJobs.{links,jobs}.test.js` · `contracts/test/vectors/`
- `contracts/scripts/{deploy-embassy,smoke-embassy,check-coverage}.js`
- Arayüz kararı: `docs/mimari/rfc/zincir-federasyonu.md` §3.2–3.3


## Savunma Güncellemesi (27 Aralık 2026)

- **Hardhat (rev `fc491a27`):** `EmbassyJobs` toplam **109/109** geçti (`links`: 63, `jobs`: 46). Sözleşme/ABI değişikliği yapılmadı ([SC7_DURUM_GECIS_ESLEME.md](../../mimari/embassy/savunma/SC7_DURUM_GECIS_ESLEME.md)).
