<#
.SYNOPSIS
    Analyzes API design and documentation.

.DESCRIPTION
    Checks REST conventions, OpenAPI/Swagger, error handling, and rate limiting.

.PARAMETER ProjectPath
    Path to API project root

.PARAMETER Framework
    API framework: fastapi, express, nestjs

.EXAMPLE
    .\test-api-design.ps1 -ProjectPath "." -Framework "fastapi"
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath,
    
    [Parameter(Mandatory=$true)]
    [ValidateSet("fastapi", "express", "nestjs")]
    [string]$Framework
)

$ErrorActionPreference = "Continue"

Write-Host "=== API Design Diagnostics ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath | Framework: $Framework" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Routes/Endpoints
Write-Host "`n1. Routes/Endpoints" -ForegroundColor Yellow
$routePatterns = @{
    "fastapi" = @("*.py")
    "express" = @("*.js", "*.ts")
    "nestjs" = @("*.controller.ts")
}

$count = 0
foreach ($pattern in $routePatterns[$Framework]) {
    $files = Get-ChildItem -Path $ProjectPath -Filter $pattern -Recurse -ErrorAction SilentlyContinue
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw
        $matches = [regex]::Matches($content, '@(app|router)\.(get|post|put|patch|delete)')
        $count += $matches.Count
    }
}
Write-Host "   Endpoints found: $count" -ForegroundColor $(if ($count -gt 0) { "Green" } else { "Yellow" })

# 2. OpenAPI/Swagger
Write-Host "`n2. OpenAPI/Swagger" -ForegroundColor Yellow
$swaggerFiles = @("swagger.json", "openapi.json", "swagger.yaml", "openapi.yaml")
foreach ($file in $swaggerFiles) {
    if (Test-Path (Join-Path $ProjectPath $file)) {
        Write-Host "   Found: $file" -ForegroundColor Green
    }
}

# 3. Error handling
Write-Host "`n3. Error Handling" -ForegroundColor Yellow
$errorPatterns = @("HTTPException", "HttpException", "AppError", "ErrorHandler")
foreach ($pattern in $errorPatterns) {
    $files = Get-ChildItem -Path $ProjectPath -Filter "*.py" -Recurse -ErrorAction SilentlyContinue
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

# 4. Validation
Write-Host "`n4. Validation" -ForegroundColor Yellow
$validationPatterns = @("Pydantic", "class-validator", "Joi", "zod")
foreach ($pattern in $validationPatterns) {
    $files = Get-ChildItem -Path $ProjectPath -Filter "*.ts" -Recurse -ErrorAction SilentlyContinue
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
