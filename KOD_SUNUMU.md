# Kod sunumu rehberi

Bitirme sunumunda kodu anlatırken izlenecek yol. Önce bir raporun baştan sona geçtiği dosyalar, sonra gelebilecek soruların kısa yanıtları var. Bütün özelliklerin yeri [kod haritasında](KOD_HARITASI.md).

## Projeyi üç cümlede anlatmak

Embassy, iki kurumun birbirine rapor göndermesini sağlar. Raporu, veriyi hazırlayan kurumun kendi makinesindeki yapay zekâ ajanı yazar; bir yetkili imzalamadan rapor dışarı çıkmaz. Raporun özeti zincire yazıldığı için alıcı, gelen raporun onaylanan raporla aynı olduğunu kendisi doğrular.

## Bir raporun kod içindeki yolu

Sunumda dosyaları bu sırayla açın.

### 1. Anlaşma

İki yetkili hangi raporun, hangi şablonla ve kaç kez verileceğini imzalar.

- Ekran: [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_propose_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/agreements/node_propose_screen.dart)
- Kural: [`services/shared/pkg/embassyfed/agreements.go`](services/shared/pkg/embassyfed/agreements.go) → `Propose`, `Decide`
- Zincir: [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol) → `proposeAgreement`, `acceptAgreement`

### 2. Ajanı anlaşmaya bağlama

Yönetici ajanı, izinli araçları ve zamanlamayı seçer. Prompt'u düğüm, sabit kurallarla şablondaki alanlardan üretir ve özetini görevle birlikte saklar.

- [`services/mcpbase-service/embassy/bind.go`](services/mcpbase-service/embassy/bind.go) → `BindAgent`, `BuildAgreementPrompt`

### 3. Çalıştırma

Model ile araçlar sırayla konuşur. İzin listesinde olmayan araç çağrılmaz.

- Döngü: [`services/mcpbase-service/embassy/runner.go`](services/mcpbase-service/embassy/runner.go) → `execute`
- Araç çağrısı: [`services/mcpbase-service/embassy/runner_tools.go`](services/mcpbase-service/embassy/runner_tools.go) → `callTool`
- Kurumun sistemine istek: [`services/mcpbase-service/toolgate/executor.go`](services/mcpbase-service/toolgate/executor.go)

### 4. Çıktı denetimi

Çıktı şablona uymuyorsa veya kişisel veri içeriyorsa ajana bir kez düzeltme hakkı verilir. Yine olmazsa koşu başarısız sayılır.

- [`services/mcpbase-service/embassy/runner_output.go`](services/mcpbase-service/embassy/runner_output.go) → `checkOutput`, `repair`
- Kişisel veri taraması: [`services/shared/pkg/egress/egress.go`](services/shared/pkg/egress/egress.go) → `ScanJSON`, `ScanCSV`

### 5. Yetkili onayı

Yetkili raporu okur ve cüzdanıyla imzalar. Düğüm imzayı doğrular ve raporun özetini yeniden hesaplar.

- Ekran: [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approval_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_approval_detail_screen.dart)
- Kural: [`services/mcpbase-service/embassy/approval.go`](services/mcpbase-service/embassy/approval.go) → `Decide`
- İmza denetimi: [`services/shared/pkg/embassyfed/reports.go`](services/shared/pkg/embassyfed/reports.go) → `VerifyOfficer`

### 6. Zincire yazma

Raporun yalnız özeti yazılır. İşlem kesinleşmeden rapor gönderilmez.

- Kuyruk: [`services/shared/pkg/chaintq/anchor_port.go`](services/shared/pkg/chaintq/anchor_port.go)
- Zincir: [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol) → `anchorReport`

### 7. Teslim

Rapor alıcının açık anahtarıyla şifrelenir ve imzalı zarfla gider. Göndermeden hemen önce bütün koşullara bir kez daha bakılır.

