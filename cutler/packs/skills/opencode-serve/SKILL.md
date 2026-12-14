---
name: opencode-serve
description: >
  Use when building, debugging, or orchestrating LLM pipelines over the opencode serve
  HTTP API: session management, SSE streaming, stall detection, provider failover, tool
  call stripping, system prompt injection, model selection, and database diagnostics.
  Also use when diagnosing 400/500 errors, rate-limit hangs, or DB corruption in
  opencode.db.
---

# opencode Serve — API HTTP & Orquestração de Pipelines

## When to Use

- Orquestrando pipelines de LLM sobre a API HTTP do opencode serve (sessões, streaming, failover).
- Diagnosticando erros 400/500, stalls de provider, ou corrupção de DB.
- Configurando tools, system prompts, ou seleção de modelo em chamadas à API.

## API Reference

### POST /session — Criar Sessão

```json
{
  "parentID": "optional",
  "title": "optional",
  "permission": [
    {"permission": "*", "pattern": "*", "action": "deny"}
  ]
}
```

- `permission` NÃO documentado oficialmente, mas aceito (v1.18.10+).
- `permission` deny-all impede subagentes (`@explore`) de drenar tokens.

### POST /session/{id}/message — Enviar Mensagem

```json
{
  "messageID": "optional",
  "model": {"providerID": "zen", "modelID": "deepseek-v4-flash-free"},
  "agent": "optional",
  "noReply": false,
  "system": "optional",
  "tools": {"bash": true},
  "parts": [{"type": "text", "text": "your prompt here"}]
}
```

**Campos obrigatórios:**
- `parts`: array de objetos `{"type":"text","text":"..."}` — NÃO existe campo `text` no body.

**Comportamento do POST é síncrono/blocking:** espera o modelo terminar (pode pendurar
por minutos com rate-limit do provider). Para testar schema, usar modelo rápido e
`--max-time` no curl.

**Descobrir o executável no Windows:** `Get-Command opencode` pode resolver para um shim
PowerShell (`opencode.ps1` → `bin/opencode.exe`); `Start-Process -FilePath "opencode"`
falha com "não é um app Win32 válido". Usar o caminho real do `.exe`.

**Campos opcionais importantes:**
- `model`: `{providerID, modelID}` — SEMPRE enviar explicitamente; omitir cai no default do servidor.
- `tools`: objeto `{toolID: true/false}` — NUNCA enviar array `[]` (causa 400).
- `system`: NÃO existe como campo nativo — ver seção System Prompt abaixo.

### GET /event — SSE Global (Streaming Real)

- Streaming incremental real vem daqui, NÃO do `?stream=true` no POST.
- Filtrar por `properties.sessionID`.
- Acumular deltas por `partID`.
- Casar com `messageID` da mensagem assistant para reconstruir só o texto visível.
- Ignorar parts `type=reasoning`.

### GET /global/health — Diagnóstico

```json
{"healthy": true, "version": "1.18.11"}
```

- Conferir versão ANTES de diagnosticar payload.

## System Prompt (Workaround)

**Não há system-prompt nativo na API.** Enviar como mensagem de usuário faz o modelo
gerar resposta completa descartada e bloquear até terminar.

**Fix:** Mesclar o system prompt no 1º turno:

```python
# Correto
full_prompt = f"{system_prompt}\n\n{user_turn}"
await send_message(session_id, parts=[{"type": "text", "text": full_prompt}])

# Errado (gasta tokens + bloqueia)
await send_message(session_id, system=system_prompt, parts=[...])
```

## Model Selection

**NUNCA omitir o campo `model`.** Se omitido, o servidor usa o próprio default,
não o que o usuário pediu.

```python
# Correto
model = {"providerID": "zen", "modelID": "deepseek-v4-flash-free"}

# Errado (cai no default do servidor)
model = None
```

`modelID` NÃO aceita prefixo de provider:
- ✅ `{"providerID": "zen", "modelID": "deepseek-v4-flash-free"}`
- ❌ `{"modelID": "zen/deepseek-v4-flash-free"}` → 500 UnknownError

## Tool Call Stripping

Mesmo com `permission` deny-all, o modelo pode vazar tool calls no texto em 2 formatos:

1. Blocos XML: `<tool_call>...</tool_call>`
2. Anotações: `thinking(...)`, `multiltool(grep, path=, pattern=)`

**Strip com 3 regex:**

