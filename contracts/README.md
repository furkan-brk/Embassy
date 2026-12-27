# Akıllı kontratlar

Solidity 0.8.24 ve Hardhat. Monad testnet üzerinde çalışır; Embassy kontratlarının adresleri `deployments/monad_testnet.json` dosyasındadır.

**Zincire rapor yazılmaz.** Yalnız özetler, imza sahipleri ve durumlar yazılır.

| Kontrat | Görevi | Başlıca işlevler |
| --- | --- | --- |
| `contracts/EmbassyRegistry.sol` | Kurum düğümlerinin kaydı, sahibi ve yetkilileri | `register`, `setOfficer`, `rotateKey`, `freezeNode` |
| `contracts/EmbassyAgreements.sol` | Rapor anlaşmaları, rapor özeti, alındı ve itiraz | `proposeAgreement`, `acceptAgreement`, `anchorReport`, `confirmReceipt`, `disputeReport`, `anchorAuditHead` |
| `contracts/EmbassyJobs.sol` | Kurumlar arası araç bağlantıları ve işler | `proposeLink`, `acceptLink`, `createJob`, `acceptJob`, `completeJob` |
| `contracts/IEmbassyRegistry.sol` | Registry'nin diğer kontratlara açtığı arayüz | |

| Klasör | İçeriği |
| --- | --- |
| `scripts/` | Dağıtım (`deploy-embassy.js`), testnet denemesi (`smoke-embassy.js`), gas ölçümü ve kapsam denetimi |
| `test/` | Kontrat testleri; `test/vectors` Go ve Dart ile ortak imza örnekleri |

```bash
npm ci
npm test
npm run deploy:embassy
```

**Çağıran:** Go tarafında `services/shared/pkg/chain` (istemci) ve `services/shared/pkg/chaintq` (kuyruk).

> Dağıtılmış kontratların kaynağına yorum bile eklemeyin. Derlenmiş koda kaynağın özeti de girer; yorum değişince doğrulanmış kontratla birebir eşleşme bozulur.
