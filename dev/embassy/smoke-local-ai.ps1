# PowerShell smoke test for Local AI in Docker (verifies port isolation + internal API).
param(
    [string]$ContainerName = "agent_tale_local_ai",
    [string]$Model = "phi-3.5-mini"
)

$ErrorActionPreference = "Stop"

Write-Host "== [1/3] Security Check: Verifying $ContainerName has NO host ports published" -ForegroundColor Cyan
$ports = docker port $ContainerName
if ($ports) {
    throw "FAIL: AI container must not publish ports to host, found: $ports"
}
Write-Host "   OK: Zero host ports published (isolated to internal Docker network)." -ForegroundColor Green

Write-Host "== [2/3] Checking internal /v1/models via docker exec" -ForegroundColor Cyan
$modelsRaw = docker exec $ContainerName curl -sf http://127.0.0.1:11434/v1/models
$models = $modelsRaw | ConvertFrom-Json
$models.data | Format-Table id, parent, owned_by

Write-Host "== [3/3] Testing internal /v1/chat/completions with model '$Model'" -ForegroundColor Cyan
$payload = '{"model":"' + $Model + '","messages":[{"role":"user","content":"Reply with one word: ready"}],"max_tokens":16}'
$respRaw = docker exec $ContainerName curl -sf -X POST http://127.0.0.1:11434/v1/chat/completions -H "Content-Type: application/json" -d $payload
$resp = $respRaw | ConvertFrom-Json
Write-Host "Assistant reply:" $resp.choices[0].message.content -ForegroundColor Green
