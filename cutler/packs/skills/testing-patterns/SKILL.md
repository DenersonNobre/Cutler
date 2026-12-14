---
name: testing-patterns
description: >
  Use when designing or debugging test suites: test pyramid (unit/integration/E2E),
  mocking strategies, test fixtures, assertions, coverage, or CI test pipelines.
  Covers pytest, vitest, Jest, DUnitX, and Playwright. For Supabase-specific
  testing patterns, see supabase-testing.
---

# Testing Patterns — Cross-Stack Reference

## When to Use

- Projetando suíte de testes para nova feature.
- Diagnosticando testes flaky ou lentos.
- Configurando CI para rodar testes automaticamente.
- Escolhendo entre mock vs real em testes de integração.
- Interpretando cobertura de código.

## Test Pyramid

```
        ┌─────────┐
        │  E2E    │  Poucos, caminho feliz
        ├─────────┤
        │ Integração│  Com DB real, APIs externas
        ├─────────┤
        │  Unit   │  Muitos, fast, isolated
        └─────────┘
```

### Proporção Típica

| Tipo | % da suíte | Velocidade | I/O |
|------|------------|------------|-----|
| Unit | 70% | ms | Nenhum |
| Integration | 20% | s | Real (DB, API) |
| E2E | 10% | min | Real (browser) |

## Unit Tests

### Padrão

```python
# pytest
def test_calculate_total():
    items = [Item(price=10), Item(price=20)]
    assert calculate_total(items) == 30

def test_calculate_total_empty():
    assert calculate_total([]) == 0
```

```typescript
// vitest
describe('calculateTotal', () => {
  it('should sum item prices', () => {
    const items = [{ price: 10 }, { price: 20 }];
    expect(calculateTotal(items)).toBe(30);
  });

  it('should return 0 for empty array', () => {
    expect(calculateTotal([])).toBe(0);
  });
});
```

### Mocking

```python
# pytest-mock
def test_get_user(mocker):
    mock_db = mocker.patch('app.db.get_db')
    mock_db.return_value.fetchrow.return_value = {'id': 1, 'name': 'John'}
    
    user = get_user(1)
    assert user['name'] == 'John'
```

```typescript
// vitest
vi.mock('./db', () => ({
  getDb: vi.fn().mockReturnValue({
    fetchrow: vi.fn().mockResolvedValue({ id: 1, name: 'John' })
  })
}));

it('should fetch user', async () => {
  const user = await getUser(1);
  expect(user.name).toBe('John');
});
```

## Integration Tests

### Database Tests

```python
# pytest + SQLite in-memory
@pytest.fixture
def db():
    conn = sqlite3.connect(':memory:')
    conn.row_factory = sqlite3.Row
    yield conn
    conn.close()

def test_insert_user(db):
    db.execute("INSERT INTO users (name) VALUES (?)", ("John",))
    row = db.execute("SELECT * FROM users").fetchone()
    assert row['name'] == 'John'
```

```typescript
// vitest + better-sqlite3
import Database from 'better-sqlite3';

beforeEach(() => {
  db = new Database(':memory:');
  db.exec('CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)');
});

afterEach(() => db.close());

it('should insert user', () => {
  db.prepare('INSERT INTO users (name) VALUES (?)').run('John');
  const user = db.prepare('SELECT * FROM users').get();
  expect(user.name).toBe('John');
});
```

### API Tests

```python
# pytest + FastAPI TestClient
from fastapi.testclient import TestClient

client = TestClient(app)

def test_create_user():
    response = client.post("/users", json={"name": "John"})
    assert response.status_code == 201
    assert response.json()["name"] == "John"
```

```typescript
// vitest + supertest
import request from 'supertest';
import app from './app';

it('should create user', async () => {
  const res = await request(app)
    .post('/users')
    .send({ name: 'John' });
  expect(res.status).toBe(201);
  expect(res.body.name).toBe('John');
});
```

## E2E Tests (Playwright)

### Padrão

```typescript
import { test, expect } from '@playwright/test';

test('should login successfully', async ({ page }) => {
  await page.goto('/login');
  await page.fill('[name="email"]', '<email>');
  await page.fill('[name="password"]', 'password');
  await page.click('button[type="submit"]');
  await expect(page).toHaveURL('/dashboard');
});
```

### Slow Test Detection

```typescript
test('slow operation', async ({ page }) => {
  test.setTimeout(60000); // 60s para este teste
  await page.goto('/slow-page');
});
```

## Fixtures

### Python (pytest)

```python
# conftest.py
@pytest.fixture
def sample_user():
    return {"name": "John", "email": "<email>"}

@pytest.fixture
def db_session():
    session = SessionLocal()
    yield session
    session.rollback()
    session.close()
```

### TypeScript (vitest)

```typescript
// setup.ts
beforeEach(() => {
  vi.clearAllMocks();
  resetDatabase();
});

afterEach(() => {
  vi.restoreAllMocks();
});
```

## Coverage

### Meta Típica

| Métrica | Meta | Descrição |
|---------|------|-----------|
| Line coverage | > 80% | Linhas executadas |
| Branch coverage | > 70% | Branches executados |
| Function coverage | > 90% | Funções chamadas |

### Comandos

```bash
# pytest
pytest --cov=app --cov-report=html

# vitest
vitest run --coverage

# Verificar cobertura
open htmlcov/index.html
```

## Flaky Tests

### Causas Comuns

| Causa | Sintoma | Fix |
|-------|---------|-----|
| Race condition | Teste passa/falha aleatoriamente | Adicionar waits, usar fixtures |
| Timezone | Data errada em CI | Usar UTC, mockar date |
| Estado global | Teste depende de outro | Isolar, resetar estado |
| Rede | Timeout intermitente | Mockar, retry |

### Diagnóstico

```bash
# Rodar teste específico 10x
for i in {1..10}; do pytest test_file.py::test_name -q; done

# Ver testes lentos
pytest --durations=10
```

## CI Pipeline

### Padrão

```yaml
# .github/workflows/test.yml
steps:
  - uses: actions/checkout@v4
  - name: Install
    run: npm ci
  - name: Lint
    run: npm run lint
  - name: Typecheck
    run: npm run typecheck
  - name: Unit tests
    run: npm run test:unit
  - name: Integration tests
    run: npm run test:integration
  - name: E2E tests
    run: npm run test:e2e
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `Timeout` | Teste lento | Aumentar timeout, otimizar |
| `AssertionError` | Lógica errada | Verificar expects, debugar |
| `Mock not called` | Mock configurado errado | Verificar vi.mock, spy |
| `Database locked` | Conexão concorrente | Usar in-memory, isolar |
| `Element not found` | Seletor errado | Verificar Playwright selectors |
