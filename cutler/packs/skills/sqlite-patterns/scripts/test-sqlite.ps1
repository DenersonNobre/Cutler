<#
.SYNOPSIS
    Diagnoses SQLite database health and configuration.

.DESCRIPTION
    Checks DB integrity, PRAGMA settings, table structure, indexes,
    and reports common issues.

.PARAMETER DBPath
    Path to SQLite database file

.EXAMPLE
    .\test-sqlite.ps1 -DBPath "app.db"
    .\test-sqlite.ps1 -DBPath "$HOME/.local/share/opencode/opencode.db"
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$DBPath
)

$ErrorActionPreference = "Continue"

Write-Host "=== SQLite Diagnostics ===" -ForegroundColor Cyan
Write-Host "Database: $DBPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. File check
Write-Host "`n1. File Check" -ForegroundColor Yellow
if (Test-Path $DBPath) {
    $file = Get-Item $DBPath
    $sizeMB = [math]::Round($file.Length / 1MB, 2)
    Write-Host "   EXISTS: $sizeMB MB" -ForegroundColor Green
    Write-Host "   Modified: $($file.LastWriteTime)" -ForegroundColor Gray
} else {
    Write-Host "   NOT FOUND" -ForegroundColor Red
    exit 1
}

# 2. PRAGMA settings
Write-Host "`n2. PRAGMA Settings" -ForegroundColor Yellow
try {
    $journalMode = sqlite3 $DBPath "PRAGMA journal_mode;" 2>$null
    $busyTimeout = sqlite3 $DBPath "PRAGMA busy_timeout;" 2>$null
    $synchronous = sqlite3 $DBPath "PRAGMA synchronous;" 2>$null
    $foreignKeys = sqlite3 $DBPath "PRAGMA foreign_keys;" 2>$null
    $cacheSize = sqlite3 $DBPath "PRAGMA cache_size;" 2>$null
    $userVersion = sqlite3 $DBPath "PRAGMA user_version;" 2>$null

    Write-Host "   journal_mode: $journalMode" -ForegroundColor $(if ($journalMode -eq "wal") { "Green" } else { "Yellow" })
    Write-Host "   busy_timeout: $busyTimeout" -ForegroundColor $(if ([int]$busyTimeout -ge 5000) { "Green" } else { "Yellow" })
    Write-Host "   synchronous: $synchronous" -ForegroundColor $(if ($synchronous -eq "normal") { "Green" } else { "Yellow" })
    Write-Host "   foreign_keys: $foreignKeys" -ForegroundColor $(if ($foreignKeys -eq "on") { "Green" } else { "Red" })
    Write-Host "   cache_size: $cacheSize" -ForegroundColor Gray
    Write-Host "   user_version: $userVersion" -ForegroundColor Gray
} catch {
    Write-Host "   Could not read PRAGMAs" -ForegroundColor Red
}

# 3. Tables
Write-Host "`n3. Tables" -ForegroundColor Yellow
try {
    $tables = sqlite3 $DBPath ".tables" 2>$null
    if ($tables) {
        $tableList = $tables -split '\s+' | Where-Object { $_ }
        Write-Host "   Count: $($tableList.Count)" -ForegroundColor Green
        $tableList | ForEach-Object {
            $count = sqlite3 $DBPath "SELECT COUNT(*) FROM $_;" 2>$null
            Write-Host "   - $_ ($count rows)" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No tables found" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not list tables" -ForegroundColor Red
}

# 4. Schema check
Write-Host "`n4. Schema" -ForegroundColor Yellow
try {
    $schema = sqlite3 $DBPath ".schema" 2>$null
    $lineCount = ($schema -split "`n").Count
    Write-Host "   Schema lines: $lineCount" -ForegroundColor Gray
    
    # Check for IF NOT EXISTS
    if ($schema -match "CREATE TABLE (?!\bIF NOT EXISTS\b)") {
        Write-Host "   WARNING: Some CREATE TABLE lack IF NOT EXISTS" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not read schema" -ForegroundColor Red
}

# 5. Indexes
Write-Host "`n5. Indexes" -ForegroundColor Yellow
try {
    $indexes = sqlite3 $DBPath ".indices" 2>$null
    if ($indexes) {
        $indexList = $indexes -split "`n" | Where-Object { $_ }
        Write-Host "   Count: $($indexList.Count)" -ForegroundColor Green
    } else {
        Write-Host "   No custom indexes" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not list indexes" -ForegroundColor Red
}

# 6. Integrity check
Write-Host "`n6. Integrity Check" -ForegroundColor Yellow
try {
    $integrity = sqlite3 $DBPath "PRAGMA integrity_check;" 2>$null
    if ($integrity -eq "ok") {
        Write-Host "   OK" -ForegroundColor Green
    } else {
        Write-Host "   ISSUES: $integrity" -ForegroundColor Red
    }
} catch {
    Write-Host "   Could not run integrity check" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
