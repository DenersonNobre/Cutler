---
name: supabase-testing
description: >
  Use when writing or running integration tests against Supabase (self-hosted or
  cloud) — from Flutter/Dart, React/Vitest, or any client. Covers the RLS-aware test
  suite pattern: creating test users via signUp, keeping a session alive (RLS/PGRST301),
  two-user isolation to validate RLS, unique emails per run, platform-channel mocks,
  singleton re-entry guards, admin API cleanup, and sequential execution (maxWorkers: 1).
  Supplements agents/rules/global_learnings.md (which holds the transversal facts).
---

# Supabase — Testes de Integração RLS-aware

## When to Use

- Escrevendo testes de integração de services/clients que tocam o Supabase (PostgREST, GoTrue, Realtime).
- Diagnosticando `JWSError (CompactDecodeError)`, `PGRST301 Unauthorized` ou `MissingPluginException` em testes.
- Validando isolamento RLS (usuário A não vê dados do usuário B).

## Por que RLS quebra testes "normais"

- Tabelas com RLS **bloqueiam chamadas sem sessão**: `JWSError (CompactDecodeError)` / `PGRST301 Unauthorized` — o PostgREST rejeita quem não é autenticado.
- Em teste headless, **platform channels não existem** → `MissingPluginException` (SharedPreferences, etc.) ao instanciar clientes.
- **Superuser bypassa RLS** — inserir com `user_id` explícito como admin não valida as policies; para validar isolamento é preciso agir como o próprio usuário.

## Padrão de suíte (canônico)

```
setUpAll   → mocks de plataforma + re-entry guard do singleton + Admin API (criar/limpar usuários via HTTP)
beforeAll  → ensureSupabase() + createTestUser() + signIn()
beforeEach → delete dados por filtro do usuário (estado limpo por teste)
afterAll   → signOut() + cleanup
```

- **`SharedPreferences.setMockInitialValues({})` ANTES de `Supabase.initialize()`** — sem isso clientes dependentes de SharedPreferences quebram.
- **Re-entry guard**: flag `_initialized` no helper (singleton do Supabase não aceita re-initialize).
- **Admin API via `dart:io` HttpClient** (HTTP puro) para criar/limpar usuários — o client autenticado não tem permissão de administração.
- **Email único por execução** (timestamp) — signUp com email repetido conflita; limpar no `tearDownAll`.
- **Dois usuários** para validar isolamento RLS: usuário A não enxerga dados de B.
- **Execução sequencial obrigatória (`maxWorkers: 1`)** — paralelismo conflita com o singleton do Supabase e com o email único.
- Testar o **DataSource real** (não mock); mock só as bordas (plataforma).
- `setUp` limpa dados entre testes (delete por filtro do usuário).

## Gotchas por framework

### Flutter/Dart

- `.order()` retorna `PostgrestTransformBuilder`, que NÃO tem métodos de filtro — encadear TODOS os filtros (`.eq()`, `.ilike()`, `.gte()`) **antes** de `.order()`/`.range()`.
- Mock `MockDbQuery` embutido NÃO implementa `Future` — mockar o `SupabaseClient` inteiro com `postgrest()` retornando `Future<PostgrestResponse>` realístico.
- GoTrue `signUp`: sessão pode não existir imediatamente (email confirmation/latência) — checar `supabase.auth.currentSession` antes de prosseguir.
- Após `signUp`, validar sessão localmente antes de redirecionar; um `AuthGuard` que faz bounce sem mensagem quando `currentSession == null` esconde a falha.

### React / Vitest

- Services que fazem CRUD no Supabase DEVEM ter teste de integração (`*Service.integration.test.ts`) — mock unitário não pega schema inválido/RLS/FK.
- Rodar contra `VITE_SUPABASE_URL=http://localhost:8000` (Kong self-hosted).
- Criar usuário de teste temporário no `beforeAll` + cleanup no `afterAll`.

## Regras de escrita de queries (transversal)

- **Defesa em profundidade**: mesmo com RLS, sempre filtrar por `user_id` no cliente (`WHERE user_id = auth.uid()`).
- `TABLES = { nome: '...' } as const` elimina magic strings.
- Unique violation PostgreSQL `23505` → mapear para 409 Conflict no backend (ex.: NestJS com `QueryFailedError`).
