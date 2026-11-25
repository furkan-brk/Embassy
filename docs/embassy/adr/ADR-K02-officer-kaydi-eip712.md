# ADR-K02 — Officer kaydı on-chain, kararlar EIP-712 ile doğrulanır

```
Durum      : KABUL EDİLDİ — 3 Kasım 2026
Bağımlılık : ADR-K01 (Owner / Operator / Officer)
Etkilenen  : EmbassyRegistry.sol (v2), IEmbassyRegistry.sol, YENİ EmbassyAgreements.sol,
             services/shared/pkg/chain, services/shared/pkg/embassyblob/eip712.go (desen),
             Flutter cüzdan katmanı, RAD Tablo 59, SDD 3.2.6 / Tablo 29–30 / Bölüm 7
```

## 1. Bağlam

SDD, `acceptAgreement(agreementId, signature)` çağrısında officer imzasının "kontrat tarafından doğrulandığını" söylüyor. Ama officer adresleri zincirde hiç tutulmuyor, dolayısıyla kontratın "geçerli imza"yı karşılaştıracağı bir liste yok.

Mevcut kod durumu:
- `EmbassyRegistry.sol` (192 satır) yalnızca node dizini. **Anlaşma, rapor anchor'ı, receipt, dispute ve audit head fonksiyonları henüz yok.**
- `EmbassyJobs.sol` (420 satır) link ve job yönetimini içeriyor.
- EIP-712 zaten kullanılıyor: `shared/pkg/embassyblob/eip712.go` blob istekleri için elle yazılmış domain hash'i içeriyor.

## 2. Karar

### 2.1 Officer listesi Registry'de tutulur, değişiklik owner imzası ister

```solidity
// EmbassyRegistry v2 (ADR-K01 ile aynı deploy)
mapping(address => mapping(address => bool)) public isOfficer;   // node => officer => aktif?

event OfficerSet(address indexed node, address indexed officer, bool active, uint256 nonce);

/// msg.sender = node (operator). İmzayı owner atar.
function setOfficer(address officer, bool active, uint256 deadline, bytes calldata ownerSig)
    external onlyActiveNode;
// EIP-712: SetOfficer(address node,address officer,bool active,uint256 nonce,uint256 deadline)
// Kurallar: officer != 0, officer != node (operator officer olamaz), block.timestamp <= deadline,
//           recover(sig) == ownerOf[node], nonce = ownerNonce[node]++
```

`IEmbassyRegistry`'ye `isOfficer(address node, address account) external view returns (bool)` eklenir.

### 2.2 Anlaşmalar ayrı bir kontratta: `EmbassyAgreements.sol`

Registry'yi büyütmek yerine, mevcut desene uyarak (`EmbassyJobs` ayrı ve Registry'yi `IEmbassyRegistry` üzerinden okuyor) yeni bir kontrat yazılır. Nedenleri:

- Registry küçük ve denetlenebilir kalır.
- Anlaşma mantığındaki bir hata node dizinini yeniden deploy etmeyi gerektirmez.
- Jobs ile simetrik bir yapı ortaya çıkar.

```solidity
contract EmbassyAgreements is EIP712("EmbassyAgreements", "1"), Ownable2Step, Pausable {
    IEmbassyRegistry public immutable registry;

    // msg.sender = requester node.  sig = requester officer
    function proposeAgreement(bytes32 agreementId, address provider, bytes32 templateHash,
        bytes32 termsHash, uint64 validUntil, uint32 maxRuns,
        uint256 deadline, bytes calldata officerSig) external;
    // ProposeAgreement(bytes32 agreementId,address requester,address provider,
    //                  bytes32 templateHash,bytes32 termsHash,uint64 validUntil,uint32 maxRuns,uint256 deadline)

    // msg.sender = provider node.  sig = provider officer
    function acceptAgreement(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external;
    function rejectAgreement(bytes32 agreementId, bytes32 reasonHash, uint256 deadline, bytes calldata officerSig) external;
    // AgreementDecision(bytes32 agreementId,bytes32 termsHash,uint8 decision,uint256 deadline)
    //   decision: 1=accept 2=reject 3=cancel(withdraw) 4=requestCancellation

    function cancelAgreement(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external;        // requester, Proposed
    function requestCancellation(bytes32 agreementId, uint256 deadline, bytes calldata officerSig) external;    // iki taraf, Active, 14 gün

    // msg.sender = provider node.  approvalSig = provider officer'ın RAPOR ONAYI
    function anchorReport(bytes32 agreementId, bytes32 reportId, bytes32 contentHash,
        uint256 deadline, bytes calldata approvalSig) external;
    // ReportApproval(bytes32 agreementId,bytes32 reportId,bytes32 contentHash,uint256 deadline)

    // msg.sender = requester node — OTOMATİK, officer imzası YOK
    function confirmReceipt(bytes32 agreementId, bytes32 reportId) external;
    function disputeReport(bytes32 agreementId, bytes32 reportId, bytes32 computedHash) external;

    function anchorAuditHead(uint64 index, bytes32 headHash) external;   // msg.sender = node
    function isActive(bytes32 agreementId) external view returns (bool);
}
```

