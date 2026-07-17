# C4 level 2: containers

```mermaid
flowchart TB
    client["Internal client application"]
    subgraph sms["SMS Notification System"]
      api["API Server<br/>Go + Gin<br/>Authenticates, validates, charges and enqueues"]
      express["Express Worker<br/>Go + Asynq<br/>Consumes default queue"]
      normal["Normal Worker<br/>Go + Asynq<br/>Consumes high and low queues"]
      pg[("PostgreSQL 16<br/>Clients, templates, providers, SMS ledger")]
      redis[("Redis 7.2<br/>Asynq tasks, schedules and retry metadata")]
    end
    p1["Provider 1 gateway"]
    p2["Provider 2 gateway"]
    sentry["Sentry"]

    client -->|"HTTP/JSON + ApiKey"| api
    api -->|"Read configuration, atomic charge and insert"| pg
    api -->|"Enqueue default/high/low task"| redis
    redis -->|"express:task from default"| express
    redis -->|"normal:task from high/low"| normal
    express -->|"Read/update SMS, refund on terminal failure"| pg
    normal -->|"Read/update SMS, refund on terminal failure"| pg
    express --> p1
    express --> p2
    normal --> p1
    normal --> p2
    api -.-> sentry
    express -.-> sentry
    normal -.-> sentry
```

## Container responsibilities

| Container | Owns | Scaling characteristic |
|---|---|---|
| API Server | HTTP middleware, handlers, application services, repository calls, enqueue client | Stateless apart from dependencies; can scale horizontally, but global throttling reads PostgreSQL |
| Express Worker | Low-latency lane for `is_express` clients; consumes only Asynq `default` with weight 10 | Scale replicas or configured concurrency |
| Normal Worker | Weighted priority lane; consumes `high` with weight 10 and `low` with weight 2 | Scale replicas or configured concurrency |
| PostgreSQL | Source of truth for client balance, template/provider selection, and message lifecycle | Transactional consistency boundary |
| Redis | Durable queue broker as configured by Redis persistence; Asynq retry orchestration | Availability affects acceptance after the DB transaction |

## Queue routing matrix

| Client flags | Logical task type | Redis queue | Consumer |
|---|---|---|---|
| `is_express=true` (VIP or not) | `express:task` | `default` | Express Worker |
| `is_express=false, is_vip=true` | `normal:task` | `high` | Normal Worker |
| neither flag | `normal:task` | `low` | Normal Worker |

Express takes precedence over VIP when choosing the logical queue; VIP changes priority, but the express bus maps every express task to `default`.
