# Shared Library

Repodaki **en çok import edilen** Go modülü: tüm GORM modelleri, veritabanı/cache
katmanı, middleware, config çözümü, güvenlik primitifleri (crypto/netguard) ve test
fixture'ları burada yaşar — diğer 10 Go modülünün hepsi buna bağımlı.

## Sahiplik
- Agent: `shared-platform-dev` (`.claude/agents/shared-platform-dev.md`)
- Takım: `backend-core-team` (`.claude/teams/agent-tale/backend-core-team.json`)
- Vault notu: `docs/vault/40-Servisler/Shared-Kutuphanesi.md`

## Hızlı Bilgiler
- Dil: Go 1.25.0
- Modül yolu: `github.com/agenttale/shared`
- go.work'te mi: evet (`services/go.work`, ilk sırada)
- Dosya sayısı: 90 `.go` (74 üretim + 16 test), toplam ~8.274 satır
- Paketler: `pkg/` altında 19 paket + `testutil/`
- Giriş noktası: yok — kütüphane modülü, `cmd/` içermez

**Bağımlılıklar (blast radius):** 10 modül `replace ../shared` ile bağlı —
`agent` · `aipipeline` · `assistant` · `auth` · `gateway` · `guild` · `mcpbase` ·
`mcpbridge` · `workspace` · `monolith`. (Masabaşı artık ayrı repoda, shared'a hiç bağlı olmadı); `image-*-service` Python.

Paket başına tüketici dosya sayısı (shared dışı, `.go` dosyası bazında):

| Paket | Dosya | Paket | Dosya |
|---|---|---|---|
| `pkg/models` | 125 | `pkg/httpserver` | 10 |
| `pkg/database` | 105 | `pkg/netguard` | 9 |
| `pkg/cache` | 35 | `pkg/httputil` | 9 |
| `pkg/safego` | 19 | `pkg/discovery` | 8 |
| `pkg/config` | 19 | `pkg/mcp` | 7 |
| `pkg/search` | 15 | `pkg/imagedeck` | 6 |
| `pkg/middleware` | 15 | `pkg/chain` | 6 |
| `pkg/claude` | 11 | `pkg/temporalclient` | 5 |
| | | `pkg/crypto` | 4 |
| | | `pkg/gamification` / `pkg/circle` | 2 / 2 |

`pkg/models` ve `pkg/database` fiilen "her dosya" demek — bu ikisinde imza
değişikliği tüm backend'i yeniden derletir.

## Sorumluluklar
- **Tüm backend'in GORM modelleri** (`pkg/models`, 42 tablo) ve `testutil`'in
  `AutoMigrate` listesiyle senkron tutulması
- Veritabanı bağlantısı/havuzlama/migration yardımcıları (`pkg/database`) ve
  in-process TTL cache + `DeletePrefix` invalidation (`pkg/cache`)
- Her servisin kullandığı middleware yüzeyi: API key auth, CORS, rate limiting,
  internal/service auth, trusted proxies, log redaksiyonu (`pkg/middleware`)
- Güvenlik primitifleri: AES-GCM envelope şifreleme (`pkg/crypto`), kullanıcı
  girdisi URL'ler için SSRF duvarı (`pkg/netguard`), panic-güvenli goroutine
  (`pkg/safego`)
- Env config + servisler arası URL çözümü (`pkg/config`, `svcDefault()`)
- Ortak istemciler ve alan primitifleri: Claude, Temporal, arama/embedding,
  MCP tipleri, on-chain kredi (`pkg/chain`, `pkg/circle`)
- Transactional outbox: `Emit(tx, …)` + Relay + Temporal başlatıcı
  (`pkg/outbox`, v3.93) — desen: `docs/vault/30-Mimari/Desenler/Outbox.md`
- Test altyapısı: `testutil.NewTestDB(t)` (sqlite in-memory, CGO'suz)

## Komutlar
```bash
cd services/shared && go vet ./...
cd services/shared && go test ./...
cd services/shared && go test ./pkg/netguard/... -run TestCheck -v

# Blast-radius sweep — shared'a dokunan HER değişiklikten sonra zorunlu
cd services && for m in shared *-service; do (cd $m && go vet ./...); done

# Exported sembol değiştirmeden önce tüketicileri say
cd services && grep -rn "<Symbol>" --include=*.go .
```
Bağımlılık değişikliği: bare `go mod tidy` **YASAK** — `go get <paket>@<sürüm>`
kullan, `cloud.google.com/go@v0.115.1` + `google.golang.org/genproto` pinlerinin
durduğunu doğrula, `go.sum`'ı kardeş modüllere kopyala (superset zararsız).

## Denetim Durumu (Audit Status)
**Son denetim**: 2026-08-13 (v3.63 servis denetim turu)

> **2026-10-11 (v3.98, #15)**: `pkg/chain` ortak `txSigner` (aynı anahtarlı tüm istemciler süreç içi tek nonce sırası), EmbassyRegistry/EmbassyJobs istemcileri, olay çözümleyiciler ve tipli revert hataları eklendi; `go vet` + `go test ./pkg/chain/...` temiz, bağlı 11 modül derleniyor. `-race` koşulmadı (Docker kapalı). Süreçler arası nonce yarışı #8'e kalır.

| Kontrol | Sonuç | Not |
|---|---|---|
| `go vet ./...` | ✅ | Temiz (exit 0). `go build ./...` de temiz. |
| `go test ./...` | ✅ | Test dosyası olan 9 paketin hepsi `ok`: chain 21,1s · crypto 10,7s · httpserver 12,5s · imagedeck 11,1s · mcp 12,9s · middleware 29,3s · netguard 11,3s · search 15,2s. 10 paket + `testutil` test dosyası içermiyor (bkz. Bulgular #1). Windows Smart App Control bu turda engellemedi. |
| `go test -race` | ⚠️ koşulmadı | `-race requires cgo; enable cgo by setting CGO_ENABLED=1` — bu makinede cgo/gcc yok. Yarış doğrulaması CI'dan alınmalı. |
| Blast-radius sweep (bağımlı modüller vet temiz) | ✅ | 11/11 PASS: `agent` · `aipipeline` · `assistant` · `auth` · `gateway` · `guild` · `mcpbase` · `mcpbridge` · `workspace` · `monolith`. Tek satır hata çıktısı yok. |
| AutoMigrate listesi models ile senkron | ✅ | **42 model struct / 42 AutoMigrate girişi — birebir.** İki yönlü diff boş: `pkg/models`'ta migrate edilmemiş struct yok, `testutil/db.go`'da karşılığı olmayan giriş yok. |
| Exported sembol değişikliği | ✅ yok | Salt-okunur denetim; hiçbir dosya değiştirilmedi, dolayısıyla kırıcı değişiklik yok. |
| Dependency pin'leri sağlam | ✅ | 10 Go modülünün hepsinde `cloud.google.com/go v0.115.1` ve `google.golang.org/genproto v0.0.0-20260526163538-3dc84a4a5aaa` mevcut ve aynı. |
| `go.sum` kardeş modüllerle senkron | ✅ | `shared/go.sum` 430 satır. Hiçbir modülün go.sum'ında shared'ın kaçırdığı temel bir satır yok; fazlalıklar modül-özel (auth +17, monolith +19, aipipeline/assistant/workspace +2, kalanlar 0) ve beklenen. |
| Güvenlik primitiflerinde negatif test | ⚠️ kısmi | `netguard` (4 test, 3'ü negatif), `crypto` (5 test, 3'ü negatif), `cors` (8, 3 negatif), `api_key_auth` (6, 3 negatif), `strip_wallet_header` (6, 3 negatif) iyi durumda. `ratelimit.go`, `internal_auth.go`, `internal_service_auth.go`, `admin.go`, `trusted_proxies.go` **hiç test edilmiyor**. |
| Senkron `RecordActivity` / async DB yazımı | ✅ | Modülde `RecordActivity` yok. Üretim kodunda yalnız 2 goroutine var: `safego.Go` (amacı bu) ve `search/embedder_pool.go:313` (havuz worker'ı) — ikisi de DB yazan async yol değil. |

## Bilinen Boşluklar / Bulgular

**1. En çok import edilen paketlerin hiç testi yok**
Test dosyası olmayan paketler: `cache` (35 tüketici), `config` (19), `safego` (19),
`httputil` (9), `discovery` (8), `database` (105), `models` (125), `claude` (11),
`temporalclient` (5), `gamification`, `circle`, `testutil`. Yani tüketici sayısına
göre en riskli iki paket (`models`, `database`) ve invalidation semantiği kritik olan
`cache` sıfır kapsamda. Test bulunan 9 paket ise görece az import ediliyor.
Özellikle `cache.DeletePrefix` (Cache-Invalidation deseninin temeli) ve
`config.svcDefault()` (servisler arası URL çözümü, deployment davranışını belirler)
regresyon testi hak ediyor.

**2. `models/agent.go:31` — `CharacterData` jsonb alanının geçerli-JSON zero value'su yok**
```go
CharacterData string `gorm:"column:character_data;type:jsonb" json:"character_data"`
```
Diğer **bütün** jsonb alanları `not null;default:'…'` taşıyor
(`dungeonmaster.go:22` `default:'[]'`, `:29` `default:'null'`, `workspace.go:49,50`
`default:'[]'`, `:104` `default:'[]'`). Bu alan tek istisna. Go zero value `""`,
PostgreSQL'de jsonb'ye yazılınca **SQLSTATE 22P02**; sqlite testutil yolu bunu kabul
ettiği için testler yakalamaz — bu tam olarak v3.32'de yaşanan sınıf.
Kodda savunma var ama delik dolu:
- `agent-service/agent/service.go:1277-1278` `""` → `"{}"` düzeltmesi yapıyor (iyi)
- `service.go:910-913` `charData` `"{}"` ile başlıyor **ama** AI istemcisi boş string
  dönerse üzerine yazıyor: `charData = charResult.CharacterData` (`charErr == nil &&
  charResult != nil` kontrolü içeriğin boş olmadığını garanti etmiyor)
- `service.go:1607` klonlama `original.CharacterData`'yı olduğu gibi kopyalıyor —
  legacy satırda `""` ise yeniden yazılır

Doğru çözüm shared tarafında: tag'i `type:jsonb;not null;default:'{}'` yapmak. Additive
bir değişiklik, ancak canlıda mevcut NULL/boş satırlar için migration gerektirir —
bu yüzden bu denetimde uygulanmadı.

**3. `netguard.guardedClient()` — özel RoundTripper'da sertleştirme sessizce düşüyor**
`netguard.go:138-145`: transport `*http.Transport`'a type-assert edilemiyorsa (yani
çağıran auth/retry sarmalayıcı bir `RoundTripper` geçmişse) ve `nil` de değilse, `ok`
`false` kalır. Bu durumda **`Proxy = nil` ve DNS-rebinding'e karşı IP'ye sabitleyen
`DialContext` hiç kurulmaz** — geriye yalnız `CheckRedirect` kalır. Hata dönmez, log
düşmez; koruma sessizce zayıflar.
Bugün aktif bir açık değil: tüm çağrı yerleri ya `nil` ya da düz `*http.Client` geçiyor
(`mcpbase/discover/engine.go:185`, `mcpbase/introspect.go:207`,
`mcpbridge/executor.go:114`, `mcpbridge/service.go:226`,
`workspace/legend_service.go:712,722`). Ancak bu bir sarmalayıcı eklendiği gün fark
edilmeden kaybolacak bir koruma — en azından fail-closed davranmalı.

**4. `netguard.isBlockedIP()` — IPv6 tarafı yalnız `fc00::/7` kapsıyor**
`netguard.go:229-230`. IPv4-mapped adresler (`::ffff:10.0.0.1`) `To4()` sayesinde
zaten kapsanıyor, `::1` de `IsLoopback()` ile. Kapsanmayanlar: NAT64 `64:ff9b::/96`,
6to4 `2002::/16` ve Teredo `2001::/32` — üçü de gövdesinde özel bir IPv4 adresi
taşıyabilir ve şu an public sayılıyor. IPv6 çıkışı olan bir ortamda gerçek bir SSRF
kaçış yolu. `netguard_test.go`'da hiç IPv6 vakası yok.

**5. Deployment modları arasında SSRF allowlist paritesizliği**
`workspace/legend_service.go:183` varsayılan olarak `netguard.New(nil)` (boş allowlist)
kuruyor; `SetURLGuard(netguard.New(cfg.AllowedToolCIDRs))` çağrısı repoda **yalnız
tek bir yerde** var: `monolith-service/cmd/monolith/main.go:287`. Mikroservis modunda
(`cmd/workspacesvc`) çağrı yok, dolayısıyla **`ALLOWED_TOOL_CIDRS` sessizce yok
sayılıyor**. Yön fail-closed (mikroservis modu daha katı), yani güvenlik açığı değil;
ama operatörün bilerek allow-list'lediği bir iç host monolith'te çalışıp mikroserviste
"SSRF blocked" ile reddedilir — teşhisi zor bir mod-bağımlı davranış farkı.
Karşılaştırma: `mcpbase`/`mcpbridge` her iki modda da doğru bağlanmış
(`embassysvc/main.go:67` ve `monolith/main.go:253`).

**6. `cache.Store.Get()` iç slice'ı referansla döndürüyor**
`cache.go:32` `return e.data, true` — saklanan `[]byte`'ın kopyası değil. İki çağıran
aynı diliyi alır; biri in-place değiştirirse (ör. `append` ile kapasiteyi aşmadan
yazarsa) diğerinin gördüğü cache girdisi bozulur. 35 tüketici dosyası olan bir pakette
sessiz veri bozulması riski. Bugün çağıranlar `json.Unmarshal` ile okuyor gibi
görünüyor (mutasyon yok), ama tip imzası bunu garanti etmiyor ve test de yok (#1).

**7. `pkg/cache` ve `pkg/middleware` süpürme goroutine'leri durdurulamıyor**
`cache.go:65-77` `NewStore()` her çağrıda `safego.Go` ile ömür boyu çalışan bir
`sweepLoop` başlatıyor; kapatma kanalı yok. Uzun ömürlü tek bir store için doğru
tasarım, ancak test içinde ya da istek başına store yaratan bir kod yolunda goroutine
birikir. `safego` panik güvenliği sağlıyor, yaşam döngüsü yönetimi sağlamıyor.

**8. (tarihsel) `masabasi-service` shared'a bağımlı değildi — artık ayrı repoda**
`go.mod`'unda `agenttale/shared` yok, pin seti de yok (go.sum 172 satır, diğerleri
~430). Bu bir eksiklik değil, ürün ayrılabilirliği kararı. Blast-radius sweep'te
"pin MISSING" olarak görünür; bunu bir hata sanıp pin eklemeye kalkmak ayrılabilirliği
bozar. `image-engine-service` Python — `go.mod`
içermezler, sweep dışıdır.

---
*Bu dosya salt-okunur denetim turunda üretildi; hiçbir mevcut dosya değiştirilmedi,
hiçbir git işlemi yapılmadı.*