**Doğrulama kuralı (tüm imzalı fonksiyonlarda aynı):**

```
1. registry.isActive(msg.sender)                         → E_NODE_INACTIVE
2. msg.sender anlaşmada beklenen taraf mı (requester/provider) → E_WRONG_PARTY
3. block.timestamp <= deadline                            → E_SIG_EXPIRED
4. signer = ECDSA.recover(_hashTypedDataV4(structHash), sig)  (OZ: malleable s reddedilir)
5. registry.isOfficer(msg.sender, signer)                 → E_NOT_OFFICER
6. durum makinesi kontrolü                                 → E_INVALID_STATE
7. event'te signer adresi yayınlanır (AgreementAccepted(id, provider, officer), ReportAnchored(..., officer))
```

**Replay koruması:** Her imza `agreementId` veya `(agreementId, reportId)` ile ve `deadline` ile bağlıdır. Durum makinesi aynı geçişin tekrarına izin vermez, `reportId` tekildir. Bu yüzden ayrı bir nonce gerekmez. Domain'deki `chainId` ve `verifyingContract` başka zincir ve kontrat üzerinde replay'i engeller.

**Bilinçli olarak zincire YAZILMAYANLAR:**
- Rapor reddi ve reject-rerun yerel kalır (audit + Officer imzası `approvals` tablosunda). Zincire yalnızca teslim edilen raporun onayı gider.
- Requester tarafındaki manuel dispute, node API'si (RBAC + audit) üzerinden `disputeReport` çağırır. Kontrat düzeyinde officer imzası istenmez, çünkü hash uyuşmazlığı zaten objektif bir kanıttır.

### 2.3 İmza standardı

| Amaç | Standart | Doğrulayan |
|---|---|---|
| Dashboard login | EIP-191 `personal_sign` (insan-okunur metin) | Node (zincir dışı) |
| Owner: register, setOfficer, freezeNode | **EIP-712** (domain EmbassyRegistry v2) | Kontrat |
| Officer: propose, accept, reject, cancel, rapor onayı | **EIP-712** (domain EmbassyAgreements v1) | Node (ön kontrol) + Kontrat |
| Blob GET | EIP-712 (mevcut `embassyblob`) | Peer node |

Tez metni için not: EIP-712 imzası, EIP-191'in `0x01` version byte'lı biçimidir. SDD'deki "EIP-191" ifadesi yanlış değildir, eksiktir. SDD'ye eklenecek cümle: *"Login uses EIP-191 personal_sign (version 0x45); decisions verified on-chain use EIP-191 version 0x01, i.e. EIP-712 typed structured data."*

### 2.4 Node ve istemci tarafı

- **Ön doğrulama:** Node, tx'i kuyruğa almadan önce aynı typed data'yı yeniden hesaplar ve imzacının `isOfficer` olduğunu `eth_call` ile kontrol eder. Böylece gas boşa gitmez. Kod `shared/pkg/embassyblob/eip712.go` desenini genelleştiren `shared/pkg/eip712` paketine taşınır.
- **Officer rolünün tek kaynağı zincir:** `FinalizedEventListener`, `OfficerSet` event'leriyle `officers_and_roles(role='officer')` kayıtlarını günceller. Admin ve Auditor yerel kalır. Admin, UI'dan officer'ı yalnızca "öner" yapabilir. Ekleme işlemi owner imzası gelene kadar `pending` bekler.
- **Flutter:**
  - Web: `eth_signTypedData_v4` (EIP-1193). Mobil: WalletConnect/Reown `eth_signTypedData_v4`.
  - MetaMask, aktif ağın domain'deki `chainId` ile eşleşmesini ister. Onboarding'e "Monad testnet'i cüzdana ekle" (`wallet_addEthereumChain`) adımı eklenir. **Fon gerekmez.**
  - Ekranda imza öncesi gösterilecek alanlar: agreementId, karşı taraf adı, termsHash (kısaltılmış), validUntil, maxRuns / reportId, contentHash.
