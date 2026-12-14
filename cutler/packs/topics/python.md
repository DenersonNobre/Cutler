# Tópico: Python (geral)

## Path relativo propaga relatividade

Chamar módulo com caminhos relativos faz `os.path.dirname()` devolver path relativo, propagando para todo path downstream — aplicar `os.path.abspath()` no topo do entry point.

## `from pkg import name` resolve ATRIBUTO antes de submódulo

Se o `__init__.py` de um pacote define `service = XService()` (padrão VSA facade), `from engine.src.features.whatsapp import service as wa_service` traz a INSTÂNCIA, não o módulo `service.py` — então `wa_service.service.notify(...)` quebra com `'WhatsAppService' object has no attribute 'service'`. Chamar direto `wa_service.notify(...)`. Para importar o submódulo mesmo assim: `import importlib; m = importlib.import_module("pkg.service")`.

## Paths em container

NUNCA assumir working directory = raiz — `Path(__file__).resolve().parent×N` pode resolver para `/` dentro do container; usar `__file__`-relativo ou env var explícita.

## Testes async exigem `pytest-asyncio` no ambiente

`@pytest.mark.asyncio` com `async def` falha com `'async def functions are not natively supported'` quando o runner não instala o plugin. Em CI (container python:slim), adicionar `pytest-asyncio` ao `pip install` — `pytest` solto não traz o plugin.

## Hashear um DIRETÓRIO como input de conteúdo hash

`open(dir)` lança `PermissionError` no Windows. Para hash de um diretório, percorrer a árvore ordenada (rel path + conteúdo), excluindo `node_modules`/`.git`/`dist`/`build`/`coverage`/`.staging`. Teste determinístico exige árvore fixa e sensibilidade a conteúdo (mudou conteúdo → hash muda; mudou excluído → hash igual).

## str-Enum em f-string injeta o NOME do membro, não o valor (Python 3.11+)

`f"... = '{MyEnum.MEMBER}'"` gera `'MyEnum.MEMBER'` (o `Enum.__str__` tem precedência sobre o mixin `str`) — query SQL retorna 0 linhas silenciosamente, filtro nunca casa. Fix: interpolar sempre `.value`. Agravante típico: `except` genérico + teste que só verifica "não crasha" mascaram o bug por meses; teste de regressão deve cobrir o EFEITO (linha achada/registro alterado). (Forja 2026-08-23)

## SQLite (Python)

- **Async/threads**: `sqlite3.connect(check_same_thread=False)` obrigatório quando o código roda dentro de FastAPI/SSE (threads separadas) — senão `ProgrammingError: SQLite objects created in a thread...`. Par complementar: `isolation_level=None` (autocommit) evita `database is locked` em conexões concorrentes.
- `conn.row_factory = sqlite3.Row` para acesso dict-like; JSON armazenado como `TEXT` (`json.dumps`/`json.loads` com try/except).
- **Unit of Work**: contextmanager com `commit()` no sucesso e `rollback()` + re-raise na exceção.
- **Schema idempotente**: detectar via `sqlite_master` + `CREATE TABLE IF NOT EXISTS` (sem cache stateful — quebra isolamento de testes com DB in-memory); cada `execute()` roda fora de transação (auto-commit).
- `PRAGMA foreign_keys = ON` no `_onOpen` e em cada upgrade batch; `= OFF` no downgrade.
- **WinError 32 ao deletar `.sqlite`** no teardown (Windows): arquivo aberto por outra conexão — envolver em try/except `PermissionError`.
- `ResourceWarning: unclosed database` no Python 3.14 é benigno (GC fecha), mas eliminar com `conn.close()` explícito ou context manager.

## FastAPI (transversal)

- **FastAPI >=0.141 tornou `include_router` lazy**: `app.routes` contém `_IncludedRouter` (não expandido) e só popula as rotas reais após `app.openapi()` ou a 1a request. Testes que inspecionam `app.routes` filtrando `APIRoute` (ex.: `assert any('/x' in r.path for r in app.routes)`) quebram com 0.141 (None/AssertionError) mesmo a rota existindo. Fix robusto para toda versao: `paths = app.openapi().get("paths", {})` e assertar sobre o dict de paths/verbos.
