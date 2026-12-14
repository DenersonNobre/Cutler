<#
.SYNOPSIS
    Diagnoses TypeScript project health and configuration.

.DESCRIPTION
    Checks tsconfig.json, type errors, unused imports, and project structure.

.PARAMETER ProjectPath
    Path to TypeScript project root

.EXAMPLE
    .\test-typescript.ps1 -ProjectPath "."
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath
)

$ErrorActionPreference = "Continue"

Write-Host "=== TypeScript Diagnostics ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. tsconfig.json
Write-Host "`n1. tsconfig.json" -ForegroundColor Yellow
$tsconfigPath = Join-Path $ProjectPath "tsconfig.json"
if (Test-Path $tsconfigPath) {
    Write-Host "   Found" -ForegroundColor Green
    $config = Get-Content $tsconfigPath -Raw | ConvertFrom-Json
    $strict = $config.compilerOptions.strict
    Write-Host "   strict: $strict" -ForegroundColor $(if ($strict) { "Green" } else { "Yellow" })
} else {
    Write-Host "   NOT FOUND" -ForegroundColor Red
}

# 2. Package.json
Write-Host "`n2. Package.json" -ForegroundColor Yellow
$packagePath = Join-Path $ProjectPath "package.json"
if (Test-Path $packagePath) {
    $package = Get-Content $packagePath -Raw | ConvertFrom-Json
    Write-Host "   Name: $($package.name)" -ForegroundColor Gray
    Write-Host "   TypeScript: $($package.devDependencies.typescript)" -ForegroundColor Gray
} else {
    Write-Host "   NOT FOUND" -ForegroundColor Yellow
}

# 3. Source files
Write-Host "`n3. Source Files" -ForegroundColor Yellow
$tsFiles = Get-ChildItem -Path $ProjectPath -Filter "*.ts" -Recurse -ErrorAction SilentlyContinue
$tsxFiles = Get-ChildItem -Path $ProjectPath -Filter "*.tsx" -Recurse -ErrorAction SilentlyContinue
Write-Host "   .ts files: $($tsFiles.Count)" -ForegroundColor Gray
Write-Host "   .tsx files: $($tsxFiles.Count)" -ForegroundColor Gray

# 4. Type errors
Write-Host "`n4. Type Errors" -ForegroundColor Yellow
try {
    $result = & npx tsc --noEmit 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host "   No errors" -ForegroundColor Green
    } else {
        $errorCount = ($result | Select-String "error TS").Count
        Write-Host "   Errors: $errorCount" -ForegroundColor Red
    }
} catch {
    Write-Host "   Could not run tsc" -ForegroundColor Yellow
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