- **Akıllı kontrat cüzdanları (EIP-1271)** PoC'de desteklenmez. Officer'lar EOA olmalıdır. Bu "future work" olarak yazılır.

### 2.5 Test vektörleri (tek doğruluk kaynağı)

`contracts/test/vectors/eip712.json` dosyası Hardhat testinde ethers v6 `signTypedData` ile **üretilir** (sabit test anahtarları). Üç taraf da aynı dosyaya karşı test edilir:

```
Hardhat (Solidity verify) ◄── vectors/eip712.json ──► Go (shared/pkg/eip712)
                                     │
                                     └──────────────► Dart (apps/embassy UI typed-data builder)
```

## 3. Sonuçlar

**Olumlu**
- Requester, raporun **yetkili bir officer tarafından onaylandığını** yalnızca zincire bakarak doğrulayabilir (`ReportAnchored` event'inde officer adresi). SC-4 ve inkâr edilemezlik için güçlü bir kanıt.
- Ele geçirilmiş bir node veya DB, sahte onay üretemez (ADR-K01 ile birlikte).

**Olumsuz / maliyet**
- Yeni bir kontrat (`EmbassyAgreements.sol`, tahmini 300–350 satır) ve Registry v2.
- Her imzalı tx'te ek bir `ecrecover` ve `isOfficer` çağrısı (~5–8k gas). Testnette önemsiz.

## 4. Belge güncellemeleri

| Belge | Yer | Değişiklik |
|---|---|---|
| RAD | Tablo 59 | Agreement/anchor fonksiyonları `EmbassyAgreements`'a taşınır; `setOfficer`, `freezeNode`, `isOfficer` eklenir; `anchorReport`'a `approvalSig` |
| RAD | FR-H3 | "EIP-191" → "EIP-712 (EIP-191 v0x01)" |
| SDD | 3.2.6 | Kontrat listesi: EmbassyRegistry (dizin + owner + officer), EmbassyAgreements (anlaşma, anchor, receipt, dispute, audit head), EmbassyJobs |
| SDD | Tablo 29 | `IChainRegistry.SubmitOfficerChange(officer, active, ownerSig)`, `SubmitFreeze(node, ownerSig)` |
| SDD | Tablo 30 | `AnchorReport(agreementId, reportId, contentHash, approvalSig)` |
| SDD | Tablo 10 | `officers_and_roles.onchain_synced`, `officers_and_roles.pending_owner_sig` |
| Plan | §5, §7 | Bu ADR'ye göre güncellendi |
| Plan | Yeni özellikler | F-CHN-09 (Registry v2 + EmbassyAgreements), F-UI-20 (Officer yönetimi + owner imza ekranı) |

## 5. Uygulama durumu (25 Kasım 2026, dalga 3)

- Kontratlar: `EmbassyRegistry.sol` v2 ve `EmbassyAgreements.sol`; Hardhat testleri ve %100 satır/dal coverage. Testnet'e deploy edilmedi.
- Vektörler: `contracts/test/vectors/eip712.json` ethers ile üretiliyor; Go (`shared/pkg/eip712`) aynı dosyaya karşı test ediliyor. Dart tarafı bu dalgada bağlanmadı.
- Bu ADR'den sapmalar: `rejectAgreement`'taki `reasonHash` imzalı mesajda değil (bilgi amaçlı). `confirmReceipt` / `disputeReport` / `anchorAuditHead` çağıranın aktif node olmasını da istiyor.
- Officer rolünün kaynağı: gateway rolleri kesinleşmiş blokta doğrudan kontrattan okuyor (`RegistryChainRoles`); olaylar ayrıca `embassy_chain_officers` tablosuna yansıtılıyor. `officers_and_roles.onchain_synced` / `pending_owner_sig` kolonları eklenmedi; zincir okuma modeli ayrı tablolarda.
