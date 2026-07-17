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
    pending --> processing: worker atomically claims delivery
    retry --> processing: worker atomically reclaims delivery
    processing --> sent: provider success + status persisted
    processing --> retry: provider error with attempts remaining
    pending --> failed: enqueue failure
    processing --> failed: final delivery failure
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
- Sent messages are not refunded.
- Expired messages are atomically marked expired and refunded once.

## Status schema evolution

Migration `000012` adds the runtime `processing`, `retry`, and `expired` values to the original PostgreSQL enum. `processing` is an atomic delivery claim: only the worker that transitions a pending/retry row to processing may invoke the external provider.
