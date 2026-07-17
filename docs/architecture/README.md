# SMS Notification architecture

This documentation describes the architecture implemented in this repository as of 2026-07-17. It uses the C4 model, supplemented by runtime, data, and operational views. Solid arrows in the diagrams represent behavior present in the code; notes marked **Gap** identify incomplete or inconsistent behavior.

## Scope and purpose

The system accepts authenticated requests to send an SMS from a stored template, charges the calling client's balance, records the message, schedules asynchronous delivery by priority, and updates the message outcome. It is a single Go codebase executed in three runtime roles: API server, express consumer, and normal consumer.

## Diagram map

| View | Question answered |
|---|---|
| [Level 1 — System context](01-system-context.md) | Who uses the system and what external systems surround it? |
| [Level 2 — Containers](02-containers.md) | What independently running processes and data stores make it work? |
| [Level 3 — API components](03-components-api.md) | How does request acceptance, charging, and enqueueing work? |
| [Level 3 — Worker components](04-components-worker.md) | How does queued delivery, retry, expiry, and refund work? |
| [Level 4 — Code map](05-code-map.md) | Where do architectural responsibilities live in the Go packages? |
| [Dynamic views](06-dynamic-views.md) | What happens during successful and failed sends? |
| [Deployment view](07-deployment.md) | How are the runtime roles deployed and configured? |
| [Data and state](08-data-and-state.md) | What is persisted and how does message state change? |
| [Decisions, qualities, and risks](09-decisions-and-risks.md) | What trade-offs and gaps should maintainers know? |

## Architectural summary

- **Interface:** Gin exposes `POST /v1/internal/sms/template`.
- **Authentication:** an `ApiKey` header identifies an active client.
- **Admission control:** balance and a global, database-derived per-minute sent count gate requests.
- **Atomic acceptance:** one PostgreSQL transaction decrements balance and inserts a pending SMS.
- **Scheduling:** Asynq stores tasks in Redis queues. Express clients use `default`; normal VIP clients use `high`; other normal clients use `low`.
- **Delivery:** separate express and normal worker commands resolve a provider adapter and send the stored content.
- **Failure handling:** Asynq retries delivery errors. Exhausted delivery and enqueue failure transition the SMS to failed and refund once via an idempotent database transaction.
- **Observability:** structured stdout logging is active. Sentry is initialized globally, but HTTP Sentry middleware is commented out.

## Repository entry points

| Runtime role | Command | Composition root |
|---|---|---|
| API | `go run ./cmd server` | `cmd/command/server.go` |
| Express worker | `go run ./cmd consumer --express` | `cmd/command/consumer.go` |
| Normal worker | `go run ./cmd consumer --normal` | `cmd/command/consumer.go` |
| Version | `go run ./cmd version` | `cmd/command/version.go` |

All roles load the same required environment configuration. The API and each worker independently connect to PostgreSQL and run migrations at startup.
