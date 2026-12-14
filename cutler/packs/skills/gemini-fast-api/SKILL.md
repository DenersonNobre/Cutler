---
name: gemini-fast-api
description: >
  Use when you need a fast Gemini response without CLI overhead (~1s vs ~16s) — call the
  API directly with PowerShell. Also use when the Gemini CLI is too slow, when you need
  single-shot text generation without tools/MCP, or when debugging API key issues
  (rate limits, empty responses, model deprecation).
---

# Gemini Fast API

Chamada direta à API do Gemini, sem overhead do CLI (~1s vs ~16s).

## Quando usar vs quando NÃO usar

| Usar gemini-fast | Usar CLI `gemini` |
|------------------|-------------------|
| Resposta < 5s necessária | Tools/MCP necessários |
| Sem histórico de sessão | Multi-turn conversation |
| Sem regras GEMINI.md | GEMINI.md rules apply |
| Só texto puro | Formatação do CLI necessária |

## Como usar

### PowerShell (função)

```powershell
gemini-fast "sua pergunta aqui"
gemini-fast "pergunta" -Model "gemini-flash-latest"
```

### Script direto

```powershell
& "$HOME/.local/bin/gemini-fast.ps1" -Prompt "pergunta"
```

### Opencode (comando)

```
/gemini sua pergunta aqui
```

## Configuração

- **API Key**: `GEMINI_API_KEY` em environment variable (Machine scope)
- **Modelo padrão**: `gemini-flash-lite-latest`
- **Script**: `~/.local/bin/gemini-fast.ps1`

## Modelos disponíveis

- `gemini-flash-lite-latest` (padrão, rápido)
- `gemini-flash-latest` (mais capaz)
- `gemini-pro-latest` (máximo)

## Gotchas

- **API key silenciosamente vazia**: se `GEMINI_API_KEY` não está setado ou está em User scope (não Machine), a resposta vem vazia sem erro. Verificar: `[System.Environment]::GetEnvironmentVariable("GEMINI_API_KEY","Machine")`.
- **Rate limit sem retry-after**: free tier retorna HTTP 429 sem header `retry-after`. Retry manual com backoff: esperar 5s, tentar novamente.
- **Modelos mudam sem aviso**: aliases como `gemini-flash-lite-latest` podem ser deprecados. Verificar modelos disponíveis: `curl https://generativelanguage.googleapis.com/v1beta/models?key=$env:GEMINI_API_KEY`.
- **Resposta truncada**: modelos free têm `maxOutputTokens` limitado. Se a resposta corta no meio, usar `gemini-flash-latest` (maior limite).
- **Shell padding**: PowerShell pode adicionar espaços em branco no início/fim da resposta. Trim: `$response.Trim()`.

## Tratamento de erros

```powershell
# Diagnosticar problema
try {
    $response = gemini-fast "teste"
    if ([string]::IsNullOrWhiteSpace($response)) {
        Write-Host "ERRO: Resposta vazia - verificar API key"
    } else {
        Write-Host $response
    }
} catch {
    if ($_.Exception.Message -match "429") {
        Write-Host "Rate limit - aguardar 5s e retry"
        Start-Sleep -Seconds 5
    } elseif ($_.Exception.Message -match "403") {
        Write-Host "API key inválida ou sem permissão"
    } else {
        Write-Host "Erro: $($_.Exception.Message)"
    }
}
```

## Validação

Rode o script de validação para diagnosticar problemas:

```bash
pwsh -NoProfile -File ./scripts/test-gemini-api.ps1
pwsh -NoProfile -File ./scripts/test-gemini-api.ps1 -Model "gemini-flash-latest"
```

Ou manualmente:
1. Testar com pergunta simples: `gemini-fast "what is 2+2"`
2. Verificar resposta não é vazia
3. Verificar latência < 5s (free tier)
