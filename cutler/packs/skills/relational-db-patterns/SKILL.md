---
name: relational-db-patterns
description: >
  Use when working with relational databases (any engine): connection management,
  transaction patterns, schema migrations, indexing strategies, connection pooling,
  ORM configuration, or debugging locks/timeouts. Covers Python (asyncpg, psycopg2,
  aiomysql), Node.js (pg, mysql2, knex), Dart (postgres, mysql_client), and Delphi
  (FireDAC, ADO). For engine-specific gotchas, see sqlite-patterns, postgresql-patterns,
  or mysql-patterns.
---

# Relational DB Patterns — Cross-Engine Reference

## When to Use

- Configurando conexões com bancos relacionais em qualquer linguagem.
- Projetando transactions multi-tabela com isolamento adequado.
- Criando migrations idempotentes e seguras.
- Diagnosticando locks, deadlocks, ou timeouts de conexão.
- Configurando connection pooling para apps de produção.

## Connection Patterns

### Python — Async (FastAPI)

```python
# PostgreSQL (asyncpg)
import asyncpg
pool = await asyncpg.create_pool(dsn="postgresql://user:pass@localhost/db", min_size=5, max_size=20)

# MySQL (aiomysql)
import aiomysql
pool = await aiomysql.create_pool(host="localhost", user="user", password="pass", db="app", minsize=5, maxsize=20)

# Uso
async with pool.acquire() as conn:
    row = await conn.fetchrow("SELECT * FROM users WHERE id = $1", user_id)
```

### Python — Sync (SQLAlchemy)

```python
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker

engine = create_engine(
    "postgresql://user:pass@localhost/db",
    pool_size=20,
    max_overflow=10,
    pool_pre_ping=True,  # Verifica conexão antes de usar
    pool_recycle=3600
)
SessionLocal = sessionmaker(bind=engine)

# Context manager
with SessionLocal() as session:
    user = session.query(User).filter(User.id == 1).first()
```

### Node.js — better-sqlite3 / pg / mysql2

```javascript
// PostgreSQL (pg)
const { Pool } = require('pg');
const pool = new Pool({
  connectionString: process.env.DATABASE_URL,
  max: 20,
  idleTimeoutMillis: 30000,
  connectionTimeoutMillis: 2000,
});

// MySQL (mysql2)
const mysql = require('mysql2/promise');
const pool = mysql.createPool({
  host: 'localhost',
  user: 'user',
  password: 'pass',
  database: 'app',
  waitForConnections: true,
  connectionLimit: 20,
});

// Uso
const { rows } = await pool.query('SELECT * FROM users WHERE id = $1', [userId]);
```

### Dart — postgres / mysql_client

```dart
// PostgreSQL
import 'package:postgres/postgres.dart';
final conn = await Connection.open(
  Endpoint(host: 'localhost', database: 'app', username: 'user', password: 'pass'),
);

// Uso
final result = await conn.execute('SELECT * FROM users WHERE id = \$1', parameters: [userId]);
```

## Transaction Patterns

### Unit of Work (Python)

```python
from contextlib import contextmanager

@contextmanager
def get_db():
    conn = SessionLocal()
    try:
        yield conn
        conn.commit()
    except Exception:
        conn.rollback()
        raise
    finally:
        conn.close()

# Uso
with get_db() as db:
    db.add(User(name="John"))
    db.add(Order(user_id=1, product="Widget"))
    # Commit automático se não houver exceção
```

### Transaction Isolation Levels

| Level | Locking | Phantom Reads | Use Case |
|-------|---------|---------------|----------|
| READ UNCOMMITTED | Minimal | Possible | Rarely useful |
| READ COMMITTED | Read locks released after read | Possible | Default, most apps |
| REPEATABLE READ | Read locks held for transaction | Possible | Reporting, analytics |
| SERIALIZABLE | Full locking | Prevented | Financial, critical ops |

