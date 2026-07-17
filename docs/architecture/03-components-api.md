# C4 level 3: API components

```mermaid
flowchart LR
    caller["Internal client"]
    router["Gin router<br/>/v1/internal/sms/template"]
    auth["InternalMiddleware<br/>API-key and balance precheck"]
    throttle["ThrottleMiddleware<br/>Global sent/minute limit"]
    handler["Template Handler<br/>Binding, validation, HTTP mapping"]
    service["Template Service<br/>Template expansion, expiry, routing"]
    clientSvc["Client Service"]
    clientRepo["Client Repository"]
    templateRepo["Template Repository"]
    providerRepo["Provider Repository"]
    smsRepo["SMS Repository<br/>Atomic accept/refund"]
    bus["Task Bus<br/>Asynq enqueue mapping"]
    pg[("PostgreSQL")]
    redis[("Redis")]

    caller --> router --> auth --> throttle --> handler --> service
    auth --> clientSvc --> clientRepo --> pg
    throttle --> smsRepo --> pg
    service --> templateRepo --> pg
    service --> providerRepo --> pg
    service --> smsRepo
    service --> bus --> redis
```

## Component behavior

1. `InternalMiddleware` reads `ApiKey`, looks up an active client, checks that its observed balance covers `SMS_PRICE`, and stores the client in the Gin context.
2. `ThrottleMiddleware` binds the body and counts globally sent SMS records updated within the last minute. Non-express clients receive `SMS_LIMIT_COUNT - SMS_LIMIT_RESERVED`; express clients receive the full limit.
3. The handler validates mobile format, template code, parameter sizes, and a future RFC 3339 expiry.
4. `Template Service` loads the template and its active provider, rejects inactive providers, expands `{param}` placeholders, and calculates effective expiry by adding the configured SMS/OTP TTL to either the supplied time or current time.
5. `SMS Repository.Accept` atomically decrements the balance with `balance >= price` and inserts a pending SMS. This second balance test is the concurrency-safe authority.
6. `Task Bus` enqueues a compact message containing the SMS id, provider identity, SMS type, template mode, and ordered parameters.
7. If enqueue fails, `FailAndRefund` atomically marks the SMS failed and restores its price. The API returns an error.

## Accepted-request consistency boundary

PostgreSQL acceptance and Redis enqueue are two separate transactions. The compensating refund handles an observed enqueue error, but a process crash between the PostgreSQL commit and the enqueue/refund can leave a charged pending message without a task. An outbox would close this gap.
