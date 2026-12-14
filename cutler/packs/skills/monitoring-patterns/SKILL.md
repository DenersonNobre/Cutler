---
name: monitoring-patterns
description: >
  Use when implementing observability: structured logging, metrics collection,
  distributed tracing, health checks, alerting, or debugging production issues.
  Covers Python (structlog, prometheus_client), Node.js (winston, prom-client),
  and Docker/container monitoring.
---

# Monitoring Patterns — Cross-Stack Reference

## When to Use

- Implementando logging estruturado em produção.
- Coletando métricas de performance.
- Configurando health checks para containers.
- Criando alertas para anomalias.
- Diagnosticando problemas em produção.

## Structured Logging

### Python (structlog)

```python
import structlog

structlog.configure(
    processors=[
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.add_log_level,
        structlog.processors.JSONRenderer()
    ]
)

log = structlog.get_logger()

# Uso
log.info("user_created", user_id=123, email="<email>")
log.error("payment_failed", order_id=456, reason="insufficient_funds")
```

### Node.js (winston)

```javascript
const winston = require('winston');

const logger = winston.createLogger({
  level: 'info',
  format: winston.format.combine(
    winston.format.timestamp(),
    winston.format.json()
  ),
  transports: [
    new winston.transports.File({ filename: 'error.log', level: 'error' }),
    new winston.transports.File({ filename: 'combined.log' })
  ]
});

// Uso
logger.info('user_created', { userId: 123, email: '<email>' });
logger.error('payment_failed', { orderId: 456, reason: 'insufficient_funds' });
```

### Log Levels

| Level | When to Use |
|-------|-------------|
| DEBUG | Detailed diagnostic info |
| INFO | Normal operations |
| WARN | Unexpected but handled |
| ERROR | Failures needing attention |
| CRITICAL | System is unusable |

## Metrics

### Prometheus

```python
# Python
from prometheus_client import Counter, Histogram, Gauge

# Counters
http_requests_total = Counter(
    'http_requests_total',
    'Total HTTP requests',
    ['method', 'endpoint', 'status']
)

# Histograms
http_request_duration_seconds = Histogram(
    'http_request_duration_seconds',
    'HTTP request duration',
    ['method', 'endpoint']
)

# Gauges
active_connections = Gauge(
    'active_connections',
    'Number of active connections'
)

# Uso
@app.middleware("http")
async def metrics_middleware(request: Request, call_next):
    http_requests_total.labels(
        method=request.method,
        endpoint=request.url.path,
        status=200
    ).inc()
    
    with http_request_duration_seconds.labels(
        method=request.method,
        endpoint=request.url.path
    ).time():
        response = await call_next(request)
    
    return response
```

```javascript
// Node.js
const promClient = require('prom-client');

const httpRequestTotal = new promClient.Counter({
  name: 'http_requests_total',
  help: 'Total HTTP requests',
  labelNames: ['method', 'endpoint', 'status']
});

const httpRequestDuration = new promClient.Histogram({
  name: 'http_request_duration_seconds',
  help: 'HTTP request duration',
  labelNames: ['method', 'endpoint']
});

// Uso
app.use((req, res, next) => {
  const end = httpRequestDuration.startTimer({ method: req.method, endpoint: req.path });
  
  res.on('finish', () => {
    httpRequestTotal.inc({ method: req.method, endpoint: req.path, status: res.statusCode });
    end();
  });
  
  next();
});
```

### Key Metrics

| Metric | Description | Alert Threshold |
|--------|-------------|-----------------|
| `http_requests_total` | Request count | Anomaly detection |
| `http_request_duration_seconds` | Latency | p95 > 500ms |
| `http_requests_error_total` | Error rate | > 1% |
| `active_connections` | Concurrent users | > capacity |
| `memory_usage_bytes` | Memory consumption | > 80% |
| `cpu_usage_seconds` | CPU consumption | > 80% |

## Health Checks

### Liveness Probe

```python
@app.get("/health/live")
async def liveness():
    return {"status": "alive"}
```

### Readiness Probe

```python
@app.get("/health/ready")
async def readiness():
    checks = {
        "database": await check_database(),
        "redis": await check_redis(),
        "external_api": await check_external_api()
    }
    
    all_healthy = all(checks.values())
    
    return {
        "status": "ready" if all_healthy else "not_ready",
        "checks": checks
    }

async def check_database():
    try:
        await db.execute("SELECT 1")
        return True
    except Exception:
        return False
```

### Docker Health Check

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:3000/health/live || exit 1
```

## Distributed Tracing

### OpenTelemetry

```python
from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import OTLPSpanExporter

# Setup
provider = TracerProvider()
processor = BatchSpanProcessor(OTLPSpanExporter())
provider.add_span_processor(processor)
trace.set_tracer_provider(provider)

tracer = trace.get_tracer(__name__)

# Uso
@app.get("/users/{user_id}")
async def get_user(user_id: int):
    with tracer.start_as_current_span("get_user") as span:
        span.set_attribute("user.id", user_id)
        
        user = await db.find_user(user_id)
        span.set_attribute("user.found", user is not None)
        
        return user
```

## Alerting

### Alert Rules (Prometheus)

```yaml
groups:
  - name: api_alerts
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_error_total[5m]) > 0.01
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          
      - alert: HighLatency
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 0.5
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency detected"
```

### Alert Channels

| Channel | Use Case |
|---------|----------|
| Email | Non-urgent, daily summary |
| Slack | Team notifications |
| PagerDuty | Critical, on-call |
| SMS | Emergency only |

## Log Aggregation

### ELK Stack

```yaml
# docker-compose.yml
services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.10.0
    environment:
      - discovery.type=single-node
    volumes:
      - es_data:/usr/share/elasticsearch/data
  
  logstash:
    image: docker.elastic.co/logstash/logstash:8.10.0
    volumes:
      - ./logstash.conf:/usr/share/logstash/pipeline/logstash.conf
  
  kibana:
    image: docker.elastic.co/kibana/kibana:8.10.0
    ports:
      - "5601:5601"
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| High latency | Slow queries, resource contention | Check metrics, optimize queries |
| Memory leak | Objects not freed | Profile memory, check for leaks |
| Connection pool exhausted | Too many concurrent requests | Increase pool, add rate limiting |
| Log flood | Too much debug logging | Adjust log levels, filter |
| Missing metrics | Metrics not exported | Verify endpoint, check scraper |
