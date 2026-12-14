<#
.SYNOPSIS
    Validates NestJS authentication setup.

.DESCRIPTION
    Checks auth module configuration, validates JWT setup, tests protected routes,
    and reports common configuration issues.

.PARAMETER AppUrl
    Application URL (default: http://localhost:3000)

.EXAMPLE
    .\validate-nestjs-auth.ps1
    .\validate-nestjs-auth.ps1 -AppUrl "http://localhost:4000"
#>
param(
    [string]$AppUrl = "http://localhost:3000"
)

$ErrorActionPreference = "Continue"

Write-Host "=== NestJS Auth Validation ===" -ForegroundColor Cyan
Write-Host "App URL: $AppUrl" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Check if app is running
Write-Host "`n1. Application Health" -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$AppUrl/health" -TimeoutSec 5
    Write-Host "   App is running" -ForegroundColor Green
} catch {
    Write-Host "   App unreachable: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "   Start the app first, then re-run this script" -ForegroundColor Yellow
    exit 1
}

# 2. Test unauthenticated access to protected route
Write-Host "`n2. Unauthenticated Access (expect 401)" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$AppUrl/api/profile" -Method Get -TimeoutSec 5 -ErrorAction Stop
    Write-Host "   FAIL: Got $($response.StatusCode) instead of 401" -ForegroundColor Red
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    if ($statusCode -eq 401) {
        Write-Host "   PASS: Got 401 as expected" -ForegroundColor Green
    } else {
        Write-Host "   WARN: Got $statusCode (expected 401)" -ForegroundColor Yellow
    }
}

# 3. Test with invalid JWT
Write-Host "`n3. Invalid JWT (expect 401)" -ForegroundColor Yellow
try {
    $headers = @{ "Authorization" = "Bearer invalid-token-12345" }
    $response = Invoke-WebRequest -Uri "$AppUrl/api/profile" -Method Get -Headers $headers -TimeoutSec 5 -ErrorAction Stop
    Write-Host "   FAIL: Got $($response.StatusCode) instead of 401" -ForegroundColor Red
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    if ($statusCode -eq 401) {
        Write-Host "   PASS: Got 401 as expected" -ForegroundColor Green
    } else {
        Write-Host "   WARN: Got $statusCode (expected 401)" -ForegroundColor Yellow
    }
}

# 4. Test registration endpoint
Write-Host "`n4. Registration Endpoint" -ForegroundColor Yellow
try {
    $body = @{
        email = "test-$(Get-Random)@example.com"
        password = "Test1234!"
    } | ConvertTo-Json
    $response = Invoke-RestMethod -Uri "$AppUrl/api/auth/register" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
    Write-Host "   PASS: Registration works" -ForegroundColor Green
    Write-Host "   User ID: $($response.user.id)" -ForegroundColor Gray
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    Write-Host "   Status: $statusCode" -ForegroundColor Yellow
}

# 5. Test rate limiting
Write-Host "`n5. Rate Limiting" -ForegroundColor Yellow
try {
    $headers = @{ "Content-Type" = "application/json" }
    $body = @{ email = "test@test.com"; password = "wrong" } | ConvertTo-Json
    $responses = @()
    for ($i = 0; $i -lt 12; $i++) {
        try {
            $response = Invoke-WebRequest -Uri "$AppUrl/api/auth/login" -Method Post -Body $body -Headers $headers -TimeoutSec 2 -ErrorAction Stop
            $responses += $response.StatusCode
        } catch {
            $responses += $_.Exception.Response.StatusCode.value__
        }
    }
    $rateLimited = $responses -contains 429
    if ($rateLimited) {
        Write-Host "   PASS: Rate limiting is active" -ForegroundColor Green
    } else {
        Write-Host "   WARN: No 429 responses (rate limiting may not be configured)" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not test rate limiting" -ForegroundColor Yellow
}

# Summary
Write-Host "`n=== Validation Complete ===" -ForegroundColor Cyan
Write-Host "Review any WARN/FAIL items above" -ForegroundColor Gray
