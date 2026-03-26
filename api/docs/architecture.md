# API Architecture

## Overview

The `api` module follows **Clean Architecture** principles. Dependencies always point inward: outer layers depend on inner layers, never the reverse. This keeps the domain and business logic free from infrastructure concerns and makes every layer independently testable.

```
┌──────────────────────────────────────────────┐
│               cmd/main.go                    │  Entry point
├──────────────────────────────────────────────┤
│        internal/application/                 │  Application layer
├──────────────────────────────────────────────┤
│        internal/infrastructure/              │  Infrastructure layer
│         handler/       dynamodb/             │  (HTTP adapters + AWS implementations)
├──────────────────────────────────────────────┤
│           internal/usecase/                  │  Use case layer
├──────────────────────────────────────────────┤
│            internal/domain/                  │  Domain layer
└──────────────────────────────────────────────┘
```

---

## Layers

### `internal/domain/`
**The innermost layer. Has zero dependencies on any other layer.**

- Defines the core entities (e.g. `DatabaseConfig`, `QueueConfig`, `StorageConfig`).
- Defines the provisioner interfaces (e.g. `DatabaseProvisioner`) that the infrastructure layer must implement.
- Contains no framework code, no AWS SDK, no HTTP — only pure Go types and interfaces.

### `internal/usecase/`
**Application business rules. Depends only on `internal/domain/`.**

- Each use case is a single-responsibility struct implementing the generic `UseCase[T, O]` interface.
- Receives a domain provisioner via constructor injection.
- Constructors return the `UseCase[T, O]` interface, not the concrete type, making the contract explicit and the implementation swappable.
- Defines its own `Input` and `Output` types, keeping the use case boundary explicit.

```go
type UseCase[T, O any] interface {
    Invoke(input T) (O, error)
}
```

### `internal/infrastructure/`
**All adapters that connect the application to the outside world. Depends on `internal/domain/` and `internal/usecase/`.**

This layer contains two kinds of adapters, both living under the same roof because they share the same architectural role: translating between the application core and external systems.

#### `internal/infrastructure/rest/`
- Translates HTTP requests into use case inputs and use case outputs into HTTP responses.
- Accepts `UseCase[T, O]` interfaces, never concrete implementations — this allows handlers to be tested with mock use cases.
- Has no knowledge of AWS, databases, or business rules.
- List endpoints return an `items` array where each entry contains `name` and `team` fields:
  ```json
  { "items": [{ "name": "users", "team": "balances" }] }
  ```

#### `internal/infrastructure/provisioner/`
- Implements the domain repository interfaces using AWS SDK v2.
- Each provisioner package (`database/`, `queue/`, `storage/`) contains a `Provisioner` struct that maps domain operations to AWS API calls.
- `List` operations fetch the `team` tag for each resource (via `ListTagsOfResource` for DynamoDB, `ListQueueTags` for SQS, `GetBucketTagging` for S3) and return full domain entities with name and team.
- Adding a new provider (e.g. a different cloud or a mock) only requires a new implementation of the domain interface.

### `internal/application/`
**Composition root and application lifecycle. Depends on all other layers.**

- `config.go` — loads all configuration from environment variables and exposes a typed `Config` struct.
- `app.go` — wires infrastructure → use cases → routes → HTTP server. This is the only place in the codebase where concrete dependencies are assembled. It also owns the server lifecycle (`Run`).
- Registering a new endpoint means adding one line here.

### `cmd/main.go`
**Entry point. Calls `application` and nothing else.**

```go
func main() {
    cfg := application.LoadConfig()
    app, err := application.New(cfg)
    log.Fatal(app.Run())
}
```

---

## Dependency Rules

| Layer                      | May import                                            | Must NOT import                              |
|----------------------------|-------------------------------------------------------|----------------------------------------------|
| `internal/domain`          | stdlib only                                           | everything else                              |
| `internal/usecase`         | `internal/domain`                                     | `internal/infrastructure`, `internal/application` |
| `internal/infrastructure`  | `internal/domain`, `internal/usecase`, AWS SDK        | `internal/application`                       |
| `internal/application`     | all internal layers                                   | —                                            |

---

## Adding a New Resource

To add support for a new resource (e.g. S3 buckets):

1. **`internal/domain/`** — add `StorageConfig` and `StorageProvisioner` interface.
2. **`internal/infrastructure/s3/`** — implement `StorageProvisioner` using the AWS S3 SDK.
3. **`internal/usecase/storage/`** — add `CreateStorage`, `ListStorage`, `DeleteStorage` use cases.
4. **`internal/infrastructure/rest/`** — add HTTP handler functions.
5. **`internal/application/app.go`** — instantiate the S3 client, wire use cases, register routes.
