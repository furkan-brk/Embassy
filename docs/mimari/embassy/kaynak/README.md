# Kaynak belgeler

Tez teslimindeki iki belgenin repo kopyası. Kod bu belgelere göre yazılır;
fark varsa farkın gerekçesi koddaki ilgili README'de yazılıdır.

| Dosya | İçerik | Koddaki karşılığı |
|---|---|---|
| `SDD_Embassy_v3.pdf` | System Design Document (Clean v3). Bölüm 4: 22 alt sistem arayüzü, Tablo 13–35 | `services/shared/pkg/embassyports` (`sdd_test.go` metot kümelerini kilitler; sapmalar `README.md` "SDD'den sapmalar") |
| `RAD_Agent_Tale_Embassy.docx` | Requirements Analysis Document: FR/NFR/UC kodları | Plan `../EMBASSY_NIHAI_PLAN.md` ve ClickUp görevlerindeki FR/NFR kodları |

Belgeler değişirse yeni sürüm aynı adla buraya konur ve `embassyports`
karşılaştırması yeniden yapılır.
