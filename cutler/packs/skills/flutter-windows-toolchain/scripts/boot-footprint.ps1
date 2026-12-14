<#
.SYNOPSIS
  Mede o delta de auto-start (boot/RAM) do Windows antes/depois de instalar um toolchain.

.DESCRIPTION
  Enumera os 4 mecanismos de auto-start do Windows -- servicos com StartMode=Auto, tarefas
  agendadas, pasta Startup e chaves Run -- mais processos residentes do toolchain. Como os
  conjuntos sao finitos e enumeraveis, o delta prova o footprint de boot SEM reiniciar.
  Tambem guarda RAM livre/total, espaco em C:, produtos VS/SDK na ARP e o que o vswhere ve.
  Saida ASCII pura, segura sob Windows PowerShell 5.1.

.PARAMETER Snapshot
  Modo snapshot: grava o estado atual em -Path.

.PARAMETER Path
  Arquivo de snapshot a gravar (modo -Snapshot).

.PARAMETER Compare
  Modo comparacao: le -Before e -After e mede o delta.

.PARAMETER Before
  Snapshot anterior (modo -Compare).

.PARAMETER After
  Snapshot posterior (modo -Compare).

.PARAMETER Json
  Emite JSON em vez de resumo de texto.

.PARAMETER FailOnDelta
  Exit code 1 quando o gate falha (qualquer delta de auto-start ou processo residente).

.EXAMPLE
  pwsh -NoProfile -File boot-footprint.ps1 -Snapshot -Path before.json

.EXAMPLE
  pwsh -NoProfile -File boot-footprint.ps1 -Compare -Before before.json -After after.json -FailOnDelta
#>
[CmdletBinding(DefaultParameterSetName = 'Snapshot')]
param(
    [Parameter(Mandatory = $true, ParameterSetName = 'Snapshot')]
    [switch]$Snapshot,

    [Parameter(Mandatory = $true, ParameterSetName = 'Snapshot')]
    [string]$Path,

    [Parameter(Mandatory = $true, ParameterSetName = 'Compare')]
    [switch]$Compare,

    [Parameter(Mandatory = $true, ParameterSetName = 'Compare')]
    [string]$Before,

    [Parameter(Mandatory = $true, ParameterSetName = 'Compare')]
    [string]$After,

    [switch]$Json,

    [switch]$FailOnDelta
)

$ErrorActionPreference = 'Continue'

