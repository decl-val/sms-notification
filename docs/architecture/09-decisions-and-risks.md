# Architecture decisions, qualities, and risks

## Implemented decisions

| Decision | Benefit | Trade-off |
|---|---|---|
| PostgreSQL transaction for charge + SMS insert | Prevents a recorded message without its charge, and prevents concurrent overspend | Database is on the synchronous request path |
| Redis/Asynq asynchronous delivery | Fast acceptance, controlled concurrency, retry support | Introduces cross-store consistency and operational dependency |
| Separate express and normal worker roles | Capacity isolation for latency-sensitive clients | More processes and routing rules to operate |
| Weighted high/low queues for normal clients | VIP preference without a separate worker | Weighted priority is not strict ordering |
| Template-selected provider persisted per SMS | Auditable provider choice and stable delivery input | No automatic failover to another provider |
| Narrow service/repository interfaces | Testable application logic and replaceable infrastructure | Some consumer dependencies remain concrete/unused |

## Quality attributes

- **Consistency:** strong inside each PostgreSQL transaction; eventual across PostgreSQL and Redis.
- **Availability:** acceptance requires both PostgreSQL and Redis. Provider outage is absorbed temporarily by retries.
- **Scalability:** API and workers are horizontally scalable; PostgreSQL count-based throttling may become a hotspot.
- **Security:** API-key authentication and balance checks exist. API keys are stored in plaintext, and transport/TLS is assumed to be handled outside the service.
- **Auditability:** SMS rows retain client, provider, template, expanded content, status, and timestamps.
- **Operability:** structured logs exist; health and Sentry HTTP integration are incomplete.

## Prioritized risks and recommended evolution

1. **Fix the status enum migration.** Add `retry` and `expired` (and decide whether to remove/retain `success`) before relying on failure or expiry behavior.
2. **Implement real provider adapters with idempotency.** Pass SMS id as the gateway idempotency key where supported; classify permanent versus transient provider errors.
3. **Close the PostgreSQL/Redis dual-write gap.** Use a transactional outbox and dispatcher, or a reconciliation job for charged pending rows without tasks.
4. **Wire health/readiness endpoints.** Readiness should verify PostgreSQL and Redis; liveness should avoid dependency checks. Protect diagnostic details as appropriate.
5. **Fix client lookup semantics.** `GetClientByApiKey` uses GORM `Find`, which can return a zero-value client without `ErrRecordNotFound`; use `First` or check `RowsAffected` so unknown keys reliably yield 403.
6. **Define expiry charging policy.** Current expiration stops delivery without a refund. Make this an explicit business rule or refund atomically.
7. **Replace database-count throttling.** For scale and per-client fairness, use an atomic Redis limiter keyed by client/tier; document behavior during Redis failure.
8. **Separate migrations from every replica startup.** Run migrations as a controlled deployment step once operational maturity requires it.
9. **Protect credentials and personal data.** Hash or otherwise protect API keys, redact mobile/content from telemetry, define retention, and rotate seeded development keys.
10. **Add end-to-end tests.** Cover atomic acceptance, queue routing, retry exhaustion, refund idempotency, expiry, unknown API keys, and process-crash reconciliation.

## Explicitly out of scope or not implemented

- Delivery receipts and carrier callbacks
- SMS history/report API
- Simple non-template send API
- Client/template/provider management API (handler code exists for some template operations but routes are not registered)
- Provider failover or circuit breaker
- Multi-region behavior
- Production deployment manifests and SLOs

## Revisit triggers

Revisit this architecture when traffic makes the PostgreSQL throttle query expensive, provider SLAs require failover, regulatory rules require content retention controls, or acceptance must remain available during Redis disruption.
