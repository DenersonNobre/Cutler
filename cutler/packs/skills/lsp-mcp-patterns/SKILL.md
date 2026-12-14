---
name: lsp-mcp-patterns
description: >
  Use when configuring or debugging LSP (Language Server Protocol) and MCP (Model Context
  Protocol) integrations: opencode LSP servers, Gemini CLI MCP servers, Codex CLI MCP
  bridge, Claude Code LSP, or diagnosing "no diagnostics", "tool not found", or connection
  failures. Covers native LSP setup, MCP configuration, and LSP-via-MCP bridges for
  agents without native LSP support.
---

# LSP & MCP Patterns — Cross-Agent Reference

## When to Use

- Configurando LSP servers no opencode para linguagens específicas.
- Integrando MCP servers no Gemini CLI ou Codex CLI.
- Diagnosticando por que LSP não retorna diagnostics.
- Configurando bridge LSP→MCP para agentes sem suporte nativo.
- Debuggando conexões MCP que falham.

## Agent Support Matrix

| Agent | LSP Nativo | MCP | Config File |
|-------|------------|-----|-------------|
| opencode | ✅ Built-in (30+) | ✅ | `opencode.json` |
| Gemini CLI | ❌ | ✅ (stdio/SSE/HTTP) | `~/.gemini/settings.json` |
| Codex CLI | ❌ (em discussão) | ✅ (como server) | `~/.codex/config.toml` |
| Cursor | ✅ (VS Code) | ✅ | Nativo do IDE |
| Claude Code | ✅ (desde v2.0.74) | ✅ | Config nativa |

## LSP Configuration

### opencode — Built-in LSP

```json
// opencode.json
{
  "lsp": true  // Habilita todos os built-ins
}
```

```json
// ou configurar individualmente
{
  "lsp": {
    "typescript": {
      "command": ["typescript-language-server", "--stdio"],
      "extensions": [".ts", ".tsx", ".js", ".jsx"]
    },
    "python": {
      "command": ["pyright-langserver", "--stdio"],
      "extensions": [".py", ".pyi"]
    },
    "dart": {
      "command": ["dart", "language-server", "--protocol=lsp"],
      "extensions": [".dart"]
    }
  }
}
```

### LSP Built-in Servers (opencode)

| LSP Server | Extensions | Requirements |
|------------|------------|--------------|
| typescript | .ts, .tsx, .js, .jsx | typescript no projeto |
| python (pyright) | .py, .pyi | pyright instalado |
| dart | .dart | comando `dart` no PATH |
| gopls | .go | comando `go` no PATH |
| rust-analyzer | .rs | rust-analyzer instalado |
| clangd | .c, .cpp | clangd instalado |
| csharp | .cs | .NET SDK |
| eslint | .ts, .tsx, .js, .jsx | eslint no projeto |

### opencode — Custom LSP

```json
{
  "lsp": {
    "delphi": {
      "command": ["<CaminhoDelphi>\\bin\\DelphiLSP.exe"],
      "extensions": [".pas", ".dpr", ".dpk", ".inc"]
    }
  }
}
```

### LSP Operations

```python
# Via tool lsp (experimental)
lsp goToDefinition    # Navegar para definição
lsp findReferences    # Encontrar referências
lsp hover             # Documentação
lsp documentSymbol    # Símbolos do arquivo
lsp workspaceSymbol   # Símbolos do workspace
lsp diagnostics       # Erros/warnings
```

## MCP Configuration

### Gemini CLI

```json
// ~/.gemini/settings.json
{
  "mcpServers": {
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_PERSONAL_ACCESS_TOKEN": "$GITHUB_PERSONAL_ACCESS_TOKEN"
      }
    },
    "postgres": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres", "postgresql://localhost/mydb"],
      "trust": true
    }
  }
}
```

```bash
# Gerenciar via CLI
gemini mcp add github --command "npx -y @modelcontextprotocol/server-github"
gemini mcp list
gemini mcp remove github
```

### Codex CLI

```toml
# ~/.codex/config.toml
[mcp_servers.github]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-github"]

[mcp_servers.filesystem]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem", "."]
```

