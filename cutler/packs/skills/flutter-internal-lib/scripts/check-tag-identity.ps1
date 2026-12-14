<#
.SYNOPSIS
    Gate de identidade de tag: compara o resolved-ref do pubspec.lock com a tag real no remoto.
.DESCRIPTION
    O resolved-ref de uma dep git grava o SHA do OBJETO-TAG anotado, nao o commit.
    'git ls-remote --tags' devolve a linha da tag (refs/tags/vX) e a linha peelada
    (refs/tags/vX^{}, que aponta para o commit). Comparar contra a linha peelada
    compara o valor errado - este gate usa sempre a linha NAO-peelada.

    Exit codes:
      0 = resolved-ref confere com a tag no remoto
      1 = divergente, tag ausente ou lock sem a lib
      2 = uso/IO (lock inexistente, git indisponivel, argumentos invalidos)

    Sem prompts interativos. -SelfTest roda contra fixtures embutidas, sem rede.
.PARAMETER LibName
    Nome do pacote da lib dentro de pubspec.lock (chave sob 'packages:').
.PARAMETER LockPath
    Caminho do pubspec.lock. Padrao: pubspec.lock no diretorio corrente.
.PARAMETER SelfTest
    Prova negativa embutida: valida parse e comparacao com fixtures (sem rede).
.PARAMETER Json
    Emite o resultado como JSON (uma linha) em vez de texto.
.EXAMPLE
    pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/check-tag-identity.ps1 -LibName minha_lib
.EXAMPLE
    pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/check-tag-identity.ps1 -SelfTest
#>
[CmdletBinding(DefaultParameterSetName = 'Check')]
param(
    [Parameter(Mandatory = $true, ParameterSetName = 'Check')]
    [string]$LibName,

    [Parameter(ParameterSetName = 'Check')]
    [string]$LockPath = 'pubspec.lock',

    [Parameter(Mandatory = $true, ParameterSetName = 'SelfTest')]
    [switch]$SelfTest,

    [switch]$Json
)

$ErrorActionPreference = 'Stop'

function Write-Result {
    param([bool]$Ok, [string]$Message, [hashtable]$Data = @{})
    if ($Json) {
        $obj = [ordered]@{ status = if ($Ok) { 'ok' } else { 'fail' }; detail = $Message }
        foreach ($k in $Data.Keys) { $obj[$k] = $Data[$k] }
        [pscustomobject]$obj | ConvertTo-Json -Compress
    } elseif ($Ok) {
        Write-Host "OK: $Message" -ForegroundColor Green
    } else {
        Write-Host "FALHOU: $Message" -ForegroundColor Red
    }
}

# Extrai url/resolved-ref/source/version do bloco de um pacote no pubspec.lock.
# O bloco comeca em '  <pkg>:' (2 espacos) e termina no proximo nivel 2.
function Get-LibLockEntry {
    param([string]$Text, [string]$Name)

    $entry = $null
    $current = $null
    foreach ($line in ($Text -split "`n")) {
        $l = $line.TrimEnd("`r")
        if ($l -match '^  ([A-Za-z0-9_]+):\s*$') {
            $current = $Matches[1]
            if ($current -eq $Name) { $entry = @{} } elseif ($null -ne $entry) { break }
            continue
        }
        if ($null -eq $entry) { continue }
        if ($l -match '^\s{4}source:\s*"?([^"\r\n]+)"?\s*$' -and -not $entry.ContainsKey('source')) {
            $entry.source = $Matches[1].Trim()
        } elseif ($l -match '^\s{4}version:\s*"?([^"\r\n]+)"?\s*$' -and -not $entry.ContainsKey('version')) {
            $entry.version = $Matches[1].Trim()
        } elseif ($l -match '^\s{6}url:\s*"?([^"\r\n]+)"?\s*$' -and -not $entry.ContainsKey('url')) {
            $entry.url = $Matches[1].Trim()
        } elseif ($l -match '^\s{6}resolved-ref:\s*"?([^"\r\n]+)"?\s*$' -and -not $entry.ContainsKey('resolvedRef')) {
            $entry.resolvedRef = $Matches[1].Trim()
        }
    }
    return $entry
}

# Seleciona a linha NAO-peelada de uma saida de 'git ls-remote --tags' para a tag alvo.
function Get-RemoteTagRef {
    param([string]$LsRemoteText, [string]$Tag)

    foreach ($line in ($LsRemoteText -split "`n")) {
        $l = $line.TrimEnd("`r").Trim()
        if (-not $l) { continue }
        $parts = $l -split '\s+'
        if ($parts.Count -ge 2 -and $parts[1] -eq "refs/tags/$Tag") {
            return $parts[0]
        }
    }
    return $null
}

