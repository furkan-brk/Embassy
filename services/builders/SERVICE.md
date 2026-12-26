# Builders

Bu bir servis DEĞİL — `services/builders/` yalnızca `go-builder.Dockerfile`
içerir: her Go modülünün `go.mod`/`go.sum` manifest'lerini önceden bakıp
katmanlara gömen, tüm servis build'lerinden önce koşulan paylaşımlı bir
build-stage image'ı (modüler bağımlılık ön-pişirme). Çalışan bir
process, endpoint'i veya portu yok; bu yüzden kendi agent'ı, testi veya
denetim durumu tablosu yok.

## Sahiplik
- Bakım: `go-backend-architect` (çapraz-kesen build/Docker konuları)
- Kaynak: `go-builder.Dockerfile`

## Ne işe yarar
`dev/build.sh` ve deploy workflow'u, servis image'larını build etmeden ÖNCE
bunu build eder (`docker build -t agenttale/go-builder:latest -f
builders/go-builder.Dockerfile .`, build context `services/`). Modül önbelleği
image katmanlarına gömülür (cache mount değil) — yalnızca bir `go.mod`/
`go.sum` değiştiğinde yeniden build olur. Servis Dockerfile'ları
`/go/pkg/mod` üzerine cache mount YAPMAMALI, aksi halde gömülü modüller
gölgelenir.

## Denetim
Statik bir Dockerfile olduğu için "go vet/test" anlamında bir denetimi yok —
tek doğrulama, `go-builder.Dockerfile`'daki modül listesinin `services/`
altındaki gerçek modül listesiyle (go.work) senkron kalması. Bu listeyi
güncel tutmak, yeni bir Go modülü eklendiğinde `go-backend-architect`'in
sorumluluğu.
