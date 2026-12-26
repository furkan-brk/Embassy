# Kaynak belgeler

Tez teslimindeki iki belgenin repo kopyası. Kod bu belgelere göre yazılır;
fark varsa farkın gerekçesi koddaki ilgili README'de yazılıdır.

| Dosya | İçerik | Koddaki karşılığı |
|---|---|---|
| `SDD_Embassy_v3.pdf` | İlk teslim edilen System Design Document (Clean v3). Bölüm 4: 22 alt sistem arayüzü, Tablo 13–35 | `services/shared/pkg/embassyports` (`sdd_test.go` metot kümelerini kilitler; sapmalar `README.md` "SDD'den sapmalar") |
| `SDD_Embassy_v4.docx`, `.pdf` | SDD'nin koda göre güncel hali (26 Aralık 2026). Mobil onay uygulaması yok; veri saklama, arayüz tabloları ve şekiller bugünkü kodu anlatır | `../genel/RAD_SDD_UYUM.md` |
| `RAD_Agent_Tale_Embassy_v3.docx`, `.pdf` | RAD'ın koda göre güncel hali (26 Aralık 2026), değişiklik izi yok. Mobil uygulama gereksinimleri (FR-H6, FR-W3, SCN-10) çıkarıldı, kalan kodlar aynı | `../genel/RAD_SDD_UYUM.md` |
| `Thesis_Agent_Tale_Embassy.docx`, `.pdf` | Bitirme tezi (İngilizce), okul şablonunda | Ölçümler 5. bölümde |
| `RAD_Agent_Tale_Embassy.docx` | Requirements Analysis Document: FR/NFR/UC kodları | Plan `../EMBASSY_NIHAI_PLAN.md` ve ClickUp görevlerindeki FR/NFR kodları |
| `RAD_Agent_Tale_Embassy_v2.docx` | RAD'ın koda göre güncellenmiş önerisi (24 Aralık 2026). Yerini v3 aldı | `../genel/RAD_SDD_UYUM.md` |
| `RAD_Agent_Tale_Embassy_v2_izli.docx` | Aynı öneri, Word değişiklik izleriyle | `../genel/RAD_SDD_DEGISIKLIKLER.md` |

Belgeler değişirse yeni sürüm aynı adla buraya konur ve `embassyports`
karşılaştırması yeniden yapılır.
