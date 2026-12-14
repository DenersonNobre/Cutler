<#
.SYNOPSIS
    Validates Gemini API key and tests connection.

.DESCRIPTION
    Checks if GEMINI_API_KEY is set in Machine scope, validates the key by calling
    the API, and reports model availability.

.PARAMETER Model
    Model to test (default: gemini-flash-lite-latest)

.EXAMPLE
    .\test-gemini-api.ps1
    .\test-gemini-api.ps1 -Model "gemini-flash-latest"
#>
param(
    [string]$Model = "gemini-flash-lite-latest"
)

$ErrorActionPreference = "Stop"

# Check API key
Write-Host "Checking GEMINI_API_KEY..." -ForegroundColor Cyan
$apiKey = [System.Environment]::GetEnvironmentVariable("GEMINI_API_KEY", "Machine")
if (-not $apiKey) {
    $apiKey = [System.Environment]::GetEnvironmentVariable("GEMINI_API_KEY", "User")
    if ($apiKey) {
        Write-Host "WARNING: API key found in User scope, not Machine scope" -ForegroundColor Yellow
        Write-Host "Recommendation: Move to Machine scope for reliability" -ForegroundColor Yellow
    } else {
        Write-Host "ERROR: GEMINI_API_KEY not found in Machine or User scope" -ForegroundColor Red
        exit 1
    }
}
Write-Host "API key found (length: $($apiKey.Length))" -ForegroundColor Green

# Test API call
Write-Host "`nTesting API with model: $Model" -ForegroundColor Cyan
try {
    $url = "https://generativelanguage.googleapis.com/v1beta/models/${Model}:generateContent?key=$apiKey"
    $body = @{
        contents = @(@{
            parts = @(@{
                text = "Say 'API test successful' in exactly 3 words."
            })
        })
    } | ConvertTo-Json -Depth 5

    $response = Invoke-RestMethod -Uri $url -Method Post -Body $body -ContentType "application/json" -TimeoutSec 30
    $text = $response.candidates[0].content.parts[0].text
    Write-Host "API response: $text" -ForegroundColor Green
    Write-Host "`nSUCCESS: Gemini API is working" -ForegroundColor Green
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    Write-Host "ERROR: API call failed (HTTP $statusCode)" -ForegroundColor Red
    if ($statusCode -eq 403) {
        Write-Host "  -> Invalid API key or insufficient permissions" -ForegroundColor Red
    } elseif ($statusCode -eq 429) {
        Write-Host "  -> Rate limited. Wait and retry." -ForegroundColor Red
    } elseif ($statusCode -eq 404) {
        Write-Host "  -> Model '$Model' not found. Check model name." -ForegroundColor Red
    } else {
        Write-Host "  -> $($_.Exception.Message)" -ForegroundColor Red
    }
    exit 1
}

# List available models
Write-Host "`nAvailable models:" -ForegroundColor Cyan
try {
    $modelsUrl = "https://generativelanguage.googleapis.com/v1beta/models?key=$apiKey"
    $models = Invoke-RestMethod -Uri $modelsUrl -TimeoutSec 15
    $models.models | ForEach-Object {
        Write-Host "  - $($_.name)" -ForegroundColor Gray
    }
} catch {
    Write-Host "  Could not list models" -ForegroundColor Yellow
}
