<#
.SYNOPSIS
    Diagnoses Git repository health and configuration.

.DESCRIPTION
    Checks remotes, branches, skip-worktree files, divergence,
    and reports common issues.

.PARAMETER RepoPath
    Path to Git repository (default: current directory)

.EXAMPLE
    .\test-git-advanced.ps1
    .\test-git-advanced.ps1 -RepoPath "C:\Projetos\MeuProjeto"
#>
param(
    [string]$RepoPath = "."
)

$ErrorActionPreference = "Continue"

Write-Host "=== Git Advanced Diagnostics ===" -ForegroundColor Cyan
Write-Host "Repository: $RepoPath" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

# 1. Basic info
Write-Host "`n1. Repository Info" -ForegroundColor Yellow
try {
    $branch = git -C $RepoPath branch --show-current
    $commitCount = git -C $RepoPath rev-list --count HEAD
    Write-Host "   Branch: $branch" -ForegroundColor Green
    Write-Host "   Commits: $commitCount" -ForegroundColor Gray
} catch {
    Write-Host "   ERROR: Not a Git repository" -ForegroundColor Red
    exit 1
}

# 2. Remotes
Write-Host "`n2. Remotes" -ForegroundColor Yellow
try {
    $remotes = git -C $RepoPath remote -v
    if ($remotes) {
        $remotes | ForEach-Object {
            Write-Host "   $_" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No remotes configured" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   Could not list remotes" -ForegroundColor Red
}

# 3. skip-worktree files
Write-Host "`n3. Skip-Worktree Files" -ForegroundColor Yellow
try {
    $skipFiles = git -C $RepoPath ls-files -v | Select-String "^S"
    if ($skipFiles) {
        $skipFiles | ForEach-Object {
            $file = $_.Line.Substring(2)
            Write-Host "   $file" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No skip-worktree files" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not check skip-worktree" -ForegroundColor Red
}

# 4. assume-unchanged files
Write-Host "`n4. Assume-Unchanged Files" -ForegroundColor Yellow
try {
    $assumeFiles = git -C $RepoPath ls-files -v | Select-String "^h"
    if ($assumeFiles) {
        $assumeFiles | ForEach-Object {
            $file = $_.Line.Substring(2)
            Write-Host "   $file" -ForegroundColor Gray
        }
    } else {
        Write-Host "   No assume-unchanged files" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not check assume-unchanged" -ForegroundColor Red
}

# 5. Divergence from remotes
Write-Host "`n5. Divergence from Remotes" -ForegroundColor Yellow
try {
    foreach ($remote in @("origin", "github")) {
        $ahead = git -C $RepoPath rev-list --count "$remote/main..HEAD" 2>$null
        $behind = git -C $RepoPath rev-list --count "HEAD..$remote/main" 2>$null
        if ($ahead -or $behind) {
            Write-Host "   $remote : ahead $ahead, behind $behind" -ForegroundColor $(if ($ahead -gt 0 -or $behind -gt 0) { "Yellow" } else { "Green" })
        }
    }
} catch {
    Write-Host "   Could not check divergence" -ForegroundColor Red
}

# 6. Stash
Write-Host "`n6. Stash" -ForegroundColor Yellow
try {
    $stashCount = git -C $RepoPath stash list | Measure-Object | Select-Object -ExpandProperty Count
    Write-Host "   Stashed entries: $stashCount" -ForegroundColor $(if ($stashCount -gt 0) { "Yellow" } else { "Green" })
} catch {
    Write-Host "   Could not check stash" -ForegroundColor Red
}

# 7. Recent commits
Write-Host "`n7. Recent Commits" -ForegroundColor Yellow
try {
    git -C $RepoPath log --oneline -5 | ForEach-Object {
        Write-Host "   $_" -ForegroundColor Gray
    }
} catch {
    Write-Host "   Could not list commits" -ForegroundColor Red
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
