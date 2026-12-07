# ADR-K15 — Demo ve PoC yerel modeli: Phi-3.5-mini; Llama-3.1-8B isteğe bağlı

```
Durum      : KABUL EDİLDİ — 1 Aralık 2026 (S0 varsayılan kuralı: K04–K14 gibi, ekip itirazı
             gelmediği için önerilen karar geçerli sayıldı — F-FND-09 §6; kod bu karara göre
             yazıldı)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §3.5, §16.3 (EMBASSY_LLM_MODEL), F-EXE-01, F-FND-08, ADR-K09, ADR-K12
Etkilenen  : dev/embassy/local-ai/, dev/deployment/targets/compose/components/{ollama,embassy-node-b}.yaml
```

## 1. Bağlam

Plan örnek yapılandırmada `llama3.1:8b` yazıyor (§16.3). İki düğümlü demo ise baştan beri `phi-3.5-mini` ile kuruldu:
- `dev/embassy/local-ai` ya host'taki Microsoft Foundry Local'a köprü kurar ya da container'da Ollama `phi3.5`'i çeker.
- Araç çağrısı için phi'ye özel bir Modelfile şablonu ekler.

Karar verilmesi gereken: demo ve PoC hangi modelle koşar.

## 2. Seçenekler

| | Seçenek | Artı | Eksi |
|---|---|---|---|
| A | Phi-3.5-mini (3,8B) | Ağırlık ~2,2 GB, 8 GB RAM'li dizüstünde çalışır; Foundry Local köprüsü indirmeden kullanır; araç çağrısı şablonu hazır ve duman testi var (`smoke-local-ai.sh`) | Uzun JSON çıktılarında 8B'den zayıf; onarım turu (F-EXE-07) daha sık gerekebilir |
| B | Llama-3.1-8B | Yapılandırılmış çıktı ve araç kullanımı daha güçlü | ~4,7 GB ağırlık, 16 GB RAM önerilir; ekip makinelerinde ve CI'da bellek sınırına takılır (bu oturumda Docker build'i bile bellek baskısıyla durduruldu) |

## 3. Karar

**A — varsayılan Phi-3.5-mini.** Llama-3.1-8B, `EMBASSY_LLM_MODEL` + `OLLAMA_PULL_MODEL` ile isteğe bağlı kalır.

## 4. Sonuçlar ve açık işler

- Demo ve PoC ölçümleri (F-EXE-03 tur süresi, F-EXE-05 şema uyumu) Phi-3.5-mini ile raporlanır.
- **Llama yolu henüz çalışır değil.** `entrypoint.sh` yalnız phi'nin sohbet şablonuyla araç destekli Modelfile üretiyor. `OLLAMA_PULL_MODEL=llama3.1:8b` vermek tek başına yetmez; Llama için ayrı şablon (ya da Ollama'nın yerleşik llama3.1 araç şablonu) ve bir duman testi gerekir. Ayrı iş.
- Plan §16.3'teki örnek değer (`llama3.1:8b`) bu ADR kabul edilince `phi-3.5-mini` olarak düzeltilir.
- **Araç çağırmayan koşu koruması (2026-12-07).** Küçük bir yerel model araç çağırmadan "bildiğini" yazabilir. İzin listesi olan bir anlaşma koşusu hiç araç çağırmadan biterse koşu `failed` olur, neden `no_tool_call`, katalog kodu `NO_TOOL_CALL` (`mcpbase-service/embassy/runner.go`). Bu çıktı onaya ve teslime gitmez. Anlaşmasız platform koşuları etkilenmez. Phi ile Llama arasında araç çağırma oranı ölçümü yapılmadı; ayrı iş.