```sql
-- Definir nível de isolamento
SET TRANSACTION ISOLATION LEVEL READ COMMITTED;

-- Ou por conexão
SET default_transaction_isolation = 'read committed';
```

### Deadlock Prevention

```python
# REGRA: sempre acessar tabelas na MESMA ordem em todas as queries

# ERRADO
async def transfer_a():
    async with conn1: await conn1.execute("UPDATE accounts SET ...")
    async with conn2: await conn2.execute("UPDATE accounts SET ...")

# CORRETO
async def transfer(order):
    async with conn1: await conn1.execute("UPDATE accounts SET ...")
    async with conn2: await conn2.execute("UPDATE accounts SET ...")
```

## Schema Migrations

### Idempotent Migrations

```sql
-- Sempre usar IF NOT EXISTS
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Índices condicionais
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
```

### Migration Versioning

```python
def migrate(conn):
    current = conn.execute("SELECT version FROM schema_version").fetchone()[0]
    
    if current < 1:
        conn.execute("CREATE TABLE IF NOT EXISTS ...")
        conn.execute("UPDATE schema_version SET version = 1")
    
    if current < 2:
        conn.execute("ALTER TABLE ... ADD COLUMN ...")
        conn.execute("UPDATE schema_version SET version = 2")
```

## Indexing Strategies

### When to Index

```sql
-- SEMPRE indexar:
-- - Primary keys (automático)
-- - Foreign keys (JOINs)
-- - Colunas em WHERE frequente
-- - Colunas em ORDER BY

-- NÃO indexar:
-- - Tabelas pequenas (< 1000 rows)
-- - Colunas com baixa selevidade (TRUE/FALSE)
-- - Colunas que mudam frequentemente
```

### Index Types

```sql
-- B-tree (default, maioria dos casos)
CREATE INDEX idx_users_email ON users(email);

-- Partial (só rows que satisfazem condição)
CREATE INDEX idx_orders_active ON orders(created_at) WHERE status = 'active';

-- Composite (múltiplas colunas)
CREATE INDEX idx_orders_user_date ON orders(user_id, created_at DESC);

-- Covering (inclui colunas extras para evitar lookup)
CREATE INDEX idx_users_email_cover ON users(email) INCLUDE (name, created_at);
```

## Connection Pooling

### Configurações Típicas

| Engine | Pool Size | Max Overflow | Idle Timeout |
|--------|-----------|--------------|--------------|
| PostgreSQL | 20 | 10 | 300s |
| MySQL | 20 | 10 | 300s |
| SQLite | 1 | 0 | N/A (embedded) |

### Health Check

```python
# SQLAlchemy
engine = create_engine(..., pool_pre_ping=True)  # Verifica conexão

# Verificar pool status
print(pool.status())
```

## Debugging

### Query Performance

```sql
-- PostgreSQL
EXPLAIN ANALYZE SELECT * FROM users WHERE email = '<email>';

-- MySQL
EXPLAIN SELECT * FROM users WHERE email = '<email>';

-- Verificar indexes usados
-- PostgreSQL: pg_stat_user_indexes
-- MySQL: SHOW INDEX FROM users;
```

### Lock Analysis

```sql
-- PostgreSQL
SELECT * FROM pg_stat_activity WHERE state = 'idle in transaction';
SELECT * FROM pg_locks WHERE NOT granted;

-- MySQL
SHOW PROCESSLIST;
SHOW ENGINE INNODB STATUS;
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `connection pool exhausted` | Pool size insuficiente | Aumentar `max_size`/`connectionLimit` |
| `idle connection timeout` | Conexão ociosa demais | Configurar `pool_recycle`/`idleTimeoutMillis` |
| `deadlock detected` | Ordem inconsistente de acesso | Padronizar ordem de tabelas |
| `lock wait timeout exceeded` | Query longa segurando lock | Otimizar query, reduzir transaction scope |
| `connection refused` | DB não acessível | Verificar host, porta, firewall |
| `authentication failed` | Credenciais inválidas | Verificar user, password, pg_hba.conf |
