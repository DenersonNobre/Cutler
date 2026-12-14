---
name: sqlite-patterns
description: >
  Use when working with SQLite specifically: PRAGMA optimizations, WAL mode,
  check_same_thread, isolation_level, embedded database gotchas, or debugging
  "database is locked", WinError 32, or ResourceWarning. For general relational
  DB patterns (connections, transactions, migrations), see relational-db-patterns.
---

# SQLite Patterns — Engine-Specific Reference

## When to Use

- Configurando SQLite em apps com threads (FastAPI, async Python, Dart isolates).
- Diagnosticando `database is locked`, `ProgrammingError`, ou `WinError 32`.
- Otimizando performance com PRAGMAs (WAL, cache_size, mmap_size).
- Trabalhando com SQLite em container Docker (volume permissions).

> **Para padrões gerais** (connection pooling, transactions, migrations, indexing), veja `relational-db-patterns`.

## PRAGMAs Essenciais

### Configuração Recomendada

```sql
-- WAL (essencial para concorrência)
PRAGMA journal_mode = WAL;

-- Busy timeout (evita "database is locked")
PRAGMA busy_timeout = 5000;

-- Sincronização balanceada (seguro com WAL)
PRAGMA synchronous = NORMAL;

-- Cache de página (default -4096 = 4MB, aumentar para DBs grandes)
PRAGMA cache_size = -8000;  -- 8MB

-- Memory-mapped I/O (performance para DBs read-heavy)
PRAGMA mmap_size = 268435456;  -- 256MB

-- Foreign keys (SEMPRE ativar)
PRAGMA foreign_keys = ON;

-- User version (para migrations)
PRAGMA user_version;
```

### Como Aplicar

```python
# Python — no _onOpen
def on_open(conn):
    conn.execute("PRAGMA foreign_keys = ON")
    conn.execute("PRAGMA journal_mode = WAL")
    conn.execute("PRAGMA busy_timeout = 5000")
    conn.execute("PRAGMA synchronous = NORMAL")

# Node.js — better-sqlite3
db.pragma('journal_mode = WAL');
db.pragma('foreign_keys = ON');

# Dart — sqflite
await db.execute('PRAGMA journal_mode = WAL');
await db.execute('PRAGMA foreign_keys = ON');
```

## Connection Management (SQLite-Specific)

### check_same_thread

```python
# OBRIGATÓRIO para FastAPI/SSE (threads separadas)
conn = sqlite3.connect(
    database="app.db",
    check_same_thread=False,  # Permite uso em threads diferentes
    isolation_level=None,     # Autocommit — evita "database is locked"
    timeout=30                # Timeout para aguardar lock
)

# Row factory para acesso dict-like
conn.row_factory = sqlite3.Row
```

### Context Manager (Unit of Work)

```python
from contextlib import contextmanager

@contextmanager
def get_db():
    conn = sqlite3.connect("app.db", check_same_thread=False)
    conn.row_factory = sqlite3.Row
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
    db.execute("INSERT INTO ...", params)
    # commit automático no exit
```

### Node.js — better-sqlite3

```javascript
const Database = require('better-sqlite3');
const db = new Database('app.db', { 
  timeout: 30000,
  wal: true 
});

// Síncrono (better-sqlite3 é síncrono por design)
db.pragma('journal_mode = WAL');
db.pragma('foreign_keys = ON');

// Prepared statements (reutilizar)
const insert = db.prepare('INSERT INTO users (name) VALUES (?)');
insert.run('John');
```

### Dart — sqflite

```dart
import 'package:sqflite/sqflite.dart';

final db = await openDatabase(
  'app.db',
  version: 1,
  onCreate: (db, version) async {
    await db.execute('CREATE TABLE users (id INTEGER PRIMARY KEY)');
  },
  onOpen: (db) async {
    await db.execute('PRAGMA foreign_keys = ON');
  },
);
```

## Windows-Specific Gotchas

### WinError 32 (Arquivo em uso)

**Causa:** Tentando deletar `.sqlite` que está aberto por outra conexão.

**Fix:** Envolver em try/except:

```python
try:
    os.remove("app.db")
except PermissionError:
    pass  # Arquivo ainda aberto, ignorar
```

### ResourceWarning: unclosed database

**Causa:** Conexão não fechada explicitamente (GC fecha, mas gera warning).

**Fix:** Usar context manager ou `conn.close()` explícito:

```python
# Fix
with get_db() as db:
    ...
# conn.close() automático no finally
```

### Path Relativo

**Causa:** `os.path.dirname(__file__)` pode retornar path relativo.

**Fix:** Sempre usar `os.path.abspath()`:

```python
import os
BASE_DIR = os.path.dirname(os.path.abspath(__file__))
DB_PATH = os.path.join(BASE_DIR, "app.db")
```

## Migration Pattern (SQLite-Specific)

```python
def migrate(conn):
    cursor = conn.cursor()
    
    # Versão atual
    current = conn.execute("PRAGMA user_version").fetchone()[0]
    
    if current < 1:
        cursor.execute("""
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY,
                name TEXT NOT NULL
            )
        """)
        cursor.execute("PRAGMA user_version = 1")
    
    if current < 2:
        cursor.execute("ALTER TABLE users ADD COLUMN email TEXT")
        cursor.execute("PRAGMA user_version = 2")
    
    conn.commit()
```

## Diagnóstico Rápido

```bash
pwsh -NoProfile -File ./scripts/test-sqlite.ps1 -DBPath "app.db"
pwsh -NoProfile -File ./scripts/test-sqlite.ps1 -DBPath "data/app.db"
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `database is locked` | Conexão concorrente sem WAL/timeout | `PRAGMA busy_timeout = 5000` + `journal_mode = WAL` |
| `ProgrammingError: SQLite objects created in a thread` | Falta `check_same_thread=False` | Adicionar na `connect()` |
| `WinError 32` | Arquivo aberto por outra conexão | try/except `PermissionError` |
| `ResourceWarning: unclosed database` | Conexão não fechada | Context manager ou `conn.close()` |
| `no such table: ...` | Schema não migrado ou DB errado | Verificar path do DB, rodar migrações |
| `FOREIGN KEY constraint failed` | Dados inconsistentes | Verificar dados, ativar `PRAGMA foreign_keys = ON` |
