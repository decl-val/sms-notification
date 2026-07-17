# C4 level 3: worker components

```mermaid
flowchart LR
    redis[("Redis / Asynq")]
    asynq["Asynq Server<br/>Concurrency and weighted queues"]
    worker["Task Worker<br/>Decode and retry policy bridge"]
    consumer["SMS Consumer<br/>State, expiry and outcome orchestration"]
    resolver["Provider Resolver<br/>Name to adapter"]
    adapter["SmsSender adapter<br/>provider1 or provider2"]
    smsRepo["SMS Repository"]
    pg[("PostgreSQL")]
    gateway["External SMS gateway"]

    redis --> asynq --> worker --> consumer
    consumer -->|"Load SMS and client, update status/refund"| smsRepo --> pg
    consumer --> resolver --> adapter --> gateway
    consumer -->|"error returned while attempts remain"| worker
    worker -->|"Asynq retry/backoff"| redis
```

## Delivery algorithm

1. Decode the task payload and obtain Asynq retry counters.
2. Load the SMS and associated client. A missing record is discarded; sent, failed, or expired records are not sent again.
3. If `expired_at <= now`, mark expired and stop without retrying.
4. Resolve the adapter using the provider name captured when the task was created.
5. Dispatch by template type: `OTP` or `SMS`. Row-template tasks currently call `SendSms` in both cases.
6. On provider success, update the SMS to sent.
7. On a retriable failure, update it to retry and return the error to Asynq.
8. On the last attempt, atomically mark failed and refund. The worker consumes the terminal error so Asynq stops retrying.

## Delivery guarantees

- Database terminal transitions and refunds are idempotent.
- Task execution is at least once.
- Provider delivery is **not exactly once**: if the provider accepts a message and the subsequent sent-status update fails, a retry may send a duplicate.
- The task carries `Message.Id`, which is the natural future provider idempotency key, but adapters do not currently pass it to a gateway.
- Provider name is snapshotted into the task, while message content and selected provider id are persisted in PostgreSQL.
