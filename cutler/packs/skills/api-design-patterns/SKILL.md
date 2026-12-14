---
name: api-design-patterns
description: >
  Use when designing or debugging REST/GraphQL APIs: resource naming, HTTP methods,
  status codes, versioning, pagination, error responses, rate limiting, or OpenAPI/Swagger
  documentation. Covers FastAPI, Express, NestJS, and Delphi Horse.
---

# API Design Patterns — Cross-Stack Reference

## When to Use

- Projetando endpoints REST para nova feature.
- Definindo versionamento de API.
- Implementando paginação e filtering.
- Padronizando error responses.
- Documentando com OpenAPI/Swagger.

## REST Resource Naming

### Conventions

```
# Plural nouns
GET    /users          # List users
POST   /users          # Create user
GET    /users/:id      # Get user
PUT    /users/:id      # Update user
DELETE /users/:id      # Delete user

# Nested resources
GET    /users/:id/orders    # User's orders
POST   /users/:id/orders    # Create order for user

# Actions (quando REST não se encaixa)
POST   /users/:id/activate  # Activate user
POST   /orders/:id/cancel   # Cancel order
```

### Query Parameters

```
# Filtering
GET /users?status=active&role=admin

# Sorting
GET /users?sort=-created_at,name

# Pagination
GET /users?page=2&limit=20

# Field selection
GET /users?fields=id,name,email
```

## HTTP Methods

| Method | Idempotent | Safe | Use Case |
|--------|------------|------|----------|
| GET | Yes | Yes | Read resource |
| POST | No | No | Create resource |
| PUT | Yes | No | Replace resource |
| PATCH | No | No | Partial update |
| DELETE | Yes | No | Delete resource |

## Status Codes

### Success

| Code | Use Case |
|------|----------|
| 200 OK | GET, PUT, PATCH success |
| 201 Created | POST success |
| 204 No Content | DELETE success |
| 202 Accepted | Async operation started |

### Client Errors

| Code | Use Case |
|------|----------|
| 400 Bad Request | Invalid input |
| 401 Unauthorized | Authentication required |
| 403 Forbidden | Insufficient permissions |
| 404 Not Found | Resource doesn't exist |
| 409 Conflict | Resource conflict |
| 422 Unprocessable Entity | Validation error |
| 429 Too Many Requests | Rate limit exceeded |

### Server Errors

| Code | Use Case |
|------|----------|
| 500 Internal Server Error | Unexpected error |
| 502 Bad Gateway | Upstream service error |
| 503 Service Unavailable | Service temporarily down |

## Error Responses

### Standard Format

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input data",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ]
  }
}
```

### FastAPI

```python
from fastapi import HTTPException

@app.get("/users/{user_id}")
async def get_user(user_id: int):
    user = db.find(user_id)
    if not user:
        raise HTTPException(
            status_code=404,
            detail={
                "code": "USER_NOT_FOUND",
                "message": f"User {user_id} not found"
            }
        )
    return user
```

### Express

```javascript
app.get('/users/:id', (req, res) => {
  const user = db.find(req.params.id);
  if (!user) {
    return res.status(404).json({
      error: {
        code: 'USER_NOT_FOUND',
        message: `User ${req.params.id} not found`
      }
    });
  }
  res.json(user);
});
```

## Versioning

### URL Path

```
GET /v1/users
GET /v2/users
```

### Header

```
Accept: application/vnd.myapp.v1+json
```

### Query Parameter

```
GET /users?version=1
```

## Pagination

### Offset-Based

```
GET /users?page=2&limit=20

Response:
{
  "data": [...],
  "pagination": {
    "page": 2,
    "limit": 20,
    "total": 100,
    "pages": 5
  }
}
```

### Cursor-Based

```
GET /users?cursor=abc123&limit=20

Response:
{
  "data": [...],
  "pagination": {
    "next_cursor": "def456",
    "has_more": true
  }
}
```

## Rate Limiting

### Headers

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1640995200
```

### Response

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests",
    "retry_after": 60
  }
}
```

## OpenAPI/Swagger

### FastAPI

```python
from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI(
    title="My API",
    version="1.0.0",
    description="API description"
)

class UserCreate(BaseModel):
    name: str
    email: str

@app.post("/users", response_model=User, status_code=201)
async def create_user(user: UserCreate):
    """Create a new user."""
    ...
```

### Express + Swagger

```javascript
swaggerJsdoc = require('swagger-jsdoc');
swaggerUi = require('swagger-ui-express');

const options = {
  definition: {
    openapi: '3.0.0',
    info: { title: 'My API', version: '1.0.0' }
  },
  apis: ['./routes/*.js']
};

const spec = swaggerJsdoc(options);
app.use('/api-docs', swaggerUi.serve, swaggerUi.setup(spec));
```

## Common Patterns

### Idempotency Keys

```
POST /payments
Idempotency-Key: unique-key-123

// Retry with same key returns same response
```

### Bulk Operations

```
POST /users/batch
{
  "operations": [
    {"method": "create", "data": {"name": "John"}},
    {"method": "create", "data": {"name": "Jane"}}
  ]
}
```

### HATEOAS

```json
{
  "id": 1,
  "name": "John",
  "links": {
    "self": "/users/1",
    "orders": "/users/1/orders",
    "activate": "/users/1/activate"
  }
}
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `400 Bad Request` | Input inválido | Validar antes de processar |
| `401 Unauthorized` | Auth faltando | Verificar token/credentials |
| `403 Forbidden` | Sem permissão | Verificar roles/permissions |
| `404 Not Found` | Recurso não existe | Verificar ID, usar soft delete |
| `409 Conflict` | Recurso já existe | Usar PUT para update, verificar unique constraints |
| `422 Unprocessable` | Validação falhou | Verificar schema, tipos |
