# Embassy demo provası (15 Ocak 2027, 12 dakika)

Akış [nihai planın](EMBASSY_NIHAI_PLAN.md) 16.4 bölümünden. Her provada son üç sütunu doldurun.
Durum: **hazır**, **düzeltilecek** ya da **videoya kalacak**.

## Sahneler

| Süre | Kim | Ekran | Jüri ne görmeli | Süre / tıklama | Durum |
| --- | --- | --- | --- | --- | --- |
| 00:30 | iki kurum | Genel bakış (A ve B yan yana) | Kurum adları, sayılar, hep açık duran bileşen durumları, son hareketler | | |
| 01:30 | Ayşe (A, Yetkili) | Şablonlar → Yeni anlaşma | Ne imzaladığını söyleyen imza özeti, işlem bağlantısı | | |
| 03:00 | Mehmet (B, Yetkili) | Anlaşmalar → öneri | Koşullar doğrulandı, kabul imzası | | |
| 04:00 | Selin (B, Operatör) | Anlaşma → ajan bağlama | Deneme sürerken "İzle" açık; bitince "Deneme çalıştırması geçti" | | |
| 05:00 | Selin | İşler → Şimdi çalıştır | Görevin panelinde raporun yolu canlı ilerler: geçen süre ve adım; sayfa değişmez | | |
| 06:30 | Mehmet (B, Yetkili) | Onaylar → rapor | En çok üç tıklama, cüzdanda imza | | |
| 07:30 | Ayşe | Teslimat → Gelen | Rapor tablo olarak, zincir kaydı doğrulandı | | |
| 08:30 | | Saldırı 1: rapor kurcalama | Rapor itirazlı | | |
| 09:30 | | Saldırı 2: prompt injection | Araç çağrısı reddedildi | | |
| 10:30 | Denetçi | Saldırı 3: denetim kaydı | "Bozuk kayda git", iki hash alt alta | | |

## Saldırıların tetiklenmesi

- **Denetim kaydı (canlı):** `dev/embassy/demo-audit-tamper.sh break <postgres-konteyneri> <veritabanı>`,
  panelde **Denetim → Bütünlüğü doğrula → Bozuk kayda git**. Ardından aynı betik `restore` ile.
  Geçici bir Postgres 16'da denendi, demo düğümünde henüz denenmedi. Betik yalnız Postgres içindir.
- **Rapor kurcalama ve prompt injection (hazır kayıt):** Depoda bunları demo düğümünde yeniden üreten
  bir betik yok. İlk provada birer kez üretilip kayıtları düğümde bırakılacak, video yedeği alınacak.

## Sunumdan önce

- [ ] B düğümü açık, `https://node-b.agenttale.com.tr/api/v1/health` yanıt veriyor
- [ ] İki düğümde kasa açık (yeniden başlatma kasayı kilitler)
- [ ] A düğümünün görünen adı "NovaRetail" (23 Aralık'ta "NovaRetail panel" idi)
- [ ] Ayşe, Mehmet ve Selin için ayrı cüzdan ve tarayıcı profili, roller zincirde kesinleşmiş
- [ ] Operatör cüzdanlarında yeterli MON
- [ ] B'de model bir kez çalıştırılıp ısıtıldı, onaya hazır yedek bir rapor var
- [ ] İşlem bağlantısı tarayıcıda açılıyor
- [ ] Mehmet'in tarayıcısında MetaMask Monad testnet'te, zilde bekleyen rapor görünüyor
- [ ] Denetim zinciri sağlam (`restore` çalıştırıldı)
- [ ] Yerel Hardhat yedeği ve video aynı bilgisayarda
