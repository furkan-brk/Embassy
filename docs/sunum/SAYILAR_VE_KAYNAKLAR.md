# Poster ve sunum: sayılar, kaynaklar, rapor farkları

Sayfa numaraları Downloads klasöründeki PDF'lerin sayfa sırasıdır. Tezde basılı numara bundan 7 eksiktir (PDF 44 = basılı 37).

## Sayılar

| Sayı | Nerede | Tez (PDF) | Yeni ölçüm (tezden sonra) |
| --- | --- | --- | --- |
| 20 / 20 tam koşu | poster, slayt 11 | s. 44, Tablo 5.7 | `logs/sc1_sc2_sc3_sc5_flows.jsonl` |
| 0 / 12 onaysız teslimat | poster, slayt 11 | s. 44 | otomatik testler (SC-4) |
| 13 / 13 rapor, 4 arıza | poster, slayt 11 | s. 44 | `logs/sc8_faults.jsonl` |
| 150 / 150 denetim kaydı değişikliği | poster, slayt 11 | s. 44 | `logs/sc6_and_nfrp4.log` |
| 191 kontrat testi | slayt 11 | s. 44 | 204 = 191 + 13 vektör testi |
| 1,42 / 1,43 / 2,14 s ve 18,4 / 52,5 / 77,0 s | slayt 7 | s. 42, Tablo 5.4 | yok |
| Gerçek modelle 1,5–2 dakika | poster, slayt 7 ve 11 | s. 44 | yok |
| Yaklaşım karşılaştırması | slayt 4 | s. 14, Tablo 2.1 | yok; Embassy sütunu bizim değerlendirmemiz |
| 24 gizli talimat, 1 yasak araç denemesi | poster, slayt 8 | **yok** | `logs/prompt_injection_qwen35_9b.jsonl` |

`logs/` klasörü: `docs/mimari/embassy/savunma-kayitlari/`.

## Tezde olmayan, sonradan eklenenler

Jüri raporda arar ve bulamazsa: "Bunlar tez tesliminden sonra eklendi."

- Kaynak veri için yalnız `SELECT` yetkili veritabanı kullanıcısı
- Belgenin ağsız sandbox'ta üretilmesi
- 24 metinlik prompt injection deneyi (tez s. 41 ve 46 bunu yapılmamış sayıyor)

## Raporlarda düzeltilmesi gerekenler

| Rapor | Sayfa | Sorun | Öneri |
| --- | --- | --- | --- |
| Tez | 45 | "Seven of the twelve success criteria were met" | Repodaki 27 Aralık sürümü bu ifadeyi kaldırdı. Hangi sürüm teslim edildiyse jüriye onu söyleyin. |
| Tez | 36 | Bulut model bağdaştırıcısı "exists" | Kodda ayarı var, düğüm yalnız yerel modeli kabul ediyor. "Gelecek çalışma" olmalı. |
| SDD | 4 ve 15 | s. 4 bulut bağdaştırıcısı "exists", s. 15 "Future work" diyor | s. 15 doğru |
| Tez / SDD | 41 / 48 | Tez, partner düğümler için hatalı giriş kilidinin olmadığını söylüyor; SDD ve RAD (s. 37) var diyor | Kodda artık var; tez cümlesi eski |
| Tez | 36 | Varsayılan model "Phi-3.5-mini" | Ayarın adı bu, indirilen model `qwen2.5:1.5b` |
| Tez | 36 | qwen3.5:9b'nin bir kısmı işlemcide çalışıyor | 31 Aralık'ta tamamı ekran kartındaydı (4096 bağlam) |
| Tez | 41 | 10.000 kayıt 0,19 s | Repodaki kayıt 165 ms; ikisi de sınırın çok altında, ayrı ölçümler |
| Tez | 43 | İşaret metinleri "unsuitable" | Yeni koşuda düğümün tanımadığı ikinci bir işaret türü kullanıldı |
| SDD | 1 | Dosya adı v4, sürüm geçmişi 2.0'da bitiyor | Adı ya da geçmişi düzeltin |
| Tez görüntüleri | 23 ve sonrası | Panelde "Embassy Tail" logosu | Poster ve sunumda kırpıldı |

## Yazı tipi

Sunum "Plus Jakarta Sans" kullanır (yatırımcı sunumundaki gibi). Kurulu olmayan bilgisayarda PowerPoint Arial'a benzer bir tip kullanır; yerleşim bozulmuyor, görünüm değişiyor. Sunum bilgisayarına kurun.
