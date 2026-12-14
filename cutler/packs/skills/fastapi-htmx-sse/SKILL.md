---
name: fastapi-htmx-sse
description: >
  Use when building or debugging a FastAPI web app with server-rendered HTML + HTMX
  and/or Server-Sent Events: SSE StreamingResponse (data:\n\n format, CancelledError,
  to_thread), the EventSource GET-only constraint (POST /send + GET /stream split),
  page vs partial via the HX-Request header, Jinja2 (cache_size=0 weakref bug), Alpine.js
  componentization, XSS escaping of LLM/user data, route ordering (static before
  parametrized), uvicorn reload=false, BackgroundTasks, and Playwright E2E testing of an
  SSE UI against a fake backend service (signature-mirroring, deterministic event
  sequences, viewport-sensitive assertions).
---

# FastAPI + HTMX + SSE — Apps Server-Rendered

## When to Use

- Construindo UI server-rendered com FastAPI + Jinja2 + HTMX/Alpine.js.
- Streamando resposta de LLM/agente para o browser via SSE.
- Diagnosticando página vs partial, disconnect de SSE, ou XSS em dados dinâmicos.

## SSE no FastAPI

- `StreamingResponse(content=generator(), media_type="text/event-stream")`.
- Formato obrigatório: `f"data: {json.dumps(data)}\n\n"` (**duplo `\n\n`** — sem ele o EventSource não entrega o evento).
- Loop infinito com `asyncio.sleep(5)`; detectar disconnect com `try: yield ... except asyncio.CancelledError: break`.
- Funções síncronas no loop → `await asyncio.to_thread(fn)` para não bloquear o event loop.

### Minimal SSE Endpoint

```python
from fastapi import FastAPI
from fastapi.responses import StreamingResponse
import asyncio, json

app = FastAPI()

async def event_generator():
    while True:
        data = {"status": "ok", "timestamp": time.time()}
        yield f"data: {json.dumps(data)}\n\n"
        await asyncio.sleep(1)

@app.get("/stream")
async def stream():
    return StreamingResponse(event_generator(), media_type="text/event-stream")
```

## Debugging Checklist

- [ ] SSE response has `\n\n` terminator on every event
- [ ] EventSource connects to GET (not POST)
- [ ] `HX-Request` header checked for page vs partial
- [ ] Route ordering: static routes before parametrized
- [ ] `cache_size=0` set on Jinja2 Environment
- [ ] XSS escaping applied to all user/LLM data in innerHTML

## EventSource é GET-only (sem body)

- `EventSource` só aceita GET → fluxo obrigatório é **POST `/send`** (persiste mensagem) + **GET `/stream`** (consome resposta); a separação evita race conditions.
- SSE > WebSocket para LLM unidirecional: reconexão automática do EventSource.

## HTMX + Jinja2: page vs partial

- `_render_page()` detecta o header **`HX-Request`** para servir partial vs full page; `hx-push-url="true"` para navegação SPA-like.
- **Partials NÃO extendem `base.html`** (HTML puro injetado via `hx-target`); só a rota principal renderiza o shell.
- Tab inicial via `hx-get` + `hx-trigger="load"`; dados de chart inline via `{{ data | tojson }}`.
- `hx-swap="outerHTML"` destrói o elemento modal Bootstrap (usar `innerHTML`); `HX-Refresh: true` para mudança de estado global.
- `<form>` dentro de `<table>` é HTML inválido → `<button hx-include="closest tr">`; `hx-on::after-request` + `new bootstrap.Modal(el).show()`.

## Jinja2

- **Jinja2 3.1.6 + Python 3.14: `cache_size=0` no `Environment` é OBRIGATÓRIO** — bug `weakref.ref` no LRUCache lança `TypeError: cannot create weak reference`.
- `{{ super() }}` obrigatório em child block; loader flat com lista de paths.

## Alpine.js

- Toda lógica em `Alpine.data('nome', ...)` no `app.js`; template só `x-data="nome(arg1)"`; estado inicial via `JSON.parse(element.textContent)` (dados inline).

