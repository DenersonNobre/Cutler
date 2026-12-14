<#
.SYNOPSIS
    Diagnoses LSP and MCP configuration health.

.DESCRIPTION
    Checks LSP servers, MCP connections, and configuration files.

.PARAMETER Agent
    Agent to check: opencode, gemini, codex

.EXAMPLE
    .\test-lsp-mcp.ps1 -Agent "opencode"
    .\test-lsp-mcp.ps1 -Agent "gemini"
#>
param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("opencode", "gemini", "codex")]
    [string]$Agent
)

$ErrorActionPreference = "Continue"

Write-Host "=== LSP/MCP Diagnostics ===" -ForegroundColor Cyan
Write-Host "Agent: $Agent" -ForegroundColor Gray
Write-Host "Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray

switch ($Agent) {
    "opencode" {
        # 1. Config file
        Write-Host "`n1. Config File" -ForegroundColor Yellow
        $configPath = Join-Path $HOME ".config/opencode/opencode.json"
        if (Test-Path $configPath) {
            Write-Host "   Found: $configPath" -ForegroundColor Green
            $config = Get-Content $configPath -Raw | ConvertFrom-Json
            if ($config.lsp) {
                Write-Host "   LSP: enabled" -ForegroundColor Green
            } else {
                Write-Host "   LSP: disabled" -ForegroundColor Yellow
            }
            if ($config.mcp) {
                Write-Host "   MCP: enabled" -ForegroundColor Green
            } else {
                Write-Host "   MCP: disabled" -ForegroundColor Yellow
            }
        } else {
            Write-Host "   NOT FOUND" -ForegroundColor Red
        }

        # 2. LSP servers
        Write-Host "`n2. LSP Servers" -ForegroundColor Yellow
        $lspServers = @("typescript-language-server", "pyright-langserver", "dart", "gopls")
        foreach ($server in $lspServers) {
            $found = Get-Command $server -ErrorAction SilentlyContinue
            if ($found) {
                Write-Host "   $server : installed" -ForegroundColor Green
            } else {
                Write-Host "   $server : NOT found" -ForegroundColor Yellow
            }
        }
    }

    "gemini" {
        # 1. Config file
        Write-Host "`n1. Config File" -ForegroundColor Yellow
        $configPath = Join-Path $HOME ".gemini/settings.json"
        if (Test-Path $configPath) {
            Write-Host "   Found: $configPath" -ForegroundColor Green
            $config = Get-Content $configPath -Raw | ConvertFrom-Json
            if ($config.mcpServers) {
                $servers = $config.mcpServers.PSObject.Properties.Name
                Write-Host "   MCP servers: $($servers.Count)" -ForegroundColor Green
                foreach ($server in $servers) {
                    Write-Host "   - $server" -ForegroundColor Gray
                }
            } else {
                Write-Host "   No MCP servers configured" -ForegroundColor Yellow
            }
        } else {
            Write-Host "   NOT FOUND" -ForegroundColor Yellow
        }

        # 2. Environment variables
        Write-Host "`n2. Environment Variables" -ForegroundColor Yellow
        $envVars = @("GITHUB_PERSONAL_ACCESS_TOKEN", "GEMINI_API_KEY")
        foreach ($var in $envVars) {
            $value = [System.Environment]::GetEnvironmentVariable($var, "User")
            if ($value) {
                Write-Host "   $var : set" -ForegroundColor Green
            } else {
                Write-Host "   $var : NOT set" -ForegroundColor Yellow
            }
        }
    }

    "codex" {
        # 1. Config file
        Write-Host "`n1. Config File" -ForegroundColor Yellow
        $configPath = Join-Path $HOME ".codex/config.toml"
        if (Test-Path $configPath) {
            Write-Host "   Found: $configPath" -ForegroundColor Green
            $content = Get-Content $configPath -Raw
            if ($content -match "\[mcp_servers") {
                Write-Host "   MCP servers: configured" -ForegroundColor Green
            } else {
                Write-Host "   No MCP servers configured" -ForegroundColor Yellow
            }
        } else {
            Write-Host "   NOT FOUND" -ForegroundColor Yellow
        }

        # 2. MCP server check
        Write-Host "`n2. Codex MCP" -ForegroundColor Yellow
        try {
            $result = codex mcp list 2>&1
            if ($LASTEXITCODE -eq 0) {
                Write-Host "   MCP: available" -ForegroundColor Green
            } else {
                Write-Host "   MCP: not available" -ForegroundColor Yellow
            }
        } catch {
            Write-Host "   codex not found" -ForegroundColor Yellow
        }
    }
}

Write-Host "`n=== Diagnostics Complete ===" -ForegroundColor Cyan
