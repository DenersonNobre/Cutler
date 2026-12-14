---
name: postgres-docker
description: >
  Use when running PostgreSQL (or Postgres-based stacks like Supabase self-hosted)
  locally with Docker Compose on Windows: project name and volume naming, the
  internal:true port-publishing trap, init scripts (/docker-entrypoint-initdb.d
  alphabetical + first-boot-only), reset with down -v, table ownership (GRANT does
  not fix), required roles (postgres for GoTrue, anon for PostgREST), RLS, running
  SQL via stdin in PowerShell, and PostgREST/Realtime specifics.
---

# PostgreSQL + Docker (Windows) — Referência

## When to Use

- Orquestrando Postgres local via Compose no Windows e diagnosticando ports/volumes.
- Quebrando a cabeça com `role "app" does not exist`, `password authentication failed`, ou scripts init que não rodam.
- Configurando ownership, roles ou RLS para um app (com ou sem Supabase).

## Compose: nomes e volumes

- **Compose V2 prefixa volumes com o nome da PASTA** do `compose.yml`: compose em `docker/` gera recursos `docker_pgdata`. Fix: `name: "<projeto>"` no topo do `compose.yml` (vira `sac_pgdata`).
- **Nomenclatura**: containers/volumes com prefixo do app (`app-postgres`, `app-pgdata`); nunca genéricos (`postgres`, `pgdata`) — conflitam entre projetos no mesmo host.
- Renomear volume exige `docker compose down` → editar → `up -d` → `docker volume rm <antigo>` (compose não remove sozinho).

## Windows + Docker Desktop

- **Rede `internal: true` BLOQUEIA a publicação de portas** no Docker Desktop — containers inacessíveis via `localhost:PORTA`; remover ou usar bridge default.
- **Porta 5432 é a mais disputada** — mapear alternativa (`5433:5432`); conferir `docker ps` antes de subir.

## Init scripts (`/docker-entrypoint-initdb.d/`)

- Executam em **ordem alfabética** e **apenas na primeira inicialização do volume** (`01_schema.sql` antes de `02_seed.sql`).
- **Mudar script não re-executa** — resetar com `docker compose down -v && up` (sem `-v` os volumes persistem e os scripts NÃO re-executam).
- Rodar SQL manual em container (PowerShell): `Get-Content arquivo.sql | docker exec -i <container> psql -U postgres -d postgres` — PowerShell **não** suporta redirecionamento `<` de stdin.

## Ownership de tabelas (o erro que GRANT não resolve)

- A app user precisa ser **owner** das tabelas; tabelas criadas por outro user (ex.: migration como admin) tornam a app user incapaz de SELECT/INSERT/DELETE.
- **`GRANT ALL PRIVILEGES` NÃO resolve ownership**.
- Fix e2e: DB dedicada com `DB_SYNC=true` para o ORM criar as tabelas como a app user (TypeORM/Prisma/qualquer).

## Roles e RLS

- `CREATE ROLE postgres;` é exigido por migrations GoTrue (Supabase).
- `GRANT anon TO authenticator;` é necessário para o PostgREST funcionar.
- `rolcreatedb: true` se a app user criar DBs programaticamente.
- RLS: `ALTER TABLE ... ENABLE ROW LEVEL SECURITY;` + policy `USING (auth.uid() = user_id) WITH CHECK (...)`; chamadas sem sessão bloqueiam com `PGRST301 Unauthorized`; **superuser bypassa RLS** (inserir com `user_id` explícito como admin não valida policies).

## Erros clássicos de volume com dados antigos

- `role "app" does not exist` / `password authentication failed` = volume com dados antigos → `docker compose down -v`.
- `relation not exists` = init scripts não rodaram (verificar volume/schema montado).

## Snippets úteis

- `gen_random_uuid()` é nativo desde PG 13 (ex.: CTE encadeando FK com `RETURNING id`).
- Trigger auto-update `updated_at`: função `BEFORE UPDATE ... NEW.updated_at = now()` + `CREATE TRIGGER ... EXECUTE FUNCTION`.
- Unique violation `23505` → 409 Conflict (ex.: NestJS com `QueryFailedError`).
- PostgREST usa imagem **distroless** (sem shell/healthcheck) — usar `condition: service_started` no compose, não healthcheck.
- Realtime: `ALTER PUBLICATION supabase_realtime ADD TABLE <tabela>;` (migrations novas precisam ser montadas explicitamente em `volumes` do compose).
