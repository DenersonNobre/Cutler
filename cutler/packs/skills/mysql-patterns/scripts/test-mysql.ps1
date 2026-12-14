<#
.SYNOPSIS
    Diagnoses MySQL database health and configuration.

.DESCRIPTION
    Checks charset, engine, indexes, connections, and queries.

.PARAMETER DBName
    Database name

.PARAMETER Host
    Database host (default: localhost)

.PARAMETER Port
    Database port (default: 3306)

.EXAMPLE
    .\test-mysql.ps1 -DBName "mydb"
    .\test-mysql.ps1 -DBName "mydb" -Host "192.168.1.100"
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$DBName,
    
    [string]$Host = "localhost",
    [int]$Port = 3306
)

$ErrorActionPreference = "Continue"

Write-Host "=== MySQL Diagnostics ===" -ForegroundColor Cyan
Write-Host "Database: $DBName | Host: $Host | Port: $Port" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Connection test
Write-Host "`n1. Connection Test" -ForegroundColor Yellow
try {
    $result = & mysql -h $Host -P $Port -d $DBName -e "SELECT 1;" 2>&1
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

# 2. Charset
Write-Host "`n2. Charset & Collation" -ForegroundColor Yellow
try {
    $charset = & mysql -h $Host -P $Port -d $DBName -N -e "SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = '$DBName';" 2>$null
    if ($charset) {
        $parts = $charset -split "`t"
        Write-Host "   Charset: $($parts[0])" -ForegroundColor $(if ($parts[0] -eq "utf8mb4") { "Green" } else { "Yellow" })
        Write-Host "   Collation: $($parts[1])" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not check charset" -ForegroundColor Red
}

# 3. Tables by engine
Write-Host "`n3. Tables by Engine" -ForegroundColor Yellow
try {
    $tables = & mysql -h $Host -P $Port -d $DBName -N -e "SELECT ENGINE, COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = '$DBName' GROUP BY ENGINE;" 2>$null
    if ($tables) {
        $tables -split "`n" | Where-Object { $_.Trim() } | ForEach-Object {
            $parts = $_ -split "`t"
            $engine = $parts[0]
            $count = $parts[1]
            $color = if ($engine -eq "InnoDB") { "Green" } else { "Yellow" }
            Write-Host "   $engine : $count tables" -ForegroundColor $color
        }
    }
} catch {
    Write-Host "   Could not list tables" -ForegroundColor Red
}

# 4. Indexes
Write-Host "`n4. Indexes" -ForegroundColor Yellow
try {
    $indexes = & mysql -h $Host -P $Port -d $DBName -N -e "SELECT TABLE_NAME, INDEX_NAME, CARDINALITY FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = '$DBName' AND SEQ_IN_INDEX = 1 ORDER BY CARDINALITY DESC LIMIT 10;" 2>$null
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
    $connections = & mysql -h $Host -P $Port -d $DBName -N -e "SELECT COUNT(*) FROM information_schema.processlist WHERE db = '$DBName';" 2>$null
    Write-Host "   Connections: $connections" -ForegroundColor $(if ([int]$connections -gt 20) { "Yellow" } else { "Green" })
} catch {
    Write-Host "   Could not count connections" -ForegroundColor Red
}

# 6. Slow queries
Write-Host "`n6. Slow Queries (>1s)" -ForegroundColor Yellow
try {
    $slow = & mysql -h $Host -P $Port -d $DBName -N -e "SELECT ID, USER, HOST, TIME, INFO FROM information_schema.processlist WHERE db = '$DBName' AND TIME > 1 AND INFO IS NOT NULL;" 2>$null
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
