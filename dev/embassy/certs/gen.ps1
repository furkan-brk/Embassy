# Generate the dev CA and node certificates for the embassy-two-node demo (task demo:up)
# (F-FND-08). Re-running keeps the CA and re-issues the node certificates.
# Development only: the CA key is stored next to the certificates.
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$nodes = if ($env:EMBASSY_DEVCA_NODES) { $env:EMBASSY_DEVCA_NODES } else { 'node-a,node-b' }
Push-Location (Join-Path $here '..\..\..\services\mcpbase-service')
try {
    go run ./cmd/embassy-devca -out $here -nodes $nodes @args
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}
