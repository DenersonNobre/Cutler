<#
.SYNOPSIS
    Analyzes monitoring and observability setup.

.DESCRIPTION
    Checks logging, metrics, health checks, and tracing configuration.

.PARAMETER ProjectPath
    Path to project root

.EXAMPLE
    .\test-monitoring.ps1 -ProjectPath "."
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath
)

$ErrorActionPreference = "Continue"

Write-Host "=== Monitoring Diagnostics ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Logging
Write-Host "`n1. Logging Setup" -ForegroundColor Yellow
$loggingPatterns = @("structlog", "winston", "logging", "loguru")
$files = Get-ChildItem -Path $ProjectPath -Include "*.py","*.js","*.ts" -Recurse -ErrorAction SilentlyContinue
foreach ($pattern in $loggingPatterns) {
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

# 2. Metrics
Write-Host "`n2. Metrics Setup" -ForegroundColor Yellow
$metricsPatterns = @("prometheus", "prom-client", "metrics")
foreach ($pattern in $metricsPatterns) {
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

# 3. Health checks
Write-Host "`n3. Health Check Setup" -ForegroundColor Yellow
$healthPatterns = @("/health", "healthcheck", "liveness", "readiness")
foreach ($pattern in $healthPatterns) {
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

# 4. Tracing
Write-Host "`n4. Tracing Setup" -ForegroundColor Yellow
$tracingPatterns = @("opentelemetry", "jaeger", "zipkin", "tracer")
foreach ($pattern in $tracingPatterns) {
    foreach ($file in $files) {
        $content = Get-Content $file.FullName -Raw -ErrorAction SilentlyContinue
        if ($content -match $pattern) {
            Write-Host "   Found: $pattern in $($file.Name)" -ForegroundColor Gray
        }
    }
}

# 5. Docker health check
Write-Host "`n5. Docker Health Check" -ForegroundColor Yellow
$dockerfile = Get-ChildItem -Path $ProjectPath -Filter "Dockerfile" -ErrorAction SilentlyContinue
if ($dockerfile) {
    $content = Get-Content $dockerfile.FullName -Raw
    if ($content -match "HEALTHCHECK") {
        Write-Host "   HEALTHCHECK found in Dockerfile" -ForegroundColor Green
    } else {
        Write-Host "   No HEALTHCHECK in Dockerfile" -ForegroundColor Yellow
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
