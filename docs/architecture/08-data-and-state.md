# Data and state views

## Entity relationship view

```mermaid
erDiagram
    CLIENTS ||--o{ SMS : requests
    PROVIDERS ||--o{ SMS : delivers
    TEMPLATES ||--o{ SMS : renders
    PROVIDERS ||--o{ TEMPLATES : active_for

    CLIENTS {
      bigint id PK
      bigint balance
      varchar name UK
      varchar api_key UK
      boolean is_active
      boolean is_vip
      boolean is_express
    }
    PROVIDERS {
      bigint id PK
      varchar name
      boolean active
      provider_type type
    }
    TEMPLATES {
      bigint id PK
      varchar code UK
      text content
      text params
      bigint active_provider_id FK
      template_type type
    }
    SMS {
      bigint id PK
      varchar mobile
      bigint client_id FK
      bigint template_id FK
      bigint provider_id FK
      text content
      sms_status status
      timestamp expired_at
    }
```

The SMS row stores expanded content and selected foreign keys, creating an immutable-enough delivery snapshot even if a template later changes. The queued task additionally snapshots provider name and ordered parameters.

## Message state machine

```mermaid
stateDiagram-v2
    [*] --> pending: atomic acceptance and charge
    pending --> sent: provider success + status persisted
    pending --> retry: provider error with attempts remaining
    retry --> retry: another retriable error
    retry --> sent: later provider success
    pending --> failed: enqueue failure / final delivery failure
    retry --> failed: final delivery failure
    pending --> expired: worker observes expiry
    retry --> expired: worker observes expiry
    sent --> [*]
    failed --> [*]
    expired --> [*]
```

## Financial invariants

- Acceptance performs `balance = balance - price` only when the stored balance is sufficient.
- A database constraint prevents negative balance.
- Failed/refund transition updates only a non-terminal SMS and increments balance in the same transaction.
- Repeating the failed/refund operation does not refund twice.
- Sent and expired messages are not refunded.

## Schema inconsistency requiring attention

The original PostgreSQL `sms_status` enum contains `pending`, `sent`, `success`, and `fail`. Runtime code writes `retry` and `expired`, neither of which is added by later migrations. Those updates will fail on a database built from these migrations. Conversely, `success` exists in the schema but has no runtime domain state. This is a production-blocking mismatch for retry and expiry paths.
