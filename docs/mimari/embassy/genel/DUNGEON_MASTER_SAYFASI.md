# Embassy’de Dungeon Master sayfası

Düğüm panelinde kenar çubuğundan (dar ekranda üstteki sekmelerden) **Dungeon Master**’ı açın. (Üst çubuktaki sohbet aynı adı taşır ama ayrıdır; [onun rehberi](DUNGEON_MASTER.md).) Hedefinizi yazın; düğümün kendi modeli rollerden oluşan bir ekip ve plan önerir. Aynı sayfa Agent Tale’in Embassy bölümünde de vardır. Dört rol de açabilir.

## Kullanım

- İlk mesajda hedef belirsizse Dungeon Master tek bir soru sorar. Seçeneklerden birine basın, **Geç** deyin veya yanıtı yazın.
- Öneri 2–4 rol, adımlar, riskler ve başarı ölçütleri içerir. **Çalışma** görünümü bunları tek sayfada toplar. **Yeniden öner** aynı hedef için başka bir ekip ister.
- **Ekiple konuş** her üyeden yanıt alır. Yazma alanının üstündeki şeritten tek bir üyeyi de seçebilirsiniz. Bütün yanıtlar tek model çağrısında üretilir.
- Sohbetler aranabilir, sabitlenebilir, yeniden adlandırılabilir, bir projeye taşınabilir ve silinebilir. Projenin talimatları o projedeki her sohbette modele gönderilir. Proje silinince sohbetleri kalır.
- Bu sayfa yalnız öneri verir. Düğümde iş başlatmaz, araç çağırmaz. Düğüm işlemleri için üst çubuktaki [Dungeon Master sohbeti](DUNGEON_MASTER.md) kullanılır.

## Platformdaki Dungeon Master’dan farkı

Ekip mağaza ajanlarından değil karakter türlerinden (wizard, strategist, oracle, guardian, artisan, bard, scholar, merchant) kurulur. Bu yüzden Değiştir, fiyat, koleksiyon ve Party düğmeleri yoktur. Agent Tale’e istek gitmez; iki taraftaki sohbetler birbirine taşınmaz.

## Veri

- Sohbetler ve projeler düğüm veritabanında `embassy_gm_*` tablolarında, cüzdana bağlı ve düz metin olarak durur ([şema](schema.md)). Düğüm yedeğine girerler. Başka bir cüzdanın kaydı “bulunamadı” döner.
- Parola, anahtar veya jeton gibi görünen metin kabul edilmez. Bu süzgeç üst çubuktaki sohbetle ortaktır ve her gizli bilgiyi yakalayamaz.
- Tur yalnız model kullanılabilir bir yanıt verdiğinde kaydedilir. Hata olursa yazdığınız metin alana geri gelir. Model iki denemede de kullanılabilir yanıt vermezse `LLM_BAD_ANSWER` döner; neden düğüm günlüğünde `dungeon master: unusable model answer` satırındadır, sohbet metni yazılmaz.
- Denetim kaydına yalnız `DUNGEON_MASTER_TURN` olayı (ad değişikliğinden önceki kayıtlarda eski olay adı durur), sohbet kimliği ve hedef yazılır. Metin yazılmaz.
- Sınırlar cüzdan başına 200 sohbet ve 50 proje, sohbet başına 200 mesaj, mesaj başına 2.000 karakterdir. Aynı cüzdanın aynı anda tek turu yürür.

## Model

[Sohbetin model ayarları](DUNGEON_MASTER.md#düğüm-ayarları) burada da geçerlidir. Model yoksa sayfa açılır ve eski sohbetler okunur; gönderme kapalıdır ve nedeni yazar. Bir tur en çok 85 saniye bekler.

[OpenAPI](api.yaml): `/api/v1/dungeon-master/{sessions,turns,projects}`. Ad değişikliğinden önceki `/api/v1/guild-master/` adresleri de çalışır.
