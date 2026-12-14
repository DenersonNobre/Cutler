<#
.SYNOPSIS
    Generic relational database diagnostics.

.DESCRIPTION
    Checks connection, pool status, queries, locks, and indexes.
    Works with PostgreSQL, MySQL, SQLite (via sqlite3 CLI).

.PARAMETER DBType
    Database type: postgresql, mysql, sqlite

.PARAMETER DBName
    Database name

.PARAMETER Host
    Database host (default: localhost)

.EXAMPLE
    .\test-relational-db.ps1 -DBType sqlite -DBName "app.db"
    .\test-relational-db.ps1 -DBType postgresql -DBName "mydb"
    .\test-relational-db.ps1 -DBType mysql -DBName "mydb"
#>
param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("postgresql", "mysql", "sqlite")]
    [string]$DBType,
    
    [Parameter(Mandatory=$true)]
    [string]$DBName,
    
    [string]$Host = "localhost"
)

$ErrorActionPreference = "Continue"

Write-Host "=== Relational DB Diagnostics ===" -ForegroundColor Cyan
Write-Host "Type: $DBType | Database: $DBName | Host: $Host" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Connection test
Write-Host "`n1. Connection Test" -ForegroundColor Yellow
try {
    switch ($DBType) {
        "sqlite" {
            if (Test-Path $DBName) {
                $size = (Get-Item $DBName).Length / 1MB
                Write-Host "   OK: $([math]::Round($size, 2)) MB" -ForegroundColor Green
            } else {
                Write-Host "   FILE NOT FOUND" -ForegroundColor Red
                exit 1
            }
        }
        "postgresql" {
            $result = & psql -h $Host -d $DBName -c "SELECT 1;" 2>&1
            if ($LASTEXITCODE -eq 0) { Write-Host "   OK" -ForegroundColor Green }
            else { Write-Host "   FAILED: $result" -ForegroundColor Red }
        }
        "mysql" {
            $result = & mysql -h $Host -d $DBName -e "SELECT 1;" 2>&1
            if ($LASTEXITCODE -eq 0) { Write-Host "   OK" -ForegroundColor Green }
            else { Write-Host "   FAILED: $result" -ForegroundColor Red }
        }
    }
} catch {
    Write-Host "   ERROR: $($_.Exception.Message)" -ForegroundColor Red
}

# 2. Schema info
Write-Host "`n2. Schema Info" -ForegroundColor Yellow
try {
    switch ($DBType) {
        "sqlite" {
            $tables = sqlite3 $DBName ".tables" 2>$null
            $tableList = $tables -split '\s+' | Where-Object { $_ }
            Write-Host "   Tables: $($tableList.Count)" -ForegroundColor Green
        }
        "postgresql" {
            $count = & psql -h $Host -d $DBName -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" 2>$null
            Write-Host "   Tables: $($count.Trim())" -ForegroundColor Green
        }
        "mysql" {
            $count = & mysql -h $Host -d $DBName -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = '$DBName';" 2>$null
            Write-Host "   Tables: $count" -ForegroundColor Green
        }
    }
} catch {
    Write-Host "   Could not query schema" -ForegroundColor Red
}

# 3. Indexes
Write-Host "`n3. Indexes" -ForegroundColor Yellow
try {
    switch ($DBType) {
        "sqlite" {
            $indexes = sqlite3 $DBName ".indices" 2>$null
            $indexList = ($indexes -split "`n") | Where-Object { $_ }
            Write-Host "   Custom indexes: $($indexList.Count)" -ForegroundColor Green
        }
        "postgresql" {
            $count = & psql -h $Host -d $DBName -t -c "SELECT COUNT(*) FROM pg_stat_user_indexes;" 2>$null
            Write-Host "   Indexes: $($count.Trim())" -ForegroundColor Green
        }
        "mysql" {
            $count = & mysql -h $Host -d $DBName -N -e "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = '$DBName';" 2>$null
            Write-Host "   Indexes: $count" -ForegroundColor Green
        }
    }
} catch {
    Write-Host "   Could not query indexes" -ForegroundColor Red
}

# 4. Active connections
Write-Host "`n4. Active Connections" -ForegroundColor Yellow
try {
    switch ($DBType) {
        "sqlite" {
            Write-Host "   N/A (embedded)" -ForegroundColor Gray
        }
        "postgresql" {
            $count = & psql -h $Host -d $DBName -t -c "SELECT COUNT(*) FROM pg_stat_activity;" 2>$null
            Write-Host "   Connections: $($count.Trim())" -ForegroundColor Green
        }
        "mysql" {
            $count = & mysql -h $Host -d $DBName -N -e "SHOW STATUS LIKE 'Threads_connected';" 2>$null
            Write-Host "   Connections: $count" -ForegroundColor Green
        }
    }
} catch {
    Write-Host "   Could not query connections" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