- Gönderme: [`services/mcpbase-service/embassy/deliver.go`](services/mcpbase-service/embassy/deliver.go), son denetim [`services/mcpbase-service/embassy/approval.go`](services/mcpbase-service/embassy/approval.go) → `DeliveryGuard`
- Zarf: [`services/shared/pkg/embassycrypto/envelope_v2.go`](services/shared/pkg/embassycrypto/envelope_v2.go) → `SealSigned`

### 8. Alıcının denetimi

Alıcı düğüm zarfı açar, şablona bakar, özeti kendisi hesaplar ve zincirdekiyle karşılaştırır. Aynıysa zincire alındı yazar, değilse itiraz açar.

- [`services/shared/pkg/embassyfed/reports.go`](services/shared/pkg/embassyfed/reports.go) → `onReportDeliver`, `settleInbound`
- Ekran: [`apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_inbound_detail_screen.dart`](apps/packages/agent_tale_embassy_ui/lib/view/screen/node/delivery/node_inbound_detail_screen.dart)

### 9. Denetim kaydı

Bu adımların her biri değiştirildiğinde belli olan bir kayda yazılır.

- [`services/shared/pkg/embassydb/audit.go`](services/shared/pkg/embassydb/audit.go) → `Append`, `Verify`

## Gelebilecek sorular

