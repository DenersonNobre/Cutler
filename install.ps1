$ErrorActionPreference = "Stop"
$Repo = "DenersonNobre/Cutler"
$InstallDir = Join-Path $env:LOCALAPPDATA "Cutler\bin"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

$ZipUrl = "https://github.com/$Repo/releases/latest/download/cutler-windows-amd64.zip"
$TmpZip = Join-Path $env:TEMP "cutler-windows-amd64.zip"
Invoke-WebRequest -Uri $ZipUrl -OutFile $TmpZip
Expand-Archive -Path $TmpZip -DestinationPath $env:TEMP -Force
Copy-Item -Path (Join-Path $env:TEMP "cutler-windows-amd64\*") -Destination $InstallDir -Recurse -Force
Remove-Item -Force $TmpZip

Write-Host "Cutler installed in $InstallDir. Add it to your PATH to use cutler-search, cutler-query, cutler-mcp, and cutler-learn."
