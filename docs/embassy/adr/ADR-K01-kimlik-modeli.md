# ADR-K01 — Kimlik modeli: Owner / Operator / Officer

```
Durum      : KABUL EDİLDİ — 3 Kasım 2026
Karar veren: Furkan Berk, Arda Gül, Muhammed Yiğit Özgül
İlgili     : ADR-K02 (officer kaydı), ADR-K03 (go-ethereum lisansı)
Etkilenen  : contracts/contracts/EmbassyRegistry.sol, IEmbassyRegistry.sol,
             services/embassy-service (embassyjobs/node.go), KeyringVault,
             RAD UC-01, UC-07, SDD 3.2.6
```

## 1. Bağlam

RAD ile SDD gas'ı kimin ödediği ve kimin imzaladığı konusunda çelişiyordu:

- **RAD UC-01 PRE-2:** "The Administrator owns a funded Monad testnet wallet (gas)."
- **RAD UC-07 PRE-4:** "The company wallet holds enough testnet gas."
- **SDD 3.2.6:** "The SingleSignerChainWorker is the only component that holds the node's company wallet key … the node wallet pays the gas", officer imzası parametre olarak gider.

"Şirket cüzdanı" hem fonlu node anahtarı hem de insanın elindeki yetkili cüzdan anlamında kullanılıyordu. Ayrıca mevcut `EmbassyRegistry.sol`, node kaydını `nodes[msg.sender]` ile tutuyor: **node kimliği = tx gönderen adres.** Bu adresin üstünde onu yetkilendiren bir kimlik yok.

## 2. Karar

Üç ayrı kimlik vardır:

```
                   ┌────────────────────────────────────────────┐
                   │ OWNER (şirket yetkili cüzdanı)               │
                   │ • DIŞARIDA: MetaMask / donanım cüzdan        │
                   │ • Gas ÖDEMEZ; sadece EIP-712 imza atar       │
                   │ • Yetkileri: node kaydına onay, officer      │
                   │   ekle/çıkar, acil durumda node'u dondur     │
                   └───────────────┬──────────────────────────────┘
                                   │ imza (parametre olarak)
                                   ▼
┌──────────────────────────────────────────────────────────────────────┐
│ OPERATOR (node cüzdanı) = Registry'deki node adresi                    │
│ • KeyringVault içinde, UC-B1'de üretilir, AES-GCM ile mühürlü          │
│ • TEK fonlanan adres; tüm tx'leri SingleSignerChainWorker gönderir      │
│ • Kendi başına officer ekleyemez, onay sahteleyemez                     │
└──────────────────────────────────────────────────────────────────────┘
                                   ▲ imza (parametre olarak)
                   ┌───────────────┴──────────────────────────────┐
                   │ OFFICER cüzdanları (1..n)                     │
                   │ • DIŞARIDA: MetaMask / WalletConnect           │
                   │ • Gas ÖDEMEZ; anlaşma ve rapor kararlarını     │
                   │   EIP-712 ile imzalar (ADR-K02)                │
                   └────────────────────────────────────────────────┘
```

| Kimlik | Saklandığı yer | Gas | On-chain kaydı |
|---|---|---|---|
| Owner | Dış cüzdan | Hayır | `ownerOf[node]` |
| Operator | KeyringVault | **Evet** | `nodes[node]` (node adresinin kendisi) |
| Officer | Dış cüzdan | Hayır | `isOfficer[node][officer]` (ADR-K02) |
| Admin / Auditor | Dış cüzdan | Hayır | **Yok**, yerel `officers_and_roles` tablosunda |

### Kontrat kuralları (EmbassyRegistry v2)

1. `owner != node`, `owner != address(0)`. Owner ile operator aynı adres olamaz. Bunu kontrat zorlar.
2. Bir owner birden fazla node'a sahip olabilir (çok şubeli şirket). Bir node'un tek owner'ı vardır.
3. Owner node'un endpoint'ini, anahtarını veya adını değiştiremez. Bunlar operatörün işidir. Mevcut kural "node yalnız kendi kaydını değiştirir" korunur.
4. Owner'ın tek doğrudan yetkisi **acil dondurmadır** (`freezeNode`). İmza ile yapılır ve herhangi bir adres tx'i gönderebilir. Owner'ın gas'a ihtiyacı olmaz. Operator ele geçirilse bile owner başka bir cüzdandan veya bir peer node üzerinden node'u durdurabilir.
5. **Operator rotasyonu PoC kapsamında DEĞİL.** `EmbassyJobs` link'leri adrese bağlı, rotasyon tüm link'lerin taşınmasını gerektirir. PoC'deki kurtarma yolu: `freezeNode`, ardından yeni operator ile yeni kayıt ve link'lerin yeniden kurulması. Tezde "future work" olarak yazılır.

