param(
  [string]$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path
)

$ErrorActionPreference = "Stop"

$FlutterBin = "C:\flutter\bin\flutter.bat"
$DartBin = "C:\flutter\bin\dart.bat"
if (-not (Test-Path $FlutterBin)) {
  $cmd = Get-Command flutter.bat -ErrorAction SilentlyContinue
  if (-not $cmd) { $cmd = Get-Command flutter -ErrorAction SilentlyContinue }
  if (-not $cmd) { throw "flutter not found (checked C:\flutter\bin\flutter.bat and PATH)" }
  $FlutterBin = $cmd.Source
}
if (-not (Test-Path $DartBin)) {
  $cmd = Get-Command dart.bat -ErrorAction SilentlyContinue
  if (-not $cmd) { $cmd = Get-Command dart -ErrorAction SilentlyContinue }
  if (-not $cmd) { throw "dart not found (checked C:\flutter\bin\dart.bat and PATH)" }
  $DartBin = $cmd.Source
}

$PkgDir = Join-Path $RepoRoot "apps\packages\agent_tale_core"
$PkgConfig = Join-Path $PkgDir ".dart_tool\package_config.json"

Push-Location $PkgDir
try {
  Write-Host "=== [Dart] Running flutter test test/embassy_eip712_test.dart ==="
  & $FlutterBin test test/embassy_eip712_test.dart
  if ($LASTEXITCODE -ne 0) {
    throw "flutter test failed with exit code $LASTEXITCODE"
  }
} finally {
  Pop-Location
}

if (-not (Test-Path $PkgConfig)) {
  throw "Missing $PkgConfig after flutter test"
}

Push-Location $RepoRoot
try {
  Write-Host "=== [Dart] Running cross_check.dart (13 vectors + tamper + live-chain digests) ==="
  & $DartBin run "--packages=$PkgConfig" (Join-Path $PSScriptRoot "cross_check.dart")
  if ($LASTEXITCODE -ne 0) {
    throw "cross_check.dart failed with exit code $LASTEXITCODE"
  }
} finally {
  Pop-Location
}
