# Starts Microsoft Foundry Local on a fixed port (5272) and loads `phi-3.5-mini`
# into memory so Docker containers can use the host GPU model via
# `http://host.docker.internal:5272/v1` without re-downloading weights.

param(
    [int]$Port = 5272,
    [string]$Model = "phi-3.5-mini"
)

$ErrorActionPreference = "Stop"

Write-Host "==> Starting Microsoft Foundry Local server on port $Port..." -ForegroundColor Cyan
foundry server stop 2>$null | Out-Null
foundry server start --port $Port --idle-timeout 0

Write-Host "==> Loading model '$Model' into Foundry Local..." -ForegroundColor Cyan
foundry model load $Model

Write-Host "==> Verifying OpenAI-compatible /v1/models endpoint..." -ForegroundColor Cyan
$models = Invoke-RestMethod -Uri "http://127.0.0.1:$Port/v1/models"
$models.data | Format-Table id, parent, owned_by

Write-Host "Ready! Docker containers can now reach Foundry Local at http://host.docker.internal:$Port/v1" -ForegroundColor Green
