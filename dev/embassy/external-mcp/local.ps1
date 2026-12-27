# Launch only the isolated development node. Never import keys from another demo.
[CmdletBinding()]
param(
  [ValidatePattern('^0x[0-9a-fA-F]{40}$')][string]$Wallet,
  [switch]$SkipBuild,
  [switch]$SkipInstall
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../../..").Path
$work = Join-Path $root 'build/mcp-local'
$envFile = Join-Path $work 'local.env'
$compose = @('compose','--env-file',$envFile,'-f',"$PSScriptRoot/compose.yaml")
function Assert-EmbassyStep { if ($LASTEXITCODE -ne 0) { throw "Embassy step failed ($LASTEXITCODE)" } }
function New-EmbassyLocalSecret {
  $bytes = New-Object byte[] 32
  $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
  try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
  return [BitConverter]::ToString($bytes).Replace('-','').ToLowerInvariant()
}
function Wait-EmbassyLocal {
  for ($i=0; $i -lt 90; $i++){
    try { return Invoke-RestMethod -TimeoutSec 3 http://127.0.0.1:18443/api/v1/setup/status }
    catch { Start-Sleep -Seconds 2 }
  }
  throw 'Dashboard unavailable. Check the isolated compose logs.'
}
Push-Location $root
try {
  [void][IO.Directory]::CreateDirectory($work)
  if (!(Test-Path -LiteralPath $envFile)) {
    @('DB_PASS','VAULT_PASS','JWT_SECRET','INTERNAL_TOKEN','JOB_KEY') | ForEach-Object {
      "$_=$(New-EmbassyLocalSecret)"
    } | Set-Content -Encoding ascii -LiteralPath $envFile
  }
  if ($Wallet) {
    $lines = @(Get-Content -LiteralPath $envFile | Where-Object { $_ -notmatch '^LOCAL_WALLET=' })
    ($lines + "LOCAL_WALLET=$Wallet") | Set-Content -LiteralPath $envFile -Encoding ascii
  }
  if (!(Test-Path 'dev/embassy/certs/node-b.pem')) {
    & ./dev/embassy/certs/gen.ps1
    Assert-EmbassyStep
  }
  if (!$SkipBuild) {
    go build -o "$work/embassy-mcp.exe" ./services/mcpbase-service/cmd/embassy-mcp
    Assert-EmbassyStep
    $oldOS=$env:GOOS
    $oldCGO=$env:CGO_ENABLED
    $oldWork=$env:GOWORK
    try {
      $env:GOOS='linux'
      $env:CGO_ENABLED='0'
      go build -o "$work/service" ./services/mcpbase-service/cmd/mcpbase
      Assert-EmbassyStep
      Set-Location dev/embassy/wms-sim
      $env:GOWORK='off'
      go build -o "$work/wms" .
      Assert-EmbassyStep
    } finally {
      $env:GOOS=$oldOS
      $env:CGO_ENABLED=$oldCGO
      $env:GOWORK=$oldWork
      Set-Location $root
    }
    Set-Location apps/embassy
    flutter build web --release --no-web-resources-cdn --dart-define=EMBASSY_LOCAL_CHAIN=true
    Assert-EmbassyStep
    Set-Location "$root/contracts"
    if (!(Test-Path 'node_modules/.bin/hardhat.cmd')) { npm.cmd ci; Assert-EmbassyStep }
    npx.cmd hardhat compile
    Assert-EmbassyStep
    Set-Location $root
  }
  if (!(Select-String -LiteralPath $envFile -Pattern '^LOCAL_CHAIN=')) {
    Add-Content -Encoding ascii -LiteralPath $envFile -Value 'LOCAL_CHAIN=local'
  }
  docker @compose up -d --wait hardhat db wms
  Assert-EmbassyStep
  for ($i=0; $i -lt 100; $i++){
    docker @compose exec -T hardhat test -s /deployments/embassy-chain.json
    if (!$LASTEXITCODE) {break}
    Start-Sleep -Seconds 3
  }
  Assert-EmbassyStep
  docker @compose up -d --no-deps --force-recreate node panel
  Assert-EmbassyStep
  $base='http://127.0.0.1:18443/api/v1/setup'
  $status=Wait-EmbassyLocal
  if ($status.state -eq 'uninitialized') {
    $pass=(Select-String -LiteralPath $envFile -Pattern '^VAULT_PASS=').Line.Split('=')[1]
    $status=Invoke-RestMethod -Method Post "$base/init" -ContentType 'application/json' -Body (@{passphrase=$pass}|ConvertTo-Json)
  }
  if ($status.state -eq 'locked') {
    $null=Invoke-RestMethod -Method Post "$base/keys" -Body '{}' -ContentType 'application/json'
    docker @compose restart node panel
    Assert-EmbassyStep
    $status=Wait-EmbassyLocal
  }
  if ($status.operatorAddr -notmatch '^0x[0-9a-fA-F]{40}$'){throw 'Missing local node identity'}
  $rpc=@{jsonrpc='2.0';id=1;method='hardhat_setBalance';params=@($status.operatorAddr,'0x8AC7230489E80000')}
  $funded=Invoke-RestMethod http://127.0.0.1:18545 -Method Post -ContentType application/json -Body ($rpc|ConvertTo-Json -Compress)
  if (!$funded.result){throw 'Local Hardhat funding failed'}
  if (!$SkipInstall) {
    python "$PSScriptRoot/install.py"
    Assert-EmbassyStep
    python "$PSScriptRoot/verify.py"
    Assert-EmbassyStep
  }
  Write-Output 'Local dashboard http://127.0.0.1:18443/setup | Hardhat 31337 http://127.0.0.1:18545'
} finally { Pop-Location }
