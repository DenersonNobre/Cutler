<#
.SYNOPSIS
    Validates skill frontmatter against agentskills.io specification.

.DESCRIPTION
    Checks all skills in the skills directory for valid frontmatter:
    - name: required, lowercase, hyphens only, max 64 chars, matches directory
    - description: required, max 1024 chars, non-empty
    - license: optional
    - compatibility: optional, max 500 chars
    - metadata: optional, key-value map
    - allowed-tools: optional, experimental

.PARAMETER SkillName
    Specific skill to validate (default: all skills)

.EXAMPLE
    .\validate-skill-frontmatter.ps1
    .\validate-skill-frontmatter.ps1 -SkillName "gemini-fast-api"
#>
param(
    [string]$SkillName
)

$ErrorActionPreference = "Continue"

Write-Host "=== Skill Frontmatter Validation ===" -ForegroundColor Cyan

# Find skills
$skillsDir = $PSScriptRoot
$skills = Get-ChildItem -Path $skillsDir -Directory | Where-Object {
    $skillMd = Join-Path $_.FullName "SKILL.md"
    (Test-Path $skillMd) -and (-not $SkillName -or $_.Name -eq $SkillName)
}

if ($skills.Count -eq 0) {
    Write-Host "No skills found" -ForegroundColor Red
    exit 1
}

$valid = 0
$invalid = 0
$warnings = 0

foreach ($skill in $skills) {
    $skillName = $skill.Name
    $skillMd = Join-Path $skill.FullName "SKILL.md"
    $content = Get-Content $skillMd -Raw

    Write-Host "`nValidating: $skillName" -ForegroundColor Yellow

    # Extract frontmatter
    if ($content -match '(?s)^---\n(.*?)\n---') {
        $frontmatter = $matches[1]

        # Parse YAML-like frontmatter (simple key-value)
        $fields = @{}
        $currentKey = $null
        $currentValue = @()
        $inMultiline = $false

        foreach ($line in $frontmatter -split "`n") {
            if ($line -match '^(\w[\w-]*):\s*(.*)') {
                if ($currentKey) {
                    $fields[$currentKey] = ($currentValue -join "`n").Trim()
                }
                $currentKey = $matches[1]
                $value = $matches[2].Trim()
                if ($value -eq '>' -or $value -eq '|' -or $value -eq '>-') {
                    $inMultiline = $true
                    $currentValue = @()
                } else {
                    $inMultiline = $false
                    $currentValue = @($value)
                }
            } elseif ($inMultiline -and $line -match '^\s+(.*)') {
                $currentValue += $matches[1]
            } elseif ($currentKey) {
                $fields[$currentKey] = ($currentValue -join "`n").Trim()
                $currentKey = $null
                $currentValue = @()
                $inMultiline = $false
            }
        }
        if ($currentKey) {
            $fields[$currentKey] = ($currentValue -join "`n").Trim()
        }

        # Validate name field
        if ($fields.ContainsKey('name')) {
            $name = $fields['name'].Trim()
            $nameIssues = @()

            if ($name.Length -gt 64) {
                $nameIssues += "Too long (max 64 chars)"
            }
            if ($name -match '^-|-$') {
                $nameIssues += "Cannot start or end with hyphen"
            }
            if ($name -match '--') {
                $nameIssues += "Cannot contain consecutive hyphens"
            }
            if ($name -match '[^a-z0-9-]') {
                $nameIssues += "Only lowercase letters, numbers, and hyphens allowed"
            }
            if ($name -ne $skillName) {
                $nameIssues += "Name '$name' doesn't match directory '$skillName'"
            }

            if ($nameIssues.Count -gt 0) {
                Write-Host "  name: INVALID - $($nameIssues -join '; ')" -ForegroundColor Red
                $invalid++
            } else {
                Write-Host "  name: OK" -ForegroundColor Green
            }
        } else {
            Write-Host "  name: MISSING (required)" -ForegroundColor Red
            $invalid++
        }

        # Validate description field
        if ($fields.ContainsKey('description')) {
            $desc = $fields['description'].Trim()
            $descIssues = @()

            if ($desc.Length -eq 0) {
                $descIssues += "Cannot be empty"
            }
            if ($desc.Length -gt 1024) {
                $descIssues += "Too long (max 1024 chars)"
            }

            if ($descIssues.Count -gt 0) {
                Write-Host "  description: INVALID - $($descIssues -join '; ')" -ForegroundColor Red
                $invalid++
            } else {
                Write-Host "  description: OK ($($desc.Length) chars)" -ForegroundColor Green
            }
        } else {
            Write-Host "  description: MISSING (required)" -ForegroundColor Red
            $invalid++
        }

        # Check optional fields
        if ($fields.ContainsKey('license')) {
            Write-Host "  license: present" -ForegroundColor Gray
        }
        if ($fields.ContainsKey('compatibility')) {
            $compat = $fields['compatibility'].Trim()
            if ($compat.Length -gt 500) {
                Write-Host "  compatibility: WARNING - Too long (max 500 chars)" -ForegroundColor Yellow
                $warnings++
            } else {
                Write-Host "  compatibility: present" -ForegroundColor Gray
            }
        }
        if ($fields.ContainsKey('metadata')) {
            Write-Host "  metadata: present" -ForegroundColor Gray
        }
        if ($fields.ContainsKey('allowed-tools')) {
            Write-Host "  allowed-tools: present (experimental)" -ForegroundColor Gray
        }

        $valid++
    } else {
        Write-Host "  NO FRONTMATTER FOUND" -ForegroundColor Red
        $invalid++
    }
}

Write-Host "`n=== Validation Summary ===" -ForegroundColor Cyan
Write-Host "Total skills: $($skills.Count)" -ForegroundColor Gray
Write-Host "Valid: $valid" -ForegroundColor Green
Write-Host "Invalid: $invalid" -ForegroundColor Red
Write-Host "Warnings: $warnings" -ForegroundColor Yellow

if ($invalid -gt 0) {
    exit 1
}
