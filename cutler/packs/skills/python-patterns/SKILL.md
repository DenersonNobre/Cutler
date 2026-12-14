---
name: python-patterns
description: >
  Use when working with Python: async/await patterns, type hints, dataclasses,
  context managers, packaging with pyproject.toml, or debugging import cycles,
  GIL issues, or memory leaks. Covers Python 3.10+ features and best practices.
---

# Python Patterns — Cross-Stack Reference

## When to Use

- Implementando async/await com FastAPI/asyncio.
- Usando type hints para código mais seguro.
- Criando dataclasses para modelos de dados.
- Gerenciando recursos com context managers.
- Configurando pyproject.toml para projetos modernos.

## Async/Await

### Basic

```python
import asyncio

async def fetch_data(url: str) -> dict:
    async with aiohttp.ClientSession() as session:
        async with session.get(url) as response:
            return await response.json()

# Run
data = asyncio.run(fetch_data("https://api.example.com"))
```

### Concurrent Execution

```python
async def main():
    # Executar múltiplas tasks concorrentemente
    results = await asyncio.gather(
        fetch_user(1),
        fetch_orders(1),
        fetch_notifications(1)
    )
    return results
```

### Error Handling

```python
async def safe_fetch(url: str) -> Result[dict, Error]:
    try:
        async with aiohttp.ClientSession() as session:
            async with session.get(url) as response:
                data = await response.json()
                return Result.ok(data)
    except Exception as e:
        return Result.fail(e)
```

## Type Hints

### Basic

```python
def greet(name: str) -> str:
    return f"Hello, {name}"

def process_items(items: list[int]) -> dict[str, int]:
    return {str(i): i for i in items}
```

### Advanced

```python
from typing import Optional, Union, Callable, Any
from collections.abc import Sequence, Mapping

def find_user(
    user_id: int,
    include_deleted: bool = False
) -> Optional[User]:
    ...

def process(
    data: Union[str, bytes],
    callback: Callable[[Any], None]
) -> None:
    ...
```

### Type Aliases

```python
from typing import TypeAlias

Vector: TypeAlias = list[float]
Matrix: TypeAlias = list[Vector]

def dot_product(a: Vector, b: Vector) -> float:
    return sum(x * y for x, y in zip(a, b))
```

## Dataclasses

### Basic

```python
from dataclasses import dataclass
from datetime import datetime

@dataclass
class User:
    id: int
    name: str
    email: str
    created_at: datetime = None

    def __post_init__(self):
        if self.created_at is None:
            self.created_at = datetime.now()
```

### Frozen (Immutable)

```python
@dataclass(frozen=True)
class Point:
    x: float
    y: float

p = Point(1.0, 2.0)
# p.x = 3.0  # AttributeError
```

### With Methods

```python
@dataclass
class Money:
    amount: float
    currency: str

    def convert(self, rate: float) -> "Money":
        return Money(self.amount * rate, self.currency)

    def __add__(self, other: "Money") -> "Money":
        if self.currency != other.currency:
            raise ValueError("Different currencies")
        return Money(self.amount + other.amount, self.currency)
```

## Context Managers

### Basic

```python
from contextlib import contextmanager

@contextmanager
def database_connection():
    conn = create_connection()
    try:
        yield conn
    finally:
        conn.close()

# Uso
with database_connection() as conn:
    conn.execute("SELECT ...")
```

### Async

```python
from contextlib import asynccontextmanager

@asynccontextmanager
async def get_db():
    conn = await create_connection()
    try:
        yield conn
    finally:
        await conn.close()

# Uso
async with get_db() as conn:
    await conn.execute("SELECT ...")
```

### Resource Management

```python
@contextmanager
def timer():
    start = time.time()
    yield
    elapsed = time.time() - start
    print(f"Elapsed: {elapsed:.2f}s")

# Uso
with timer():
    slow_operation()
```

## pyproject.toml

### Modern Python

```toml
[build-system]
requires = ["setuptools>=68.0", "wheel"]
build-backend = "setuptools.backends._legacy:_Backend"

[project]
name = "myapp"
version = "1.0.0"
description = "My application"
readme = "README.md"
license = {text = "MIT"}
requires-python = ">=3.10"
dependencies = [
    "fastapi>=0.100.0",
    "uvicorn[standard]>=0.23.0",
    "pydantic>=2.0.0",
]

[project.optional-dependencies]
dev = [
    "pytest>=7.0.0",
    "pytest-cov>=4.0.0",
    "ruff>=0.1.0",
    "mypy>=1.0.0",
]

[tool.ruff]
line-length = 88
target-version = "py310"

[tool.mypy]
python_version = "3.10"
strict = true
```

## Common Patterns

### Singleton

```python
from functools import lru_cache

@lru_cache(maxsize=1)
def get_config() -> Config:
    return Config.load()

# OU
class Singleton:
    _instance = None

    def __new__(cls):
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance
```

### Factory

```python
class UserFactory:
    @staticmethod
    def create(name: str, email: str) -> User:
        return User(
            id=generate_id(),
            name=name,
            email=email,
            created_at=datetime.now()
        )
```

### Strategy

```python
from typing import Protocol

class SortStrategy(Protocol):
    def sort(self, data: list) -> list: ...

class QuickSort:
    def sort(self, data: list) -> list:
        ...

class MergeSort:
    def sort(self, data: list) -> list:
        ...

def sort_data(data: list, strategy: SortStrategy) -> list:
    return strategy.sort(data)
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `ImportError` | Módulo não encontrado | Verificar import, pyproject.toml |
| `RecursionError` | Stack overflow | Aumentar sys.setrecursionlimit |
| `MemoryError` | Memória insuficiente | Usar generators, processar em chunks |
| `RuntimeError: coroutine awaited` | await duas vezes | Usar apenas um await |
| `TypeError: unhashable type` | Usar dict em set | Usar frozenset ou tuple |
