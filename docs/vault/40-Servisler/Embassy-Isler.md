---
tip: servis
katman: backend
durum: kod (canlı testnet doğrulaması yok)
etiketler: [servis, backend, federasyon, temporal, e9]
---
# Embassy İşleri (`embassy-jobs-tq`, E9 #17)

> [!info] [[Zincir-Federasyonu]]'nda bir düğümün başka bir düğümdeki tool'u çağırması. Kod:
> `services/embassy-service/embassyjobs/` + `cmd/embassyjobs`. Kurallar: `docs/rfc/zincir-federasyonu.md` §5.
> Veri katmanı: [[Elcilik-Sifreleme-ve-Blob]]. Zincir yazımı: [[Temporal-Orkestrasyon]] `chain-tq`.

## Akış

- **Giden (A):** `JobsService.Submit` → satır + outbox olayı tek transaction'da (çağrı içeriği satırda KEK +
  satır anahtarıyla mühürlü, outbox'ta yalnız id) → relay → `OutboundJobWorkflow`
  (`embassy-job-sub-<row>-<nonce>`): registry oku → payload'ı B'nin güncel anahtarına mühürle → `createJob`
  (`chain-tq`; `StaleKeyVersion`'da bir kez yeniden oku/mühürle) → **çocuk** `OutboundWatchWorkflow`
  (`embassy-job-out-<jobId>`): `accepted` / `rejected` / `cancelled` / `completed` olayları; `completed`'da imzalı
  çekme → hash → çözme → sonuç satırda mühürlü. `EMBASSY_JOB_OPEN_TIMEOUT`'ta hâlâ `Open` ise `cancelJob`;
  kaybederse (B önce kabul etti) beklemeye devam eder. `EMBASSY_JOB_TIMEOUT`'ta yerelde `expired`.
- **Gelen (B):** chainworker Dispatcher'ı `JobCreated(to=self)`'te `InboundJobWorkflow`'u **adıyla** başlatır
  (`embassy-job-in-<jobId>`): link → boyut → rate limit (#19 kancası) → yinelenen blob → iptal anahtar
  (reject 4/3/2/8/6) → imzalı çekme (reject 7) → çözme → kapsam (reject 1) → politika / operatör onayı
  (`embassy-approve` sinyali, reject 5) → `acceptJob` → **finalize `JobAccepted` gelince** çalıştır → sonucu
  A'nın güncel anahtarına mühürle → `completeJob`.

## Kararlar

- **Workflow kimliği:** `jobId` ancak `createJob` makbuzundan sonra kesin; `senderNonce`'tan önceden hesaplamak
  aynı cüzdanın başka bir `createJob`'uyla yarışır ve bir revert'ten sonra kalıcı olarak kayar. Bu yüzden
  ebeveyn `embassy-job-sub-…`, kimlik bilinince çocuk `embassy-job-out-<jobId>` (Dispatcher'ın sinyallediği ad).
- **Olay indeksi:** Dispatcher her olayı önce `embassy_job_events`'e yazar, sonra sinyaller. Çalışmayan workflow'a
  giden sinyal düşer; workflow'lar başta ve her `finalizeRecheck`'te (10 dk) indeksten yetişir. Çocuk başlamadan
  finalize olan olay ve dinleyicinin "indeksledi ama sinyallemedi" çöküşü böyle kaybolmaz.
- **Finalize kabul kapısı:** B tool'u `JobAccepted` sinyali (ya da indeksteki finalize olay) olmadan çalıştırmaz;
  `RunInboundTool` aktivitesi de indekste finalize `accepted` yoksa reddeder. `acceptJob` `JobNotOpen` ile
  dönerse (iptal kazandı) iş `cancelled`, tool hiç çalışmaz.
- **İçerik Temporal'a girmez:** workflow/aktivite girdi-çıktıları yalnız satır id'si, zincir referansları ve kararlar;
  şifre çözme, tool çağrısı ve sonuç yazımı aktivite içinde. Testler gerçek geçmiş JSON'unda gizli işaretçi arar.
- **Anahtarlar:** X25519 keyring bu süreçte, `embassy_node_keys`'te `SealPrivateKey` ile mühürlü (KEK env'de);
  acil rotasyonla imha edilen sürüm "tombstone" satırıyla yeniden başlatmada da reject(6). Cüzdan anahtarı yok:
  `SignBlobFetch` chainworker'da, özeti **kendisi** kurar (genel imza servisi değil).
- **İki dinleyici:** iç iş API'si `:8097` (gateway başlığına güvenir) ve sitelerarası blob uç noktası `:8098` ayrı
  portlarda — yanlış kapsamlı bir edge rotası kimlik atlatmaya dönüşmesin.
- **TTL:** `Sweeper` (10 dk) süresi dolan satır içeriğini crypto-shred eder (satır anahtarını siler), blob'ları
  `EMBASSY_BLOB_TTL` sonrası siler, emekli anahtarları budar.

## Açık

- Canlı Monad testnet / iki gerçek düğüm doğrulaması yok. Gateway (`core-service`) ve APISIX yönlendirmesi yok (#20/#21).
- #18 link yönetimi + onay UI'ı, #19 rate limit/açık iş sınırı (şimdilik `AllowAll`), #20 kayıt/rotasyon UX'i,
  #21 TUI/web gönderim yüzeyi. Agent/Legend/assistant için `JobsService.CallRemote` var, köprü arayüzleri yok.
- `EMBASSY_JOB_TIMEOUT` sonrası gelen "geç sonuç" çekilmez (workflow bitmiştir).

## İlişkiler

[[Embassy-Servisi]] · [[EmbassyJobs]] · [[EmbassyRegistry]] · [[Claim-Check]] · [[Outbox]] · [[Shared-Kutuphanesi]]
