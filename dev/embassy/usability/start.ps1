# Kullanıcı denemesi (SC-10) için bir katılımcının oturumunu açar.
#   .\dev\embassy\usability\start.ps1 -Participant K1
# Her oturum sıfırdan başlar: yerel zincir, iki düğüm ve karar bekleyen iki rapor.
# Kapatmak için Enter'a basın; yalnız bu betiğin açtığı programlar kapanır.
param(
  [Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9_-]{1,12}$')][string]$Participant,
  [switch]$RebuildPanel,
  # Enter yerine bu dosya oluşunca kapanır (otomatik deneme için).
  [string]$StopFile = ''
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../../..").Path
$work = Join-Path $root 'build/usability'
$results = Join-Path $PSScriptRoot 'sonuclar'
$result = Join-Path $results "$Participant.json"
if (Test-Path $result) { throw "$Participant için sonuç zaten var: $result" }
New-Item -ItemType Directory -Force $work, $results | Out-Null

$chainPort = 18611; $wmsPort = 18612; $panelPort = 18443
foreach ($p in $chainPort, $wmsPort, $panelPort) {
  if (Get-NetTCPConnection -State Listen -LocalPort $p -ErrorAction SilentlyContinue) { throw "Port $p kullanımda. Önce onu kullanan programı kapatın." }
}
function Assert-Step([string]$what) { if ($LASTEXITCODE -ne 0) { throw "$what başarısız oldu (kod $LASTEXITCODE)" } }

$web = Join-Path $work 'web'
if ($RebuildPanel -or !(Test-Path "$web/index.html")) {
  Write-Host 'Panel derleniyor (yalnız ilk seferde)...'
  Push-Location "$root/apps/embassy"
  try { flutter build web --release --no-web-resources-cdn --dart-define=EMBASSY_LOCAL_CHAIN=true -o $web; Assert-Step 'Panel derlemesi' } finally { Pop-Location }
}
Write-Host 'Düğüm derleniyor...'
Push-Location "$root/services/mcpbase-service/cmd/mcpbase"
try { go test -c -o "$work/session.exe" .; Assert-Step 'Düğüm derlemesi' } finally { Pop-Location }
Push-Location "$root/dev/embassy/wms-sim"
$oldWork = $env:GOWORK
try { $env:GOWORK = 'off'; go build -o "$work/wms.exe" .; Assert-Step 'WMS derlemesi' } finally { $env:GOWORK = $oldWork; Pop-Location }

$stop = $StopFile
if (!$stop) { $stop = Join-Path $work "stop-$PID" }
if (Test-Path $stop) { throw "Durdurma dosyası zaten var: $stop" }
$started = @()
$saved = @{}
function Set-Var([string]$name, [string]$value) {
  $saved[$name] = [Environment]::GetEnvironmentVariable($name)
  [Environment]::SetEnvironmentVariable($name, $value)
}
try {
  Push-Location "$root/contracts"
  try {
    if (!(Test-Path 'node_modules/hardhat')) { npm.cmd ci; Assert-Step 'npm ci' }
    $started += Start-Process node -PassThru -WindowStyle Hidden -WorkingDirectory "$root/contracts" -ArgumentList 'node_modules/hardhat/internal/cli/cli.js', 'node', '--hostname', '127.0.0.1', '--port', $chainPort -RedirectStandardOutput "$work/chain.log" -RedirectStandardError "$work/chain.err"
    $ready = $false
    foreach ($i in 1..60) {
      Start-Sleep -Milliseconds 500
      if (Get-NetTCPConnection -State Listen -LocalPort $chainPort -ErrorAction SilentlyContinue) { $ready = $true; break }
    }
    if (!$ready) { throw "Yerel zincir açılmadı: $work/chain.err" }
    Set-Var 'HARDHAT_RPC_URL' "http://127.0.0.1:$chainPort"
    node node_modules/hardhat/internal/cli/cli.js run scripts/deploy-embassy-local.js --network localhost | Out-Null
    Assert-Step 'Sözleşme kurulumu'
  } finally { Pop-Location }

  Set-Var 'PORT' "$wmsPort"; Set-Var 'WMS_DB_DSN' ''
  $started += Start-Process "$work/wms.exe" -PassThru -WindowStyle Hidden -ArgumentList '-sentinel-file=', "-addr=127.0.0.1:$wmsPort" -RedirectStandardError "$work/wms.log"

  Set-Var 'EMBASSY_HARDHAT_RPC' "http://127.0.0.1:$chainPort"
  Set-Var 'EMBASSY_REGISTRY_ADDRESS' '0x5FbDB2315678afecb367f032d93F642f64180aa3'
  Set-Var 'EMBASSY_JOBS_ADDRESS' '0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512'
  Set-Var 'EMBASSY_AGREEMENTS_ADDRESS' '0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0'
  Set-Var 'EMBASSY_EVIDENCE_WMS_URL' "http://127.0.0.1:$wmsPort"
  Set-Var 'EMBASSY_EVIDENCE_LOG_DIR' ''
  Set-Var 'EMBASSY_STUDY_ADDR' "127.0.0.1:$panelPort"
  Set-Var 'EMBASSY_STUDY_WEB_DIR' $web
  Set-Var 'EMBASSY_STUDY_STOP' $stop
  Set-Var 'EMBASSY_STUDY_RESULT' $result
  # Hardhat'in herkesçe bilinen 19 numaralı test hesabı. Gerçek para için kullanmayın.
  Set-Var 'EMBASSY_STUDY_KEY' '0xdf57089febbacf7ba0bc227dafbffa9fc08a93fdc68e1e42411a14efcf23656e'
  $log = "$work/session-$Participant.log"
  $session = Start-Process "$work/session.exe" -PassThru -WindowStyle Hidden -WorkingDirectory "$root/services/mcpbase-service/cmd/mcpbase" -ArgumentList '-test.run', 'TestStudy_Session', '-test.v', '-test.timeout', '150m' -RedirectStandardOutput $log -RedirectStandardError "$log.err"
  $started += $session
  Write-Host 'İki düğüm kuruluyor ve raporlar hazırlanıyor...'
  while (!(Select-String -Path $log -Pattern '^READY ' -Quiet -ErrorAction SilentlyContinue)) {
    if ($session.HasExited) { Get-Content $log -Tail 20; throw "Oturum açılamadı: $log" }
    Start-Sleep -Milliseconds 500
  }
  Write-Host "$Participant hazır: http://localhost:$panelPort"
  if ($StopFile) { while (!(Test-Path $stop)) { Start-Sleep -Milliseconds 300 } }
  else {
    Read-Host 'Katılımcı bitirince Enter''a basın' | Out-Null
    New-Item -ItemType File $stop | Out-Null
  }
  if (!$session.WaitForExit(60000)) { throw 'Oturum bir dakikada kapanmadı.' }
  if (!(Test-Path $result)) { Get-Content $log -Tail 20; throw 'Sonuç yazılamadı.' }
  Write-Host "Sonuç: $result"
  Get-Content $result
} finally {
  foreach ($p in $started) { if (!$p.HasExited) { Stop-Process -Id $p.Id -Force } }
  foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) }
  if (!$StopFile -and (Test-Path $stop)) { Remove-Item $stop }
}
