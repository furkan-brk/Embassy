# Embassy Mobile Approver — Release Build, Doğrudan Dağıtım ve İmza Anahtarı Runbook'u

> Referanslar: `docs/mimari/embassy/genel/EMBASSY_NIHAI_PLAN.md` §2, §8 (**EPIC 9 · F-MOB-04**), `docs/mimari/embassy/genel/OWNER_KEY_RUNBOOK.md`.

## 1. Kapsam ve Platform Durumu

- **Android (PoC kapsamı):** Mağaza yayını (Google Play Store) **yoktur**. İmzalı release APK (`io.agenttale.embassy`) doğrudan dağıtım (GitHub Releases veya kurum içi dosya sunucusu) + `SHA256SUMS.txt` doğrulamasıyla kurulur.
- **iOS:** **yapılmadı** — Apple Developer hesabı bulunmadığından EPIC 9 (`F-MOB-04`) kapsamı gereği iOS paketi üretilmez.

## 2. Düğüm Sürümü ile Eşleştirme (Tek Kaynak)

Mobil APK'nın `versionName` değeri her zaman Embassy düğüm sürümüyle birebir eşleşir:

| Bileşen | Kaynak |
| --- | --- |
| Kanonik sürüm dosyası | `services/mcpbase-service/VERSION` |
| Embassy Go düğümü & `/api/v1/health` | `services/mcpbase-service/gateway/version.go` (`gateway.NodeVersion`) |
| Flutter paket manifesti | `apps/web/pubspec.yaml` (`version`) |
| Android APK `versionName` | `apps/web/android/app/build.gradle.kts` (`services/mcpbase-service/VERSION` dosyasını okur) |

Sürüm yükseltilirken `services/mcpbase-service/VERSION`, `gateway/version.go`, `apps/web/pubspec.yaml` ve `node_mobile_models.dart` (`kEmbassyNodeVersion`) birlikte güncellenir; Go (`TestNodeVersion_MatchesFile`) ve Dart (`embassy_mobile_release_test.dart`) testleri olası sapmayı CI'da engeller.

## 3. İmza Anahtarı Oluşturma ve CI Secret Kurulumu

**İmza anahtarı (`.p12` / `.jks` / `.keystore`) ve `key.properties` ASLA git deposuna eklenmez.** `apps/web/android/app/build.gradle.kts` release görevlerinde imza bilgileri eksikse debug anahtarına geri dönmez, derlemeyi kasıtlı olarak durdurur (fail-closed).

### 3.1 Yeni Release Keystore Oluşturma (Tek Seferlik, Güvenli Makinede)

```bash
keytool -genkeypair -v \
  -storetype PKCS12 \
  -keystore embassy-release.p12 \
  -alias embassy-approver \
  -keyalg RSA -keysize 4096 \
  -validity 10000 \
  -dname "CN=Agent Tale Embassy Approver, OU=Security, O=Agent Tale, C=TR"
```

İmza sertifikasının SHA-256 parmak izini kaydedin (kullanıcıların APK bütünlüğünü doğrulaması için sürüm notunda paylaşılır):

```bash
keytool -list -v -keystore embassy-release.p12 -alias embassy-approver | grep -E "Owner:|SHA256:"
```

### 3.2 GitHub Actions Secret'ları (`.github/workflows/embassy-mobile-release.yml`)

