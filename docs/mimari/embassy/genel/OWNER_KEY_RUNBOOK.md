# Embassy Owner Key Backup & Recovery Runbook

> Referanslar: `docs/embassy/adr/ADR-K01-kimlik-modeli.md`, `docs/embassy/adr/ADR-K02-officer-kaydi-eip712.md`, `docs/embassy/EMBASSY_NIHAI_PLAN.md` §8 (**F-UI-20**, Risk #6).

## 1. Neden Owner Cüzdanı Kritiktir?

Embassy v2 kimlik modelinde üç ayrı anahtar bulunur:

- **Owner** (kurumun dış soğuk / donanım cüzdanı): Gas ödemez, yalnızca `EmbassyRegistry v2` üzerinde `RegisterNode`, `SetOfficer` ve `FreezeNode` EIP-712 mesajlarını imzalar.
- **Operator** (düğümün kendi sıcak cüzdanı): `KeyringVault` içinde saklanır, tüm zincir işlemlerini ve gas ücretini öder; tek başına Officer ekleyemez veya düğümü donduramaz.
- **Officer** (kurum yetkili cüzdanları): Anlaşma teklif/kabul/iptal ve rapor onaylarını (`EmbassyAgreements`) EIP-712 ile imzalar; gas ödemez.

`EmbassyRegistry.sol` üzerinde `ownerOf[node]` ilk `register(...)` anında bağlanır ve değiştirilemez. **Owner anahtarı kaybedilirse:**
- Yeni Officer eklenemez veya mevcut bir Officer çıkarılamaz (`setOfficer`).
- Operator anahtarı ele geçirildiğinde acil dondurma (`freezeNode`) imzalanamaz.

## 2. Owner Anahtarı Saklama ve Yedekleme Prosedürü

1. **Donanım cüzdanı tercih edin**: Üretim ortamında Owner adresi tek bir tarayıcı uzantısında değil, donanım cüzdanı (Ledger / Trezor) veya kurumsal soğuk cüzdan üzerinde oluşturulmalıdır.
2. **Ayrım kuralı**: Owner cüzdanı **asla** düğümün Operator adresi (`STATE_DIR/node/keyring.vault`) veya günlük çalışan sunucu ortam değişkenleri (`EMBASSY_*`) ile aynı makinede saklanmaz.
3. **Çevrimdışı kurtarma yedeği (2-of-2 fiziksel ayrım)**:
   - Kurtarma ifadesi (BIP-39 12/24 kelime) dijital ekran görüntüsü / bulut notu olmadan iki ayrı fiziksel kasada (ör. kurum kasası + yetkili yönetici kasası) metal/kağıt ortamda saklanır.
   - Yedek doğrulaması: ilk düğüm kaydından (`RegisterNode`) **önce**, ikinci bir çevrimdışı cihazda adres türetimi yapılarak `ownerAddr` eşleşmesi doğrulanır.
4. **Ağ hazırlığı (gas gerekmez)**:
   - Owner ve Officer cüzdanlarında MON bakiyesi gerekmez; yalnızca EIP-712 domain zinciriyle eşleşmek için **Monad Testnet (Chain ID `10143`)** ağı eklenir (Kurulum, Giriş ve Ayarlar → Yetkiler ekranlarındaki *"Monad Testnet'i cüzdana ekle"* düğmesiyle tek tıkla eklenebilir; Yetkiler'de düğme yalnız Owner'a ve cüzdan başka ağdayken görünür).

## 3. Rutin Officer Ekleme / Çıkarma (İki Kişilik Akış)

1. **Admin (Operator)** Ayarlar → Yetkiler (`/settings?tab=roles`) bölümünden **Yetkili öner** düğmesine basar, açılan pencerede aday cüzdanı girip **Öneriyi gönder** der (veya mevcut aktif Yetkili satırında **Çıkarmayı öner** aksiyonunu çalıştırır). Öneri düğümde `awaiting_owner_sig` durumunda bekler ve `OFFICER_CHANGE_PROPOSED` denetim kaydı yazılır.
2. **Owner** kendi cüzdanıyla düğüme bağlanıp Ayarlar → Yetkiler bölümünde bekleyen öneride **İncele ve imzala** düğmesine basar.
3. İmza öncesi özet penceresinde **Kim (Owner) · Ne (Officer ekle/çıkar + adres) · Hedef düğüm** ile cihazda yeniden hesaplanan EIP-712 özeti (`Digest matches the node`) doğrulanır ve `eth_signTypedData_v4` ile imzalanır.
4. Düğüm Operatör cüzdanı `EmbassyRegistry.setOfficer(...)` işlemini zincire gönderir (`OFFICER_CHANGE_SUBMITTED`, durum `pending_chain`). Kesinleşmiş blokta `OfficerSet` olayı işlendiğinde yeni rol aktifleşir.

## 4. Acil Düğüm Dondurma (`FreezeNode`) ve Kurtarma

Operator anahtarının sızdığından veya düğüm sunucusunun ele geçirildiğinden şüphelenildiğinde:

1. **Owner**, Ayarlar → Yetkiler bölümünün en altındaki **Acil durum** satırında **Düğümü dondur** düğmesine basar, çift onay (`FREEZE`) verip `FreezeNode(node, nonce, deadline)` EIP-712 mesajını imzalar.
   - Düğüm sunucusu çevrimdışı veya düşmanca ise Owner'ın `FreezeNode` imzası herhangi bir güvenilir üçüncü taraf (ör. bir eş düğüm veya ayrı bir CLI) tarafından `EmbassyRegistry.freezeNode(node, deadline, ownerSig)` ile zincire iletilebilir (ADR-K01 §2.4).
2. `NodeFrozen` olayı kesinleştiğinde eski düğüm kalıcı olarak pasifleşir (`active = false`, `frozen = true`); yeni anlaşma, rapor sabitleme ve teslimat kabul edilmez.
3. **Kurtarma (ADR-K01 §2.5)**:
   - Operatör dondurmayı geri alamaz; kurtarma her zaman Owner cüzdanının yetkisini gerektirir.
   - PoC `EmbassyRegistry v2` üzerinde dondurma kalıcıdır: temiz bir düğüm sunucusunda yeni `KeyringVault` (yeni Operator anahtarı) oluşturulur, Owner cüzdanı yeni düğüm için `RegisterNode` imzalar ve ardından eş bağlantıları ile Officer yetkileri yeniden tanımlanır.

## 5. Owner Cüzdanı Kaybedilirse Ne Yapılır?

- Eski düğüm üzerinde artık `setOfficer` veya `freezeNode` imzalanamaz.
- Operatör mevcut düğümde `deregister()` çağırarak düğümü dizinden pasife alabilir, tüm eş düğümlerden pairing iptali (`revoke`) istenir ve yeni bir kurumsal Owner cüzdanı + yeni Operator anahtarıyla sıfırdan düğüm kaydı yapılır.
- Bu nedenle **Bölüm 2'deki yedekleme doğrulaması düğüm kaydı öncesinde zorunlu kontrol noktasıdır.**