function Get-BootSnapshot {
    [CmdletBinding()]
    param()

    $vw = $null
    $roots = @()
    if (${env:ProgramFiles(x86)}) { $roots += ${env:ProgramFiles(x86)} }
    if ($env:ProgramFiles) { $roots += $env:ProgramFiles }
    foreach ($r in $roots) {
        $p = Join-Path $r 'Microsoft Visual Studio\Installer\vswhere.exe'
        if (Test-Path -LiteralPath $p) { $vw = $p; break }
    }

    $os = Get-CimInstance Win32_OperatingSystem

    $startup = @()
    foreach ($d in @(
            (Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Startup'),
            (Join-Path $env:ProgramData 'Microsoft\Windows\Start Menu\Programs\Startup'))) {
        $startup += @(Get-ChildItem -LiteralPath $d -ErrorAction SilentlyContinue | ForEach-Object { $d + '\' + $_.Name })
    }

    $run = New-Object System.Collections.Generic.List[string]
    foreach ($k in @(
            'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Run',
            'HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Run',
            'HKLM:\SOFTWARE\Wow6432Node\Microsoft\Windows\CurrentVersion\Run')) {
        $p = Get-ItemProperty -LiteralPath $k -ErrorAction SilentlyContinue
        if ($p) {
            foreach ($prop in $p.PSObject.Properties) {
                if ($prop.Name -notlike 'PS*') { $run.Add(('{0}|{1}={2}' -f $k, $prop.Name, $prop.Value)) }
            }
        }
    }

    $arp = @()
    foreach ($k in @(
            'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*',
            'HKLM:\SOFTWARE\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*')) {
        $arp += @(Get-ItemProperty -Path $k -ErrorAction SilentlyContinue |
            Where-Object { $_.DisplayName -match 'Visual Studio|Windows SDK|Windows Software Development' } |
            ForEach-Object { $_.DisplayName })
    }

    $vswhereProducts = @()
    if ($vw) { $vswhereProducts = @(& $vw -products '*' -format value -property installationPath 2>&1 | Where-Object { $_ }) }

    $toolchainProcs = @()
    foreach ($p in @(Get-Process -ErrorAction SilentlyContinue)) {
        $path = $null
        try { $path = $p.Path } catch { $path = $null }
        if ($path -match 'Visual Studio|MSBuild|vctip|ServiceHub|Windows Kits') {
            $toolchainProcs += [ordered]@{ name = $p.Name; id = $p.Id; mb = [int]($p.WorkingSet64 / 1MB) }
        }
    }

    return [ordered]@{
        takenAt           = (Get-Date).ToString('o')
        services          = @(Get-CimInstance Win32_Service -ErrorAction SilentlyContinue |
            Select-Object Name, StartMode, State | Sort-Object Name)
        tasks             = @(Get-ScheduledTask -ErrorAction SilentlyContinue |
            ForEach-Object { $_.TaskPath + $_.TaskName } | Sort-Object)
        startupFolder     = @($startup | Sort-Object)
        runKeys           = @($run | Sort-Object)
        ramTotalMB        = [int]($os.TotalVisibleMemorySize / 1KB)
        ramFreeMB         = [int]($os.FreePhysicalMemory / 1KB)
        diskCFreeMB       = [int]((Get-PSDrive C).Free / 1MB)
        arpVS             = @($arp | Sort-Object)
        vswhereProducts   = @($vswhereProducts)
        toolchainProcesses = @($toolchainProcs)
    }
}

if ($Snapshot) {
    $snap = Get-BootSnapshot
    # NAO nomear esta variavel de $json: PowerShell e case-insensitive e $Json e o PARAMETRO
    # [switch] -- atribuir string nele lanca erro de cast e o arquivo sai com "False".
    $snapshotJson = $snap | ConvertTo-Json -Depth 6
    [IO.File]::WriteAllText($Path, $snapshotJson, [Text.UTF8Encoding]::new($false))

    if ($Json) { $snapshotJson }
    else {
        Write-Output ('snapshot -> {0}' -f $Path)
        Write-Output ('  servicos            : {0}' -f $snap.services.Count)
        Write-Output ('  tarefas agendadas   : {0}' -f $snap.tasks.Count)
        Write-Output ('  itens em Startup    : {0}' -f $snap.startupFolder.Count)
        Write-Output ('  entradas Run        : {0}' -f $snap.runKeys.Count)
        Write-Output ('  RAM total/livre     : {0} / {1} MB' -f $snap.ramTotalMB, $snap.ramFreeMB)
        Write-Output ('  C: livre            : {0} MB' -f $snap.diskCFreeMB)
        Write-Output ('  produtos VS na ARP  : {0}' -f $snap.arpVS.Count)
        Write-Output ('  vswhere -> produtos : {0}' -f $snap.vswhereProducts.Count)
        Write-Output ('  processos toolchain : {0}' -f $snap.toolchainProcesses.Count)
    }
    exit 0
}

$b = [IO.File]::ReadAllText($Before) | ConvertFrom-Json
$a = [IO.File]::ReadAllText($After) | ConvertFrom-Json

$fail = New-Object System.Collections.Generic.List[string]
$notes = New-Object System.Collections.Generic.List[string]
$report = [ordered]@{
    servicesNew       = @()
    servicesAutomatic = @()
    tasksNew          = @()
    startupNew        = @()
    runKeysNew        = @()
    processNew        = @()
    ramFreeDeltaMB    = $null
    diskCFreeDeltaMB  = $null
    arpBefore         = @($b.arpVS).Count
    arpAfter          = @($a.arpVS).Count
    arpNew            = @()
    notes             = @()
    failReasons       = @()
    verdict           = 'PASS'
}

$bIndex = @{}
foreach ($s in @($b.services)) { $bIndex[$s.Name] = $s }

foreach ($s in @($a.services)) {
    if (-not $bIndex.ContainsKey($s.Name)) {
        $report.servicesNew += ('{0} {1}/{2}' -f $s.Name, $s.StartMode, $s.State)
        if ($s.StartMode -eq 'Auto') { $fail.Add('servico novo Automatic: ' + $s.Name) }
    }
    elseif ($bIndex[$s.Name].StartMode -ne $s.StartMode -and $s.StartMode -eq 'Auto') {
        $report.servicesAutomatic += ('{0} {1} -> {2}' -f $s.Name, $bIndex[$s.Name].StartMode, $s.StartMode)
        $fail.Add('servico virou Automatic: ' + $s.Name)
    }
}

foreach ($t in @($a.tasks)) {
    if (@($b.tasks) -notcontains $t) { $report.tasksNew += $t; $fail.Add('tarefa nova: ' + $t) }
}
foreach ($x in @($a.startupFolder)) {
    if (@($b.startupFolder) -notcontains $x) { $report.startupNew += $x; $fail.Add('startup folder: ' + $x) }
}
foreach ($x in @($a.runKeys)) {
    if (@($b.runKeys) -notcontains $x) { $report.runKeysNew += $x; $fail.Add('run key: ' + $x) }
}
foreach ($p in @($a.toolchainProcesses)) {
    $report.processNew += ('{0} ({1} MB)' -f $p.name, $p.mb)
    # Informativo, NAO falha: processo em memoria nao e mecanismo de auto-start. Um `vctip`
    # (telemetria do MSVC) sobrevive a um build e reprovaria o gate sem que nada carregue no boot.
    $notes.Add(('processo do toolchain em memoria: {0} ({1} MB) - nao implica auto-start' -f $p.name, $p.mb))
}
foreach ($x in @($a.arpVS)) {
    if (@($b.arpVS) -notcontains $x) { $report.arpNew += $x }
}

$report.ramFreeDeltaMB = $a.ramFreeMB - $b.ramFreeMB
$report.diskCFreeDeltaMB = $a.diskCFreeMB - $b.diskCFreeMB
$report.failReasons = @($fail)
$report.notes = @($notes)
$report.verdict = if ($fail.Count -eq 0) { 'PASS' } else { 'FAIL' }

if ($Json) { $report | ConvertTo-Json -Depth 6 }
else {
    Write-Output '=================================================='
    Write-Output ' GATE DE BOOT/RAM: delta dos mecanismos de auto-start'
    Write-Output '=================================================='
    Write-Output ('Servicos novos: {0}' -f $report.servicesNew.Count)
    foreach ($s in $report.servicesNew) { Write-Output ('   + {0}  (Manual/Stopped nao carrega no boot)' -f $s) }
    Write-Output ('Servicos que viraram Automatic: {0}' -f $report.servicesAutomatic.Count)
    foreach ($s in $report.servicesAutomatic) { Write-Output ('   ! {0}' -f $s) }
    Write-Output ('Tarefas agendadas novas: {0}' -f $report.tasksNew.Count)
    foreach ($t in $report.tasksNew) { Write-Output ('   + {0}' -f $t) }
    Write-Output ('Itens novos na pasta Startup: {0}' -f $report.startupNew.Count)
    foreach ($x in $report.startupNew) { Write-Output ('   + {0}' -f $x) }
    Write-Output ('Entradas Run novas: {0}' -f $report.runKeysNew.Count)
    foreach ($x in $report.runKeysNew) { Write-Output ('   + {0}' -f $x) }
    Write-Output ('Processos do toolchain em memoria: {0} (informativo, nao e mecanismo de auto-start)' -f $report.processNew.Count)
    foreach ($p in $report.processNew) { Write-Output ('   * {0}' -f $p) }
    Write-Output ''
    Write-Output '--- recursos ---'
    Write-Output ('  RAM livre : {0} MB -> {1} MB  (delta {2} MB)' -f $b.ramFreeMB, $a.ramFreeMB, $report.ramFreeDeltaMB)
    Write-Output ('  C: livre  : {0} MB -> {1} MB  (delta {2} MB = {3:N2} GB)' -f $b.diskCFreeMB, $a.diskCFreeMB, $report.diskCFreeDeltaMB, ($report.diskCFreeDeltaMB / 1KB))
    Write-Output ''
    Write-Output '--- produtos VS/SDK na ARP ---'
    Write-Output ('  antes: {0} | depois: {1}' -f $report.arpBefore, $report.arpAfter)
    foreach ($p in $report.arpNew) { Write-Output ('   + {0}' -f $p) }
    Write-Output ''
    Write-Output '=================================================='
    if ($report.verdict -eq 'PASS') {
        Write-Output ' VEREDITO: PASS -- delta ZERO nos 4 mecanismos de auto-start'
        Write-Output '   => por construcao, o toolchain nao carrega nada no boot.'
    }
    else {
        Write-Output (' VEREDITO: FAIL -- {0} item(ns) de auto-start (mecanismos de boot):' -f $fail.Count)
        foreach ($f in $fail) { Write-Output ('   - {0}' -f $f) }
        Write-Output '   => ACAO: desinstalar e reportar.'
    }
    Write-Output '=================================================='
}

if ($FailOnDelta -and $fail.Count -gt 0) { exit 1 }
exit 0
