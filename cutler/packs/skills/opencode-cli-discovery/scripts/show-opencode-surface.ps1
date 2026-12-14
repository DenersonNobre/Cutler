<#
.SYNOPSIS
    Mostra a superficie REAL do CLI do opencode instalado: o executavel por tras do shim do
    PATH, a versao, os agentes/subagentes registrados e o catalogo de modelos.

.DESCRIPTION
    Nao confia na doc nem em memoria: pergunta ao proprio CLI. O PATH costuma expor o shim do
    npm (`opencode.ps1`/`.cmd`), que nao serve para `Start-Process` nem para gate que procura
    binario - este script deriva o `.exe` real A PARTIR do proprio shim (o nome do pacote ja
    mudou com o tempo: derive, nao decore).

    `opencode agent list` (V1) foi removido no V2: o comando usado aqui e `debug agents`,
    que devolve JSON puro (array com id/name/mode/hidden/permissions).

    Saida: JSON no stdout (o campo `diagnostics` carrega o rastro da resolucao), sem prompt
    interativo (shell headless).

    Diagnostico NAO vai para o stderr: no Windows, stderr de processo nativo volta ao chamador
    como `NativeCommandError` - ruido que um agente le como falha do script. Vai para
    `Write-Verbose` (rode com `-Verbose`) e para o JSON.

.PARAMETER Cli
    Caminho explicito do opencode.exe. Default: resolve a partir do PATH.

.PARAMETER SkipAgents
    Pula `debug agents` e `models` (devolve so executavel, versao e diagnostico).

.EXAMPLE
    pwsh -NoProfile -File scripts/show-opencode-surface.ps1

.EXAMPLE
    pwsh -NoProfile -File scripts/show-opencode-surface.ps1 -Cli 'C:\...\opencode.exe' -SkipAgents

.NOTES
    Exit codes:
      0 = ok
      1 = executavel nao resolvido (PATH sem shim e sem -Cli valido)
      2 = o CLI respondeu erro em `debug agents` ou `models` (ver campo `probes`)
#>
[CmdletBinding()]
param(
    [string]$Cli,
    [switch]$SkipAgents
)

[Console]::OutputEncoding = [Text.Encoding]::UTF8
$script:diag = @()

function Write-Diag {
    param([string]$Message)
    $script:diag += $Message
    Write-Verbose $Message
}

function Resolve-CliPath {
    param([string]$Explicit)

    if ($Explicit) {
        if (-not (Test-Path -LiteralPath $Explicit)) {
            Write-Diag "caminho informado nao existe: $Explicit"
            return $null
        }
        return (Resolve-Path -LiteralPath $Explicit).Path
    }

    $cmd = Get-Command opencode -ErrorAction SilentlyContinue
    if (-not $cmd) { Write-Diag 'opencode nao esta no PATH'; return $null }
    $src = [string]$cmd.Source
    if ($src -match '\.exe$' -and (Test-Path -LiteralPath $src)) { return $src }

    Write-Diag "PATH resolve para um shim ($src); derivando o .exe ao lado dele"
    $dir = Split-Path -Parent $src
    $candidates = @(
        (Join-Path $dir 'node_modules\@opencode\cli\bin\opencode.exe'),
        (Join-Path $dir '..\node_modules\@opencode\cli\bin\opencode.exe'),
        (Join-Path $dir 'node_modules\@opencode-ai\cli\bin\opencode.exe'),
        (Join-Path $dir 'node_modules\opencode-ai\bin\opencode.exe')
    )

    # O shim cita o caminho real (`$basedir` no .ps1, `%dp0%` no .cmd): vale mais que o chute.
    try {
        $raw = Get-Content -LiteralPath $src -Raw -ErrorAction Stop
        $pattern = '(?:(?:\$basedir|%dp0%|%~dp0)[\\/]|[A-Za-z]:\\)[^"''\s<>|]*opencode\.exe'
        foreach ($match in [regex]::Matches($raw, $pattern)) {
            $cand = $match.Value -replace '(?i)^\$basedir[\\/]', ''
            $cand = $cand -replace '(?i)^%(?:~?dp0)%[\\/]?', ''
            if ($cand -notmatch '^[A-Za-z]:') { $cand = Join-Path $dir $cand }
            $candidates += $cand
        }
    } catch {
        Write-Diag "shim ilegivel: $($_.Exception.Message)"
    }

    foreach ($cand in $candidates) {
        if ($cand -and (Test-Path -LiteralPath $cand)) { return (Resolve-Path -LiteralPath $cand).Path }
    }

    Write-Diag 'nenhum candidato ao lado do shim; busca limitada (profundidade 4)'
    $found = Get-ChildItem -LiteralPath $dir -Filter 'opencode.exe' -Recurse -Depth 4 -File -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if ($found) { return $found.FullName }
    return $null
}

function Invoke-CliProbe {
    param(
        [string]$Exe,
        [string[]]$CliArgs,
        [switch]$AsJson
    )

    # `2>&1` num comando nativo pode virar NativeCommandError e derrubar o script inteiro:
    # o exit code real e a evidencia, entao a captura e defensiva de proposito.
    $text = ''
    $exit = 127
    try {
        $text = (& $Exe @CliArgs 2>&1 | Out-String)
        $exit = $LASTEXITCODE
    } catch {
        $text = "ERRO ao executar: $($_.Exception.Message)"
        $exit = 127
    }

    $json = $null
    if ($AsJson) {
        $start = $text.IndexOfAny([char[]]@('[', '{'))
        if ($start -ge 0) {
            try { $json = $text.Substring($start) | ConvertFrom-Json } catch { $json = $null }
        }
    }

    return [pscustomobject]@{ exit = $exit; text = $text; json = $json }
}

$exe = Resolve-CliPath -Explicit $Cli
if (-not $exe) {
    [pscustomobject]@{
        ok          = $false
        error       = 'executavel do opencode nao resolvido'
        diagnostics = $script:diag
    } | ConvertTo-Json -Depth 6
    exit 1
}

$result = [ordered]@{
    ok          = $true
    cli         = [ordered]@{ path = $exe; version = $null }
    probes      = [ordered]@{}
    agents      = $null
    models      = $null
    diagnostics = $null
}

$version = Invoke-CliProbe -Exe $exe -CliArgs @('--version')
$result.probes.version = $version.exit
$result.cli.version = $version.text.Trim()

$failed = $false

if (-not $SkipAgents) {
    $agents = Invoke-CliProbe -Exe $exe -CliArgs @('debug', 'agents') -AsJson
    $result.probes.debugAgents = $agents.exit
    if ($agents.exit -ne 0 -or $null -eq $agents.json) { $failed = $true }

    $list = @($agents.json)
    $result.agents = [ordered]@{
        total       = $list.Count
        visible     = @($list | Where-Object { -not $_.hidden } | ForEach-Object { $_.id })
        hidden      = @($list | Where-Object { $_.hidden } | ForEach-Object { $_.id })
        id_and_mode = @($list | ForEach-Object { '{0}={1}' -f $_.id, $_.mode })
    }

    $models = Invoke-CliProbe -Exe $exe -CliArgs @('models')
    $result.probes.models = $models.exit
    if ($models.exit -ne 0) { $failed = $true }

    $ids = @($models.text -split "`r?`n" | Where-Object { $_ -match '^\S+/\S+$' })
    $result.models = [ordered]@{
        count     = $ids.Count
        providers = @($ids | ForEach-Object { ($_ -split '/')[0] } | Sort-Object -Unique)
    }
}

$result.diagnostics = $script:diag
$result | ConvertTo-Json -Depth 6

if ($failed) { exit 2 }
exit 0
