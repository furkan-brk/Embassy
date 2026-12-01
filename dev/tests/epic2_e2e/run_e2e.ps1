param(
  [int]$Port = 18545,
  [switch]$SkipNode,
  [switch]$SkipGo,
  [switch]$SkipDart
)

$ErrorActionPreference = "Stop"

$ScriptDir = $PSScriptRoot
$RepoRoot = (Resolve-Path (Join-Path $ScriptDir "..\..\..")).Path
$ContractsDir = Join-Path $RepoRoot "contracts"
$HardhatCLI = Join-Path $ContractsDir "node_modules\hardhat\internal\cli\cli.js"
$AgrArtifact = Join-Path $ContractsDir "artifacts\contracts\EmbassyAgreements.sol\EmbassyAgreements.json"
$RegArtifact = Join-Path $ContractsDir "artifacts\contracts\EmbassyRegistry.sol\EmbassyRegistry.json"
$JobsArtifact = Join-Path $ContractsDir "artifacts\contracts\EmbassyJobs.sol\EmbassyJobs.json"

function Assert-Tool($name) {
  $cmd = Get-Command $name -ErrorAction SilentlyContinue
  if (-not $cmd) { throw "Pre-flight failed: '$name' not found on PATH" }
  return $cmd.Source
}

Write-Host "=== Pre-flight checks ==="
$NodeBin = Assert-Tool "node"
$DockerBin = Assert-Tool "docker"
$FlutterBin = "C:\flutter\bin\flutter.bat"
$DartBin = "C:\flutter\bin\dart.bat"
if (-not (Test-Path $FlutterBin)) { $FlutterBin = Assert-Tool "flutter" }
if (-not (Test-Path $DartBin)) { $DartBin = Assert-Tool "dart" }

if (-not (Test-Path $HardhatCLI)) { throw "Missing Hardhat CLI at $HardhatCLI (run 'npm ci' in contracts/)" }
foreach ($a in @($RegArtifact, $JobsArtifact, $AgrArtifact)) {
  if (-not (Test-Path $a)) { throw "Missing compiled contract artifact: $a (run 'npx hardhat compile' in contracts/)" }
}

if ($Port -eq 8545 -or $Port -eq 8547) {
  throw "Refusing to run on forbidden port $Port (must be >= 18545, never 8545 or 8547)"
}

function Find-FreePort([int]$startPort) {
  for ($p = $startPort; $p -lt ($startPort + 50); $p++) {
    if ($p -eq 8545 -or $p -eq 8547) { continue }
    $listener = $null
    try {
      $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, $p)
      $listener.Start()
      $listener.Stop()
      return $p
    } catch {
      if ($listener) { try { $listener.Stop() } catch {} }
    }
  }
  throw "No free TCP port found starting at $startPort"
}

