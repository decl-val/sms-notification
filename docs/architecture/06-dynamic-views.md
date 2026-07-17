# C4 dynamic views

## Successful acceptance and delivery

```mermaid
sequenceDiagram
    autonumber
    participant C as Internal client
    participant A as API server
    participant P as PostgreSQL
    participant R as Redis / Asynq
    participant W as Worker
    participant G as Provider adapter

    C->>A: POST /v1/internal/sms/template + ApiKey
    A->>P: Load active client and count recent sent SMS
    A->>P: Load template and active provider
    A->>P: BEGIN, decrement balance, insert pending SMS, COMMIT
    A->>R: Enqueue task by express/VIP priority
    R-->>A: Task accepted
    A-->>C: 200 accepted
    R->>W: Deliver task
    W->>P: Load SMS and client
    W->>G: SendSms / SendOTP / SendWithTemplate
    G-->>W: Success
    W->>P: Update SMS status to sent
```

## Enqueue failure compensation

```mermaid
sequenceDiagram
    autonumber
    participant C as Internal client
    participant A as API server
    participant P as PostgreSQL
    participant R as Redis / Asynq

    C->>A: Send request
    A->>P: Atomic charge + pending SMS insert
    A->>R: Enqueue task
    R--xA: Error
    A->>P: Atomic pending/retry -> failed + balance refund
    A-->>C: 500 internal error
```

## Delivery retry and terminal refund

```mermaid
sequenceDiagram
    autonumber
    participant R as Redis / Asynq
    participant W as Worker
    participant P as PostgreSQL
    participant G as Provider adapter

    R->>W: Attempt N
    W->>P: Load non-terminal SMS
    W->>G: Send
    G--xW: Delivery error
    alt attempts remain
      W->>P: Set status retry
      W--xR: Return error for Asynq retry
    else last attempt
      W->>P: Atomic set failed + refund client
      W-->>R: Consume terminal error, no more retry
    end
```

## Expiry path

If a worker sees `expired_at <= now`, it updates the SMS to expired and consumes the task without contacting a provider or refunding. The price therefore remains charged for an expired queued message under current behavior.
