param(
    [string]$Root = "."
)
$ErrorActionPreference = 'Stop'

$exts = @('.pas', '.pp', '.lpr', '.lfm', '.lpk', '.lpi', '.inc')
$skipDirs = @('__history', '__recovery', '.git', 'builds', 'deploy', 'lib', 'backup')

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

    # 1. Checar presenca de U+FFFD cru (bytes EF BF BD) indicando corrupcao irreversivel previa
    for ($i = 0; $i -le $bytes.Length - 3; $i++) {
        if ($bytes[$i] -eq 0xEF -and $bytes[$i + 1] -eq 0xBF -and $bytes[$i + 2] -eq 0xBD) {
            $problems.Add('U+FFFD-corrompido')
            break
        }
    }

    # 2. Validar se os bytes decodificam como UTF-8 estrito
    try {
        [void]$utf8Strict.GetString($bytes)
    } catch {
        $problems.Add('ANSI-1252-invalido-em-UTF8')
    }

    if ($problems.Count -gt 0) {
        $offenders.Add("  FALHA: $rel -> " + ($problems -join ','))
    }
}

Write-Host "[check_lazarus_encoding] $checked arquivos verificados em $([System.IO.Path]::GetFileName($rootPath))/"
foreach ($o in $offenders) { Write-Host $o }
if ($offenders.Count -gt 0) {
    Write-Host "[check_lazarus_encoding] $($offenders.Count) arquivo(s) violam o padrao UTF-8 do Lazarus."
    exit 1
}
Write-Host "[check_lazarus_encoding] OK - todos os arquivos estao em conformidade com UTF-8."
exit 0
