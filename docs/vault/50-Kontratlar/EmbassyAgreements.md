---
tip: kontrat
katman: blockchain
durum: kodlandi-deploy-bekliyor
etiketler: [kontrat, blockchain, federasyon, embassy]
---
# EmbassyAgreements.sol

> [!info] İki düğüm arasındaki rapor anlaşmalarının, teslim edilen her raporun hash'inin, alındı / itirazın ve düğümlerin denetim kaydı başının zincirdeki kaydı (ADR-K02 §2.2, F-CHN-09). Zincire yalnız hash yazılır. Düğüm ve officer kontrolü için [[EmbassyRegistry]] v2'yi okur.

## Akış

| Fonksiyon | Gönderen | İmza (EIP-712, `EmbassyAgreements` / `1`) |
|---|---|---|
| `proposeAgreement` | requester node | requester officer — `ProposeAgreement(...)` |
| `acceptAgreement` / `rejectAgreement` | provider node | provider officer — `AgreementDecision(id, termsHash, 1/2, deadline)` |
| `cancelAgreement` (Proposed) | requester node | requester officer — karar 3 |
| `requestCancellation` (Active) | iki taraf | kendi officer'ı — karar 4; iki istek 14 gün içindeyse iptal |
| `anchorReport` | provider node | provider officer — `ReportApproval(id, reportId, contentHash, deadline)` |
| `confirmReceipt` / `disputeReport` | requester node | imza yok (hash eşleşmesi nesnel) |
| `manuallyDisputeReport` | requester node | requester officer — `ManualDispute(agreementId, reportId, reasonHash, deadline)` |
| `anchorAuditHead(index, head)` | her node | imza yok; index artmalı |

Kontrol sırası: node aktif → doğru taraf → deadline → `ECDSA.recover` (yüksek-s reddedilir) → `isOfficer` → durum. Olaylarda imzalayan officer'ın adresi yayınlanır.

## Kurallar

- K-04: rapor yalnız `Active` ve `block.timestamp < validUntil` iken anchor'lanır, ek süre yok.
- K-05: zincirdeki sayaç **onaylanan alındılar**; `maxRuns`'a ulaşınca `Fulfilled`.
- Manuel itiraz, kesinleşmiş alındıdan sonra rapor başına bir kez açılır. Gerekçe hash'i ve Officer adresi `ReportManuallyDisputed` olayından `embassy_manual_disputes` tablosuna yansır. Anchor durumu, onaylanan alındı sayısı ve anlaşma durumu korunur.
- Alıcı yalnız `verified` raporu indirebilir. `verified_with_violations` durumunda ihlal özeti ve kesinleşmiş alındı sonrası manuel itiraz kullanılabilir.
- K-11: `reportId` imzalı mesajın içinde.
- Tekrar koruması nonce'suz: imzalar `agreementId` (+ `reportId`) ve deadline'a bağlı, durum makinesi aynı geçişi tekrarlamaz.
- `pause()` yalnız yeni taahhütleri (propose, accept, anchor) keser.

## Backend

`services/shared/pkg/chain/embassy_agreements.go` (istemci, typed hatalar), `chaintq/agreement_writes.go` (chain-tq aktiviteleri), `chaintq/anchor_port.go` (`IChainAnchorService`: yazımlar `embassy_chain_tasks`'ta görev, `embassydb.ChainTaskStore`, açılışta `RecoverPending`), `chaintq/projection.go` (kesinleşmiş olaylar → `embassy_chain_agreements` / `embassy_chain_anchors`; kendi düğümünün `OfficerSet`'i `embassy_officers_and_roles`'a da yansır, chain_synced/chain_active, migration `0006`). Adres: `EMBASSY_AGREEMENTS_ADDRESS`. Yerel zincirde (`--profile chain`) kontratlar sabit adreslere kurulur: `contracts/scripts/deploy-embassy-local.js`.

## Kaynak Dosyalar (repo)

- `contracts/contracts/EmbassyAgreements.sol` · `contracts/test/EmbassyAgreements.test.js` · `contracts/test/EIP712Vectors.test.js`
- Karar: `docs/mimari/embassy/adr/ADR-K02-officer-kaydi-eip712.md`


## Savunma Güncellemesi (27 Aralık 2026 — FR-D4 Korundu)

- **ABI/sözleşme/göç değişikliği yapılmadı.**
- **FR-D4 davranışı:** Hash eşleşip şema geçerliyse `confirmReceipt` (+1, indirme/Lore açık); hash eşleşip şema hatalıysa `confirmReceipt` (+1, `maxRuns` ise `Fulfilled`, indirme/Lore **kapalı**); hash uyuşmazlığında `disputeReport` (0, kapalı); alındı sonrası `manuallyDisputeReport` (0, önceki +1 ve erişim kuralları korunur).
- **Hardhat (rev `fc491a27`):** `EmbassyAgreements` **31/31** geçti; toplam workspace **204/204** geçti ([SC7_DURUM_GECIS_ESLEME.md](../../mimari/embassy/savunma/SC7_DURUM_GECIS_ESLEME.md)).
