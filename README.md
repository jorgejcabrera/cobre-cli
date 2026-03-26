# cobre-cli

Infrastructure provisioning CLI and API for AWS resources (DynamoDB, SQS, S3).

## Requirements

- Go 1.25+
- Docker (for local development with LocalStack)

## Project structure

```
cobre-cli/
├── go.work                        # Go workspace (ties api and cli modules)
├── docker-compose.yml             # LocalStack + Temporal + API services
├── Makefile                       # Build and run commands
├── api/                           # REST API module
│   ├── cmd/main.go                # API entry point
│   ├── docs/                      # Architecture documentation
│   ├── mocks/                     # Generated mocks for testing
│   │   ├── domain/                # Domain repository mocks
│   │   ├── provisioner/           # AWS client mocks
│   │   └── usecase/               # Use case mocks
│   └── internal/
│       ├── application/           # Application wiring
│       │   ├── config/aws/        # AWS client factories (dynamodb, sqs, s3)
│       │   └── errors/            # Error types and factory
│       ├── domain/                # Entities and repository interfaces
│       │   ├── database/
│       │   ├── queue/
│       │   └── storage/
│       ├── usecase/               # Application logic (create, list, delete, find)
│       │   ├── database/
│       │   ├── queue/
│       │   └── storage/
│       └── infrastructure/
│           ├── provisioner/       # AWS implementations of domain repositories
│           │   ├── database/      # DynamoDB
│           │   ├── queue/         # SQS
│           │   └── storage/       # S3
│           ├── rest/              # HTTP handlers and validators
│           │   ├── database/
│           │   ├── queue/
│           │   └── storage/
│           ├── temporal/          # Temporal workflows and activities
│           │   ├── activity/      # Activities for async provisioning
│           │   ├── workflow/      # Workflow definitions
│           │   └── worker/        # Temporal worker setup
│           └── middleware/        # Error handler, context helpers
└── cli/                           # CLI module
    ├── cmd/main.go                # CLI entry point
    ├── root.go                    # Root cobra command
    ├── commands/                  # Command implementations
    │   ├── database.go            # DynamoDB commands
    │   ├── queue.go               # SQS commands
    │   ├── storage.go             # S3 commands
    │   └── workspace.go           # Workspace management
    └── internal/
        ├── usecase/               # API client use cases
        │   ├── database/          # DynamoDB provisioning
        │   ├── queue/             # SQS provisioning
        │   └── storage/           # S3 provisioning
        └── workspace/             # ~/.cobre/workspace persistence
```

---

## Local development

Start LocalStack and the API:

```bash
make up        # starts LocalStack + cobre API via docker-compose
# or separately:
make infra     # LocalStack only (port 4566)
make api       # builds and runs the API (port 8080)
```

Environment variables for the API:

| Variable            | Default        | Description                          |
|---------------------|----------------|--------------------------------------|
| `COBRE_API_ADDR`    | `:8080`        | Address the API listens on           |
| `AWS_ENDPOINT_URL`  | _(unset)_      | Override AWS endpoint (e.g. LocalStack) |
| `AWS_DEFAULT_REGION`| _(unset)_      | AWS region                           |

---

## API

### Endpoints

| Method | Path                         | Description          |
|--------|------------------------------|----------------------|
| GET    | /livez                       | Liveness probe       |
| POST   | /v1/database/dynamodb        | Create DynamoDB table |
| GET    | /v1/database/dynamodb        | List DynamoDB tables  |
| DELETE | /v1/database/dynamodb/{name} | Delete DynamoDB table |
| POST   | /v1/queue/sqs                | Create SQS queue      |
| GET    | /v1/queue/sqs                | List SQS queues       |
| DELETE | /v1/queue/sqs/{name}         | Delete SQS queue      |
| POST   | /v1/storage/s3               | Create S3 bucket      |
| GET    | /v1/storage/s3               | List S3 buckets       |
| DELETE | /v1/storage/s3/{name}        | Delete S3 bucket      |

### Example requests

```bash
# Health check
curl http://localhost:8080/livez
# {"status":"ok"}

# Create a DynamoDB table
curl -X POST http://localhost:8080/v1/database/dynamodb \
  -H 'Content-Type: application/json' \
  -d '{"name":"users","partition_key":"id","team":"platform"}'

# Create an SQS queue
curl -X POST http://localhost:8080/v1/queue/sqs \
  -H 'Content-Type: application/json' \
  -d '{"name":"notifications","team":"platform"}'

# Create an S3 bucket
curl -X POST http://localhost:8080/v1/storage/s3 \
  -H 'Content-Type: application/json' \
  -d '{"name":"media-assets","team":"platform"}'
```

---

## CLI

### Install

```bash
make install   # installs the binary to $GOPATH/bin
# or build locally:
make cli       # builds ./cobre
```

### Workspace

All resources are tagged with a team name. Set the active team before creating resources:

```bash
cobre workspace <team-name>
# e.g.
cobre workspace platform
```

The team name is persisted to `~/.cobre/workspace`.

### Commands

#### Database (DynamoDB)

```bash
# Create a table
cobre database create <table-name>
cobre database create <table-name> --partition-key <key>   # default: id

# List tables
cobre database list

# Delete a table
cobre database delete <table-name>
```

#### Queue (SQS)

```bash
# Create a queue
cobre queue create <queue-name>
cobre queue create <queue-name> --fifo              # FIFO queue
cobre queue create <queue-name> --dlq <dlq-name>   # with dead-letter queue

# List queues
cobre queue list

# Delete a queue
cobre queue delete <queue-name>
```

#### Storage (S3)

```bash
# Create a bucket
cobre storage create <bucket-name>

# List buckets
cobre storage list

# Delete a bucket
cobre storage delete <bucket-name>
```

### Help

```bash
cobre --help
cobre database --help
cobre queue create --help
```

### Environment variables

| Variable        | Default                  | Description              |
|-----------------|--------------------------|--------------------------|
| `COBRE_API_URL` | `http://localhost:8080`  | URL of the cobre API     |

---

## Tests

```bash
# API
cd api && go test ./...

# CLI
cd cli && go test ./...
```