```bash
# Gerenciar via CLI
codex mcp add github --command "npx -y @modelcontextprotocol/server-github"
codex mcp list
```

### MCP Transports

| Transport | Config | Uso |
|-----------|--------|-----|
| stdio | `command` + `args` | Local, baixa latência |
| SSE | `url` | Remoto, legacy |
| HTTP | `httpUrl` | Remoto, recomendado |

### MCP Tools

```json
// Listar ferramentas disponíveis
// Gemini CLI
/mcp

// Codex CLI
codex mcp list
```

## LSP-via-MCP Bridge

### lsp-tools-mcp

Para agentes sem LSP nativo (Gemini CLI, Codex CLI):

```bash
# Instalar
npm install -g lsp-tools-mcp

# Configurar no Gemini CLI
gemini mcp add lsp --command "lsp-tools-mcp" --args "mcp"

# ou com config de projeto
LSP_TOOLS_MCP_PROJECT_CONFIG=.gemini/lsp.json node dist/cli.js mcp
```

```json
// .gemini/lsp.json
{
  "servers": {
    "typescript": {
      "command": "typescript-language-server",
      "args": ["--stdio"],
      "extensions": [".ts", ".tsx"]
    },
    "python": {
      "command": "pyright-langserver",
      "args": ["--stdio"],
      "extensions": [".py"]
    }
  }
}
```

### Ferramentas Expostas via Bridge

| Ferramenta | Descrição |
|------------|-----------|
| `lsp_diagnostics` | Erros/warnings do arquivo |
| `lsp_goto_definition` | Navegar para definição |
| `lsp_find_references` | Encontrar referências |
| `lsp_symbols` | Símbolos do arquivo/workspace |
| `lsp_hover` | Documentação |
| `lsp_rename` | Renomear símbolo |
| `lsp_status` | Status dos servers |

## Diagnóstico

### LSP Não Spawna (opencode)

**Sintoma:** nenhum processo do server aparece ao abrir arquivos, mesmo com config carregado
(`enabled LSP servers ... <id>` no log) e o binário respondendo `initialize` em handshake manual.

**Causas reais (verificadas por sonda):**
1. `Read` do agente e `FilePart` via API do `opencode serve` NÃO abrem documento no worker
   LSP — o spawn só ocorre quando o arquivo é aberto no editor do TUI.
2. Processos server LSP órfãos (de instâncias/processos anteriores) wedgam o worker: ele usa
   o mapeamento antigo (`serverId → PID`) em vez de re-spawnar. Matar os órfãos destrava.

**Fix:** (1) limpar órfãos (`Stop-Process -Name pasls,DelphiLSP`); (2) abrir o arquivo da
extensão no editor do TUI (não via agent `read`); (3) se persistir, restart completo do
processo — nova sessão no mesmo processo não reinicia o worker LSP.

**Sinal positivo:** matar um server vivo faz o opencode re-spawná-lo quando há documento
aberto. Órfão que não reaparece = sem documento TUI aberto.

### Extensão Compartilhada (extension overlap) — Desempate por Manifesto

**Problema:** duas stacks compartilham a extensão (ex.: `.pas` em Delphi E Lazarus). Declarar
a extensão em ambos os LSPs no `opencode.json` faz o opencode escolher o PRIMEIRO da lista —
errado para a segunda stack.

**Regra:** LSP acionado pelo arquivo de manifesto exclusivo, não pela extensão compartilhada.
- Delphi: `.dpr`, `.dpk`, `.dproj`, `.groupproj`
- Lazarus: `.lpr`, `.lpk`, `.lpi`, `.pp`
- Compartilhados (`.pas`, `.inc`): sem LSP explícito — server ativado pelo manifesto.

**Operação com `.pas`/`.inc`:** abrir o manifesto exclusivo no TUI para levantar o server
correto (o server resolve os `.pas`/`.inc` via contexto). Reverter drift local que
reintroduza `.pas`/`.inc` no server errado e reiniciar o opencode (config não é hot-reload).

### Silent-Exit ≠ Crash do Server — Validar o Payload Primeiro