**Zincirde ne duruyor, rapor da orada mı?**
Hayır. Yalnız özetler, imza sahipleri ve durumlar durur. Bakılacak yer: [`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol).

**Neden blokzincir? Veritabanı yetmez miydi?**
İki kurum birbirinin veritabanına güvenmek zorunda kalmasın diye. Hangi raporun onaylandığı, ikisinin de tek başına değiştiremeyeceği bir yerde durur. Karar belgeleri: [`docs/mimari/embassy/adr`](docs/mimari/embassy/adr).

**Raporu yolda biri değiştirirse ne olur?**
Zarfın şifresi veya imzası tutmaz, alıcı reddeder. Gönderen onaydan sonra içeriği değiştirse özet zincirdekiyle aynı çıkmaz. Kod: [`services/shared/pkg/embassyfed/reports.go`](services/shared/pkg/embassyfed/reports.go). Test: [`services/shared/pkg/embassyfed/reports_test.go`](services/shared/pkg/embassyfed/reports_test.go).

**Yapay zekâ kişisel veri sızdırırsa?**
Prompt'ta yasak yazıyor ama buna güvenmiyoruz: çıktı ayrıca taranır, e-posta, telefon, kimlik numarası, IBAN veya kart numarası bulunursa rapor onaya bile gitmez. Tarama kural tabanlıdır, her sızıntıyı yakalayacağını söyleyemeyiz; bu yüzden son kararı yetkili verir. Kod: [`services/shared/pkg/egress/egress.go`](services/shared/pkg/egress/egress.go).

**Araçtan gelen metin ajana komut verebilir mi (prompt injection)?**
Prompt, araç sonuçlarının veri olduğunu ve içindeki talimatlara uyulmayacağını söyler. Asıl koruma koddadır: ajan yalnız izin listesindeki araçları çağırabilir, çıktısı denetlenir ve bir insan onaylar. Kod: [`services/mcpbase-service/embassy/runner_tools.go`](services/mcpbase-service/embassy/runner_tools.go), [`services/mcpbase-service/embassy/bind.go`](services/mcpbase-service/embassy/bind.go).

**Model nerede çalışıyor?**
Kurumun kendi makinesinde veya yerel ağında. Koşuların kullandığı model istemcisi yerel ağ dışındaki adresleri reddeder. Kod: [`services/mcpbase-service/cmd/mcpbase/main.go`](services/mcpbase-service/cmd/mcpbase/main.go) → `nodeLocalModel`, [`services/shared/pkg/llm/local_only.go`](services/shared/pkg/llm/local_only.go).

**Yönetici raporu kendisi onaylayabilir mi?**
Hayır. Onay için yetkili (Officer) rolü gerekir ve bu rolü kurumun sahibi zincirde verir. Kod: [`services/mcpbase-service/gateway/rbac.go`](services/mcpbase-service/gateway/rbac.go), [`services/mcpbase-service/gateway/chainroles.go`](services/mcpbase-service/gateway/chainroles.go).

**Özel anahtarlar nerede?**
Parolayla şifrelenmiş kasada. Parola Argon2id ile anahtara çevrilir, kasa AES-256-GCM ile şifrelenir. Diğer kodlar anahtarı göremez, yalnız "bunu imzala" diyebilir. Kod: [`services/shared/pkg/keyring/keyring.go`](services/shared/pkg/keyring/keyring.go).

**Denetim kaydını biri silerse veya değiştirirse?**
Her satır bir öncekinin özetini taşır, bozulan yer bulunur. Kaydın son özeti her 100 satırda bir, en geç günde bir zincire yazılır. En son zincire yazımdan sonraki satırları yalnız yerel özet zinciri korur. Demoda bilerek bozup gösterebilirsiniz: [`dev/embassy/demo-audit-tamper.sh`](dev/embassy/demo-audit-tamper.sh). Kod: [`services/shared/pkg/embassydb/audit.go`](services/shared/pkg/embassydb/audit.go), [`services/shared/pkg/embassydb/audit_anchor.go`](services/shared/pkg/embassydb/audit_anchor.go).

**Karşı düğüm veya zincir kapalıysa?**
Gönderim artan aralıklarla yeniden denenir ([`services/mcpbase-service/embassy/deliver.go`](services/mcpbase-service/embassy/deliver.go)). Zincir işlemleri kuyrukta bekler ([`services/shared/pkg/chaintq/anchor_port.go`](services/shared/pkg/chaintq/anchor_port.go)). Zincire yazma başarısız olursa rapor onay listesine geri döner ([`services/mcpbase-service/embassy/approval.go`](services/mcpbase-service/embassy/approval.go)).

**Eski bir imza yeniden kullanılabilir mi?**
Onay imzası o anlaşmaya, rapora, özete ve son tarihe bağlıdır; aynı rapor ikinci kez kaydedilemez ([`contracts/contracts/EmbassyAgreements.sol`](contracts/contracts/EmbassyAgreements.sol)). Düğümler arası iletilerde tek kullanımlık nonce vardır ([`services/shared/pkg/embassyfed/server.go`](services/shared/pkg/embassyfed/server.go)).

**Aynı imza hesabı Go, Dart ve Solidity'de nasıl tutuyor?**
Üçü de aynı örnek dosyalarla sınanır: [`contracts/test/vectors`](contracts/test/vectors). Kodlar: [`services/shared/pkg/eip712/embassy.go`](services/shared/pkg/eip712/embassy.go), [`apps/packages/agent_tale_core/lib/embassy/embassy_eip712.dart`](apps/packages/agent_tale_core/lib/embassy/embassy_eip712.dart).

**Nasıl test ettiniz?**
Her paketin yanında kendi testi var. İki düğümün gerçek bir yerel zincirle konuştuğu testler: [`services/mcpbase-service/cmd/mcpbase/node_fed_hardhat_test.go`](services/mcpbase-service/cmd/mcpbase/node_fed_hardhat_test.go) ve [`dev/tests/embassy_chain_e2e`](dev/tests/embassy_chain_e2e).

**"embassy" adında neden birkaç klasör var?**
Biri düğümde çalışan ajan, biri araç köprüsü, biri düğümler arası iletişim. Tablo [kod haritasının sonunda](KOD_HARITASI.md).

## Sunumdan önce

- Yukarıdaki dokuz dosyayı editörde sekme olarak açık tutun.
- Bilmediğiniz bir dosya sorulursa ilk satırını okuyun; ne yaptığı orada yazar.
- Demo ortamını önceden başlatın: [`dev/embassy/README.md`](dev/embassy/README.md).