## XSS

- Sempre escapar `&`, `<`, `>`, `"`, `'` **antes** de injetar dados de LLM/usuário no `innerHTML` — nunca usar innerHTML com dados brutos.

## FastAPI (outros gotchas)

- **Ordem de rotas**: rotas com path ESTÁTICO (`/projects/deleted`, `/projects/new`) DEVEM ser declaradas ANTES de rotas parametrizadas (`/projects/{id}`) — FastAPI casa na ordem de declaração (senão `{id}` captura "deleted" → 404). O mesmo vale no Slim (PHP).
- **Variável de módulo usada por rotas** (ex.: string `HTML_PAGE`) DEVE ser definida ANTES do bloco `if __name__ == "__main__"` — o uvicorn importa o módulo e o registro de rotas acha `NameError`.
- Uvicorn com arquivos-fonte escritos dinamicamente em runtime (LLM sobrescrevendo durante stream): desabilitar auto-reload (`reload=False`) — senão o servidor reinicia abruptamente e derruba conexões ativas.
- `BackgroundTasks` ideal para operações longas (pipeline): cliente recebe 200 imediato, tarefa roda em background.
- Import shadowing: `from pkg.features import event as event_service` com diretório `features/event/` liga ao PACOTE — importar a sub-rota explícita: `from pkg.features.event import service as event_service`.
- Python `0 or 24` avalia para `24` (0 é falsy) — usar `x if x is not None else default`, nunca `x or default`.
- Ruff com src-layout: `ruff check src/` retorna "No Python files found" mesmo com `.py` (CWD na raiz confunde o discovery) — passar caminhos explícitos.
- httpx streaming: `async with client.stream("POST", url, json=payload) as response: async for line in response.aiter_lines():` — `aiter_lines()` já descarta o `\n` (sem strip manual); parser do prefixo `data: `.

## E2E de UI SSE com serviço fake (Playwright)

- **Boot da app real em teste**: fixture session-scoped sobe `uvicorn.Server` em thread, porta livre, poll com httpx até 200; injeta o serviço fake no lugar do de produção (`monkeypatch` no atributo do app).
- Fake registra chamadas em `.calls[]`, emite sequência determinística de eventos SSE (`initializing → round_start → agent_turn → round_complete → consensus_check → final_decision → complete`) com `asyncio.sleep(0.05)`, retorna `SimpleNamespace(report=..., decision_id=...)` e lança `RuntimeError` para o caso de erro (string sentinela no problema).
- **Contrato de assinatura**: cada novo campo/param do serviço de produção deve ser espelhado no `run()` do fake no MESMO commit — mismatch vira `TypeError` → evento SSE de erro → teste de UI quebra (padrão recorrente).
- Assert de `textarea`/`input` com `to_have_value(re.compile(...))`, NÃO `to_contain_text`.
- Breakpoint mobile exige `page.set_viewport_size` (ex.: 390x844) — invisível no viewport default 1280x720.
- Seletor ambíguo em múltiplos painéis → `.first`.
- Fluxo de cancelamento cooperativo: testar com sentinela que loopa até o token de cancelamento disparar.

## Troubleshooting

| Sintoma | Causa | Fix |
|---------|-------|-----|
| EventSource não recebe eventos | Falta `\n\n` no final do evento | Adicionar `f"data: {...}\n\n"` |
| EventSource conecta e desconecta | POST usado em vez de GET | Mudar para GET `/stream` |
| 404 em rota `/projects/deleted` | `{id}` captura "deleted" | Mover rotas estáticas ANTES de parametrizadas |
| `TypeError: cannot create weak reference` | Jinja2 cache_size default | Definir `cache_size=0` no Environment |
| innerHTML com XSS | Dados brutos de LLM/usuário | Escapar `&`, `<`, `>`, `"`, `'` antes de injetar |
| Uvicorn reinicia durante stream | Auto-reload habilitado | Definir `reload=False` |
| `NameError` em variável de módulo | Definição após `if __name__` | Mover definição ANTES do bloco main |
