---
name: security-patterns
description: >
  Use when implementing or auditing security: JWT authentication, OAuth2 flows,
  password hashing, CORS configuration, rate limiting, input validation, OWASP Top 10,
  or secrets management. Covers FastAPI, Express, NestJS, and Delphi apps.
---

# Security Patterns — Cross-Stack Reference

## When to Use

- Implementando autenticação JWT/OAuth2.
- Configurando CORS para APIs públicas.
- Gerenciando secrets e credenciais.
- Validando input para prevenir injection.
- Auditando código para vulnerabilidades OWASP.

## Authentication

### JWT (JSON Web Tokens)

```python
# FastAPI
from datetime import datetime, timedelta
from jose import JWTError, jwt

SECRET_KEY = "your-secret-key"
ALGORITHM = "HS256"
ACCESS_TOKEN_EXPIRE_MINUTES = 30

def create_access_token(data: dict) -> str:
    to_encode = data.copy()
    expire = datetime.utcnow() + timedelta(minutes=ACCESS_TOKEN_EXPIRE_MINUTES)
    to_encode.update({"exp": expire})
    return jwt.encode(to_encode, SECRET_KEY, algorithm=ALGORITHM)

def verify_token(token: str) -> dict:
    try:
        payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
        return payload
    except JWTError:
        return None
```

```javascript
// Express
const jwt = require('jsonwebtoken');

const SECRET_KEY = process.env.JWT_SECRET;
const EXPIRES_IN = '30m';

function createToken(payload) {
  return jwt.sign(payload, SECRET_KEY, { expiresIn: EXPIRES_IN });
}

function verifyToken(token) {
  try {
    return jwt.verify(token, SECRET_KEY);
  } catch (error) {
    return null;
  }
}
```

### Password Hashing

```python
# FastAPI (bcrypt)
from passlib.context import CryptContext

pwd_context = CryptContext(schemes=["bcrypt"], deprecated="auto")

def hash_password(password: str) -> str:
    return pwd_context.hash(password)

def verify_password(plain: str, hashed: str) -> bool:
    return pwd_context.verify(plain, hashed)
```

```javascript
// Express (bcrypt)
const bcrypt = require('bcrypt');

async function hashPassword(password) {
  return await bcrypt.hash(password, 12);
}

async function verifyPassword(plain, hashed) {
  return await bcrypt.compare(plain, hashed);
}
```

## OAuth2

### Authorization Code Flow

```
1. User clicks "Login with Google"
2. Redirect to Google authorization endpoint
3. User grants permission
4. Google redirects back with authorization code
5. Exchange code for access token
6. Use token to get user info
```

### FastAPI OAuth2

```python
from fastapi import FastAPI, Depends
from fastapi.security import OAuth2PasswordBearer

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="token")

@app.get("/users/me")
async def read_users_me(token: str = Depends(oauth2_scheme)):
    user = verify_token(token)
    if not user:
        raise HTTPException(status_code=401)
    return user
```

## CORS Configuration

### FastAPI

```python
from fastapi.middleware.cors import CORSMiddleware

app.add_middleware(
    CORSMiddleware,
    allow_origins=["https://example.com"],  # NUNCA "*"
    allow_credentials=True,
    allow_methods=["GET", "POST", "PUT", "DELETE"],
    allow_headers=["*"],
)
```

### Express

```javascript
const cors = require('cors');

app.use(cors({
  origin: 'https://example.com',  // NUNCA "*"
  credentials: true,
  methods: ['GET', 'POST', 'PUT', 'DELETE'],
  allowedHeaders: ['Content-Type', 'Authorization']
}));
```

## Secrets Management

### Environment Variables

```python
# NUNCA hardcode secrets
import os

SECRET_KEY = os.environ.get("SECRET_KEY")
DATABASE_URL = os.environ.get("DATABASE_URL")
```

### .env Files (Development Only)

```bash
# .env (NUNCA committar)
SECRET_KEY=your-secret-key
DATABASE_URL=postgresql://user:pass@localhost/db
```

```python
# Carregar .env em desenvolvimento
from dotenv import load_dotenv
load_dotenv()  # Só em dev!
```

### Docker Secrets

```yaml
services:
  app:
    secrets:
      - db_password
    environment:
      - DATABASE_URL=postgresql://user@db:5432/app

secrets:
  db_password:
    file: ./secrets/db_password.txt
```

## Input Validation

### SQL Injection Prevention

```python
# ERRADO — SQL injection vulnerability
query = f"SELECT * FROM users WHERE id = {user_id}"

# CORRETO — parameterized query
query = "SELECT * FROM users WHERE id = %s"
cursor.execute(query, (user_id,))
```

### XSS Prevention

```python
# FastAPI — auto escaping in templates
from fastapi.templating import Jinja2Templates

templates = Jinja2Templates(directory="templates")

# Jinja2 escapa HTML automaticamente
@app.get("/user/{name}")
async def get_user(request: Request, name: str):
    return templates.TemplateResponse("user.html", {"request": request, "name": name})
```

### Command Injection Prevention

```python
# ERRADO — command injection vulnerability
os.system(f"ping {user_input}")

# CORRETO — use subprocess with list
subprocess.run(["ping", user_input], capture_output=True)
```

## Rate Limiting

### FastAPI

```python
from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware
import time

app = FastAPI()

request_counts = {}

@app.middleware("http")
async def rate_limit(request: Request, call_next):
    client_ip = request.client.host
    current_time = time.time()
    
    # Clean old entries
    request_counts[client_ip] = [
        t for t in request_counts[client_ip]
        if current_time - t < 60
    ]
    
    if len(request_counts[client_ip]) >= 100:
        return JSONResponse(
            status_code=429,
            content={"error": "Rate limit exceeded"}
        )
    
    request_counts[client_ip].append(current_time)
    return await call_next(request)
```

## OWASP Top 10

### Common Vulnerabilities

| Vulnerability | Prevention |
|---------------|------------|
| Injection | Parameterized queries, input validation |
| Broken Authentication | Strong passwords, MFA, secure session |
| Sensitive Data Exposure | Encryption, HTTPS, no secrets in code |
| XML External Entities | Disable XML parsing, use JSON |
| Broken Access Control | RBAC, deny by default |
| Security Misconfiguration | Harden defaults, remove defaults |
| Cross-Site Scripting | Output encoding, CSP headers |
| Insecure Deserialization | Validate input, use safe formats |
| Using Components with Known Vulnerabilities | Update dependencies, scan |
| Insufficient Logging | Log security events, monitor |

## Security Headers

```python
# FastAPI
@app.middleware("http")
async def security_headers(request: Request, call_next):
    response = await call_next(request)
    response.headers["X-Content-Type-Options"] = "nosniff"
    response.headers["X-Frame-Options"] = "DENY"
    response.headers["X-XSS-Protection"] = "1; mode=block"
    response.headers["Strict-Transport-Security"] = "max-age=31536000; includeSubDomains"
    response.headers["Content-Security-Policy"] = "default-src 'self'"
    return response
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `401 Unauthorized` | Token inválido/expirado | Verificar token, refresh |
| `403 Forbidden` | Sem permissão | Verificar roles, claims |
| `CORS error` | Origins não configuradas | Adicionar origin ao CORS |
| `JWT validation error` | Secret errado | Verificar SECRET_KEY |
| `Rate limit exceeded` | Muitas requisições | Aumentar limite, retry-after |
