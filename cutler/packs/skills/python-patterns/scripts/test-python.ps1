<#
.SYNOPSIS
    Diagnoses Python project health and configuration.

.DESCRIPTION
    Checks pyproject.toml, virtual environment, dependencies, and linting.

.PARAMETER ProjectPath
    Path to Python project root

.EXAMPLE
    .\test-python.ps1 -ProjectPath "."
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath
)

$ErrorActionPreference = "Continue"

Write-Host "=== Python Diagnostics ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Python version
Write-Host "`n1. Python Version" -ForegroundColor Yellow
try {
    $version = python --version 2>&1
    Write-Host "   $version" -ForegroundColor Green
} catch {
    Write-Host "   Python not found" -ForegroundColor Red
}

# 2. Virtual environment
Write-Host "`n2. Virtual Environment" -ForegroundColor Yellow
$venvPath = Join-Path $ProjectPath ".venv"
if (Test-Path $venvPath) {
    Write-Host "   Found: .venv" -ForegroundColor Green
} else {
    Write-Host "   No .venv found" -ForegroundColor Yellow
}

# 3. pyproject.toml
Write-Host "`n3. pyproject.toml" -ForegroundColor Yellow
$pyprojectPath = Join-Path $ProjectPath "pyproject.toml"
if (Test-Path $pyprojectPath) {
    Write-Host "   Found" -ForegroundColor Green
    $content = Get-Content $pyprojectPath -Raw
    if ($content -match "requires-python") {
        Write-Host "   has requires-python" -ForegroundColor Gray
    }
} else {
    Write-Host "   NOT FOUND" -ForegroundColor Yellow
}

# 4. Dependencies
Write-Host "`n4. Dependencies" -ForegroundColor Yellow
$reqPath = Join-Path $ProjectPath "requirements.txt"
if (Test-Path $reqPath) {
    $count = (Get-Content $reqPath | Where-Object { $_ -match "^[a-z]" }).Count
    Write-Host "   requirements.txt: $count packages" -ForegroundColor Gray
}

# 5. Linting
Write-Host "`n5. Linting Tools" -ForegroundColor Yellow
$lintTools = @("ruff", "mypy", "black", "isort")
foreach ($tool in $lintTools) {
    $config = Get-ChildItem -Path $ProjectPath -Filter "*$tool*" -ErrorAction SilentlyContinue
    if ($config) {
        Write-Host "   $tool : found" -ForegroundColor Gray
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
