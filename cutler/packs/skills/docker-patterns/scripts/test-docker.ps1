<#
.SYNOPSIS
    Diagnoses Docker and Docker Compose health.

.DESCRIPTION
    Checks Docker daemon, containers, images, volumes, and compose status.

.PARAMETER ComposePath
    Path to docker-compose.yml

.EXAMPLE
    .\test-docker.ps1
    .\test-docker.ps1 -ComposePath "."
#>
param(
    [string]$ComposePath = "."
)

$ErrorActionPreference = "Continue"

Write-Host "=== Docker Diagnostics ===" -ForegroundColor Cyan
Write-Host "Compose Path: $ComposePath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Docker daemon
Write-Host "`n1. Docker Daemon" -ForegroundColor Yellow
try {
    $version = docker version --format '{{.Server.Version}}' 2>$null
    if ($version) {
        Write-Host "   OK: Docker $version" -ForegroundColor Green
    } else {
        Write-Host "   NOT RUNNING" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "   ERROR: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# 2. Containers
Write-Host "`n2. Containers" -ForegroundColor Yellow
try {
    $containers = docker ps -a --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>$null
    if ($containers) {
        $containers -split "`n" | Select-Object -First 10 | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No containers" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not list containers" -ForegroundColor Red
}

# 3. Images
Write-Host "`n3. Images" -ForegroundColor Yellow
try {
    $images = docker images --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}" 2>$null
    if ($images) {
        $images -split "`n" | Select-Object -First 10 | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not list images" -ForegroundColor Red
}

# 4. Volumes
Write-Host "`n4. Volumes" -ForegroundColor Yellow
try {
    $volumes = docker volume ls --format "{{.Name}}" 2>$null
    if ($volumes) {
        $volumes -split "`n" | Select-Object -First 10 | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not list volumes" -ForegroundColor Red
}

# 5. Compose status
Write-Host "`n5. Compose Status" -ForegroundColor Yellow
try {
    $composeFile = Join-Path $ComposePath "docker-compose.yml"
    if (Test-Path $composeFile) {
        Write-Host "   Found: docker-compose.yml" -ForegroundColor Green
        docker compose ps 2>$null | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No docker-compose.yml found" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not check compose" -ForegroundColor Red
}

# 6. Disk usage
Write-Host "`n6. Disk Usage" -ForegroundColor Yellow
try {
    $diskUsage = docker system df 2>$null
    if ($diskUsage) {
        $diskUsage -split "`n" | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not check disk usage" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
