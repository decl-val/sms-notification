# C4 level 4: code map

This level maps architectural responsibilities to packages. It is intentionally package-level; a class-by-class diagram would duplicate the source without improving system understanding.

```mermaid
flowchart TB
    cmd["cmd + cmd/command<br/>CLI and composition roots"]
    rest["internal/api/rest<br/>Gin server, middleware, handlers, requests, transformers"]
    services["internal/services<br/>Application use cases"]
    tasks["internal/tasks<br/>Asynq task, bus and worker"]
    consumers["internal/consumers/sms_consumer<br/>Delivery orchestration"]
    resolver["internal/factories/sms_resolver<br/>Adapter selection"]
    repos["internal/repositories<br/>GORM persistence and transactions"]
    domain["internal/domain + dto + constants<br/>Core data and contracts"]
    model["internal/model<br/>Database mappings"]
    providers["pkg/smsproviders<br/>Gateway port and adapters"]
    infra["pkg/postgres + redis + asynq<br/>Infrastructure clients"]
    cross["pkg/logger + sentry + response_formatter<br/>Cross-cutting concerns"]

    cmd --> rest
    cmd --> services
    cmd --> tasks
    cmd --> consumers
    cmd --> repos
    cmd --> infra
    rest --> services
    rest --> cross
    services --> repos
    services --> tasks
    services --> domain
    tasks --> consumers
    tasks --> domain
    consumers --> repos
    consumers --> resolver
    resolver --> providers
    repos --> model --> domain
    providers --> domain
    infra --> cross
```

## Dependency rules visible in the code

- Composition occurs in `cmd/command`; constructors inject repository/service interfaces into the API path.
- Services depend on narrow local interfaces, not concrete GORM repositories.
- The consumer currently depends on concrete repository interfaces exported by `internal/repositories` and retains unused DB/client/config fields.
- Domain objects do not import infrastructure packages; models translate to domain objects.
- Provider implementations are behind `smsproviders.SmsSender`.
- Configuration is environment-driven through Viper and is read before Cobra dispatch, so even `version` requires the full environment set.

## Main source landmarks

| Concern | Source |
|---|---|
| Runtime wiring | `cmd/command/server.go`, `cmd/command/consumer.go` |
| HTTP contract | `internal/api/rest/router.go`, `requests/send_with_template.go` |
| Acceptance workflow | `internal/services/template/send.go` |
| Financial transaction | `internal/repositories/sms.go` |
| Queue semantics | `internal/tasks/sms.go` |
| Delivery workflow | `internal/consumers/sms_consumer/consumer.go` |
| Provider selection | `internal/factories/sms_resolver/resolver.go` |
| Schema evolution | `migrations/` |
