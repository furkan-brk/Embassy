# Kullanıcı ve kurulum denemeleri (SC-10, SC-12)

| Dosya | Görevi |
| --- | --- |
| `formlar.pdf` | Görev kâğıdı, anket, iki gözlem formu (yazdırılır; kaynağı `formlar.html`) |
| `start.ps1` | Bir katılımcının oturumunu sıfırdan açar |
| `anket-sablonu.csv` | Yanıtların girileceği tablo |
| `puanla.py` | SUS puanını ve işlem sayılarını hesaplar |
| `sonuclar/` | Oturum kayıtları (`K1.json`, ...) ve `anket.csv` |

## Kullanıcı denemesi (SC-10)

**Hedef:** Karar başına en çok 3 işlem, SUS ortalaması en az 70, en az 5 katılımcı. Katılımcılar projede çalışmamış olmalı.

### Bir kez yapılacak hazırlık

1. Etik izin gerekip gerekmediğini danışmanınıza sorun.
2. Docker gerekmez. Go 1.25, Node.js 20 ve Flutter kurulu olmalı.
3. Chrome'da **ayrı bir profil** açın ve MetaMask kurun. Kendi cüzdanınızı bu profile eklemeyin.
4. MetaMask'e bu test hesabını içe aktarın. Hardhat'in herkesçe bilinen 19 numaralı hesabıdır, gerçek para için kullanmayın:
   `0xdf57089febbacf7ba0bc227dafbffa9fc08a93fdc68e1e42411a14efcf23656e`
5. Bir oturum açın (aşağıda) ve MetaMask'e ağı ekleyin: RPC `http://127.0.0.1:18611`, zincir kimliği `31337`, simge `ETH`.
6. Kendiniz bir deneme yapın: `-Participant deneme`. Bu kaydı sonuçlara katmayın.

### Her katılımcı için (yaklaşık 20 dakika)

1. Depo kökünde: `.\dev\embassy\usability\start.ps1 -Participant K1`
2. `http://localhost:18443` adresini açın, test cüzdanıyla **siz** giriş yapın. Panel dilini Türkçe yapın ve **Onaylar** sayfasında bırakın. Sayfayı yenilemeyin; yenilenince oturum kapanır ve yeniden giriş gerekir.
3. Görev kâğıdını verin. Gözlem formunu doldurun; yol göstermeyin.
4. Anketi verin.
5. PowerShell penceresinde Enter'a basın. Kararlar `sonuclar/K1.json` dosyasına yazılır.

Her oturum yeni bir zincir ve yeni düğümlerle başlar; bütün katılımcılar aynı iki raporu görür. Taslaklar sabit metindir, model çalışmaz. MetaMask yeni oturumda işlem sayacı uyarısı verirse Ayarlar > Gelişmiş > "Etkinlik ve nonce verilerini temizle" kullanın.

### Sonuç

`anket-sablonu.csv` dosyasını `sonuclar/anket.csv` olarak kopyalayıp doldurun, sonra:

```powershell
python dev/embassy/usability/puanla.py dev/embassy/usability/sonuclar/anket.csv
```

İşlem sayısı kuralı gözlem formunda yazar ve denemeden önce sabitlendi; sonuçlara bakıp değiştirmeyin.

**Bilinen durum (31 Aralık 2026 denemesi):** Bu kurala göre en kısa onay 3 işlemdir (raporu aç, Onayla, Cüzdanla imzala). En kısa ret ise 4 işlemdir (raporu aç, Reddet, gerekçeden sonra yeniden Reddet, Cüzdanla imzala). Panel değişmezse "en çok 3 işlem" hedefi ret için tutmaz. Cüzdan penceresindeki onay her ikisinde de bir adım daha ekler.

## Başkasının kurulumu (SC-12)

**Hedef:** Projeyi tanımayan bir kişi, yalnız README ile iki düğümü 60 dakikada kurar.

1. Docker Desktop, Go 1.25 ve Flutter kurulu, başka bir bilgisayar kullanın. Kişiye yalnız depo adresini verin.
2. Kişi ana [README](../../../README.md) içindeki "Hızlı başlangıç" adımlarını izler.
3. `formlar.pdf` dosyasının son sayfasını doldurun. İndirme süresi toplama dahildir, ayrıca da yazılır. Verilen her yardımı not edin.
4. Depodaki README güncel olmalı: aşağıdaki düzeltmeler GitHub'a gönderilmeden bu denemeyi yapmayın.

**Ön deneme (31 Aralık 2026, geliştirme bilgisayarı, SC-12 sonucu değildir):** Temiz bir kopyada README adımları izlendi; iki düğüm 2 dk 41 sn'de açıldı. Go ve Docker temel imajları önceden inmişti ve internetten model indirmesi sürüyordu, yani yeni bir bilgisayarda süre daha uzun olur. Panel, tarayıcı sertifikayı tanımadığı için düğüme bağlanamadı; README'ye bu adım, Windows sertifika komutu, sağlık kontrolü ve durdurma komutu eklendi.
