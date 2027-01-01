# SC-9'un bulut yarısı: 30 görevi bir bulut modeliyle koşar (ücretlidir).
#   .\dev\embassy\model-eval-cloud.ps1
# Anahtar gizli sorulur, dosyaya ve günlüğe yazılmaz. Buluta yalnız simülatörlerin
# sentetik verisi gider; ürün düğümünün ayarları değişmez.
param(
  [string]$Url = 'https://api.anthropic.com/v1/',
  [string]$Model = 'claude-sonnet-5-6',
  [string]$Log = ''
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$work = Join-Path $root 'build/model-eval'
New-Item -ItemType Directory -Force $work | Out-Null
if (!$Log) { $Log = Join-Path $root ('docs/mimari/embassy/savunma-kayitlari/sc9_' + ($Model -replace '[^A-Za-z0-9]+', '_') + '.jsonl') }
if (Test-Path $Log) { throw "Bu modelin kaydı zaten var: $Log" }

$names = 'GOWORK', 'EMBASSY_EVAL_URL', 'EMBASSY_EVAL_MODEL', 'EMBASSY_EVAL_KEY_ENV', 'EMBASSY_EVAL_WMS_BIN', 'EMBASSY_EVAL_RETAIL_BIN', 'EMBASSY_EVAL_LOG', 'EMBASSY_EVAL_CLOUD_KEY'
$saved = @{}
foreach ($n in $names) { $saved[$n] = [Environment]::GetEnvironmentVariable($n) }
try {
  $env:GOWORK = 'off'
  foreach ($sim in 'wms', 'retail') {
    Push-Location "$root/dev/embassy/$sim-sim"
    try { go build -o "$work/$sim.exe" .; if ($LASTEXITCODE -ne 0) { throw "$sim-sim derlenemedi" } } finally { Pop-Location }
  }
  [Environment]::SetEnvironmentVariable('GOWORK', $saved['GOWORK'])
  if (!$env:EMBASSY_EVAL_CLOUD_KEY) {
    $secret = Read-Host "$Model için API anahtarı" -AsSecureString
    $env:EMBASSY_EVAL_CLOUD_KEY = (New-Object Net.NetworkCredential('', $secret)).Password
  }
  if (!$env:EMBASSY_EVAL_CLOUD_KEY) { throw 'Anahtar girilmedi.' }
  $env:EMBASSY_EVAL_KEY_ENV = 'EMBASSY_EVAL_CLOUD_KEY'
  $env:EMBASSY_EVAL_URL = $Url
  $env:EMBASSY_EVAL_MODEL = $Model
  $env:EMBASSY_EVAL_WMS_BIN = "$work/wms.exe"
  $env:EMBASSY_EVAL_RETAIL_BIN = "$work/retail.exe"
  $partial = Join-Path $work 'running.jsonl'
  $env:EMBASSY_EVAL_LOG = $partial
  Push-Location "$root/services/mcpbase-service"
  try { go test ./embassy -run TestLive_ModelEvaluation -v -count=1 -timeout 90m; $code = $LASTEXITCODE } finally { Pop-Location }
  if ($code -ne 0) { throw "Koşu tamamlanmadı (kod $code). Yarım kayıt: $partial" }
  Move-Item $partial $Log
  Write-Host "Kayıt: $Log"
} finally {
  foreach ($n in $names) { [Environment]::SetEnvironmentVariable($n, $saved[$n]) }
}
