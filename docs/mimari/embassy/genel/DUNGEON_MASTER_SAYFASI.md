# Embassy’de Dungeon Master sayfası

Düğüm panelinde kenar çubuğundan (dar ekranda üstteki sekmelerden) **Dungeon Master**’ı açın. (Üst çubuktaki sohbet aynı adı taşır ama ayrıdır; [onun rehberi](DUNGEON_MASTER.md).) Hedefinizi yazın; düğümün kendi modeli rollerden oluşan bir ekip ve plan önerir. Aynı sayfa Agent Tale’in Embassy bölümünde de vardır. Dört rol de açabilir.

## Kullanım

- İlk mesajda hedef belirsizse Dungeon Master tek bir soru sorar. Seçeneklerden birine basın, **Geç** deyin veya yanıtı yazın.
- Öneri 2–4 rol, her adımın sorumlusu, riskler ve başarı ölçütleri içerir ve sohbetin içinde durur. **Planı değiştir** ile konuşarak düzeltin. **Yeniden öner** aynı hedef için başka bir ekip ister.
- Yazma alanındaki **Kime** menüsü mesajı Dungeon Master’a, bütün ekibe veya tek bir üyeye gönderir. Bütün yanıtlar tek model çağrısında üretilir.
- Sohbetler aranabilir, sabitlenebilir, yeniden adlandırılabilir, bir projeye taşınabilir ve silinebilir. Projenin talimatları o projedeki her sohbette modele gönderilir. Proje silinince sohbetleri kalır.

## Plan ve Work

- **Plan** ekibi ve planı kurar. Hiçbir araç çalıştırmaz.
- **Work’te başlat** planı adım adım yürütür. Her adımı sorumlu üye ayrı bir model çağrısıyla yapar; düğümdeki kayıtları sizin cüzdanınızın yetkileriyle okur.
- Üye düğümde bir şey değiştirmek isterse (örneğin şablon kaydetmek) adım onay bekler. **Onayla ve uygula** demeden hiçbir şey uygulanmaz; **Düzenle** ile alanları değiştirebilir, **Reddet** ile geçebilirsiniz. Karardan sonra ekip sıradaki adıma geçer.
- **Durdur**, sayfayı kapatmak veya başka sohbete geçmek çalışmayı bitirir. Biten adımlar kalır, yarım adım kaydedilmez; **Devam et** kaldığı yerden sürdürür.
- Work’teyken Dungeon Master’a yazılan soru planı değiştirmez. Plan değişirse biten adımların sonuçları sohbette mesaj olarak kalır.
- Bir adım en çok 8 okuma yapar ve 5 dakika sürer.
- Şablon önerisi onaya sunulmadan önce düğümün kendi kurallarıyla denetlenir. Kayıtlı şablonlar önce okunur, eksik örnek satır sütunlardan üretilir. Daha önce onaylanıp yapılan değişiklik bir daha önerilmez.
- Üye yalnız sohbette veya okuduğu kayıtlarda geçen kimlikleri kullanabilir. Dört kez geçersiz istek yaparsa eylemleri kapanır ve adımı yazıyla bitirir.
- Küçük model, yapılmamış bir iş için “gönderildi” yazabilir. Adımda uygulanan değişiklik yoksa panel sonucun altına “Bu adım düğümde bir şey değiştirmedi.” yazar.

## Olayları izlemek

Yanıt hazırlanırken olanlar sohbette satır satır görünür: çağrılan üye, modelin düşünmesi, okunan kayıt ve istenen onay. Satıra basınca ayrıntısı açılır. Yanıt bitince olaylar “2 ajan, 5 araç, 42 sn” gibi tek satıra toplanır ve sohbetle birlikte saklanır.

- Düşünme yalnız model gerçekten gönderirse görünür. `EMBASSY_LLM_REASONING_EFFORT=none` olan düğümde görünmez. Yalnız Work’te açmak için `EMBASSY_LLM_WORK_REASONING_EFFORT=low` verin; düşünmeyle yanıt alınamazsa adım düşünmesiz sürer. `qwen3.5:4b` ile RTX 5050 üzerinde ölçtük (2027-01-01): kapalıyken 2–4 adımlık bütün plan 19–30 sn, `low` ile tek adım 79 sn. Bu yüzden varsayılan kapalıdır.
- Parola, anahtar veya jeton gibi görünen düşünme metni gösterilmez ve saklanmaz. Okunan kayıtlar üst çubuktaki sohbetle aynı süzgeçten geçer; uzun yanıtlar kısaltılır.
- Durdurulan veya hata veren adımın olayları saklanmaz.

## Platformdaki Dungeon Master’dan farkı

Ekip mağaza ajanlarından değil karakter türlerinden (wizard, strategist, oracle, guardian, artisan, bard, scholar, merchant) kurulur. Bu yüzden Değiştir, fiyat, koleksiyon ve Party düğmeleri yoktur. Agent Tale’e istek gitmez; iki taraftaki sohbetler birbirine taşınmaz.

## Veri

- Sohbetler ve projeler düğüm veritabanında `embassy_gm_*` tablolarında, cüzdana bağlı ve düz metin olarak durur ([şema](schema.md)). Düğüm yedeğine girerler. Başka bir cüzdanın kaydı “bulunamadı” döner.
- Parola, anahtar veya jeton gibi görünen metin kabul edilmez. Bu süzgeç üst çubuktaki sohbetle ortaktır ve her gizli bilgiyi yakalayamaz.
- Tur yalnız model kullanılabilir bir yanıt verdiğinde kaydedilir. Hata olursa yazdığınız metin alana geri gelir. Model iki denemede de kullanılabilir yanıt vermezse `LLM_BAD_ANSWER` döner; neden düğüm günlüğünde `dungeon master: unusable model answer` satırındadır, sohbet metni yazılmaz.
- Denetim kaydına `DUNGEON_MASTER_TURN` (ad değişikliğinden önceki kayıtlarda eski olay adı durur), `DUNGEON_MASTER_STEP` ve `DUNGEON_MASTER_DECISION` olayları; sohbet kimliği, hedef veya adım, araç adları ve karar yazılır. Metin ve araç alanları yazılmaz.
- Sınırlar cüzdan başına 200 sohbet ve 50 proje, sohbet başına 200 mesaj, mesaj başına 2.000 karakterdir. Aynı cüzdanın aynı anda tek turu yürür.

## Model

[Sohbetin model ayarları](DUNGEON_MASTER.md#düğüm-ayarları) burada da geçerlidir. Model yoksa sayfa açılır ve eski sohbetler okunur; gönderme kapalıdır ve nedeni yazar. Bir tur en çok 85 saniye, bir Work adımı en çok 5 dakika bekler.

[OpenAPI](api.yaml): `/api/v1/dungeon-master/{sessions,turns,projects}`. `turns`, `Accept: text/event-stream` ile çağrılırsa olayları `activity`, son yanıtı `result` olayıyla gönderir; başlık yoksa eskisi gibi tek JSON döner. Ad değişikliğinden önceki `/api/v1/guild-master/` adresleri de çalışır.