**Sintoma:** o server LSP "morre limpo" (exit 0, sem resposta) ao receber `initialize`
com `rootUri` + capabilities. Parecia crash em payloads reais.

**Causa raiz típica:** o JSON do seu teste está malformado (ex.: falta UM `}` — balance +1).
Um `try/except` pelado no `Receive` do server engole a exceção e retorna nil → o main loop
trata como `End of stream` e sai com exit 0.

**Checklist antes de culpar o server:**
1. Validar o JSON do teste: contar `{` vs `}` (balance == 0) antes de enviar.
2. Replay mode > pipe: se o server expõe `--replay <file>`, usar transcrições `.bin` com
   framing `Content-Length: N\r\n\r\n` — determinístico e isolado do cliente.
3. Bisect por artefato, não por string: comparar os `.bin` byte a byte (hash + diff
   posicional) revela diferenças da estrutura.
4. Instrumentar o server (DebugLog no `Receive`, log da exceção no `except`) ANTES de teorizar.
5. Bare `try/except` que engole exceção de request é defeito real de diagnóstica: converter
   o ponto de falha num log antes de fechar root-cause.

### LSP Não Retorna Diagnostics

```bash
# 1. Verificar se o LSP server está instalado
which typescript-language-server
which pyright-langserver

# 2. Verificar config no opencode
cat opencode.json | jq '.lsp'

# 3. Testar LSP server manualmente
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}' | typescript-language-server --stdio

# 4. Verificar extensões suportadas
# LSP só funciona para extensões declaradas na config
```

### MCP Server Não Conecta

```bash
# 1. Verificar configuração
cat ~/.gemini/settings.json | jq '.mcpServers'

# 2. Testar comando manualmente
npx -y @modelcontextprotocol/server-github --help

# 3. Verificar variáveis de ambiente
echo $GITHUB_PERSONAL_ACCESS_TOKEN

# 4. Verificar logs
# Gemini CLI: /mcp
# Codex CLI: codex mcp list
```

### MCP Tool Não Aparece

```bash
# 1. Verificar se o server está CONNECTED
# Gemini CLI: /mcp → Connection status
# Codex CLI: codex mcp list

# 2. Verificar includeTools/excludeTools
# Se includeTools está definido, só essas tools ficam disponíveis

# 3. Conflito de nomes
# Se dois servers têm a mesma tool, a segunda recebe prefixo: serverName__toolName
```

## Agentes Sem LSP Nativo — Workarounds

### Gemini CLI

```json
// Opção 1: LSP-via-MCP bridge
{
  "mcpServers": {
    "lsp": {
      "command": "lsp-tools-mcp",
      "args": ["mcp"]
    }
  }
}

// Opção 2: Usar linter/typecheck como proxy
// Rodar npm run typecheck ou ruff como ferramenta
```

### Codex CLI

```toml
# Opção 1: LSP-via-MCP bridge
[mcp_servers.lsp_bridge]
command = "codex-lsp-bridge"
args = ["serve", "--transport", "stdio"]

# Opção 2: AGENTS.md com linters
# Instruir o agente para rodar typecheck/lint
```

## Boas Práticas

1. **Preferir LSP nativo** quando disponível (opencode, Cursor, Claude Code)
2. **Usar MCP para integrações externas** (GitHub, databases, APIs)
3. **Bridge LSP→MCP só quando necessário** (Gemini/Codex sem LSP nativo)
4. **Configurar `trust: true`** para MCP servers locais conhecidos
5. **Usar `includeTools`/`excludeTools`** para limitar ferramentas MCP
6. **Verificar `which <lsp-server>`** antes de configurar LSP

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `LSP not starting` | Server não instalado | Instalar LSP server |
| `No diagnostics` | Extensão não mapeada | Verificar `extensions` na config |
| `MCP connection refused` | Server não roda | Testar comando manualmente |
| `Tool not found` | Nome errado ou conflito | Verificar `/mcp` ou `mcp list` |
| `Permission denied` | Token inválido | Verificar env vars |
| `Schema validation error` | JSON inválido | Validar syntax do config |
