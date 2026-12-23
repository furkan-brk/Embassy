# Embassy’de Dungeon Master

Agent Tale’de Embassy’yi veya bağımsız paneli açın. Düğümde cüzdanınızla oturum açtıktan sonra üst çubuktan **Dungeon Master**’ı seçin. Sohbetin başındaki düğüm adresini, cüzdanı ve rolleri kontrol edin. Terminalde ikinci düğümü seçerseniz sohbet o düğümün oturumuna geçer.

## Kullanım

- “Düğümün durumunu göster” veya “Bekleyen işleri listele” yazın. Sorgu sonuçlarını genişleterek düğümden gelen verileri inceleyin. Modelin özeti hatalı olabilir.
- “peer:12 ve peer:13 teslimatlarını yeniden dene” yazın. Örnekteki kimliklerin yerine kendi teslimat kuyruğunuzdaki kimlikleri kullanın.
- **Düzenle**, **Çıkar** veya **Adım ekle** ile öneriyi değiştirin. **Tüm işlemler** menüsü o anda yetkili olduğunuz sorgu ve işlemleri listeler. Alanları doldurduktan sonra sorguyu çalıştırabilir veya özeti inceleyebilirsiniz. Bu menü model yanıt vermediğinde de kullanılabilir.
- **Onayla ve uygula** aynı düğümde en çok 20 adımı gösterilen sırada başlatır. Cüzdan imzası, Officer kararı ve hassas işlemlere özgü doğrulamalar ayrıca istenir. Hata veya imza iptalinde kalan adımlar başlatılmaz. Önceki adımlar geri alınmaz. Bir sonraki adım henüz oluşmamış bir kimliğe bağlıysa önce kimliğin oluşmasını bekleyip yeni bir öneri başlatın.
- Sohbeti kapatıp açmak açık oturumdaki geçmişi korur. Sayfayı yenilemek, çıkış yapmak, rolü, cüzdanı veya düğümü değiştirmek sohbeti temizler. Parola, erişim anahtarı ve imzaları sohbete yazmayın. Servis kimlik bilgisi gerektiğinde ayrı maskeli alan kullanılır. Rapor önizlemesi istemcide açılır ve model geçmişine eklenmez.

## Düğüm ayarları

İki düğümlü Compose profilini güncel dağıtım dosyalarından yeniden üretin. A için `EMBASSY_A_CHAT_BASE_URL` varsayılanı `http://ollama:11434/v1` olur. Bu ad A ağında ayrı `ollama-a` servisine gider. `EMBASSY_A_PULL_MODEL` indirilen modeli, `EMBASSY_A_CHAT_MODEL` sunulan model adını belirler. Varsayılanlar sırasıyla `qwen2.5:1.5b` ve `phi-3.5-mini` takma adıdır. İlk indirme için ağ erişimi gerekir. A’da `EMBASSY_REQUESTER_ONLY=true` kalır.

B mevcut yerel modelini `EMBASSY_LLM_BASE_URL` ve `EMBASSY_LLM_MODEL` ile kullanır. Yönetilen katalog tanımlıysa `dungeon-chat` amacı ve `chat` yeteneği için yerel bir model tanımlayın. Katalog önceliklidir. Tek başına çalışan düğümde ayrı bir sohbet sunucusu için `EMBASSY_CHAT_BASE_URL`, `EMBASSY_CHAT_MODEL` ve gerekiyorsa sunucu tarafında `EMBASSY_CHAT_API_KEY` kullanın. `EMBASSY_CHAT_DISABLED=true` model bağlantısını kapatır. Bulut modeline otomatik geçiş yoktur.

## API ve denetim

[OpenAPI](api.yaml) sözleşmesindeki `POST /api/v1/assistant/chat` düğüm oturumunu gerektirir. `message` ile sohbet, `catalog: true` ile yetki listesi, `review` ile düzenlenmiş adım doğrulaması yapılır. Bu uç noktadan değişiklik uygulanmaz. Onay sonrasında panel, her işlem için mevcut API yolunu çağırır. Sunucu önerilen işlem adlarını `ASSISTANT_PREVIEW` olarak denetim kaydına ekler. Bu panelin sohbetleri için kalıcı veri deposu yoktur; [Dungeon Master sayfasının](DUNGEON_MASTER_SAYFASI.md) sohbetleri ise düğümde saklanır.
