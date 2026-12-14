---
name: docker-patterns
description: >
  Use when working with Docker: multi-stage builds, compose services, volume mounts,
  networking, health checks, or debugging container startup failures. Covers
  docker-compose.yml, Dockerfile best practices, and Windows/Docker gotchas.
  For PostgreSQL-specific Docker patterns, see postgres-docker.
---

# Docker Patterns — Cross-Stack Reference

## When to Use

- Criando Dockerfiles otimizados (multi-stage, caching).
- Configurando docker-compose.yml para desenvolvimento.
- Diagnosticando containers que não iniciam.
- Gerenciando volumes e networks.
- Configurando health checks.

## Dockerfile Best Practices

### Multi-Stage Build (Node.js)

```dockerfile
# Build stage
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production
COPY . .
RUN npm run build

# Production stage
FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/node_modules ./node_modules
EXPOSE 3000
CMD ["node", "dist/main.js"]
```

### Multi-Stage Build (Python)

```dockerfile
FROM python:3.12-slim AS builder
WORKDIR /app
COPY requirements.txt .
RUN pip install --user --no-cache-dir -r requirements.txt

FROM python:3.12-slim
WORKDIR /app
COPY --from=builder /root/.local /root/.local
COPY . .
ENV PATH=/root/.local/bin:$PATH
CMD ["python", "main.py"]
```

### Caching Optimization

```dockerfile
# ERRADO — copia tudo antes de instalar deps
COPY . .
RUN npm install

# CORRETO — copia package.json primeiro
COPY package*.json ./
RUN npm install
COPY . .
```

## Docker Compose

### Padrão

```yaml
services:
  app:
    build: .
    ports:
      - "3000:3000"
    environment:
      - NODE_ENV=production
      - DATABASE_URL=postgresql://user:pass@db:5432/app
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - ./src:/app/src  # Hot reload em dev
    restart: unless-stopped

  db:
    image: postgres:16
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init:/docker-entrypoint-initdb.d
    environment:
      POSTGRES_DB: app
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U user -d app"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

### Comandos Úteis

```bash
# Build e iniciar
docker compose up -d --build

# Ver logs
docker compose logs -f app

# Executar comando no container
docker compose exec app sh

# Parar e limpar
docker compose down -v  # Remove volumes também

# Rebuild sem cache
docker compose build --no-cache
```

## Networking

### Networks

```yaml
services:
  app:
    networks:
      - frontend
      - backend
  
  db:
    networks:
      - backend

networks:
  frontend:
  backend:
```

### Service Discovery

```yaml
# Containers se comunicam pelo nome do serviço
services:
  app:
    environment:
      - DB_HOST=db  # Resolve para o container db
      - REDIS_HOST=redis
  
  db:
    image: postgres:16
  
  redis:
    image: redis:7-alpine
```

## Health Checks

### Padrão

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:3000/health || exit 1
```

### Docker Compose

```yaml
services:
  app:
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/health"]
      interval: 30s
      timeout: 3s
      start_period: 5s
      retries: 3
```

## Volumes

### Named Volumes

```yaml
volumes:
  postgres_data:  # Persiste entre restarts
  redis_data:
```

### Bind Mounts

```yaml
services:
  app:
    volumes:
      - ./src:/app/src  # Desenvolvimento
      - /app/node_modules  # Exclui node_modules do host
```

## Windows-Specific Gotchas

### Line Endings (CRLF vs LF)

```dockerfile
# No Dockerfile
RUN sed -i 's/\r$//' /app/entrypoint.sh
```

### Volume Permissions

```yaml
# Windows paths
volumes:
  - ./:/app  # CUIDADO: pode ter problemas de permissão
```

### Daemon Socket

```yaml
# Para Docker-in-Docker
volumes:
  - /var/run/docker.sock:/var/run/docker.sock
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `Cannot connect to Docker daemon` | Docker não rodando | Iniciar Docker Desktop |
| `port is already allocated` | Porta em uso | Mudar porta ou parar processo |
| `no space left on device` | Disco cheio | `docker system prune -a` |
| `container name already in use` | Nome duplicado | `docker rm <name>` ou mudar nome |
| `network not found` | Network não existe | Criar network ou verificar compose |
| `invalid reference format` | Imagem errada | Verificar nome da imagem |