```python
import re

def strip_tool_calls(text: str) -> str:
    # 1. XML blocks
    text = re.sub(r'<tool_call>.*?</tool_call>', '', text, flags=re.DOTALL)
    # 2. Annotations
    text = re.sub(
        r'(?:@?e?)(?:thinking|multiltool|tool|read_file|write|edit|bash|grep|glob|explore)\s*\([^)]*\)',
        '', text
    )
    # 3. Parenthesized args with lookbehind
    text = re.sub(r'(?<=\w)\([^)]*\)', '', text)
    return text.strip()
```

## Stall Detection

**Watchdog mede do INÍCIO do POST**, não do 1º delta. Provider pode travar antes
de emitir token.

```python
import time

last_activity = time.monotonic()  # Atualizar em QUALQUER evento da sessão

# Não só em deltas de texto!
# Eventos: session.updated, part.delta, message.created, etc.

if time.monotonic() - last_activity > 30:
    raise ProviderStalled()
```

**Stall NÃO é erro HTTP.** Não envolver em retry genérico (retry storm = custo duplicado).

**Fix correto:**
1. Invalidar a sessão
2. Retry 1x em sessão nova (`(retry)`)
3. Backoff jittered (5s±1s)
4. Cooldown 60s
5. Só então failover pago

## Failover Pago

```python
# Reservar cota ANTES da chamada paga
quota.reserve(cost_estimate)

try:
    result = await call_provider(provider, model, prompt)
except ProviderError:
    # Nunca reembolsar em falha
    if allow_paid and provider != fallback_provider:
        result = await call_provider(fallback_provider, fallback_model, prompt)
        emit("degraded", failovers_used=1)
```

**Regras:**
- Reservar cota ANTES da chamada
- Nunca reembolsar em falha
- Destino deve diferir do provider de origem
- Expor `degraded` + `failovers_used` em eventos
- Default `allow_paid=False`

## ID Uniqueness

**IDs por timestamp-segundo colidem sob concorrência.**

```python
# Errado — colisão sob concorrência
run_id = f"D{datetime.now():%Y%m%d_%H%M%S}"

# Correto — sufixo incremental
base = f"D{datetime.now():%Y%m%d_%H%M%S}"
run_id = base
suffix = 1
while db.exists(run_id):
    run_id = f"{base}-{suffix}"
    suffix += 1
```

## DB Corruption Diagnosis

**Sintoma:** `POST /session` retorna `500 UnknownError` para QUALQUER payload,
enquanto `GET /session` e `GET /global/health` funcionam.

**Causa raiz:** `project_id` inválido no `opencode.db` (FOREIGN KEY constraint failed).

**Fix:** Reiniciar o `opencode serve`. O hash do diretório é recalculado.

**Inspeção somente leitura:**

```powershell
sqlite3 "$HOME/.local/share/opencode/opencode.db" "SELECT id,worktree FROM project;"
```

⚠️ DB pode ter 2GB+; NÃO editar com servidor aberto.

## Rate-Limit (Provider Externo)

Rate-limit do provider zen free é EXTERNO: o servidor segura a conexão aberta
enquanto retenta internamente (hangs de 3-5min) e devolve `500 UnknownError` no fim.

**Não é bug do cliente.** Diagnosticar com `--max-time` no curl.

## Churn entre Versões

A API do opencode muda entre versões. Ao diagnosticar erro:

1. Conferir versão: `GET /global/health`
2. Reproduzir com `curl.exe` no servidor vivo
3. Consultar spec oficial / tipos gerados
4. Suspeitar de upgrade quando 400 "aparece do nada"

## Diagnóstico Rápido

```bash
pwsh -NoProfile -File ./scripts/test-opencode-serve.ps1
pwsh -NoProfile -File ./scripts/test-opencode-serve.ps1 -Port 3000
```

## Validation

1. `GET /global/health` → `{"healthy": true}`
2. `POST /session` → 200 com session ID
3. `POST /session/{id}/message` com modelo rápido → resposta não vazia
4. `GET /event` → conexão SSE aberta
5. `GET /session` → lista de sessões

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| 400 `Expected object \| null, got []` | `tools: []` (array) | Usar `tools: {"bash": true}` ou omitir |
| 500 UnknownError (hang 3-5min) | Rate-limit externo do provider | Aguardar ou usar outro provider |
| 401 em tudo | `JwtModule.register()` sem async | Usar `registerAsync` + `ConfigService` |
| 500 no POST /session | DB corrompido | Reiniciar opencode serve |
| Resposta vazia | `model` omitido | Enviar `model` explicitamente |
| Tool calls no texto | deny-all não remove tudo | Aplicar regex de strip |
| Stall falso positivo | Subagente `@explore` ativo | Usar `permission` deny-all |
