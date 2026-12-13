# Kapanış Raporu — #15 Kurumlar arası iletişim için iki akıllı kontrat (rehber + iş kutusu)

| Alan | Değer |
|---|---|
| ClickUp | `z8tj1hfzy1` · Ana görev E9 (`z8tj1hfzxf`) |
| Tarih | 2026-10-11 |
| Sürüm | v3.98 |
| Durum | **Kod tamam; Monad testnet deploy ve testnet smoke yapılmadı** (fonlu cüzdan bekleniyor). Görev tamamlandı olarak kapatılmamalı. |
| Dayanak | `docs/mimari/rfc/zincir-federasyonu.md` §3, §3.4, §12.1 |

## Özet

#0.2 ADR'sindeki iki kontrat yazıldı, test edildi ve iki bağımsız güvenlik incelemesinden geçirildi. `shared/pkg/chain` içine, aynı anahtarla
imza atan tüm istemcilerin nonce'u tek yerden sıraladığı ortak bir imzalayıcı ve iki kontratın Go istemcileri eklendi.
Hiçbir servise bağlanmadı (#16/#17).

## Kabul kriterleri

| Kriter | Durum |
|---|---|
| `EmbassyRegistry` + `EmbassyJobs` (ADR §3) | ✅ |
| Hardhat testleri, `npm test` yeşil | ✅ 141 test |
| Deploy betiği (`deploy.js` benzeri) | ✅ `deploy-embassy.js` (yalnız iki kontrat, `deployments.json`'a birleştirir) |
| `shared/pkg/chain` Go istemcileri + birim testleri | ✅ |
| Bağımsız güvenlik gözden geçirmesi | ✅ ajan incelemesi (kontrat + Go) + Slither; bulgular düzeltildi. Harici insan denetimi mainnet kararına kalır |
| Monad testnet'e deploy | ❌ **yapılmadı** |

## Kontratlar

- Ortak: `Ownable2Step`, yalnız yeni taahhütleri kesen `Pausable`, `renounceOwnership` her zaman revert, custom error, sabit pragma `0.8.24`, `ReentrancyGuard` yok.
- **EmbassyRegistry:** düğüm kaydı (X25519 anahtar, blob uç noktası, kurum adı); `keyVersion` hiç sıfırlanmaz; kontrol baytları reddedilir.
- **EmbassyJobs:** ikili yönlü link (öner / kabul / karşı öneri / geri çekme / ret / ek yetki / revoke), kabulde beklenen kapsam hash'i (`ScopeMismatch` ile front-run koruması),
  4 slotluk iş kaydı, gönderen-nonce `jobId`, revoke işaretçisi (eski iş diriltilemez).
- Ölçüm: `EmbassyJobs` 105/105 satır, 80/80 dal; `EmbassyRegistry` 54/54 satır, 38/38 dal. Slither'da Embassy bulgusu yok.
- Gas (en kötü durum): `register` 413.997 · `updateEndpoint` 274.334 · `createJob` 132.967 · `revokeLink` 62.982 · `acceptJob` 46.810 · `completeJob` 56.058.

## Go tarafı

- **Ortak `txSigner`** (`send.go`): nonce = max(yerel, RPC bekleyen). Düşen işlem 30 sn sonra RPC nonce'una geri döner. Kilit bağlam iptaline duyarlı, RPC çağrıları
  15 sn zaman aşımlı, HTTP istemcisi 30 sn. Belirsiz gönderimde `ErrSendAmbiguous`. RPC adresi hata mesajlarında maskeli. İmzalayıcı anahtarı yazdırmaz.
- **İstemciler:** 17 yazma metodu, her yazımdan önce `eth_call` ön simülasyonu, tipli revert hataları (`errors.Is/As`), 15 olay çözümleyici (sözleşme adresi ve `Removed` kontrollü),
  `ComputeJobID`, `ScopeHash` (+ `ScopeHashStrict`), `RevokedAtVersion`.
- **Gas sabitleri** = ölçüm × 1.25; ölçüm kayarsa kırılan test var.
- **Config:** `EMBASSY_REGISTRY_ADDRESS`, `EMBASSY_JOBS_ADDRESS` (boşsa istemci kurulmaz; imza anahtarı mevcut `REGISTRY_PRIVATE_KEY`).

## İncelemeler ve düzeltmeler

| İnceleme | Önemli bulgular | Sonuç |
|---|---|---|
| ADR (v3.97) | Link kabulünde front-run, `keyVersion` sıfırlanması, onay şifre çözülmeden önce, blob↔iş bağı, Temporal geçmişinde düz veri | ADR'ye işlendi |
| Kontrat kodu | Eski iş diriltme, geri çekilemeyen teklifler, `renounceOwnership` | düzeltildi, test eklendi |
| Go kodu | Düşen işlemde kalıcı nonce boşluğu (yüksek), kilidin ağ çağrıları boyunca tutulması (yüksek), belirsiz gönderim, RPC adresi sızıntısı, sahte olay | düzeltildi, test eklendi |

## Doğrulama (bu oturumda gerçekten koşulanlar)

- `cd contracts && npx hardhat test` → 141 geçti. `npm run coverage && npm run coverage:check` → geçti.
- `cd services/shared && go vet ./... && go test ./pkg/chain/... -count=1` → geçti.
- `go build ./... && go vet ./...` → agent, aipipeline, assistant, auth, core, guild, lore, mcpbase, mcpbridge, monolith, workspace temiz (masabasi kapsam dışı).
- Yerel Hardhat ağında `deploy:embassy:local` + `smoke:embassy:local` (register → link → iş → tamamlama, `finalized` blokta olay okuma) → geçti.

## Koşulmadı / açık

| Madde | Neden / sonraki adım |
|---|---|
| Monad testnet deploy | Fonlu `DEPLOYER_PRIVATE_KEY` gerekiyor. Komut: `cd contracts && npm ci && npm run deploy:embassy` |
| Testnet smoke | İkinci fonlu cüzdan (`SMOKE_SECOND_PRIVATE_KEY`) gerekiyor; yoksa yalnız salt-okunur doğrulama yapılır |
| Go `-race` | Docker kapalı, makinede C derleyicisi yok. `docker run --rm -v C:/Projeler/Agent-Tale/services:/src -w /src/shared golang:1.25 go test ./pkg/chain/... -race` |
| Gas sabitlerinin Monad'da doğrulanması | Monad gas limitine göre ücretlendirir ve bazı işlem kodlarını farklı fiyatlar; deploy sonrası `eth_estimateGas` ile kontrol, gerekirse sabitler güncellenir |
| ClickUp kapanış yorumu | Günlük MCP çağrı sınırı dolmuştu; görev testnet deploy'a kadar açık kalacak |

## Bilinen sınırlar ve sonraki görevler

- Nonce sıralaması yalnız süreç içi; mikroservis modunda aynı anahtarlı farklı süreçler hâlâ yarışabilir → **#8** (`chain-tq`).
- Eski `deploy.js` yeniden çalıştırılırsa `deployments.json` baştan yazılır ve Embassy adreslerini düşürür (betik değiştirilmedi).
- Alıcının ek yetkisi (grant) yeniden müzakerede korunur; belgelendi, davranış değişikliği istenirse küçük bir kontrat değişikliği gerekir.
- Blob uç noktasının `https`/SSRF kontrolü zincirde değil, çeken tarafta (`netguard`) → **#16/#17**.
- Düğüm tarafı notları (#17/#19): link başına otomatik ret sınırı ve eşik sonrası otomatik `revoke`; `keyCompromised` sürümlü işleri `reject(6)` ile kapat; arayüzde kurum adı tek başına güvenilir gösterilmez.
- Önceden var olan, bu iş kapsamı dışı: `AgentRegistry.sol` için Slither'da 3 orta bulgu; `credits_test.go` / `registry_test.go` CRLF satır sonları.

## Değişen dosyalar (özet)

| Alan | Dosyalar |
|---|---|
| Kontratlar | `contracts/contracts/{IEmbassyRegistry,EmbassyRegistry,EmbassyJobs}.sol` |
| Testler/vektörler | `contracts/test/Embassy*.test.js`, `helpers/embassy.js`, `vectors/{embassy-vectors,embassy-gas}.json` |
| Betikler/CI | `contracts/scripts/{deploy-embassy,smoke-embassy,check-coverage,measure-embassy-gas}.js`, `.solcover.js`, `package.json`, `.github/workflows/ci.yml` (`contracts-test`) |
| Go | `services/shared/pkg/chain/{send,registry,credits,casebridge}.go`, `embassy_{registry,jobs,events,errors}.go`, testler, `pkg/config/config.go` |
| Dokümanlar | ADR (§3.4, §12.1), `GENEL_MIMARI.md`, vault (`EmbassyRegistry`, `EmbassyJobs`, MOC'lar), `COMMANDS.md`, `ARCHITECTURE.md`, playbook `contracts.md`, `SPRINT_HISTORY.md` v3.98, `CLAUDE.md`, `shared/SERVICE.md` |
