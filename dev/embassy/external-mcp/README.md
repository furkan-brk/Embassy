# Embassy’yi Codex ve Claude ile kullanma

Bu kurulum Windows’ta Codex, Claude Code ve Claude Desktop için ayrı `embassy` bağlantıları oluşturur. Test düğümünün adı `embassy-mcp-local`. Mevcut B demosunun verilerine, cüzdanlarına veya ağlarına bağlanmaz.

## Kurulmuş düğüme cüzdan ekleme

Docker Desktop çalışırken depo kökünde PowerShell açın. Örnekteki adresi kendi **herkese açık test cüzdanı adresinizle** değiştirin.

```powershell
.\dev\embassy\external-mcp\local.ps1 -Wallet '0x...' -SkipBuild -SkipInstall
```

Bu komut yerel Operator adresini değiştirir. Otuz günlük cihaz eşleştirmeleri ve veritabanı korunur. Cüzdanın özel anahtarını veya kurtarma kelimelerini paylaşmayın.

1. Cüzdana Hardhat ağını ekleyin. RPC adresi `http://127.0.0.1:18545`, zincir kimliği `31337`, simge `ETH`. Yalnızca test hesabı kullanın.
2. [Yerel panelde kurulumu açın](http://127.0.0.1:18443/setup). Düğüm kaydı henüz tamamlanmadıysa ad girin, yerel blob adresini koruyun, Owner cüzdanını bağlayın ve kayıt özetini inceleyip imzalayın. İşlem ücretini yerel test bakiyesiyle düğüm öder.
3. Panelde oturum açın. Rapor içeriği ve rapor kararları için Owner, Ayarlar’dan ilgili cüzdana Officer rolü vermeli ve kayıt zincirde kesinleşmelidir. Operator rolü tek başına rapor içeriği açmaz.
4. İstemciyi tamamen kapatıp yeniden açın. Yeni bir sohbette **Embassy için embassy_connect aracını çağır, bağlantıyı ve kodu göster** yazın.
5. Bağlantıya tıklayın. İstemci adı ve kod eşleşiyorsa erişim kapsamını ve izin vereceğiniz kurum araçlarını seçin. Cüzdanınızla erişim iletisini imzalayın. Her istemciyi ayrı ayrı eşleştirin.
6. Araç listesi en geç 15 saniyede yenilenir. Eski listeyi tutan istemcilerde MCP bağlantısını yenileyin veya yeni sohbet açın.

**Örnekler**

- “Embassy düğümünün sağlık durumunu kontrol et.”
- “get_stock ile stokları sorgula.” İlk eşleştirmede bu aracı seçin.
- “Onay bekleyen raporları getir ve seçtiğim raporu incele.”
- “Bu anlaşmayı kabul etmek için imza bağlantısı oluştur. Sonra embassy_operation_status ile kontrol et.”

İmzalı işlemler ve ek panel onayı gerektiren değişiklikler, on dakikalık tek kullanımlık inceleme bağlantısı döndürür. Bağlantıyı açmak işlemi yürütmez. Oturumun daha önce bitmesi durumunda yeni istek oluşturun. İşlem durumu panelden gelir. Zincir kesinleşmesi için ilgili kaydı ayrıca sorgulayın.

## Yetkiler ve gizlilik

[Profil → Dış MCP bağlantıları](http://127.0.0.1:18443/external) üzerinden izinleri değiştirebilir veya bağlantıyı iptal edebilirsiniz. Eşleştirme 30 gün saklanır. Erişim en fazla 8 saat açıktır. Yenilemek için tekrar `embassy_connect` kullanın. Panelden çıkış açık MCP erişimini iptal etmez.

Onaylanan bilgiler dış istemciye ve kullandığı model sağlayıcısına ulaşabilir. Kurumun veri çıkış kurallarına uygun izinler verin. Seçilen kurum araçları yazma işlemleri dahil doğrudan çalışabilir. Kapalı ve confidential araçlar sunulmaz. Araç şeması veya veri sınıfı değişince izni yeniden seçin. Test düğümü sentetik WMS verileri ve yerleşik deneme modeli kullanır.

## Sıfırdan kurulum ve test

Windows PowerShell, Python 3.11+, Docker Desktop (Linux containers), Go 1.25+, Flutter, Node.js 20+, Codex CLI, Claude Code ve Claude Desktop gerekir. Depo kökünde çalıştırın.

```powershell
.\dev\embassy\external-mcp\local.ps1
python dev/embassy/external-mcp/verify.py
```

Kurucu, kullanıcı ayarlarını tarihli `.pre-embassy-*` dosyalarına yedekler. Yerel köprü ve CA, kullanıcıya ait LocalAppData altındaki Embassy/MCP dizinine kurulur. Cihaz kimlikleri kullanıcıya özel DPAPI ile korunur. Test düğümünün parolaları yerel `build/mcp-local/local.env` dosyasındadır. Bu dosyayı, sertifika anahtarlarını ve ayar yedeklerini paylaşmayın.

`verify.py` üç kayıtlı STDIO komutunun açılışını, araç listesini ve bağlantı isteğini sınar. `node dev/embassy/external-mcp/check-local.cjs` yalnızca bu test ortamında düğüm ve paneli yeniden başlatarak geçici Operator ile gerçek WMS sorgusunu, reddi ve iptali doğrular.

Hardhat zinciri bellektedir. Zincir konteynerini yeniden başlatırsanız mevcut veritabanı ve kasa eski kayıtları hatırlayabilir. Düğüm ve paneli yenilemek için `-SkipBuild -SkipInstall` kullanın. Canlı bir ortama bu test profilini kurmayın.

## Sunucu

`EMBASSY_EXTERNAL_MCP=true` yalnızca özel TLS dinleyicisinde `POST /external/mcp` adresini açar. Bu anahtar varsayılan olarak kapalıdır. Yerel portlar yalnızca loopback üzerinden yayınlanır. Sunucu PostgreSQL, TLS, panel ve migration 0017 gerektirir. Panelin cüzdan doğrulamalı işlemleri `POST /api/v1/external-mcp` üzerinden yürür. Dış istemciye panel JWT’si, yönetim anahtarı veya cüzdan imzası verilmez.

## Canlı Node B’ye bağlanma

Node B bu bilgisayarda çalışır. Test düğümü yerine ona bağlanmak için:

1. Node B’nin ayar dosyasına `EMBASSY_B_EXTERNAL_MCP=true` yazın ve yalnız `embassy-node-b` konteynerini yeniden oluşturun. Kasa kilitlenir, panelden yeniden açın.
2. Panelde **Profil → Dış MCP bağlantıları** sayfasını açın ve **Windows için indir** düğmesine basın. İnen dosyayı bir kez açın. Program kendini ve düğümün sertifikasını LocalAppData altındaki Embassy/MCP dizinine kurar.
3. Aynı sayfadaki komutu PowerShell’e yapıştırın. Bilgisayarda eski bir `embassy` kaydı varsa önce `claude mcp remove --scope user embassy` çalıştırın.
4. Uygulamayı yeniden açın, sohbette `embassy_connect` aracını çağırın ve gelen bağlantıda izinleri seçip imzalayın.

Sayfadaki düğüm adresi `EMBASSY_EXTERNAL_MCP_NODE` ayarından gelir. Ayar boşsa sayfa, bu düğüme böyle bağlanılamayacağını söyler. Sertifika indirilen dosyanın içindedir; `--ca` yalnız başka bir sertifika kullanmak için gerekir. Program imzalı olmadığından Windows uyarı verebilir.

`--node` yalnız yerel adres kabul eder. `--panel` yerel adres veya HTTPS adresi alır, yalnız inceleme bağlantılarında kullanılır. `/external/mcp` internetten açılmaz. `local.ps1` komutunu `-SkipInstall` olmadan çalıştırmak `embassy` kaydını yeniden test düğümüne çevirir.