function Invoke-SelfTest {
    $lockFixture = @'
packages:
  minha_lib:
    dependency: "direct main"
    description:
      path: "."
      ref: HEAD
      resolved-ref: "2222222222222222222222222222222222222222"
      url: "http://git.example.internal/org/minha_lib.git"
    source: git
    version: "0.2.3"
'@
    # tag anotada: linha da tag (objeto-tag 2222...) e linha peelada (commit 1111...)
    $remoteFixture = "2222222222222222222222222222222222222222`trefs/tags/v0.2.3`n1111111111111111111111111111111111111111`trefs/tags/v0.2.3^{}"

    $script:failures = 0
    function Assert-That {
        param([bool]$Cond, [string]$Label)
        if ($Cond) { Write-Host "  [OK]   $Label" -ForegroundColor Green }
        else { Write-Host "  [FAIL] $Label" -ForegroundColor Red; $script:failures++ }
    }

    $entry = Get-LibLockEntry -Text $lockFixture -Name 'minha_lib'
    Assert-That ($null -ne $entry) 'parse: pacote encontrado no lock'
    Assert-That ($entry.source -eq 'git') 'parse: source = git'
    Assert-That ($entry.version -eq '0.2.3') 'parse: version = 0.2.3'
    Assert-That ($entry.resolvedRef -eq '2222222222222222222222222222222222222222') 'parse: resolved-ref lido'
    Assert-That ($null -eq (Get-LibLockEntry -Text $lockFixture -Name 'outra_lib')) 'parse: pacote ausente devolve $null'

    $remote = Get-RemoteTagRef -LsRemoteText $remoteFixture -Tag 'v0.2.3'
    Assert-That ($remote -eq '2222222222222222222222222222222222222222') 'remoto: linha NAO-peelada selecionada (nao o commit 1111...)'
    Assert-That ($null -eq (Get-RemoteTagRef -LsRemoteText $remoteFixture -Tag 'v9.9.9')) 'remoto: tag inexistente devolve $null'

    Assert-That ($entry.resolvedRef -eq $remote) 'comparacao: lock == tag remota passa'
    Assert-That ($entry.resolvedRef -ne '1111111111111111111111111111111111111111') 'comparacao: valor peelado (commit) NAO e usado'

    if ($script:failures -gt 0) {
        Write-Result -Ok $false -Message "SelfTest: $($script:failures) assercao(oes) falharam"
        exit 1
    }
    Write-Result -Ok $true -Message 'SelfTest: 9 assercoes passaram'
    exit 0
}

if ($SelfTest) { Invoke-SelfTest }

if (-not (Test-Path -LiteralPath $LockPath)) {
    Write-Result -Ok $false -Message "lock nao encontrado: $LockPath"
    exit 2
}
$entry = Get-LibLockEntry -Text (Get-Content -LiteralPath $LockPath -Raw) -Name $LibName
if ($null -eq $entry) {
    Write-Result -Ok $false -Message "lib '$LibName' nao encontrada no lock" -Data @{ lib = $LibName }
    exit 1
}
if ($entry.source -ne 'git' -or -not $entry.resolvedRef -or -not $entry.version -or -not $entry.url) {
    Write-Result -Ok $false -Message "entrada do lock incompleta ou nao-git (source=$($entry.source))" -Data @{ lib = $LibName }
    exit 1
}
if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    Write-Result -Ok $false -Message 'git indisponivel no PATH'
    exit 2
}

$tag = "v$($entry.version)"
$lsRemote = git ls-remote --tags $entry.url "refs/tags/$tag" 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Result -Ok $false -Message "git ls-remote falhou para $($entry.url)" -Data @{ url = $entry.url }
    exit 2
}
$remoteRef = Get-RemoteTagRef -LsRemoteText ($lsRemote -join "`n") -Tag $tag
if ($null -eq $remoteRef) {
    Write-Result -Ok $false -Message "tag $tag ausente no remoto" -Data @{ lib = $LibName; tag = $tag; url = $entry.url }
    exit 1
}
if ($remoteRef -ne $entry.resolvedRef) {
    Write-Result -Ok $false -Message "resolved-ref diverge da tag $tag (lock=$($entry.resolvedRef) remoto=$remoteRef)" `
        -Data @{ lib = $LibName; tag = $tag; lockRef = $entry.resolvedRef; remoteRef = $remoteRef; url = $entry.url }
    exit 1
}
Write-Result -Ok $true -Message "resolved-ref confere com $tag ($($entry.version))" `
    -Data @{ lib = $LibName; tag = $tag; ref = $remoteRef; url = $entry.url }
exit 0
