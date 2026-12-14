---
name: postgresql-patterns
description: >
  Use when working with PostgreSQL specifically: extensions (pgcrypto, uuid-ossp),
  JSONB queries, RLS policies, pg_stat_activity monitoring, LISTEN/NOTIFY,
  COPY, or debugging connection refused, authentication failed, or pg_hba.conf
  errors. For general relational DB patterns (connections, transactions, migrations),
  see relational-db-patterns.
---

# PostgreSQL Patterns — Engine-Specific Reference

## When to Use

- Configurando PostgreSQL com extensions (pgcrypto, uuid-ossp, pg_trgm).
- Criando queries JSONB complexas (containment, existence, path operators).
- Implementando Row Level Security (RLS) para multi-tenant.
- Monitorando queries lentas e conexões ativas via pg_stat_activity.
- Configurando Docker PostgreSQL com init scripts.

> **Para padrões gerais** (connection pooling, transactions, migrations, indexing), veja `relational-db-patterns`.

## Extensions Essenciais

### Instalação

```sql
-- UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Cryptographic functions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Full-text search (portuguese/english)
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Permitir extensões no schema público
GRANT CREATE ON SCHEMA public TO postgres;
```

### Uso

```sql
-- UUID automático
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL
);

-- Hash de senha
INSERT INTO users (name, email, password_hash)
VALUES ('John', '<email>', crypt('senha123', gen_salt('bf')));

-- Busca fuzzy
SELECT * FROM users WHERE name % 'Jonh';  -- pg_trgm
```

## JSONB Patterns

### Criar Coluna JSONB

```sql
CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    data JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Índice GIN para queries JSONB
CREATE INDEX idx_events_data ON events USING GIN (data);
```

### Queries JSONB

```sql
-- Containment (@>)
SELECT * FROM events WHERE data @> '{"type": "purchase"}';

-- Existence (?)
SELECT * FROM events WHERE data ? 'user_id';

-- Path access (->, ->>)
SELECT data->>'user_id' AS user_id FROM events;
SELECT data#>>'{address,city}' AS city FROM events;

-- Array contains
SELECT * FROM events WHERE data->'tags' ? 'important';

-- Nested query
SELECT * FROM events 
WHERE data @> '{"metadata": {"priority": "high"}}';
```

### Atualizar JSONB

```sql
-- Set field
UPDATE events SET data = jsonb_set(data, '{type}', '"refund"');

-- Add field
UPDATE events SET data = data || '{"processed": true}';

-- Remove field
UPDATE events SET data = data - 'temp';
```

## Row Level Security (RLS)

### Setup

```sql
-- Habilitar RLS
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;

-- Policy: usuário só vê seus próprios pedidos
CREATE POLICY user_orders ON orders
    FOR ALL
    USING (user_id = current_setting('app.current_user_id')::UUID);

-- Admin vê tudo
CREATE POLICY admin_orders ON orders
    FOR ALL
    USING (
        current_setting('app.user_role') = 'admin'
    );
```

### Aplicar no App

```python
# Antes de cada query
conn.execute("SET app.current_user_id = %s", [user_id])
conn.execute("SET app.user_role = %s", [user_role])

# Agora as queries filtram automaticamente
rows = conn.execute("SELECT * FROM orders").fetchall()
```

## Monitoring

### pg_stat_activity

```sql
-- Queries ativas
SELECT pid, state, query, query_start, now() - query_start AS duration
FROM pg_stat_activity
WHERE state != 'idle'
ORDER BY duration DESC;

-- Queries bloqueadas
SELECT blocked.pid AS blocked_pid,
       blocked.query AS blocked_query,
       blocking.pid AS blocking_pid,
       blocking.query AS blocking_query
FROM pg_stat_activity blocked
JOIN pg_locks bl ON bl.pid = blocked.pid
JOIN pg_locks kl ON kl.locktype = bl.locktype
    AND kl.database IS NOT DISTINCT FROM bl.database
    AND kl.relation IS NOT DISTINCT FROM bl.relation
    AND kl.page IS NOT DISTINCT FROM bl.page
    AND kl.tuple IS NOT DISTINCT FROM bl.tuple
    AND kl.transactionid IS NOT DISTINCT FROM bl.transactionid
    AND kl.pid != bl.pid
    AND kl.granted
JOIN pg_stat_activity blocking ON kl.pid = blocking.pid
WHERE NOT bl.granted;
```

### pg_stat_user_indexes

```sql
-- Índices não usados
SELECT indexrelname, idx_scan
FROM pg_stat_user_indexes
WHERE idx_scan = 0
ORDER BY pg_relation_size(indexrelid) DESC;

-- Índices mais usados
SELECT indexrelname, idx_scan, pg_size_pretty(pg_relation_size(indexrelid))
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC
LIMIT 10;
```

## LISTEN/NOTIFY

### Padrão

```python
# Publisher
async def notify_change(conn, table, operation, payload):
    await conn.execute(f"NOTIFY {table}, '{json.dumps(payload)}'")

# Listener
async def listen(conn, table, callback):
    await conn.add_listener(table, lambda *args: callback(args[2]))
```

### Uso

```python
# Publishe
await notify_change(conn, 'orders', 'insert', {'order_id': 123})

# Escute
await listen(conn, 'orders', handle_new_order)
```

## Docker PostgreSQL

### Init Scripts

```yaml
# docker-compose.yml
services:
  db:
    image: postgres:16
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init:/docker-entrypoint-initdb.d  # Scripts SQL aqui
    environment:
      POSTGRES_DB: app
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
```

```sql
-- init/01-extensions.sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- init/02-schema.sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL
);
```

### Reset Completo

```powershell
# Parar e remover volumes
docker compose down -v

# Reiniciar
docker compose up -d

# Verificar logs
docker compose logs db | Select-String "ready"
```

## Performance Tips

### Connection Pooling (asyncpg)

```python
import asyncpg

pool = await asyncpg.create_pool(
    dsn="postgresql://user:pass@localhost/db",
    min_size=5,
    max_size=20,
    command_timeout=60,
    server_settings={
        'application_name': 'myapp',
        'statement_timeout': '30s',
    }
)
```

### Query Optimization

```sql
-- EXPLAIN ANALYZE
EXPLAIN ANALYZE SELECT * FROM orders WHERE user_id = 'uuid';

-- Verificar indexes usados
EXPLAIN (FORMAT JSON) SELECT * FROM orders WHERE user_id = 'uuid';

-- Vacuum analyze periodicamente
VACUUM ANALYZE orders;
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `connection refused` | PG não acessível | Verificar host, porta, pg_hba.conf |
| `authentication failed` | Credenciais inválidas | Verificar pg_hba.conf, user, password |
| `permission denied for table` | Falta GRANT | `GRANT ALL ON ALL TABLES IN SCHEMA public TO user` |
| `relation does not exist` | Schema errado | Verificar search_path, qualificador schema |
| `current transaction is aborted` | Query anterior falhou | `ROLLBACK;` antes de nova query |
| `duplicate key value violates unique constraint` | INSERT duplicado | Usar `INSERT ... ON CONFLICT DO UPDATE` |
