<#
.SYNOPSIS
  Verifica o check "Visual Studio" pela consulta EXATA que o validador do Flutter faz.

.DESCRIPTION
  Repete a chamada do vswhere (um workload + os componentes exigidos) em vez de confiar no
  texto do doctor, e exige isComplete / isLaunchable / rebootRequired vazio. Confere tambem
  o Windows SDK no registro E no disco (SDK declarado sem Include/ e assinatura de verde
  falso). Saida ASCII pura, segura sob Windows PowerShell 5.1.

.PARAMETER Workload
  Workload exigido pelo validador (default: Microsoft.VisualStudio.Workload.VCTools).

.PARAMETER Json
  Emite JSON em vez de texto.

.OUTPUTS
  Texto (default) ou JSON. Exit code 0 = PASS, 1 = FAIL.

.EXAMPLE
  pwsh -NoProfile -File check-toolchain.ps1

.EXAMPLE
  pwsh -NoProfile -File check-toolchain.ps1 -Json
#>
[CmdletBinding()]
param(
    [string]$Workload = 'Microsoft.VisualStudio.Workload.VCTools',
    [switch]$Json
)

$ErrorActionPreference = 'Continue'

# Os 2 componentes sao o que o validador exige ALEM do workload (medido no Flutter v3.47.6,
# visual_studio.dart:287-315 e 343-347). O Windows SDK NAO entra aqui: nao e exigido pelo
# check, e sim pelo build.
$Components = @(
    'Microsoft.VisualStudio.Component.VC.Tools.x86.x64',
    'Microsoft.VisualStudio.Component.VC.CMake.Project'
)
$SdkKeys = @(
    'HKLM:\SOFTWARE\Wow6432Node\Microsoft\Microsoft SDKs\Windows\v10.0',
    'HKLM:\SOFTWARE\Microsoft\Microsoft SDKs\Windows\v10.0'
)

function Find-Vswhere {
    [CmdletBinding()]
    param()
    $roots = @()
    if (${env:ProgramFiles(x86)}) { $roots += ${env:ProgramFiles(x86)} }
    if ($env:ProgramFiles) { $roots += $env:ProgramFiles }
    foreach ($r in $roots) {
        $p = Join-Path $r 'Microsoft Visual Studio\Installer\vswhere.exe'
        if (Test-Path -LiteralPath $p) { return $p }
    }
    return $null
}

$reasons = New-Object System.Collections.Generic.List[string]
$notes = New-Object System.Collections.Generic.List[string]
$installations = @()
$sdk = $null
$vswhere = Find-Vswhere

if (-not $vswhere) {
    $reasons.Add('vswhere.exe nao encontrado: nenhum produto VS registrado (o check fica vermelho)')
}
else {
    $vswhereArgs = @('-format', 'json', '-products', '*', '-utf8', '-latest', '-version', '16', '-requires', $Workload) + $Components
    $rawLines = @(& $vswhere @vswhereArgs 2>&1 | Where-Object { $_ })
    # vswhere pode emitir aviso antes do JSON: cortar tudo antes da primeira linha de JSON.
    $start = -1
    for ($i = 0; $i -lt $rawLines.Count; $i++) {
        if ($rawLines[$i] -match '^\s*[\[\{]') { $start = $i; break }
    }
    if ($start -gt 0) { $notes.Add('linha antes do JSON (aviso do vswhere): ' + (($rawLines[0..($start - 1)]) -join ' / ')) }
    $parsed = @()
    if ($start -ge 0) {
        $jsonText = ($rawLines[$start..($rawLines.Count - 1)] -join "`n")
        # ARMADILHA: `@($null).Count` e 1 em PowerShell. Sem filtrar nulos, "0 instalacoes"
        # vira "1 instalacao com campos vazios" e o gate da PASS sem nada instalado.
        $parsed = @(($jsonText | ConvertFrom-Json)) | Where-Object { $null -ne $_ }
    }
    if ($parsed.Count -eq 0) {
        $reasons.Add('nenhuma instalacao satisfaz -requires (0 resultados para workload + componentes)')
    }
    foreach ($o in $parsed) {
        $props = @($o.PSObject.Properties.Name)
        if (-not $o.installationPath) { $reasons.Add('instalacao no JSON sem installationPath (resultado vazio disfarcado de instalacao)') }
        $installations += [ordered]@{
            installationPath    = $o.installationPath
            displayName         = $o.displayName
            installationVersion = $o.installationVersion
            isComplete          = $o.isComplete
            isLaunchable        = $o.isLaunchable
            rebootRequired      = $o.rebootRequired
        }
        if ($props -contains 'isComplete' -and -not $o.isComplete) {
            $reasons.Add("isComplete=false em $($o.installationPath)")
        }
        if ($props -contains 'isLaunchable' -and -not $o.isLaunchable) {
            $reasons.Add("isLaunchable=false em $($o.installationPath)")
        }
        if (-not [string]::IsNullOrWhiteSpace([string]$o.rebootRequired)) {
            $reasons.Add("rebootRequired preenchido em $($o.installationPath): o check fica [!] ate reiniciar")
        }
        if ($props -notcontains 'isComplete') { $notes.Add('vswhere antigo: sem isComplete/isLaunchable no JSON') }
    }
}

