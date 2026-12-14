param(
    [string]$Root = "."
)
$ErrorActionPreference = 'Stop'

$exts = @('.pas', '.dfm', '.dpr', '.inc', '.dpk')
$skipDirs = @('__history', '__recovery', '.git', 'builds', 'deploy')

$rootPath = (Resolve-Path -LiteralPath $Root).Path
$utf8Strict = [System.Text.UTF8Encoding]::new($false, $true)

$checked = 0
$offenders = New-Object System.Collections.Generic.List[string]

$files = Get-ChildItem -LiteralPath $rootPath -Recurse -File
foreach ($f in $files) {
    if ($exts -notcontains $f.Extension.ToLowerInvariant()) { continue }

    $rel = $f.FullName.Substring($rootPath.Length + 1)
    $skip = $false
    foreach ($seg in ($rel -split '[\\/]')) {
        if ($skipDirs -contains $seg.ToLowerInvariant()) { $skip = $true; break }
    }
    if ($skip) { continue }
    $checked++

    $bytes = [System.IO.File]::ReadAllBytes($f.FullName)
    $problems = New-Object System.Collections.Generic.List[string]

    if ($bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF) {
        $problems.Add('BOM-UTF8')
    }

    for ($i = 0; $i -le $bytes.Length - 3; $i++) {
        if ($bytes[$i] -eq 0xEF -and $bytes[$i + 1] -eq 0xBF -and $bytes[$i + 2] -eq 0xBD) {
            $problems.Add('U+FFFD-cru')
            break
        }
    }

    if ($problems -notcontains 'BOM-UTF8') {
        $hasHigh = $false
        foreach ($b in $bytes) {
            if ($b -ge 0x80) { $hasHigh = $true; break }
        }
        if ($hasHigh) {
            try {
                [void]$utf8Strict.GetString($bytes)
                $problems.Add('UTF8-sem-BOM')
            } catch {
                # byte invalido para UTF-8 = ANSI-1252 legitimo
            }
        }
    }

    if ($problems.Count -gt 0) {
        $offenders.Add("  FALHA: $rel -> " + ($problems -join ','))
    }
}

Write-Host "[check_encoding] $checked arquivos verificados em $([System.IO.Path]::GetFileName($rootPath))/"
foreach ($o in $offenders) { Write-Host $o }
if ($offenders.Count -gt 0) {
    Write-Host "[check_encoding] $($offenders.Count) arquivo(s) violam o padrao ANSI-1252."
    exit 1
}
Write-Host "[check_encoding] OK - nenhum desvio de encoding."
exit 0
