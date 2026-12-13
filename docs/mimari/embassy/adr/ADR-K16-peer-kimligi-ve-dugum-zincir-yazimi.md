# ADR-K16 — Peer istek kimliği düğüm cüzdanıyla; düğüm zincire kendi kasasından yazar

```
Durum      : KABUL EDİLDİ — 1 Aralık 2026 (S0 varsayılan kuralı: K04–K14 gibi, ekip itirazı
             gelmediği için önerilen karar geçerli sayıldı — F-FND-09 §6; kod bu karara göre
             yazıldı)
Kayıt      : Furkan Berk (kayda geçiren). Ekip itiraz ederse ADR güncellenir, karar yeniden açılır.
İlgili     : plan §6.4, §7; ADR-K01, ADR-K02, ADR-K10; docs/mimari/rfc/zincir-federasyonu.md
Etkilenen  : shared/pkg/embassyfed, mcpbase-service cmd/mcpbase (node_fed.go, node_audit.go, node_chain.go)
```

## 1. Bağlam

Plan §6.4 peer isteklerinin Ed25519 ile imzalanmasını ve imza anahtarının "zincirdeki kayıttan" doğrulanmasını istiyor. EmbassyRegistry v2 ise yalnız düğüm cüzdan adresini (secp256k1), X25519 şifreleme anahtarını, blob uç noktasını ve görünen adı tutuyor; zincirde Ed25519 anahtarı yok.

Plan zincir yazımlarını chain-tq (Temporal, tek imzacı) üzerinden tarif ediyor. Kurum düğümünde (mcpbase) ise Temporal yok.

RFC (`zincir-federasyonu.md`) iş yükünü blob'a, iletişimi zincire koymuştu. Bu ADR, ayrı bir peer API kanalı açılmasını yalnız anlaşma mesajlarıyla sınırlı tutar.

## 2. Karar

1. **Peer isteği düğüm cüzdanıyla imzalanır.**
   - İmzanın kapsamı: method, path, ts, nonce ve SHA256(gövde), `\x19Embassy Peer Request v1` önekiyle. Bu önek imzanın işlem ya da EIP-712 onayı olarak yeniden kullanılmasını engeller.
   - Alıcı imzadan adresi kurtarır; `X-Peer-Node` ile eşleşmesini, Registry'de aktif, `keyVersion > 0` ve dondurulmamış olmasını kontrol eder.
   - Ed25519 anahtarı peer kimliği için kullanılmaz; audit dışa aktarımını imzalamaya devam eder (F-STO-09).
2. **Peer API yalnız anlaşma ve eşleştirme mesajları içindir** (`pair.*`, `agreement.*`). İş yükleri blob'da kalır; RFC kararı bu kanal için genişletilmiş olur.
3. **Düğüm zincire kendi kasasıyla yazar.**
   - Kayıt, `proposeAgreement`/`accept`/`reject`/`cancel`/`requestCancellation` ve `anchorAuditHead` işlemleri `Vault.SignTransaction` ile, düğüm sürecinde imzalanır.
   - Officer kararları EIP-712 imzası olarak işleme eklenir; kontrat Registry'ye karşı doğrular (ADR-K02).
   - chain-tq platform tarafında (embassyjobs, chainworker) kalır.
4. **Durum yalnız finalized olaylardan türetilir.** Düğüm, `chaintq` dinleyicisi ve projeksiyonunu kendi veritabanında çalıştırır (ADR-K10); `report_agreements` uzlaştırma ile güncellenir.
5. **İptal semantiği kontratınki.**
   - Kabul öncesi geri çekme `cancelAgreement` ile yapılır (yalnız öneren).
   - Aktif anlaşma, iki tarafın da 14 gün (CANCEL_WINDOW) içinde `requestCancellation` çağırmasıyla iptal olur. Karşı taraf istemezse anlaşma sürer; görev metnindeki "14 gün sonra kendiliğinden iptal" kontratta yoktur.

## 3. Sonuçlar

- Peer kimliği için zincire yeni alan gerekmez; kayıtlı her düğüm, kurulumdan sonra peer API'yi kullanabilir.
- Düğüm cüzdanı yazım ücretini öder; kasa kilitliyken zincir yazımı yapılmaz, outbox'taki peer mesajları bekler.
- Platform ve düğüm iki ayrı imzacıdır. Aynı anahtarı paylaşmazlar, nonce çakışması olmaz.

## 4. Açık işler

- ~~Plan metni (§6.4 Ed25519, §8 F-FED-08 otomatik iptal) bu ADR kabul edilince güncellenir.~~ Güncellendi (2 Ara 2026, EPIC 5 kapanışı). §2.3'ün düğüm için yeni hali ADR-K19 §2.4: düğüm link ve iş yazımlarını da kendi tek imzacı kuyruğundan gönderir, Temporal'sız.
