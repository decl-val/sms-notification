# C4 level 1: system context

```mermaid
flowchart LR
    caller["Internal client application<br/>Uses an assigned API key"]
    operator["Operator / maintainer<br/>Configures clients, templates, providers and runtime"]
    system["SMS Notification System<br/>Accepts, charges, queues and delivers templated SMS"]
    gateway1["SMS Provider 1<br/>External delivery gateway"]
    gateway2["SMS Provider 2<br/>External delivery gateway"]
    sentry["Sentry<br/>Error and trace collection"]

    caller -->|"HTTPS/JSON: request templated SMS"| system
    system -->|"HTTP/API: deliver SMS or OTP"| gateway1
    system -->|"HTTP/API: deliver SMS or OTP"| gateway2
    system -.->|"Errors and traces when enabled"| sentry
    operator -->|"Deploys and supplies configuration/data"| system
```

## People and systems

| Element | Responsibility | Trust boundary |
|---|---|---|
| Internal client application | Sends a mobile number, template code, parameters, and optional expiry | Outside the service; trusted only after API-key lookup |
| SMS Notification System | Validates, authorizes, charges, persists, queues, delivers, retries, expires, and refunds | System in scope |
| Provider 1 / Provider 2 | Deliver SMS to a mobile network | External dependency selected by the template's active provider |
| Sentry | Receives diagnostic telemetry when active | External observability service |
| Operator / maintainer | Provisions environment variables and database records | Operational actor; no management API is currently exposed |

> **Current implementation boundary:** both provider adapters satisfy the gateway interface but only write a success log and return `nil`; they do not yet perform an external network call. The gateway relationships above express the system boundary the adapters are designed to occupy.

## Primary contract

`POST /v1/internal/sms/template` with header `ApiKey` and a JSON body:

```json
{
  "mobile": "+989121234567",
  "template_code": "auth.otp",
  "params": { "code": "123456" },
  "expired_at": "2026-07-17T14:30:00Z"
}
```

An HTTP 200 means the message was accepted and queued, not that a carrier delivered it.
