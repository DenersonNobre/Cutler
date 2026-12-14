<#
.SYNOPSIS
  Gera a assinatura de release de um app Android/Flutter: upload keystore
  (.jks) + key.properties. A Play exige assinatura propria; debug nao serve.

  Idempotente: se keystore E key.properties existem, nao faz nada (exit 0).
  Se apenas um dos dois existe, ABORTA (exit 1) - recuperacao de keystore ou
  senha perdida e manual; o script NUNCA sobrescreve um keystore existente.

.PARAMETER DName
  DN do certificado. O padrao e um placeholder - SOBRESCREVA com os dados
  reais. keytool aceita ST= (estado); SP= e rejeitado ("Invalid keyword").
  Sem acentos: key.properties e lido pelo Java como ISO-8859-1 (o script
  recusa nao-ASCII, exit 4).

.PARAMETER Alias
  Alias da chave no keystore. Padrao: upload.

.PARAMETER AndroidDir
  Diretorio android/ do projeto, relativo a raiz git. Padrao: android.

.PARAMETER ValidityDays
  Validade do certificado em dias. Padrao: 10000.

.SAIDA
  <AndroidDir>/upload-keystore.jks   (gitignore: **/*.jks)
  <AndroidDir>/key.properties        (gitignore: key.properties)

  storeFile gravado no key.properties e relativo ao modulo Gradle
  (android/app/), por isso o "../".

.NOTES
  - Senha: aleatoria (24 chars alnum), gravada SOMENTE no key.properties.
    Fazer backup do .jks + senha no gerenciador de senha IMEDIATAMENTE.
  - Depois de publicar na Play, a app signing key fica com o Google (Play
    App Signing) e o upload key fica resetavel no Console; antes da 1a
    publicacao, perder o .jks = gerar outro (nenhum update preso).

.EXIT CODES
  0  gerado, ou ja existia (idempotente)
  1  estado inconsistente (so um dos dois arquivos existe, ou raiz/alias
     invalidos)
  2  pre-requisito ausente (keytool/JDK ou diretorio <AndroidDir>)
  3  keytool falhou na geracao/verificacao
  4  parametro invalido (DName com nao-ASCII)

.EXAMPLE
  pwsh -NoProfile -File scripts\create-keystore.ps1 -DName 'CN=Meu App, OU=Mobile, O=Minha Org, L=Cidade, ST=SP, C=BR'
#>
param(
  [string]$DName = 'CN=Example App, OU=Mobile, O=Example Org, L=Sao Paulo, ST=SP, C=BR',
  [string]$Alias = 'upload',
  [string]$AndroidDir = 'android',
  [int]$ValidityDays = 10000
)

$ErrorActionPreference = 'Stop'
$raiz = git rev-parse --show-toplevel 2>$null
if (-not $raiz) { Write-Host 'ERRO: nao esta dentro de um repositorio git' -ForegroundColor Red; exit 1 }

$android = Join-Path $raiz $AndroidDir
if (-not (Test-Path -LiteralPath $android)) {
  Write-Host "ERRO: diretorio '$AndroidDir' nao existe em $raiz" -ForegroundColor Red
  exit 2
}
if ([string]::IsNullOrWhiteSpace($Alias)) {
  Write-Host 'ERRO: -Alias nao pode ser vazio' -ForegroundColor Red
  exit 1
}
if ($DName -match '[^\x00-\x7F]') {
  Write-Host 'ERRO: -DName contem nao-ASCII (key.properties e lido como ISO-8859-1). Reescreva sem acentos.' -ForegroundColor Red
  exit 4
}
if ($DName -notmatch '(?i)(^|,)\s*ST=') {
  Write-Host 'ERRO: -DName precisa de ST= (estado); SP= e rejeitado pelo keytool com "Invalid keyword".' -ForegroundColor Red
  exit 4
}

$keystore = Join-Path $android 'upload-keystore.jks'
$props    = Join-Path $android 'key.properties'

$ksExiste = Test-Path $keystore
$kpExiste = Test-Path $props

if ($ksExiste -and $kpExiste) {
  Write-Host 'Assinatura de release ja pronta (keystore + key.properties presentes).' -ForegroundColor Green
  exit 0
}
if ($ksExiste -or $kpExiste) {
  Write-Host 'ESTADO INCONSISTENTE:' -ForegroundColor Red
  Write-Host "  keystore:       $(if ($ksExiste) { 'EXISTE' } else { 'FALTA' }) ($keystore)"
  Write-Host "  key.properties: $(if ($kpExiste) { 'EXISTE' } else { 'FALTA' }) ($props)"
  Write-Host 'Restaurar o artefato faltante manualmente (backup); o script nao sobrescreve keystore.' -ForegroundColor Red
  exit 1
}

# Localiza keytool (JAVA_HOME primeiro, depois PATH) ---------------------------
$keytool = $null
if ($env:JAVA_HOME) {
  $cand = Join-Path $env:JAVA_HOME 'bin\keytool.exe'
  if (Test-Path $cand) { $keytool = $cand }
}
if (-not $keytool) {
  $cmd = Get-Command keytool -ErrorAction SilentlyContinue
  if ($cmd) { $keytool = $cmd.Source }
}
if (-not $keytool) {
  Write-Host 'ERRO: keytool nao encontrado (instale um JDK ou defina JAVA_HOME).' -ForegroundColor Red
  exit 2
}

# Senha aleatoria (alfabeto sem ambigos; 24 chars) ------------------------------
$alfabeto = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789'
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$bytes = [byte[]]::new(48)
$rng.GetBytes($bytes)
$senha = -join (0..23 | ForEach-Object { $alfabeto[$bytes[$_] % $alfabeto.Length] })

Write-Host "==> Gerando keystore ($keystore)" -ForegroundColor Cyan
& $keytool -genkeypair -keystore $keystore -storepass $senha -keypass $senha `
  -alias $Alias -keyalg RSA -keysize 2048 -validity $ValidityDays -dname $DName
if ($LASTEXITCODE -ne 0) {
  Write-Host 'ERRO: keytool falhou' -ForegroundColor Red
  if (Test-Path $keystore) { Remove-Item $keystore -Force }
  exit 3
}

# key.properties (ASCII puro: Properties do Java le ISO-8859-1) ----------------
$conteudo = "storePassword=$senha`nkeyPassword=$senha`nkeyAlias=$Alias`nstoreFile=../upload-keystore.jks`n"
[System.IO.File]::WriteAllText($props, $conteudo, [System.Text.ASCIIEncoding]::new())

# Prova: lista o alias com a senha gravada -------------------------------------
& $keytool -list -keystore $keystore -storepass $senha -alias $Alias | Out-Null
if ($LASTEXITCODE -ne 0) {
  Write-Host 'ERRO: keystore gerado mas a senha nao autentica (remanejar manualmente)' -ForegroundColor Red
  exit 3
}

Write-Host ''
Write-Host 'Pronto. Proximos passos:' -ForegroundColor Green
Write-Host "  1. BACKUP AGORA: $keystore + a senha em $props (gerenciador de senha)."
Write-Host '  2. Nunca commite os dois arquivos (gitignore ja cobre **/*.jks e key.properties).'
Write-Host '  3. Build de Play: flutter build appbundle --target=<entrypoint de producao>'
Write-Host '  4. Conferir assinatura: keytool -printcert -jarfile <app-release.aab>'
exit 0
