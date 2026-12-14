---
name: express-sequelize-vsa
description: >
  Use when building or debugging Node.js backends with Express, Sequelize (SQLite), and
  Vitest in CommonJS — fix Vitest globals setup, CORS middleware ordering, N+1 queries,
  transaction handling, or VSA folder structure. Also use when migrating endpoints in
  Vertical Slice Architecture or diagnosing Sequelize sync issues.
---

# Express + Sequelize + Vitest (VSA)

Padrões e soluções para backends Node.js (CommonJS) com Express, Sequelize (SQLite) e Vitest em Vertical Slice Architecture.

## VSA Project Structure

```
src/
├── features/
│   └── [feature]/
│       ├── [feature].controller.js    # HTTP handlers
│       ├── [feature].service.js       # Business logic
│       ├── [feature].repository.js    # DB queries (Sequelize)
│       ├── [feature].model.js         # Sequelize model
│       └── [feature].routes.js        # Express router
├── middleware/
├── config/
└── app.js
```

Each feature is a vertical slice — controller, service, repository, model, and routes co-located.

## Setup Checklist

- [ ] Express with `cors()` middleware registered BEFORE routes
- [ ] Sequelize initialized with `logging: false` in production
- [ ] Vitest configured with `--globals` (no `require('vitest')`)
- [ ] Test database separated from production (use `:memory:` or separate file)
- [ ] `afterAll` closes Sequelize connection to prevent hanging

## Gotchas

### 1. Vitest em CommonJS

**Problema**: `require('vitest')` falha — Vitest é ESM puro.

**Solução**: Não importar nada do Vitest. Rodar com globals:
```json
"scripts": {
  "test": "vitest run --globals"
}
```

### 2. CORS Middleware Ordering

**Problema**: `Failed to fetch` ou 404 silencioso quando frontend e backend rodando em portas diferentes.

**Solução**: `cors()` ANTES das rotas:
```javascript
app.use(cors());
app.use(express.json());
app.use('/api', myRoutes);
```

### 3. Contratos Obsoletos na Migração VSA

**Problema**: Endpoints legados somem quando lógica migra para Service. SPA antiga faz POST em `/api/history` que não existe mais.

**Solução**: Mockar endpoints legados no client:
```javascript
const api = {
  createHistoryEvent: (payload) => Promise.resolve({})
}
```

### 4. N+1 Queries (Sequelize)

**Problema**: `User.findAll()` + `user.getOrders()` para cada user = N+1 queries.

**Solução**: Eager loading com `include`:
```javascript
User.findAll({ include: [{ model: Order, as: 'orders' }] })
```

### 5. Transaction Handling

**Problema**: Operações multi-tabela sem transação corrompem dados em caso de erro.

**Solução**: Sempre usar transações:
```javascript
const t = await sequelize.transaction();
try {
  await User.create({ ... }, { transaction: t });
  await Order.create({ ... }, { transaction: t });
  await t.commit();
} catch (err) {
  await t.rollback();
  throw err;
}
```

### 6. SQLite Limitations

**Problema**: SQLite não suporta `ALTER TABLE ADD COLUMN` com constraints complexas, nem `DROP COLUMN`.

**Solução**: Usar migrações do Sequelize (`sequelize-cli migrate`) em vez de `sync()`.

## Validation (DTO Patterns)

### Input Validation with Joi or express-validator

```javascript
// middleware/validate.js
const Joi = require('joi');

const validate = (schema) => (req, res, next) => {
  const { error } = schema.validate(req.body);
  if (error) {
    return res.status(400).json({ error: error.details[0].message });
  }
  next();
};

// features/user/user.schema.js
const createUserSchema = Joi.object({
  name: Joi.string().min(2).max(100).required(),
  email: Joi.string().email().required(),
  password: Joi.string().min(8).required()
});

// features/user/user.routes.js
router.post('/', validate(createUserSchema), controller.create);
```

