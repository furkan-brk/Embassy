# Embassy RAD diyagramları

`RAD_Agent_Tale_Embassy.docx` içindeki Figure 2–15 ve federasyon için eklenen Figure 4a, 6a, 10a–10b, 12a–12b, 15a şekillerinin kaynakları. Use case diyagramları yalnız High öncelikli use case'leri çizer.
Üretilen PNG'ler repoda tutulmaz; kaynaklardan yeniden üretilir.

| Tür | Şekiller | Kaynak | Araç |
|---|---|---|---|
| Use case (yalnız High) | 2, 3, 4, 4a | `ucd.py` | Python + matplotlib (çizgi kesişimini önlemek için sabit ızgara) |
| Durum (elle yerleşim) | 11, 12a | `stated.py` | Python + matplotlib |
| Karar akışı | 15a | `flowd.py` | Python + matplotlib |
| Sınıf | 5, 6, 6a | `fig05…`, `fig06…`, `fig06a…` `.puml` | PlantUML + Graphviz |
| Sequence | 7, 8, 9, 10, 10a, 10b | `fig07…` `fig10b….puml` | PlantUML |
| Durum (otomatik) | 12, 12b | `fig12-…`, `fig12b-….puml` | PlantUML + Graphviz |
| Activity | 13, 14, 15 | `fig13…` `fig15….puml` | PlantUML + Graphviz |

Ortak stil: `style.puml` (PlantUML) ve her `.py` dosyasının başındaki renk sabitleri (aynı palet: `#D9E2F3` dolgu, `#44546A` çizgi).

## Yeniden üretim

```bash
# Python şekilleri (çıktı: <dizin>/fig*.png, 300 dpi)
python ucd.py out/uc
python stated.py out/st
python flowd.py out/fl

# PlantUML şekilleri (plantuml.jar ve Graphviz gerekir; GRAPHVIZ_DOT dot yolunu göstermeli)
java -DPLANTUML_LIMIT_SIZE=16384 -jar plantuml.jar -tpng -charset UTF-8 -o out/pu fig*.puml
```

Bağımlılıklar: Python 3 + matplotlib, Java, Graphviz, `plantuml.jar` (≥ 1.2026).
