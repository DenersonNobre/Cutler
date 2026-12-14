<#
.SYNOPSIS
    Diagnoses PostgreSQL database health and configuration.

.DESCRIPTION
    Checks extensions, RLS status, indexes, connections, and queries.

.PARAMETER DBName
    Database name

.PARAMETER Host
    Database host (default: localhost)

.PARAMETER Port
    Database port (default: 5432)

.EXAMPLE
    .\test-postgresql.ps1 -DBName "mydb"
    .\test-postgresql.ps1 -DBName "mydb" -Host "192.168.1.100"
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$DBName,
    
    [string]$Host = "localhost",
    [int]$Port = 5432
)

$ErrorActionPreference = "Continue"

Write-Host "=== PostgreSQL Diagnostics ===" -ForegroundColor Cyan
Write-Host "Database: $DBName | Host: $Host | Port: $Port" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Connection test
Write-Host "`n1. Connection Test" -ForegroundColor Yellow
try {
    $result = & psql -h $Host -p $Port -d $DBName -c "SELECT 1;" 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host "   OK" -ForegroundColor Green
    } else {
        Write-Host "   FAILED: $result" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "   ERROR: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# 2. Extensions
Write-Host "`n2. Extensions" -ForegroundColor Yellow
try {
    $extensions = & psql -h $Host -p $Port -d $DBName -t -c "SELECT extname FROM pg_extension ORDER BY extname;" 2>$null
    if ($extensions) {
        $extensions -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            Write-Host "   - $($_.Trim())" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not list extensions" -ForegroundColor Red
}

# 3. RLS Status
Write-Host "`n3. Row Level Security" -ForegroundColor Yellow
try {
    $rls = & psql -h $Host -p $Port -d $DBName -t -c "SELECT tablename, rowsecurity FROM pg_tables WHERE schemaname = 'public';" 2>$null
    if ($rls) {
        $rls -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            $parts = $_.Trim() -split '\s+'
            $table = $parts[0]
            $enabled = $parts[1]
            $color = if ($enabled -eq "t") { "Green" } else { "Gray" }
            Write-Host "   $table : RLS $(if ($enabled -eq 't') {'ENABLED'} else {'DISABLED'})" -ForegroundColor $color
        }
    }
} catch {
    Write-Host "   Could not check RLS status" -ForegroundColor Red
}

# 4. Indexes
Write-Host "`n4. Indexes" -ForegroundColor Yellow
try {
    $indexes = & psql -h $Host -p $Port -d $DBName -t -c "SELECT indexrelname, idx_scan FROM pg_stat_user_indexes ORDER BY idx_scan DESC LIMIT 10;" 2>$null
    if ($indexes) {
        $indexes -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not list indexes" -ForegroundColor Red
}

# 5. Active connections
Write-Host "`n5. Active Connections" -ForegroundColor Yellow
try {
    $connections = & psql -h $Host -p $Port -d $DBName -t -c "SELECT state, COUNT(*) FROM pg_stat_activity GROUP BY state;" 2>$null
    if ($connections) {
        $connections -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "   Could not list connections" -ForegroundColor Red
}

# 6. Slow queries
Write-Host "`n6. Slow Queries (>1s)" -ForegroundColor Yellow
try {
    $slow = & psql -h $Host -p $Port -d $DBName -t -c "SELECT pid, now() - query_start AS duration, query FROM pg_stat_activity WHERE state = 'active' AND now() - query_start > interval '1 second' ORDER BY duration DESC;" 2>$null
    if ($slow -and $slow.Trim()) {
        $slow -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Yellow
        }
    } else {
        Write-Host "   None found" -ForegroundColor Green
    }
} catch {
    Write-Host "   Could not check slow queries" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