```solidity
// EmbassyRegistry v2 — eklenen alanlar ve fonksiyonlar
mapping(address => address) public ownerOf;     // node(operator) => owner
mapping(address => uint256) public ownerNonce;  // node başına owner imza nonce'u

event NodeOwnerBound(address indexed node, address indexed owner);
event NodeFrozen(address indexed node, address indexed owner);

// Mevcut register imzası genişler (eski register kaldırılır, yeni deploy):
function register(
    bytes32 encPubKey, string calldata blobEndpoint, string calldata displayName,
    address owner, uint256 deadline, bytes calldata ownerSig
) external whenNotPaused;
// EIP-712: RegisterNode(address node,address owner,bytes32 encPubKey,uint256 nonce,uint256 deadline)

function freezeNode(address node, uint256 deadline, bytes calldata ownerSig) external;
// EIP-712: FreezeNode(address node,uint256 nonce,uint256 deadline)
// Etki: active=false (deregister ile aynı), Jobs'ta _requireActive başarısız olur.
```

EIP-712 domain: `{name: "EmbassyRegistry", version: "2", chainId: 10143, verifyingContract: <Registry>}`.

### Node tarafı

- **UC-B1 cold start:** KeyringVault, X25519 ve Ed25519 anahtarlarıyla birlikte **operator secp256k1** anahtarını da üretir. Admin'e operator adresi ve faucet uyarısı gösterilir.
- **UC-01 kayıt sihirbazı:**
  1. Node `RegisterNode` typed data'sını üretir.
  2. Owner cüzdanı bunu imzalar (Flutter, `eth_signTypedData_v4`).
  3. Operator `register(...)` tx'ini gönderir.
- Mevcut `REGISTRY_PRIVATE_KEY` gibi env değişkeniyle anahtar yükleme **sadece `EMBASSY_DEV_KEYS=true` dev modunda** kalır. Prod yolunda anahtar keyring'den gelir.
- Admin rolü yerel kalır. Demo kolaylığı için Admin ve Owner aynı insan cüzdanı olabilir. Bu izinlidir, ama ikisi de operator adresiyle aynı olamaz.

## 3. Sonuçlar

**Olumlu**
- Sadece operator fonlanır. Officer, owner ve admin'lerin MON'a ihtiyacı yok.
- NFR-X9 ("Admin tek başına onaylayamaz") artık kriptografik olarak garanti altında. Node anahtarı ve DB tamamen ele geçse bile, owner imzası olmadan officer eklenemez ve geçerli bir onay üretilemez.
- Sıcak anahtar (operator) ele geçirilirse hasar sınırlıdır: sahte proposal veya DoS yapılabilir, owner `freezeNode` ile durdurur.

**Olumsuz / maliyet**
- Kayıt sihirbazına bir imza adımı daha eklenir.
- Registry yeniden deploy edilir (v2). Kontrat zaten "no proxy, new version = new deployment" kuralıyla yazılmış. Mevcut testnet node kayıtları yeniden yapılır.

## 4. Belge güncellemeleri

| Belge | Yer | Değişiklik |
|---|---|---|
| RAD | UC-01 PRE-2 | "The node's operator wallet (generated by the node) is funded with testnet gas; the Administrator holds the company owner wallet." |
| RAD | UC-07 PRE-4 | "company wallet" → "node operator wallet" |
| RAD | Tablo 58 (sınıflar) | Company: `ownerAddress`, `operatorAddress` |
| SDD | 3.2.6 | "company wallet key" → "operator key"; owner/officer imzalarının parametre olarak gittiği belirtilir |
| SDD | Tablo 10 | `node_identity_keys.operator_addr`, `node_identity_keys.owner_addr` |
| SDD | Tablo 12 (STRIDE) | Yeni satır: "Operator key compromise → spoofed proposals / DoS; mitigated by owner freezeNode and officer-signed decisions" |
| Plan | F-CHN-01, F-GW-08, F-UI-04 | Owner imza adımı |