# Segunda fonte, independente do vswhere: a lista real de pacotes selecionados que o
# instalador grava por instancia. Responde "o componente esta instalado de fato?" sem
# depender da semantica de filtro do vswhere (e sobrevive a um JSON vazio).
$instances = @()
$instancesRoot = Join-Path $env:ProgramData 'Microsoft\VisualStudio\Packages\_Instances'
if (Test-Path -LiteralPath $instancesRoot) {
    foreach ($dir in @(Get-ChildItem -LiteralPath $instancesRoot -Directory -ErrorAction SilentlyContinue)) {
        $stateFile = Join-Path $dir.FullName 'state.json'
        if (-not (Test-Path -LiteralPath $stateFile)) { continue }
        try {
            $st = [IO.File]::ReadAllText($stateFile) | ConvertFrom-Json
            $ids = @(@($st.selectedPackages) | Where-Object { $null -ne $_ } | ForEach-Object { $_.id })
            $instances += [ordered]@{
                installationName = $st.installationName
                installationPath = $st.installationPath
                selectedCount    = $ids.Count
                ids              = $ids
            }
        }
        catch { $notes.Add('state.json nao parseia: ' + $stateFile) }
    }
}
if ($instances.Count -gt 0) {
    $allIds = @($instances | ForEach-Object { $_.ids } | Sort-Object -Unique)
    $missing = @((@($Workload) + $Components) | Where-Object { $allIds -notcontains $_ })
    foreach ($m in $missing) {
        $reasons.Add('ausente da lista real de pacotes instalados (state.json selectedPackages): ' + $m)
    }
    if ($missing.Count -eq 0) { $notes.Add('os IDs exigidos estao na lista real instalada (selectedPackages)') }
}
else {
    $notes.Add('_Instances/state.json nao encontrado: presenca conferida apenas pelo vswhere')
}

foreach ($k in $SdkKeys) {
    $p = Get-ItemProperty -LiteralPath $k -ErrorAction SilentlyContinue
    if (-not $p) { continue }
    $folder = [string]$p.InstallationFolder
    $include = $null
    $versions = @()
    if ($folder -and (Test-Path -LiteralPath $folder)) {
        $include = Join-Path $folder 'Include'
        if (Test-Path -LiteralPath $include) {
            $versions = @(Get-ChildItem -LiteralPath $include -Directory -ErrorAction SilentlyContinue |
                Select-Object -ExpandProperty Name)
        }
    }
    $sdk = [ordered]@{
        key                = $k
        installationFolder = $folder
        productVersion     = $p.ProductVersion
        folderExists       = [bool]($folder -and (Test-Path -LiteralPath $folder))
        includeVersions    = $versions
    }
    break
}

if (-not $sdk) {
    $notes.Add('Windows SDK ausente do registro: o check pode ficar verde e o build windows falhar')
}
elseif (-not $sdk.folderExists) {
    $reasons.Add('Windows SDK declarado no registro mas ausente do disco')
}
elseif ($sdk.includeVersions.Count -eq 0) {
    $reasons.Add('Windows SDK sem Include/: provavel verde falso, o build nao linka')
}

$verdict = if ($reasons.Count -eq 0) { 'PASS' } else { 'FAIL' }
$result = [ordered]@{
    verdict                = $verdict
    reasons                = @($reasons)
    notes                  = @($notes)
    vswhere                = $vswhere
    workload               = $Workload
    components             = $Components
    installations          = $installations
    instances              = $instances
    sdk                    = $sdk
    capabilityProofPending = 'rode o E2E: puro flutter build windows --debug'
}

if ($Json) {
    $result | ConvertTo-Json -Depth 6
}
else {
    Write-Output '=================================================='
    Write-Output ' CHECK "VISUAL STUDIO" (consulta espelhada do validador)'
    Write-Output '=================================================='
    Write-Output ("  vswhere    : {0}" -f $(if ($vswhere) { $vswhere } else { '(ausente)' }))
    Write-Output ("  workload   : {0}" -f $Workload)
    foreach ($c in $Components) { Write-Output ("  componente : {0}" -f $c) }
    Write-Output ''
    if ($installations.Count -eq 0) {
        Write-Output '  RESULTADO: nenhuma instalacao satisfaz o -requires'
    }
    foreach ($i in $installations) {
        Write-Output '  RESULTADO: instalacao satisfaz o -requires'
        Write-Output ("    path           : {0}" -f $i.installationPath)
        Write-Output ("    displayName    : {0}" -f $i.displayName)
        Write-Output ("    version        : {0}" -f $i.installationVersion)
        Write-Output ("    isComplete     : {0}" -f $i.isComplete)
        Write-Output ("    isLaunchable   : {0}" -f $i.isLaunchable)
        Write-Output ("    rebootRequired : {0}" -f $(if ([string]::IsNullOrWhiteSpace([string]$i.rebootRequired)) { '(vazio)' } else { $i.rebootRequired }))
    }
    Write-Output ''
    if ($instances.Count -gt 0) {
        foreach ($i in $instances) {
            Write-Output ("  instancia  : {0} | {1} pacote(s) selecionado(s)" -f $i.installationName, $i.selectedCount)
        }
    }
    if ($sdk) {
        Write-Output ("  SDK: {0} | {1}" -f $sdk.installationFolder, $sdk.productVersion)
        Write-Output ("       Include/: {0}" -f $(if ($sdk.includeVersions.Count) { $sdk.includeVersions -join ', ' } else { '(nenhum)' }))
    }
    else {
        Write-Output '  SDK: ausente do registro'
    }
    foreach ($n in $notes) { Write-Output ("  NOTA: {0}" -f $n) }
    Write-Output ''
    Write-Output '=================================================='
    if ($verdict -eq 'PASS') {
        Write-Output ' VEREDITO: PASS -- o check deve aparecer verde'
        Write-Output '   Falta o Gate 3: prove a CAPACIDADE (o verde pode certificar nada).'
    }
    else {
        Write-Output (' VEREDITO: FAIL -- {0} motivo(s):' -f $reasons.Count)
        foreach ($r in $reasons) { Write-Output ("   - {0}" -f $r) }
    }
    Write-Output '=================================================='
}

if ($verdict -eq 'PASS') { exit 0 } else { exit 1 }
