<#
.SYNOPSIS
    Diagnoses opencode serve health and common issues.

.DESCRIPTION
    Checks server health, version, session creation, DB integrity,
    and reports common configuration problems.

.PARAMETER Port
    opencode serve port (default: 3000)

.PARAMETER SkipDBCheck
    Skip database integrity check

.EXAMPLE
    .\test-opencode-serve.ps1
    .\test-opencode-serve.ps1 -Port 3000
#>
param(
    [int]$Port = 3000,
    [switch]$SkipDBCheck
)

$ErrorActionPreference = "Continue"
$baseUrl = "http://localhost:$Port"

Write-Host "=== opencode Serve Diagnostics ===" -ForegroundColor Cyan
Write-Host "Port: $Port" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Health check
Write-Host "`n1. Health Check" -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/global/health" -TimeoutSec 5
    Write-Host "   Status: $(if ($health.healthy) { 'HEALTHY' } else { 'UNHEALTHY' })" -ForegroundColor $(if ($health.healthy) { 'Green' } else { 'Red' })
    Write-Host "   Version: $($health.version)" -ForegroundColor Gray
} catch {
    Write-Host "   ERROR: Server unreachable" -ForegroundColor Red
    Write-Host "   $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "`n   Is opencode serve running? Start with: opencode serve" -ForegroundColor Yellow
    exit 1
}

# 2. Session creation
Write-Host "`n2. Session Creation" -ForegroundColor Yellow
try {
    $body = @{ title = "diagnostic-test" } | ConvertTo-Json
    $session = Invoke-RestMethod -Uri "$baseUrl/session" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 10
    Write-Host "   Session ID: $($session.id)" -ForegroundColor Green
    $testSessionId = $session.id
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    Write-Host "   ERROR: Failed to create session (HTTP $statusCode)" -ForegroundColor Red
    if ($statusCode -eq 500) {
        Write-Host "   Possible DB corruption - restart opencode serve" -ForegroundColor Yellow
    }
}

# 3. Message sending (if session created)
if ($testSessionId) {
    Write-Host "`n3. Message Sending" -ForegroundColor Yellow
    try {
        $msgBody = @{
            model = @{ providerID = "zen"; modelID = "deepseek-v4-flash-free" }
            parts = @(@{ type = "text"; text = "Say 'test ok' in 2 words" })
        } | ConvertTo-Json -Depth 5
        $response = Invoke-RestMethod -Uri "$baseUrl/session/$testSessionId/message" -Method Post -Body $msgBody -ContentType "application/json" -TimeoutSec 30
        Write-Host "   Response received: $($response.Length) chars" -ForegroundColor Green
    } catch {
        Write-Host "   ERROR: Failed to send message" -ForegroundColor Red
        Write-Host "   $($_.Exception.Message)" -ForegroundColor Red
    }

    # Cleanup
    try {
        Invoke-RestMethod -Uri "$baseUrl/session/$testSessionId" -Method Delete -TimeoutSec 5 | Out-Null
        Write-Host "   Test session cleaned up" -ForegroundColor Gray
    } catch {}
}

# 4. SSE connection
Write-Host "`n4. SSE Connection" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/event" -Method Get -TimeoutSec 3 -ErrorAction Stop
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    if ($statusCode -eq 200 -or $_.Exception.Message -match "stream") {
        Write-Host "   SSE endpoint reachable" -ForegroundColor Green
    } else {
        Write-Host "   SSE endpoint returned HTTP $statusCode" -ForegroundColor Yellow
    }
}

# 5. DB check
if (-not $SkipDBCheck) {
    Write-Host "`n5. Database Check" -ForegroundColor Yellow
    $dbPath = "$HOME/.local/share/opencode/opencode.db"
    if (Test-Path $dbPath) {
        $dbSize = (Get-Item $dbPath).Length / 1MB
        Write-Host "   DB exists: $([math]::Round($dbSize, 1)) MB" -ForegroundColor Gray
        try {
            $projectCount = sqlite3 $dbPath "SELECT COUNT(*) FROM project;" 2>$null
            Write-Host "   Projects: $projectCount" -ForegroundColor Green
        } catch {
            Write-Host "   Could not query DB (may be locked)" -ForegroundColor Yellow
        }
    } else {
        Write-Host "   DB not found at expected path" -ForegroundColor Yellow
    }
}

# 6. Config check
Write-Host "`n6. Configuration" -ForegroundColor Yellow
$apiKey = [System.Environment]::GetEnvironmentVariable("GEMINI_API_KEY", "Machine")
if ($apiKey) {
    Write-Host "   GEMINI_API_KEY: Set (Machine scope)" -ForegroundColor Green
} else {
    $apiKey = [System.Environment]::GetEnvironmentVariable("GEMINI_API_KEY", "User")
    if ($apiKey) {
        Write-Host "   GEMINI_API_KEY: Set (User scope - recommend Machine)" -ForegroundColor Yellow
    } else {
        Write-Host "   GEMINI_API_KEY: Not set" -ForegroundColor Red
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