$SelectedPort = Find-FreePort $Port
$RpcHost = "http://127.0.0.1:$SelectedPort"
$RpcDocker = "http://host.docker.internal:$SelectedPort"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("epic2-e2e-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null
$HhOutLog = Join-Path $TmpDir "hardhat.stdout.log"
$HhErrLog = Join-Path $TmpDir "hardhat.stderr.log"
$HhProc = $null

$Results = [ordered]@{}
$OverallExit = 0

try {
  Write-Host "=== Starting isolated Hardhat node on 0.0.0.0:$SelectedPort ==="
  $HhProc = Start-Process -FilePath $NodeBin `
    -ArgumentList @($HardhatCLI, "node", "--hostname", "0.0.0.0", "--port", "$SelectedPort") `
    -WorkingDirectory $ContractsDir `
    -RedirectStandardOutput $HhOutLog `
    -RedirectStandardError $HhErrLog `
    -PassThru -NoNewWindow

  $ready = $false
  $deadline = (Get-Date).AddSeconds(60)
  while ((Get-Date) -lt $deadline) {
    if ($HhProc.HasExited) {
      $outTxt = if (Test-Path $HhOutLog) { Get-Content $HhOutLog -Raw } else { "" }
      $errTxt = if (Test-Path $HhErrLog) { Get-Content $HhErrLog -Raw } else { "" }
      throw "Hardhat node exited prematurely ($($HhProc.ExitCode)):`nSTDOUT: $outTxt`nSTDERR: $errTxt"
    }
    try {
      $body = '{"jsonrpc":"2.0","id":1,"method":"eth_chainId","params":[]}'
      $resp = Invoke-RestMethod -Method Post -Uri $RpcHost -ContentType "application/json" -Body $body -TimeoutSec 2
      if ($resp.result -eq "0x7a69") {
        $ready = $true
        break
      }
    } catch {
      Start-Sleep -Milliseconds 300
    }
  }
  if (-not $ready) {
    $outTxt = if (Test-Path $HhOutLog) { Get-Content $HhOutLog -Raw } else { "" }
    $errTxt = if (Test-Path $HhErrLog) { Get-Content $HhErrLog -Raw } else { "" }
    throw "Timed out waiting for isolated Hardhat RPC at $RpcHost`nSTDOUT: $outTxt`nSTDERR: $errTxt"
  }
  Write-Host "Hardhat RPC ready at $RpcHost (chainId 31337, PID=$($HhProc.Id))"

  # Deploy EmbassyRegistry v2, EmbassyJobs, EmbassyAgreements from artifacts using Hardhat #0
  $DeployScript = @'
const fs = require("fs");
const path = require("path");
const contractsDir = process.argv[2];
const rpcUrl = process.argv[3];
const ethers = require(path.join(contractsDir, "node_modules/ethers"));
const provider = new ethers.JsonRpcProvider(rpcUrl, undefined, { cacheTimeout: -1, batchMaxCount: 1 });
const mnemonic = "test test test test test test test test test test test junk";
const hd = ethers.HDNodeWallet.fromMnemonic(ethers.Mnemonic.fromPhrase(mnemonic), "m/44'/60'/0'/0/0").connect(provider);
function art(name) {
  return JSON.parse(fs.readFileSync(path.join(contractsDir, "artifacts/contracts", name + ".sol", name + ".json"), "utf8"));
}
(async () => {
  let nonce = await provider.getTransactionCount(hd.address, "pending");
  const regArt = art("EmbassyRegistry");
  const reg = await (new ethers.ContractFactory(regArt.abi, regArt.bytecode, hd)).deploy(hd.address, { nonce: nonce++ });
  await reg.waitForDeployment();
  const regAddr = await reg.getAddress();

  const jobsArt = art("EmbassyJobs");
  const jobs = await (new ethers.ContractFactory(jobsArt.abi, jobsArt.bytecode, hd)).deploy(regAddr, hd.address, { nonce: nonce++ });
  await jobs.waitForDeployment();
  const jobsAddr = await jobs.getAddress();

  const agrArt = art("EmbassyAgreements");
  const agr = await (new ethers.ContractFactory(agrArt.abi, agrArt.bytecode, hd)).deploy(regAddr, hd.address, { nonce: nonce++ });
  await agr.waitForDeployment();
  const agrAddr = await agr.getAddress();

  console.log(JSON.stringify({ registry: regAddr, jobs: jobsAddr, agreements: agrAddr }));
})().catch((e) => { console.error(e); process.exit(1); });
'@
  $DeployJsPath = Join-Path $TmpDir "deploy.js"
  Set-Content -Path $DeployJsPath -Value $DeployScript -Encoding UTF8
  $DeployJson = & $NodeBin $DeployJsPath $ContractsDir $RpcHost
  if ($LASTEXITCODE -ne 0) { throw "Initial contract deployment failed" }
  $Addrs = $DeployJson | ConvertFrom-Json

  $env:E2E_RPC_URL = $RpcHost
  $env:EMBASSY_HARDHAT_RPC = $RpcHost
  $env:EMBASSY_REGISTRY_ADDRESS = $Addrs.registry
  $env:EMBASSY_JOBS_ADDRESS = $Addrs.jobs
  $env:EMBASSY_AGREEMENTS_ADDRESS = $Addrs.agreements
  $env:E2E_CHAIN_ID = "31337"

  Write-Host "Deployed contracts on isolated Hardhat:"
  Write-Host "  EMBASSY_REGISTRY_ADDRESS   = $($Addrs.registry)"
  Write-Host "  EMBASSY_JOBS_ADDRESS       = $($Addrs.jobs)"
  Write-Host "  EMBASSY_AGREEMENTS_ADDRESS = $($Addrs.agreements)"

  # 1. Dart EIP-712 Suite + Live JSON Digests
  if (-not $SkipDart) {
    Write-Host "`n=== [Channel 1/3] Dart EIP-712 Suite ==="
    try {
      & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $ScriptDir "dart\run_dart_e2e.ps1") -RepoRoot $RepoRoot
      if ($LASTEXITCODE -ne 0) { throw "Dart suite exited $LASTEXITCODE" }
      $PkgConfig = Join-Path $RepoRoot "apps\packages\agent_tale_core\.dart_tool\package_config.json"
      Push-Location $RepoRoot
      try {
        $DartJson = & $DartBin run "--packages=$PkgConfig" (Join-Path $ScriptDir "dart\cross_check.dart") --json
        if ($LASTEXITCODE -ne 0) { throw "Dart JSON digest check failed" }
        $env:E2E_DART_DIGESTS_JSON = ($DartJson | Out-String).Trim()
      } finally {
        Pop-Location
      }
      $Results["Dart EIP-712"] = "PASS"
    } catch {
      Write-Host "Dart suite FAILED: $_" -ForegroundColor Red
      $Results["Dart EIP-712"] = "FAIL"
      $OverallExit = 1
    }
  }

  # 2. Node/Hardhat & Compose Suite
  if (-not $SkipNode) {
    Write-Host "`n=== [Channel 2/3] Node/Hardhat & Compose E2E Suite ==="
    try {
      Push-Location (Join-Path $ScriptDir "node")
      try {
        & $NodeBin --test --test-concurrency=1 `
          ./t1_contracts_e2e.test.js `
          ./t2_contracts_boundary.test.js `
          ./t2_deploy_smoke.test.js `
          ./t3_eip712_vectors.test.js `
          ./t4_compose_fallback.test.js
        if ($LASTEXITCODE -ne 0) { throw "Node E2E exited $LASTEXITCODE" }
      } finally {
        Pop-Location
      }
      $Results["Node/Hardhat & Compose"] = "PASS"
    } catch {
      Write-Host "Node/Hardhat suite FAILED: $_" -ForegroundColor Red
      $Results["Node/Hardhat & Compose"] = "FAIL"
      $OverallExit = 1
    }
  }

  # 3. Go -race Suite in Docker golang:1.25
  if (-not $SkipGo) {
    Write-Host "`n=== [Channel 3/3] Go -race E2E Suite (Docker golang:1.25) ==="
    try {
      $DockerRepoRoot = $RepoRoot -replace '\\', '/'
      $DartEnv = if ($env:E2E_DART_DIGESTS_JSON) { $env:E2E_DART_DIGESTS_JSON } else { "" }
      & $DockerBin run --rm `
        -v "${DockerRepoRoot}:/repo" `
        -v "agenttale_gomod:/go/pkg/mod" `
        --add-host=host.docker.internal:host-gateway `
        -w /repo/dev/tests/epic2_e2e/go `
        -e "E2E_RPC_URL=$RpcDocker" `
        -e "EMBASSY_HARDHAT_RPC=$RpcDocker" `
        -e "EMBASSY_REGISTRY_ADDRESS=$($Addrs.registry)" `
        -e "EMBASSY_JOBS_ADDRESS=$($Addrs.jobs)" `
        -e "EMBASSY_AGREEMENTS_ADDRESS=$($Addrs.agreements)" `
        -e "E2E_CHAIN_ID=31337" `
        -e "E2E_DART_DIGESTS_JSON=$DartEnv" `
        golang:1.25 `
        go test -race -count=1 -v ./...
      if ($LASTEXITCODE -ne 0) { throw "Go -race E2E exited $LASTEXITCODE" }
      $Results["Go -race"] = "PASS"
    } catch {
      Write-Host "Go -race suite FAILED: $_" -ForegroundColor Red
      $Results["Go -race"] = "FAIL"
      $OverallExit = 1
    }
  }
} finally {
  if ($HhProc -and -not $HhProc.HasExited) {
    Write-Host "`n=== Stopping isolated Hardhat node tree (PID=$($HhProc.Id)) ==="
    & taskkill.exe /PID $HhProc.Id /T /F 2>$null | Out-Null
  }
  if (Test-Path $TmpDir) {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
  }
}

Write-Host "`n================ EPIC 2 E2E SUMMARY ================"
foreach ($k in $Results.Keys) {
  Write-Host ("{0,-28} : {1}" -f $k, $Results[$k])
}
Write-Host "===================================================="
exit $OverallExit
