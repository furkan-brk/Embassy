# PowerShell smoke test for Local AI (Foundry Local or Docker Ollama) + Embassy nodes.
param(
    [string]$AiUrl = "http://127.0.0.1:11434",
    [string]$Model = "phi-3.5-mini"
)

$ErrorActionPreference = "Stop"

Write-Host "== 1. Checking $AiUrl/v1/models" -ForegroundColor Cyan
$models = Invoke-RestMethod -Uri "$AiUrl/v1/models"
$models.data | Format-Table id, parent, owned_by

Write-Host "== 2. Testing /v1/chat/completions with model '$Model'" -ForegroundColor Cyan
$body = @{
    model = $Model
    messages = @(
        @{ role = "user"; content = "Reply with one word: ready" }
    )
    max_tokens = 16
} | ConvertTo-Json -Depth 5

$resp = Invoke-RestMethod -Method Post -Uri "$AiUrl/v1/chat/completions" -ContentType "application/json" -Body $body
Write-Host "Assistant reply:" $resp.choices[0].message.content -ForegroundColor Green
