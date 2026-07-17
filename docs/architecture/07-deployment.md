# C4 deployment view

```mermaid
flowchart TB
    subgraph runtime["Application environment"]
      lb["Ingress / service endpoint"]
      api1["API process replica<br/>notification server"]
      api2["API process replica<br/>notification server"]
      ew["Express worker replica(s)<br/>notification consumer --express"]
      nw["Normal worker replica(s)<br/>notification consumer --normal"]
    end
    subgraph data["Data services"]
      pg[("PostgreSQL 16")]
      redis[("Redis 7.2")]
    end
    ext["SMS gateways"]
    obs["Sentry + centralized stdout logs"]

    lb --> api1
    lb --> api2
    api1 --> pg
    api2 --> pg
    api1 --> redis
    api2 --> redis
    redis --> ew
    redis --> nw
    ew --> pg
    nw --> pg
    ew --> ext
    nw --> ext
    api1 -.-> obs
    api2 -.-> obs
    ew -.-> obs
    nw -.-> obs
```

## Local topology

`docker-compose.yml` provisions only PostgreSQL and Redis with persistent named volumes and health checks. The Go processes run separately. No application Dockerfile or production orchestration manifest exists in this repository.

## Runtime configuration groups

| Group | Important settings |
|---|---|
| HTTP | `API_HTTP_HOST`, `API_HTTP_PORT`, `TRUSTED_PROXIES` |
| PostgreSQL | host, port, user, password, database, timezone |
| Redis | host, port, password, database |
| Admission | `SMS_PRICE`, `SMS_LIMIT_COUNT`, `SMS_LIMIT_RESERVED` |
| Worker | high/low concurrency, retry settings, task timeout |
| Expiry | `DEFAULT_OTP_TTL`, `DEFAULT_SMS_TTL` |
| Observability | log level and Sentry activation/sampling fields |

## Operational characteristics

- Graceful API shutdown is driven by SIGINT/SIGTERM and `http.Server.Shutdown`.
- `asynq.Server.Run` owns worker lifecycle; explicit signal handling is delegated to Asynq.
- Every process initializes configuration, stdout logging, and Sentry.
- API and worker startup run database migrations. Multiple simultaneous starts therefore depend on migration-library locking behavior.
- `/health` is registered by the server composition root. Its current service is a liveness-style stub and does not yet verify PostgreSQL or Redis readiness.
- Secrets, deployment manifests, TLS termination, Redis HA, PostgreSQL HA, backup, and restore policies are outside this repository.