### DTO vs Model Separation

```javascript
// features/user/user.dto.js (input)
class CreateUserDto {
  constructor({ name, email, password }) {
    this.name = name;
    this.email = email;
    this.password = password; // hash before passing to model
  }
}

// features/user/user.model.js (Sequelize)
class User extends Model {
  // Never expose password_hash in responses
  toJSON() {
    const values = { ...this.get() };
    delete values.password_hash;
    return values;
  }
}
```

### Middleware Error Handling

```javascript
// middleware/errorHandler.js
const errorHandler = (err, req, res, next) => {
  if (err.name === 'SequelizeValidationError') {
    return res.status(400).json({
      error: err.errors.map(e => e.message)
    });
  }
  if (err.name === 'SequelizeUniqueConstraintError') {
    return res.status(409).json({
      error: 'Resource already exists'
    });
  }
  res.status(500).json({ error: 'Internal server error' });
};
```

## Testing Patterns

### Unit Tests (Service Layer)

```javascript
// features/user/__tests__/user.service.test.js
describe('UserService', () => {
  let service;
  let mockRepository;

  beforeEach(() => {
    mockRepository = {
      create: vi.fn(),
      findByEmail: vi.fn(),
      findById: vi.fn()
    };
    service = new UserService(mockRepository);
  });

  it('should create user with hashed password', async () => {
    const dto = { name: 'John', email: '<email>', password: 'secret123' };
    mockRepository.create.mockResolvedValue({ id: 1, ...dto });

    const result = await service.create(dto);

    expect(mockRepository.create).toHaveBeenCalledWith(
      expect.objectContaining({ password: expect.any(String) })
    );
    expect(result.password).toBeUndefined();
  });
});
```

### Contract Tests (Repository vs Real DB)

```javascript
// features/user/__tests__/user.repository.contract.test.js
describe('UserRepository Contract', () => {
  let repo;
  let sequelize;

  beforeAll(async () => {
    sequelize = new Sequelize('sqlite::memory:');
    repo = new UserRepository(sequelize);
    await sequelize.sync();
  });

  afterAll(async () => {
    await sequelize.close();
  });

  it('should create and retrieve user', async () => {
    const created = await repo.create({ name: 'Test', email: '<email>' });
    const found = await repo.findById(created.id);
    expect(found.email).toBe('<email>');
  });
});
```

### Integration Tests (Full Stack)

```javascript
// features/user/__tests__/user.integration.test.js
describe('User API Integration', () => {
  let app;
  let server;

  beforeAll(async () => {
    app = await createApp({ test: true });
    server = app.listen(0);
  });

  afterAll(async () => {
    server.close();
  });

  it('POST /api/users should create user', async () => {
    const res = await request(server)
      .post('/api/users')
      .send({ name: 'John', email: '<email>', password: 'secret123' });

    expect(res.status).toBe(201);
    expect(res.body).toHaveProperty('id');
    expect(res.body).not.toHaveProperty('password');
  });
});
```

### Test File Structure

```
features/user/
├── __tests__/
│   ├── user.service.test.js        # Unit (mocked deps)
│   ├── user.repository.contract.test.js  # Contract (real DB)
│   └── user.integration.test.js    # Integration (full stack)
├── user.controller.js
├── user.service.js
├── user.repository.js
├── user.model.js
├── user.routes.js
└── user.dto.js
```

## Validation

After setup, verify:
1. `npm test` passes with all layers wired
2. `curl http://localhost:3000/api/health` returns 200
3. Sequelize connection closes after tests (no hanging)

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `require('vitest')` fails | Vitest is ESM only | Use `--globals`, don't import |
| CORS errors in browser | `cors()` after routes | Move `cors()` before route registration |
| N+1 query in logs | Missing eager loading | Add `include` to Sequelize queries |
| Transaction not rolling back | Missing `transaction` option | Pass `{ transaction: t }` to all operations |
