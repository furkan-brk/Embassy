# ADR-K03 — go-ethereum (LGPL-3.0) kullanımda kalır; lisans kapısı adlandırılmış istisna ile güncellenir

```
Durum      : KABUL EDİLDİ — 3 Kasım 2026
Önceki öneri: "Seçenek A — kendi minimal EVM istemcimiz" (Plan §15). Bu ADR o öneriyi,
             repo incelemesiyle ortaya çıkan veriye dayanarak DEĞİŞTİRİR (bkz. §2).
Etkilenen  : RAD NFR-I6 / NFR-L4, CI lisans kapısı, Dockerfile'lar, THIRD_PARTY_NOTICES
Kısıt      : Ücretli veya ticari lisanslı hiçbir bağımlılık kullanılmaz.
```

## 1. Bağlam

RAD **NFR-I6:** *"All third-party libraries shall have a licence from the allowed set (MIT, BSD, Apache-2.0, ISC); a licence check shall run in the build pipeline."*

`github.com/ethereum/go-ethereum` lisansları:
- **Kütüphane paketleri** (`common`, `crypto`, `core/types`, `accounts/abi`, `ethclient`, `rpc`, ...): **LGPL-3.0**
- **`cmd/` altındaki programlar** (geth, abigen, ...): **GPL-3.0**

İkisi de **ücretsiz ve açık kaynak**. "Ücretli lisans istemiyoruz" kısıtı her iki seçenekte de sağlanıyor. Asıl soru copyleft yükümlülükleri ve NFR-I6'nın metniydi.

## 2. Yeni veri (3 Kasım 2026 repo incelemesi)

```
go-ethereum v1.13.14 doğrudan bağımlılık olan modüller : 12  (+ lore-service dolaylı)
  shared, agent, aipipeline, assistant, auth, core, embassy, guild, mcpbase,
  ops-tools, workspace (+ lore indirect)
embassy-service + shared içindeki import sayıları:
  common 65 · core/types 25 · crypto 24 · accounts/abi 11 · ethclient 6 ·
  hexutil 5 · ethereum 5 · rpc 3 · signer/core/apitypes 1 · common/math 1
services/shared/pkg/chain : Registry, Credits, CaseBridge, EmbassyJobs, EmbassyRegistry istemcileri
services/embassy-service  : ~25.400 satır Go (embassyjobs ~8.300)
```

Plan §15'teki "~800 satır, 4–5 gün" tahmini **sıfırdan yazılan bir node** varsayımına dayanıyordu. Gerçekte go-ethereum tüm platformun ve mevcut Embassy kodunun zincir katmanı. Seçenek A artık "küçük bir istemci yazmak" değil, **12 modülün zincir katmanını değiştirmek** anlamına geliyor: birkaç haftalık iş, Furkan'ın kritik yolunda ve 6 Aralık happy-path kilometre taşını doğrudan riske atıyor.

## 3. Seçenekler (güncel)

| | Seçenek | Maliyet | Lisans durumu | Karar |
|---|---|---|---|---|
| A | Kendi minimal EVM istemcimiz (decred secp256k1 ISC + x/crypto/sha3 BSD + elle ABI/RLP) | 12 modülde geçiş, birkaç hafta | Tamamen permissive | **Reddedildi** (şimdilik) |
| B | go-ethereum kalır, NFR-I6'ya adlandırılmış LGPL istisnası | ~0.5 gün (CI + notice) | LGPL-3.0, ücretsiz | **SEÇİLDİ** |
| C | Node.js sidecar (viem, MIT) | Orta | Permissive | Reddedildi (NFR-I1 "tek Go servisi") |
| D | Ticari / dual-licence bir SDK | — | Ücretli | Reddedildi (kısıt) |

## 4. Karar

**B seçeneği.** go-ethereum v1.13.14 kullanımda kalır. NFR-I6 şu şekilde güncellenir:

> **NFR-I6 (rev.):** All third-party libraries shall have a licence from the allowed set (MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC). **Named exception:** the library packages of `github.com/ethereum/go-ethereum` (LGPL-3.0-only) are permitted unmodified; its `cmd/` packages (GPL-3.0) are not. GPL, AGPL, SSPL, BUSL and commercial licences are forbidden. A licence check shall run in the build pipeline.

### 4.1 LGPL-3.0 uyum kuralları (ekip için bağlayıcı)

| # | Kural | Neden |
|---|---|---|
| L1 | go-ethereum **değiştirilmez** (fork, vendored patch, `replace` direktifi yok) | Değişiklik yapılırsa değiştirilen kaynağın LGPL ile yayınlanması gerekir |
| L2 | `github.com/ethereum/go-ethereum/cmd/...` **asla import edilmez** | GPL-3.0; tüm binary'yi GPL'e çeker |
| L3 | Repo kökünde `THIRD_PARTY_NOTICES.md`: go-ethereum adı, sürümü, LGPL-3.0 tam metni (veya bağlantısı + `LICENSES/LGPL-3.0.txt`), GPL-3.0 metni | LGPL §4(a)(b): bildirim ve lisans metni |
| L4 | Her Docker image'ı ve dağıtılan binary `/licenses/` altında bu dosyaları ve uygulama kaynak kodunun bağlantısını içerir (kaynak commit SHA'sı ile) | LGPL §4(d): yeniden bağlama (relinking) imkânı. Go statik linklediği için bu, uygulama kaynağının erişilebilir olmasıyla sağlanır |
| L5 | Agent Tale kaynağı MIT lisanslı ve açık olduğu sürece L4 kendiliğinden sağlanır | — |

