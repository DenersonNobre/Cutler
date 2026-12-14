<#
.SYNOPSIS
    Runs skill evaluations and generates reports.

.DESCRIPTION
    Reads evals.json files from skill directories, runs test cases,
    and generates evaluation reports with pass_rate metrics.

.PARAMETER SkillName
    Specific skill to evaluate (default: all skills)

.PARAMETER OutputDir
    Directory for evaluation results (default: ./metrics)

.PARAMETER ValidateOnly
    Validates the eval definitions without generating result templates.

.EXAMPLE
    .\run-evals.ps1
    .\run-evals.ps1 -SkillName "gemini-fast-api"
    .\run-evals.ps1 -OutputDir "./reports"
#>
param(
    [string]$SkillName,
    [string]$OutputDir = "./metrics",
    [switch]$ValidateOnly
)

$ErrorActionPreference = "Stop"

function Assert-EvaluationDefinition {
    param([string]$Path, [string]$Skill)

    $definition = Get-Content -LiteralPath $Path -Raw | ConvertFrom-Json
    if (-not $definition.evals -or $definition.evals.Count -eq 0) {
        throw "Skill '$Skill' não possui evals."
    }

    $seenIds = @{}
    foreach ($eval in $definition.evals) {
        foreach ($field in @("id", "prompt", "expected_output", "assertions")) {
            if (-not $eval.PSObject.Properties[$field]) {
                throw "Skill '$Skill': eval sem campo obrigatório '$field'."
            }
        }
        if ([string]::IsNullOrWhiteSpace($eval.id) -or $seenIds.ContainsKey($eval.id)) {
            throw "Skill '$Skill': id de eval ausente ou duplicado ('$($eval.id)')."
        }
        if ([string]::IsNullOrWhiteSpace($eval.prompt) -or [string]::IsNullOrWhiteSpace($eval.expected_output)) {
            throw "Skill '$Skill': eval '$($eval.id)' sem prompt ou expected_output."
        }
        if (-not $eval.assertions -or $eval.assertions.Count -eq 0) {
            throw "Skill '$Skill': eval '$($eval.id)' sem assertions."
        }
        $seenIds[$eval.id] = $true
    }
    return $definition
}

# Create output directory only when templates are requested.
if (-not $ValidateOnly -and -not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
}

# Find skills with evals
$skillsDir = $PSScriptRoot
$skills = Get-ChildItem -Path $skillsDir -Directory | Where-Object {
    $evalsPath = Join-Path $_.FullName "evals\evals.json"
    (Test-Path $evalsPath) -and (-not $SkillName -or $_.Name -eq $SkillName)
}

if ($skills.Count -eq 0) {
    Write-Host "No skills with evals found" -ForegroundColor Red
    exit 1
}

Write-Host "=== Skill Evaluation Runner ===" -ForegroundColor Cyan
Write-Host "Skills to evaluate: $($skills.Count)" -ForegroundColor Gray
if ($ValidateOnly) {
    Write-Host "Mode: validation only" -ForegroundColor Gray
} else {
    Write-Host "Output directory: $OutputDir" -ForegroundColor Gray
}
Write-Host ""

# Process each skill
foreach ($skill in $skills) {
    $skillName = $skill.Name
    $evalsPath = Join-Path $skill.FullName "evals\evals.json"
    $evals = Assert-EvaluationDefinition -Path $evalsPath -Skill $skillName

    Write-Host "Evaluating: $skillName" -ForegroundColor Yellow
    Write-Host "  Test cases: $($evals.evals.Count)" -ForegroundColor Gray

    if ($ValidateOnly) {
        Write-Host "  Definition valid" -ForegroundColor Green
        continue
    }

    # Create skill results directory
    $skillResultsDir = Join-Path $OutputDir $skillName
    if (-not (Test-Path $skillResultsDir)) {
        New-Item -ItemType Directory -Path $skillResultsDir -Force | Out-Null
    }

    # Generate evaluation template
    $template = @{
        skill_name = $skillName
        timestamp = (Get-Date -Format "yyyy-MM-dd HH:mm:ss")
        test_cases = @()
    }

    foreach ($eval in $evals.evals) {
        $template.test_cases += @{
            id = $eval.id
            prompt = $eval.prompt
            expected_output = $eval.expected_output
            assertions = $eval.assertions
            status = "pending"
            passed_assertions = 0
            total_assertions = $eval.assertions.Count
            notes = ""
        }
    }

    # Save template
    $templatePath = Join-Path $skillResultsDir "eval-template.json"
    $template | ConvertTo-Json -Depth 5 | Set-Content $templatePath

    Write-Host "  Template saved: $templatePath" -ForegroundColor Green
    Write-Host ""
}

# Generate summary
$summary = @{
    generated_at = (Get-Date -Format "yyyy-MM-dd HH:mm:ss")
    skills = @()
}

foreach ($skill in $skills) {
    $evalDefinition = Assert-EvaluationDefinition -Path (Join-Path $skill.FullName "evals\evals.json") -Skill $skill.Name
    $summary.skills += @{
        name = $skill.Name
        eval_count = $evalDefinition.evals.Count
        result_mode = if ($ValidateOnly) { "not-generated" } else { "manual-result-template" }
        results_dir = if ($ValidateOnly) { "" } else { Join-Path $OutputDir $skill.Name }
    }
}

$summary.skills_total = $summary.skills.Count
$summary.evals_total = ($summary.skills | Measure-Object -Property eval_count -Sum).Sum

if ($ValidateOnly) {
    Write-Host "=== Evaluation Definitions Valid ===" -ForegroundColor Green
    Write-Host "Skills: $($summary.skills_total); evals: $($summary.evals_total)" -ForegroundColor Green
    exit 0
}

$summaryPath = Join-Path $OutputDir "eval-summary.json"
$summary | ConvertTo-Json -Depth 5 | Set-Content $summaryPath -Encoding UTF8

Write-Host "=== Evaluation Setup Complete ===" -ForegroundColor Cyan
Write-Host "Summary: $summaryPath" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Edit eval-template.json files to record results" -ForegroundColor Gray
Write-Host "2. Run each test case with the skill loaded" -ForegroundColor Gray
Write-Host "3. Record pass/fail for each assertion" -ForegroundColor Gray
Write-Host "4. Calculate pass_rate per skill" -ForegroundColor Gray