| Secret / Variable | Zorunlu | Açıklama |
| --- | --- | --- |
| `EMBASSY_ANDROID_KEYSTORE_BASE64` | Evet (Secret) | `base64 -w0 embassy-release.p12` çıktısı |
| `EMBASSY_KEYSTORE_PASSWORD` | Evet (Secret) | Keystore parolası |
| `EMBASSY_KEY_ALIAS` | Evet (Secret) | Anahtar takma adı (ör. `embassy-approver`) |
| `EMBASSY_KEY_PASSWORD` | Evet (Secret) | Anahtar parolası (PKCS12'de keystore parolasıyla aynı) |
| `REOWN_PROJECT_ID` | Önerilen (Secret/Var) | WalletConnect v2 (`eth_signTypedData_v4`) proje kimliği (`K-08`) |
| `EMBASSY_ANDROID_GOOGLE_SERVICES_JSON_BASE64` | İsteğe bağlı (Secret) | İçeriksiz FCM push için base64 kodlu `google-services.json` (yoksa uygulama canlı SSE ile çalışır) |

### 3.3 Yerel İmzalı Release Derlemesi

```bash
export EMBASSY_KEYSTORE_PATH="/guvenli/dizin/embassy-release.p12"
export EMBASSY_KEYSTORE_PASSWORD="..."
export EMBASSY_KEY_ALIAS="embassy-approver"
export EMBASSY_KEY_PASSWORD="..."
export REOWN_PROJECT_ID="..."

# Linux / macOS:
bash dev/embassy/build-mobile-release.sh

# Windows PowerShell (JDK 17 ile):
.\dev\embassy\build-mobile-release.ps1 -JdkHome "C:\Program Files\Eclipse Adoptium\jdk-17.0.21.10002-hotspot"
```

Üretilen dosyalar (`dev/embassy/out-mobile/`, gitignored):
- `embassy-approver-v<sürüm>-android.apk`
- `SHA256SUMS.txt`
- `SIGNING_CERT_SHA256.txt`

## 4. Temiz Android Cihaza Kurulum (Doğrudan Dağıtım)

1. Dağıtım kanalından `embassy-approver-v<sürüm>-android.apk` ve `SHA256SUMS.txt` dosyalarını indirin.
2. İndirilen dosyanın bütünlüğünü doğrulayın:
   ```bash
   sha256sum -c SHA256SUMS.txt
   ```
3. Android cihazda (Android 6.0 / API 23+) ekran kilidi veya biyometrik korumanın (PIN / parmak izi) açık olduğundan emin olun (`F-MOB-02` biyometrik kilit gereksinimi).
4. APK dosyasını cihaza aktarın (veya USB ile `adb install -r embassy-approver-v<sürüm>-android.apk` komutunu çalıştırın); cihaz üzerinden kuruluyorsa ilgili uygulama için **Bilinmeyen kaynaklardan uygulama yükle** iznini verin.
5. Uygulamayı açın → biyometrik/PIN kilidini geçin → Embassy web panelindeki **Mobil cihaz eşleştir** QR kodunu okutup TLS sertifika parmak izini onaylayın → cüzdanınızla (`WalletConnect v2`) ilk onayı test edin (`SCN-10`).

## 5. Risk Yönetimi — İmza Anahtarı Kaybı (`F-MOB-04` §6)

### 5.1 Önleyici Yedekleme (2-of-2 Çevrimdışı)

1. `embassy-release.p12` dosyası ve parolaları **ayrı kanallarda** saklanır:
   - Şifreli PKCS12 dosyası: iki ayrı çevrimdışı donanım ortamında (ör. kurum şifreli kasası + yedek şifreli USB) saklanır; bulut sürücüye veya Slack/e-postaya **asla** yüklenmez.
   - Parolalar: kurumsal parola kasasında (`Owner` / güvenlik sorumlusunda) tutulur.
2. Her sürümde `SIGNING_CERT_SHA256.txt` içindeki sertifika SHA-256 parmak izi, bir önceki sürümün parmak iziyle karşılaştırılır; beklenmeyen değişiklik derhal durdurulur.

### 5.2 İmza Anahtarı Kaybedilir veya Sızarsa Kurtarma Prosedürü

Android, aynı `applicationId` (`io.agenttale.embassy`) için farklı sertifikayla imzalanmış bir güncelleme APK'sını üstüne kurmaya izin vermez. **Ancak Officer cüzdan anahtarları dış mobil cüzdanda, düğüm verileri ise kurum içi sunucuda saklandığından veri veya zincir kimliği kaybı yaşanmaz:**

1. Güvenli makinede §3.1 adımıyla yeni bir `embassy-release-v2.p12` keystore oluşturun ve yeni SHA-256 parmak izini duyurun.
2. GitHub Actions secret'larını (`EMBASSY_ANDROID_KEYSTORE_BASE64`, `EMBASSY_KEYSTORE_PASSWORD`, `EMBASSY_KEY_ALIAS`, `EMBASSY_KEY_PASSWORD`) güncelleyin ve yeni sürüm numarasıyla imzalı APK derleyin.
3. Officer'lar telefonlarından eski **Embassy Approver** uygulamasını kaldırıp (eski cihaz kimliğini düğüm web panelinden **İptal et** ile düşürüp) yeni imzalı APK'yı temiz kurar ve yeni tek kullanımlık QR kodla tekrar eşleştirir.