> **Not (26 Aralık 2026):** L5 artık geçerli değil. Embassy'nin lisansı PolyForm Strict 1.0.0 oldu; bu lisans değiştirmeyi ve dağıtmayı yasaklar. LGPL §4(d) için gereken yeniden bağlama izni `NOTICE.md` ile ayrıca verilir. Image alan ama depoya erişemeyen kişiye, isterse ilgili commit'in kaynağı sağlanmalıdır. §5'teki 1. tetikleyici (kapalı kaynak binary dağıtımı) geçerliliğini korur.

### 4.2 Lisans kapısı (CI)

```
1. go-licenses check ./... --allowed_licenses=MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC \
       --ignore github.com/ethereum/go-ethereum
   (her Go modülü için; go-ethereum'un KENDİ transitif bağımlılıkları yine kontrol edilir)
2. go list -deps ./... | grep -q 'github.com/ethereum/go-ethereum/cmd/'  → bulunursa FAIL   (L2)
3. grep 'replace github.com/ethereum/go-ethereum' */go.mod               → bulunursa FAIL   (L1)
4. test -f THIRD_PARTY_NOTICES.md                                        → yoksa FAIL       (L3)
5. Flutter: dart pub deps + license_checker aynı izinli liste (istisnasız)
6. contracts: license-checker --onlyAllow "MIT;BSD-2-Clause;BSD-3-Clause;Apache-2.0;ISC;0BSD" --production --excludePrivatePackages
   (0BSD eklendi 1 Ara 2026: `tslib`, ethers bağımlılığı; 0BSD atıf bile istemez, listedekilerden daha serbesttir)
```

### 4.3 Yayılmayı sınırlama (ileride A'ya geçişi ucuz tutmak için)

- **Yeni** go-ethereum import'ları yalnızca şu paketlerde serbest: `shared/pkg/chain`, `shared/pkg/eip712` (ADR-K02), `shared/pkg/embassyblob`, `embassy-service/embassyjobs` zincir adaptörleri.
- Başka bir pakete yeni import gerekiyorsa PR açıklamasında gerekçe yazılır. CI bu kontrolü bir uyarı olarak raporlar, build'i kırmaz.
- Embassy'nin üst katmanları (execution, delivery, gateway) zincire **yalnızca `ports.IChain*` arayüzleriyle** erişir. Mevcut `common.Address` kullanımları zorla taşınmaz. Değişen dosyada fırsat olursa `[20]byte` veya kendi `Address` tipine geçilir.

## 5. Yeniden değerlendirme tetikleyicisi

Aşağıdakilerden biri olursa bu ADR yeniden açılır:

1. Agent Tale veya Embassy **kapalı kaynak** olarak müşteriye binary dağıtımına geçerse (RAD'daki node başına lisanslı ticari model). O zaman ya A seçeneği, ya da LGPL §4(d)'ye uygun "object file ile yeniden bağlama paketi" sağlanır.
2. go-ethereum'un lisansı veya sürüm desteği değişirse.

Mezuniyet projesi süresince (15 Ocak 2027'ye kadar) bu tetikleyicilerin hiçbiri beklenmiyor.

## 6. Sonuçlar

**Olumlu**
- Kritik yolda sıfır ek iş. Mevcut 25 bin satırlık Embassy kodu ve 12 modül etkilenmez.
- Olgun ve denetlenmiş bir kütüphane (RLP, tx imzalama, ABI). Kendi yazdığımız kripto/kodlama hatası riski yok.
- Tezde savunulabilir: "Copyleft bağımlılık bilinçli, kapsamı sınırlı ve uyum kuralları CI'da denetleniyor."

**Olumsuz**
- NFR-I6 değişiyor. Tezde gerekçesiyle yazılmalı (bu ADR).
- Kapalı kaynak ticari dağıtım ileride ek iş gerektirir (§5).

## 7. Belge güncellemeleri

| Belge | Yer | Değişiklik |
|---|---|---|
| RAD | NFR-I6 | §4'teki revize metin |
| RAD | NFR-L4 (açık kaynak lisans uyumu) | THIRD_PARTY_NOTICES ve image içi lisans dosyaları |
| SDD | Tablo 9 (hazır bileşenler) | go-ethereum satırı: "LGPL-3.0, named exception per ADR-K03" |
| SDD | 2.x tasarım kararları | Bu ADR'ye atıf |
| Plan | F-FND-06, F-CHN-03, §14 R15 | Güncellendi |

*Not: Bu ADR bir mühendislik kararıdır, hukuki görüş değildir. Ticari dağıtım öncesinde lisans uyumu bir hukukçuyla teyit edilmelidir.*
