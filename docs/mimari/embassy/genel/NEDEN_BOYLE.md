# Embassy ekranları: neden böyle?

Sunumda sorulabilecek tasarım soruları ve kısa cevapları. Üç sayfa: Araçlar, İşler, çalıştırma ayrıntısı.

## Araçlar

- **Sayfa neden katalogla açılıyor?** Servis nadiren eklenir, izinlere sık bakılır. İçe aktarma formu **Servis içe aktar** düğmesiyle açılır.
- **Erişim anahtarı neden her satırda?** İzin araç başına verilir. Kapalı araç çağrılamaz.
- **Veri sınıfı ne işe yarıyor?** Aracın döndürdüğü verinin hassasiyetini belirtir. Gizli sınıftaki araç bir göreve bağlanırken önerilmez.
- **"Bağlantıyı kaldır" neden kırmızı değil?** Günlük iş değildir, sayfanın ana eylemi gibi durmamalı. Onay penceresi yine çıkar.

## İşler

- **Satırda neden tek ana düğme var?** Görevin sıradaki adımını gösterir: Denemeyi başlat, Yeniden dene veya Şimdi çalıştır. Çalışırken düğme yoktur; raporun yolu ve canlı ilerleme aynı panelde görünür.
- **Neden önce deneme?** Ajan, aracı ve modeli gerçek rapor göndermeden önce bir kez sınanır. Deneme raporu kimseye gitmez, bu yüzden onay da sorulmaz.
- **Görev neden silinebiliyor?** Denemesi geçmiş bir görev varken aynı anlaşma yeniden bağlanırsa ikinci görev açılır. Yalnız bu düğümde bağlanan görev silinir. Süren çalıştırması veya onay bekleyen raporu varsa silinmez. Geçmişi ve denetim kaydı kalır.
- **Zamanlama neden 11.00?** Sunucu `0 8 * * *` ifadesini UTC'ye göre işletir; Türkiye'de 11.00 eder. Ekran izleyenin yerel saatini yazar. Cümleye çevrilemeyen ifadeler "UTC" notuyla ham kalır.
- **İstem ve sınırlar neden kapalı?** Her gün değişmezler. Dondurulmuş istem, izinli araçlar ve tur sınırı **Ayrıntılar** altında.
- **Talep eden düğümde neden Görevler yok?** O düğüm rapor üretmez, ister. Çalıştırma sağlayan düğümde olur, sonuç Teslimat'a gelir.

## Çalıştırma ayrıntısı

- **Neden iki sütun?** Solda raporun hangi adımda olduğu, sağda raporun kendisi: "Nerede?" ve "Ne diyor?" soruları bir arada.
- **Hash değerleri nerede?** **Teknik ayrıntılar** altında; hiçbiri silinmedi. Zincir işlemi raporun yolunda bağlantı olarak görünür.
- **Alan adları neden farklı yazılıyor?** `rapor_tarihi` ekranda "Rapor tarihi" olur. İmzalanan veri değişmez, bu yüzden "Onerilen" gibi adlara Türkçe harf eklenmez.
