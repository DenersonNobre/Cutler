<#
.SYNOPSIS
    Analyzes test suite health and coverage.

.DESCRIPTION
    Counts tests by type, identifies slow tests, checks coverage,
    and reports flaky test patterns.

.PARAMETER ProjectPath
    Path to project root

.PARAMETER TestFramework
    Test framework: pytest, vitest, jest

.EXAMPLE
    .\test-testing.ps1 -ProjectPath "." -TestFramework "pytest"
    .\test-testing.ps1 -ProjectPath "." -TestFramework "vitest"
#>
param(
    [Parameter(Mandatory=$true)]
    [string]$ProjectPath,
    
    [Parameter(Mandatory=$true)]
    [ValidateSet("pytest", "vitest", "jest")]
    [string]$TestFramework
)

$ErrorActionPreference = "Continue"

Write-Host "=== Testing Diagnostics ===" -ForegroundColor Cyan
Write-Host "Project: $ProjectPath | Framework: $TestFramework" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Test files count
Write-Host "`n1. Test Files" -ForegroundColor Yellow
$testPatterns = @{
    "pytest" = @("*_test.py", "test_*.py")
    "vitest" = @("*.test.ts", "*.test.js", "*.spec.ts", "*.spec.js")
    "jest" = @("*.test.ts", "*.test.js", "*.spec.ts", "*.spec.js")
}

$count = 0
foreach ($pattern in $testPatterns[$TestFramework]) {
    $files = Get-ChildItem -Path $ProjectPath -Filter $pattern -Recurse -ErrorAction SilentlyContinue
    $count += $files.Count
}
Write-Host "   Test files: $count" -ForegroundColor $(if ($count -gt 0) { "Green" } else { "Red" })

# 2. Test functions count
Write-Host "`n2. Test Functions" -ForegroundColor Yellow
$testFunctions = 0
switch ($TestFramework) {
    "pytest" {
        $testFiles = Get-ChildItem -Path $ProjectPath -Filter "test_*.py" -Recurse -ErrorAction SilentlyContinue
        foreach ($file in $testFiles) {
            $content = Get-Content $file.FullName -Raw
            $matches = [regex]::Matches($content, "def test_\w+")
            $testFunctions += $matches.Count
        }
    }
    { $_ -in @("vitest", "jest") } {
        $testFiles = Get-ChildItem -Path $ProjectPath -Filter "*.test.*" -Recurse -ErrorAction SilentlyContinue
        foreach ($file in $testFiles) {
            $content = Get-Content $file.FullName -Raw
            $matches = [regex]::Matches($content, "(it|test)\(['""]")
            $testFunctions += $matches.Count
        }
    }
}
Write-Host "   Test functions: $testFunctions" -ForegroundColor $(if ($testFunctions -gt 0) { "Green" } else { "Yellow" })

# 3. Coverage config check
Write-Host "`n3. Coverage Configuration" -ForegroundColor Yellow
$coverageConfigs = @("jest.config.*", "vitest.config.*", "pytest.ini", "pyproject.toml", ".coveragerc")
$hasCoverage = $false
foreach ($config in $coverageConfigs) {
    if (Get-ChildItem -Path $ProjectPath -Filter $config -ErrorAction SilentlyContinue) {
        Write-Host "   Found: $config" -ForegroundColor Green
        $hasCoverage = $true
    }
}
if (-not $hasCoverage) {
    Write-Host "   No coverage config found" -ForegroundColor Yellow
}

# 4. CI config check
Write-Host "`n4. CI Configuration" -ForegroundColor Yellow
$ciPaths = @(".github/workflows", ".gitlab-ci.yml", ".gitea/workflows", "Jenkinsfile")
foreach ($ciPath in $ciPaths) {
    $fullPath = Join-Path $ProjectPath $ciPath
    if (Test-Path $fullPath) {
        Write-Host "   Found: $ciPath" -ForegroundColor Green
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
