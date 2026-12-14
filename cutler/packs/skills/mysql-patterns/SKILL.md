---
name: mysql-patterns
description: >
  Use when working with MySQL specifically: InnoDB vs MyISAM, utf8mb4 charset,
  connection pooling, SHOW PROCESSLIST, EXPLAIN, or debugging "table doesn't exist",
  "column not found", or charset/collation issues. For general relational DB patterns
  (connections, transactions, migrations), see relational-db-patterns.
---

# MySQL Patterns — Engine-Specific Reference

## When to Use

- Configurando MySQL com charset correto (utf8mb4).
- Escolhendo InnoDB vs MyISAM para diferentes casos de uso.
- Monitorando queries lentas via SHOW PROCESSLIST.
- Configurando Docker MySQL com init scripts.
- Diagnosticando problemas de charset/collation.

> **Para padrões gerais** (connection pooling, transactions, migrations, indexing), veja `relational-db-patterns`.

## Charset & Collation

### Configuração Recomendada

```sql
-- Server-level
[mysqld]
character-set-server = utf8mb4
collation-server = utf8mb4_unicode_ci

-- Database-level
CREATE DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Connection-level
SET NAMES utf8mb4;
```

### Criar Tabela

```sql
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    bio TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### Converter Tabela Existente

```sql
-- Converter para utf8mb4
ALTER DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Converter tabela
ALTER TABLE users CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Verificar charset
SHOW TABLE STATUS LIKE 'users';
```

## Engine Selection

### InnoDB (Recomendado)

```sql
-- Transações ACID
-- Row-level locking
-- Foreign keys
-- Crash recovery
-- Suporte a JSON

CREATE TABLE orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    total DECIMAL(10,2) NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;
```

### MyISAM (Legado)

```sql
-- Sem transações
-- Table-level locking
-- Sem foreign keys
-- Full-text search (ANTIGO)

-- Só usar para:
-- - Tabelas read-only com.full-text search antigo
-- - Migração de legado
```

## Connection Patterns

### Python — mysql-connector

```python
import mysql.connector

config = {
    'host': 'localhost',
    'user': 'user',
    'password': 'pass',
    'database': 'app',
    'charset': 'utf8mb4',
    'collation': 'utf8mb4_unicode_ci',
    'pool_name': 'mypool',
    'pool_size': 20,
    'pool_reset_session': True
}

pool = mysql.connector.pooling.MySQLConnectionPool(**config)

# Uso
conn = pool.get_connection()
cursor = conn.cursor(dictionary=True)
cursor.execute("SELECT * FROM users WHERE id = %s", (user_id,))
```

### Node.js — mysql2

```javascript
const mysql = require('mysql2/promise');

const pool = mysql.createPool({
    host: 'localhost',
    user: 'user',
    password: 'pass',
    database: 'app',
    charset: 'utf8mb4',
    waitForConnections: true,
    connectionLimit: 20,
    queueLimit: 0,
    enableKeepAlive: true,
    keepAliveInitialDelay: 0
});

// Uso
const [rows] = await pool.execute('SELECT * FROM users WHERE id = ?', [userId]);
```

### Dart — mysql_client

```dart
import 'package:mysql_client/mysql_client.dart';

final conn = await MySQLConnection.createConnection(
    host: 'localhost',
    port: 3306,
    userName: 'user',
    password: 'pass',
    databaseName: 'app',
);

await conn.connect();
```

## Monitoring

### SHOW PROCESSLIST

```sql
-- Queries ativas
SHOW FULL PROCESSLIST;

-- Filtrar por usuário
SELECT * FROM information_schema.processlist WHERE user = 'app_user';

-- Queries bloqueadas
SELECT * FROM information_schema.innodb_lock_waits;
```

### SHOW ENGINE INNODB STATUS

```sql
-- Status completo do InnoDB
SHOW ENGINE INNODB STATUS;

-- Seções importantes:
-- SEMAPHORES: locks e waits
-- TRANSACTIONS: transações ativas
-- BUFFER POOL: cache hit ratio
-- LATEST DEADLOCKS: deadlocks recentes
```

### EXPLAIN

```sql
-- Analisar query
EXPLAIN SELECT * FROM orders WHERE user_id = 1;

-- Verbose
EXPLAIN FORMAT=JSON SELECT * FROM orders WHERE user_id = 1;

-- Analisar com ANALYZE
EXPLAIN ANALYZE SELECT * FROM orders WHERE user_id = 1;
```

## Performance Tips

### Query Cache (MySQL 5.7)

```sql
-- Habilitar query cache
SET GLOBAL query_cache_type = 1;
SET GLOBAL query_cache_size = 1048576;  -- 1MB

-- Verificar status
SHOW STATUS LIKE 'Qcache%';
```

### Connection Pooling

```python
# Configurações típicas
pool_size = 20  # Conexões simultâneas
max_overflow = 10  # Conexões extras temporárias
pool_recycle = 3600  # Reciclar após 1 hora
```

### Índices

```sql
-- Primary key (clustered)
ALTER TABLE users ADD PRIMARY KEY (id);

-- Unique
ALTER TABLE users ADD UNIQUE INDEX idx_email (email);

-- Composite
ALTER TABLE orders ADD INDEX idx_user_date (user_id, created_at DESC);

-- Covering
CREATE INDEX idx_cover ON users(email) INCLUDE (name, created_at);
```

## Docker MySQL

### Init Scripts

```yaml
# docker-compose.yml
services:
  db:
    image: mysql:8.0
    volumes:
      - mysql_data:/var/lib/mysql
      - ./init:/docker-entrypoint-initdb.d
    environment:
      MYSQL_ROOT_PASSWORD: rootpass
      MYSQL_DATABASE: app
      MYSQL_USER: user
      MYSQL_PASSWORD: pass
    command: --default-authentication-plugin=mysql_native_password
```

```sql
-- init/01-charset.sql
ALTER DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- init/02-schema.sql
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### Reset Completo

```powershell
# Parar e remover volumes
docker compose down -v

# Reiniciar
docker compose up -d

# Verificar logs
docker compose logs db | Select-String "ready for connections"
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `Table doesn't exist` | Case-sensitive ou DB errado | Verificar `lower_case_table_names`, qualificador DB |
| `Column not found` | Query com coluna errada | Verificar schema com `DESCRIBE table` |
| `Unknown charset` | Charset não suportado | Usar `utf8mb4`, não `utf8` |
| `Lock wait timeout exceeded` | Query longa segurando lock | Otimizar query, reduzir transaction scope |
| `Deadlock found` | Ordem inconsistente | Padronizar ordem de tabelas |
| `Too many connections` | Pool insuficiente | Aumentar `max_connections`, verificar leaks |
| `Access denied for user` | Credenciais inválidas | Verificar user, password, grants |
