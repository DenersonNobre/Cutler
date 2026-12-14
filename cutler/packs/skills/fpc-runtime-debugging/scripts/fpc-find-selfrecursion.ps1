<#
.SYNOPSIS
    Finds self-recursive (infinite-recursion) functions in an FPC unit.

.DESCRIPTION
    Compiles a Free Pascal unit with the -al flag (assembler listing) and scans
    the generated .s listing for functions that CALL their own label. A function
    that calls itself is the signature of infinite recursion -> EStackOverflow.

    Intended for agentic use: non-interactive, JSON on stdout, diagnostics on
    stderr, meaningful exit codes.

.PARAMETER UnitPath
    Path to the .pas/.pp unit to analyze (required).

.PARAMETER FpcPath
    Path to fpc.exe. If omitted, resolves via Get-Command or common Lazarus
    install paths.

.PARAMETER UnitPaths
    Additional -Fu search paths (e.g., package lib directories with .ppu).

.PARAMETER OutputDir
    Where to keep the .s listing and .ppu (default: a temp dir). Use
    -KeepListing to keep them from being removed.

.PARAMETER KeepListing
    Do not delete the generated .s/.ppu files after analysis.

.PARAMETER Help
    Print usage and exit.

.EXAMPLE
    .\fpc-find-selfrecursion.ps1 -UnitPath .\Source\Breeze\Core\Breeze.Filters.pas

.EXAMPLE
    .\fpc-find-selfrecursion.ps1 -UnitPath .\unit.pas -UnitPaths .\Builds\Core\lib\x86_64-win64 -KeepListing

.OUTPUT
    JSON on stdout:
    {
      "unit": "Breeze.Filters",
      "fpc": "C:\\fpc\\bin\\x86_64-win64\\fpc.exe",
      "listing": "C:\\Temp\\...\\Breeze.Filters.s",
      "self_recursive_functions": [
        { "function": "BREEZE.FILTERS$_$..._LENGTH$VARIANT$$VARIANT", "call_sites": 2 }
      ],
      "total_functions": 21
    }

.EXITCODE
    0  success (analysis completed)
    1  unit compile failed
    2  assembler listing not produced
    3  fpc not found
    4  unit file not found
    5  missing required argument (-UnitPath)
#>
param(
    [Parameter(Mandatory = $true)]
    [string]$UnitPath,
    [string]$FpcPath,
    [string[]]$UnitPaths,
    [string]$OutputDir,
    [switch]$KeepListing,
    [switch]$Help
)

function Write-Stderr {
    param([string]$Message)
    [Console]::Error.WriteLine($Message)
}

function Resolve-Fpc {
    if ($FpcPath) {
        if (-not (Test-Path -LiteralPath $FpcPath)) {
            Write-Stderr "ERROR: FpcPath does not exist: $FpcPath"
            exit 3
        }
        return (Resolve-Path -LiteralPath $FpcPath).Path
    }
    $cmd = Get-Command fpc.exe -ErrorAction SilentlyContinue
    if ($cmd) {
        return $cmd.Source
    }
    $candidates = @(
        "$env:ProgramFiles\lazarus\fpc\*\bin\*\fpc.exe",
        "$env:LOCALAPPDATA\lazarus\fpc\*\bin\*\fpc.exe",
        "A:\Desenvolvimento\Lazarus\Lazarus-4.6\fpc\3.2.2\bin\x86_64-win64\fpc.exe"
    )
    foreach ($pattern in $candidates) {
        $hit = Get-ChildItem -Path $pattern -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($hit) {
            return $hit.FullName
        }
    }
    return $null
}

function Show-Help {
    Get-Content -LiteralPath $PSCommandPath -TotalCount 60 |
        Where-Object { $_ -match '^\s{4}[A-Za-z.]|^\.SYNOPSIS|^\.DESCRIPTION|^\.PARAMETER|^\.EXAMPLE|^\.OUTPUT|^\.EXITCODE' } |
        ForEach-Object { $_.Trim() }
}

if ($Help) {
    Show-Help
    exit 0
}

if (-not $UnitPath) {
    Write-Stderr "ERROR: -UnitPath is required. Run with -Help for usage."
    exit 5
}
if (-not (Test-Path -LiteralPath $UnitPath)) {
    Write-Stderr "ERROR: unit file not found: $UnitPath"
    exit 4
}

$fpc = Resolve-Fpc
if (-not $fpc) {
    Write-Stderr "ERROR: fpc.exe not found. Pass -FpcPath explicitly."
    exit 3
}

$unitFull = (Resolve-Path -LiteralPath $UnitPath).Path
$baseName = [System.IO.Path]::GetFileNameWithoutExtension($unitFull)
$work = $OutputDir
if (-not $work) {
    $work = Join-Path $env:TEMP ("fpc-sr-" + [guid]::NewGuid().ToString("N"))
}
New-Item -ItemType Directory -Path $work -Force | Out-Null

$fpcArgs = @(
    "-al",
    "-FU$work",
    "-FE$work"
)
foreach ($up in $UnitPaths) {
    if ($up) {
        $fpcArgs += "-Fu$up"
    }
}
$fpcArgs += $unitFull

Write-Stderr "INFO: compiling with -al -> $work"
& $fpc @fpcArgs 2>&1 | Out-Null
$compileExit = $LASTEXITCODE
if ($compileExit -ne 0) {
    Write-Stderr "ERROR: unit compile failed (exit $compileExit). Check the unit compiles standalone with -Fu paths."
    exit 1
}

$listing = Join-Path $work "$baseName.s"
if (-not (Test-Path -LiteralPath $listing)) {
    Write-Stderr "ERROR: assembler listing not produced at $listing"
    exit 2
}

$content = Get-Content -LiteralPath $listing -Raw
$globals = [regex]::Matches($content, '(?m)^\.globl\s+(.+)$') |
    ForEach-Object { $_.Groups[1].Value.Trim() } |
    Where-Object { $_ -ne '' }

$selfRecursive = @()
foreach ($g in $globals) {
    $pattern = '(?mi)^\s*call\s+' + [regex]::Escape($g) + '\b'
    $count = [regex]::Matches($content, $pattern).Count
    if ($count -gt 0) {
        $selfRecursive += [PSCustomObject]@{
            function   = $g
            call_sites = $count
        }
    }
}

$result = [PSCustomObject]@{
    unit                     = $baseName
    fpc                      = $fpc
    listing                  = $listing
    self_recursive_functions = $selfRecursive
    total_functions          = $globals.Count
}

$result | ConvertTo-Json -Depth 4

if (-not $KeepListing) {
    Remove-Item -LiteralPath (Join-Path $work "$baseName.s") -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath (Join-Path $work "$baseName.o") -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath (Join-Path $work "$baseName.ppu") -Force -ErrorAction SilentlyContinue
}

exit 0