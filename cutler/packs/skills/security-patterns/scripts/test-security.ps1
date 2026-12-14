<#
.SYNOPSIS
    Audits security configuration in a project.

.DESCRIPTION
    Checks for hardcoded secrets, CORS configuration, authentication setup,
    and common security issues.

.PARAMETER ProjectPath
    Path to project root

.EXAMPLE
    .\test-security.ps1 -ProjectPath "."
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath
)

$ErrorActionPreference = "Continue"

Write-Host "=== Security Audit ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Hardcoded secrets
Write-Host "`n1. Hardcoded Secrets Check" -ForegroundColor Yellow
$secretPatterns = @(
    'password\s*=\s*["\'][^"\']+["\']',
    'secret\s*=\s*["\'][^"\']+["\']',
    'api_key\s*=\s*["\'][^"\']+["\']',
    'AWS_ACCESS_KEY',
    'PRIVATE_KEY'
)

$foundSecrets = 0
$files = Get-ChildItem -Path $ProjectPath -Include "*.py","*.js","*.ts" -Recurse -ErrorAction SilentlyContinue
foreach ($file in $files) {
    $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
    foreach ($pattern in $secretPatterns) {
        if ($content -match $pattern) {
            Write-Host "   FOUND: $pattern in $($file.Name)" -ForegroundColor Red
            $foundSecrets++
        }
    }
}
if ($foundSecrets -eq 0) {
    Write-Host "   No hardcoded secrets found" -ForegroundColor Green
}

# 2. .env files
Write-Host "`n2. .env Files Check" -ForegroundColor Yellow
$envFiles = Get-ChildItem -Path $ProjectPath -Filter ".env*" -Recurse -ErrorAction SilentlyContinue
if ($envFiles) {
    foreach ($file in $envFiles) {
        Write-Host "   Found: $($file.Name)" -ForegroundColor Yellow
    }
    $gitignore = Get-ChildItem -Path $ProjectPath -Filter ".gitignore" -ErrorAction SilentlyContinue
    if ($gitignore) {
        $content = Get-Content $gitignore.FullName -Raw
        if ($content -match "\.env") {
            Write-Host "   .env is in .gitignore" -ForegroundColor Green
        } else {
            Write-Host "   WARNING: .env NOT in .gitignore" -ForegroundColor Red
        }
    }
} else {
    Write-Host "   No .env files found" -ForegroundColor Gray
}

# 3. CORS configuration
Write-Host "`n3. CORS Configuration" -ForegroundColor Yellow
$corsFiles = Get-ChildItem -Path $ProjectPath -Include "*.py","*.js","*.ts" -Recurse -ErrorAction SilentlyContinue
foreach ($file in $corsFiles) {
    $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
    if ($content -match "allow_origins.*\*") {
        Write-Host "   WARNING: CORS allows all origins in $($file.Name)" -ForegroundColor Red
    }
}

# 4. Authentication setup
Write-Host "`n4. Authentication Setup" -ForegroundColor Yellow
$authPatterns = @("JWT", "OAuth", "Bearer", "passport")
foreach ($pattern in $authPatterns) {
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

Write-Host "`n=== Audit Complete ===" -ForegroundColor Cyan
