<#
.SYNOPSIS
    Diagnoses Gitea Actions runner and job status.

.DESCRIPTION
    Checks runner registration, labels, network connectivity, and recent job status.
    Useful for troubleshooting pending jobs or failed pipelines.

.PARAMETER GiteaUrl
    Gitea URL (default: http://gitea.lan)

.PARAMETER RunnerContainer
    Runner container name (default: devops-act_runner)

.EXAMPLE
    .\diagnose-gitea-runner.ps1
    .\diagnose-gitea-runner.ps1 -GiteaUrl "http://gitea:3000"
#>
param(
    [string]$GiteaUrl = "http://gitea.lan",
    [string]$RunnerContainer = "devops-act_runner"
)

$ErrorActionPreference = "Continue"

Write-Host "=== Gitea Runner Diagnostics ===" -ForegroundColor Cyan
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Check runner container
Write-Host "`n1. Runner Container Status" -ForegroundColor Yellow
try {
    $status = docker inspect --format='{{.State.Status}}' $RunnerContainer 2>$null
    if ($status -eq "running") {
        Write-Host "   Container: RUNNING" -ForegroundColor Green
    } else {
        Write-Host "   Container: $status" -ForegroundColor Red
    }
} catch {
    Write-Host "   Container: NOT FOUND" -ForegroundColor Red
}

# 2. Check runner labels
Write-Host "`n2. Runner Labels" -ForegroundColor Yellow
try {
    $labels = docker exec $RunnerContainer cat /data/.runner 2>$null | ConvertFrom-Json
    $labels.labels | ForEach-Object {
        Write-Host "   - $_" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not read labels" -ForegroundColor Red
}

# 3. Check network
Write-Host "`n3. Network Connectivity" -ForegroundColor Yellow
try {
    $networks = docker network ls --format '{{.Name}}' | Where-Object { $_ -match "devops|gitea" }
    $networks | ForEach-Object {
        Write-Host "   Network: $_" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not list networks" -ForegroundColor Red
}

# 4. Check Gitea API
Write-Host "`n4. Gitea API Health" -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$GiteaUrl/api/v1/version" -TimeoutSec 5
    Write-Host "   Version: $($health.version)" -ForegroundColor Green
} catch {
    Write-Host "   API unreachable: $($_.Exception.Message)" -ForegroundColor Red
}

# 5. Recent runs (from SQLite)
Write-Host "`n5. Recent Runs (from SQLite)" -ForegroundColor Yellow
try {
    $dbPath = "/tmp/gitea.db"
    docker cp devops-gitea:/data/gitea/gitea.db $dbPath 2>$null
    if (Test-Path $dbPath) {
        $runs = sqlite3 $dbPath "SELECT id, name, status, created FROM action_run ORDER BY created DESC LIMIT 5;"
        $runs | ForEach-Object {
            $parts = $_ -split '\|'
            $statusColor = if ($parts[2] -eq "1") { "Green" } else { "Red" }
            Write-Host "   Run $($parts[0]): $($parts[1]) - Status: $($parts[2])" -ForegroundColor $statusColor
        }
        Remove-Item $dbPath -Force -ErrorAction SilentlyContinue
    }
} catch {
    Write-Host "   Could not query SQLite" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
