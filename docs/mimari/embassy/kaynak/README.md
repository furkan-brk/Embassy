# Kaynak belgeler

Tez teslimindeki iki belgenin repo kopyası. Kod bu belgelere göre yazılır;
fark varsa farkın gerekçesi koddaki ilgili README'de yazılıdır.

| Dosya | İçerik | Koddaki karşılığı |
|---|---|---|
| `SDD_Embassy_v3.pdf` | İlk teslim edilen System Design Document (Clean v3). Bölüm 4: 22 alt sistem arayüzü, Tablo 13–35 | `services/shared/pkg/embassyports` (`sdd_test.go` metot kümelerini kilitler; sapmalar `README.md` "SDD'den sapmalar") |
| `SDD_Embassy_v4.docx`, `.pdf` | SDD'nin savunma hazırlığıyla koda göre güncel hali (27 Aralık 2026, rev `fc491a27` + P0/P1). FR-D4, FR-U4, FR-U1, NFR-X8, FR-D6, FR-W5, NFR-K2, FR-N7/N8 RTM, gerçek RBAC ve TLS 1.2 min/1.3 tercihli bilgileri içerir | `../genel/RAD_SDD_UYUM.md`, `../savunma/` |
| `RAD_Agent_Tale_Embassy_v3.docx`, `.pdf` | RAD'ın savunma hazırlığıyla koda göre güncel hali (27 Aralık 2026, rev `fc491a27` + P0/P1). FR-D4 altın cümlesi, UC-15, WMS 4 OpenAPI operasyonu (`seed=20261124`), FR-U4/U1, FR-W5, FR-F5 ve genişletilmiş tablo sütunları | `../genel/RAD_SDD_UYUM.md`, `../savunma/` |
| `Thesis_Agent_Tale_Embassy.docx`, `.pdf` | Bitirme tezi (İngilizce), okul şablonunda; savunma güncellemesi (27 Aralık 2026): 204 Hardhat testi, SC-6 (1.000 kayıt, 150/150, 10.56 ms), NFR-P4 (165.08 ms), FR-D4 ve dürüst kanıt durumları | `../savunma/KANIT_MATRISI.md` |
| `RAD_Agent_Tale_Embassy.docx` | Requirements Analysis Document: FR/NFR/UC kodları | Plan `../EMBASSY_NIHAI_PLAN.md` ve ClickUp görevlerindeki FR/NFR kodları |
| `RAD_Agent_Tale_Embassy_v2.docx` | RAD'ın koda göre güncellenmiş önerisi (24 Aralık 2026). Yerini v3 aldı | `../genel/RAD_SDD_UYUM.md` |
| `RAD_Agent_Tale_Embassy_v2_izli.docx` | Aynı öneri, Word değişiklik izleriyle | `../genel/RAD_SDD_DEGISIKLIKLER.md` |

Belgeler değişirse yeni sürüm aynı adla buraya konur ve `embassyports`
karşılaştırması yeniden yapılır.
