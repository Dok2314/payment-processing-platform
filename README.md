# Payment Processing Platform

A backend payment processing platform built with Go and PostgreSQL, focused on reliability, transactional consistency, asynchronous event processing, and production-oriented backend engineering.

The project explores practical backend architecture, Domain-Driven Design (DDD), Clean Architecture principles, idempotency, the Transactional Outbox pattern, observability, and containerized services.

> **Status:** Work in progress 🚧

## Overview

The platform exposes an HTTP API for managing payments and processes payment-related events asynchronously.

It consists of two main application components:

- **Payment API** — handles incoming HTTP requests, validates business operations, and persists payment data.
- **Outbox Worker** — periodically retrieves pending events from PostgreSQL and delivers notifications to an external Notification Platform.

Payment state changes and corresponding outbox events are stored transactionally, ensuring that an event is not lost when a payment operation is committed.

## Architecture

```text
                    Client
                      |
                      v
              +---------------+
              |  Payment API  |
              |   Go / Chi    |
              +-------+-------+
                      |
                      v
              +---------------+
              |  Application  |
              |    Layer      |
              +-------+-------+
                      |
                      v
              +----------------------+
              |      PostgreSQL      |
              |                      |
              |       Payments       |
              |     Outbox Events    |
              |   Idempotency Keys   |
              +----------+-----------+
                         |
                         | Poll every 5 seconds
                         v
                +----------------+
                |  Outbox Worker |
                |       Go       |
                +--------+-------+
                         |
                         | HTTP notification
                         v
                +----------------------+
                | Notification Platform|
                +----------------------+
```

### Transactional Outbox

The platform uses the Transactional Outbox pattern to reliably publish events resulting from payment operations.

Instead of sending notifications directly from the HTTP request handler:

1. The payment operation is executed.
2. The payment and corresponding event are saved within the same database transaction.
3. The Outbox Worker periodically retrieves pending events.
4. The Worker sends notifications to the Notification Platform.
5. Successfully delivered events are marked as processed.

The Worker currently polls PostgreSQL every 5 seconds and retrieves up to 10 pending events per execution.

This separates payment processing from notification delivery and prevents notification service availability from directly affecting the payment API request.

**Delivery semantics:** The current implementation provides at-least-once delivery behavior. A notification may be sent again if delivery succeeds but the Worker fails before marking the event as processed. Idempotent notification handling is an area for further development.

## Payment Lifecycle

Each payment follows an explicit lifecycle:

```text
             +--------------+
             |    PENDING   |
             +------+-------+
                    |
                    v
             +--------------+
             |  PROCESSING  |
             +------+-------+
                    |
              +-----+-----+
              |           |
              v           v
       +------------+ +------------+
       | COMPLETED  | |   FAILED   |
       +------------+ +------------+

PENDING / PROCESSING -> CANCELLED
```

Invalid state transitions are rejected by the domain layer.

## Features

- **Payment lifecycle management** — explicit payment states and validated state transitions.
- **Idempotent payment creation** — prevents duplicate payments when clients retry requests using the same idempotency key.
- **Payload validation** — validates payment amounts, currencies, and identifiers.
- **Money representation** — stores monetary values as integers in minor currency units.
- **Currency support** — USD, EUR, and JPY, with currency-specific decimal precision.
- **PostgreSQL persistence** — stores payments, idempotency records, and outbox events.
- **Transactional Outbox** — persists payment-related events within the same transaction as payment changes.
- **Asynchronous notification delivery** — a separate Worker processes pending events.
- **Graceful shutdown** — handles SIGINT and SIGTERM.
- **Structured logging** — JSON logging with Go's standard `log/slog` package.
- **Metrics** — Prometheus instrumentation and Grafana dashboards.
- **Distributed tracing** — OpenTelemetry instrumentation with Jaeger.
- **Containerization** — Docker and Docker Compose.
- **Automated tests** — unit and HTTP handler tests.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go 1.26.2 | Backend development |
| PostgreSQL 17 | Persistent storage |
| pgx | PostgreSQL driver and connection pooling |
| Chi | HTTP routing and middleware |
| Docker | Containerization |
| Docker Compose | Local multi-service orchestration |
| Prometheus | Metrics collection |
| Grafana | Metrics visualization |
| OpenTelemetry | Observability instrumentation |
| Jaeger | Distributed tracing |
| slog | Structured logging |

## Project Structure

```text
.
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │   └── payment/
│   │
│   ├── application/
│   │   └── payment/
│   │       ├── service.go
│   │       ├── request.go
│   │       ├── errors.go
│   │       ├── payload_hash.go
│   │       ├── event.go
│   │       └── worker.go
│   │
│   ├── infrastructure/
│   │   ├── postgres/
│   │   ├── notification/
│   │   └── observability/
│   │
│   └── transport/
│       └── http/
│
├── migrations/
│
├── monitoring/
│   └── prometheus.yml
│
├── local-config/
│
├── cmd/
│
├── Dockerfile
├── compose.yaml
├── go.mod
├── go.sum
└── README.md
```

*Note: This is a preliminary overview. The exact directory tree should be synchronized with the current repository.*

## Architecture Principles

The project follows a layered architecture inspired by Domain-Driven Design and Clean Architecture.

### Domain Layer

Contains core business concepts and rules:

- Payment entity.
- Payment status transitions.
- Money value object.
- Currency validation and precision rules.

The domain layer does not depend on HTTP, PostgreSQL, or external services.

### Application Layer

Coordinates payment-related use cases:

- Creating and retrieving payments.
- Processing payment state transitions.
- Managing outbox events.
- Processing pending events through the Worker.

Defines interfaces for infrastructure dependencies.

### Infrastructure Layer

Contains implementations of external dependencies:

- PostgreSQL repositories and connection pooling.
- Notification HTTP client.
- Observability instrumentation.

### Transport Layer

Exposes application functionality through HTTP endpoints using Chi.

Responsible for request handling, response serialization, and HTTP status codes.

## API

Base URL:

```text
http://localhost:8080
```

### Health Check

```http
GET /health
```

### Version

```http
GET /version
```

### Create Payment

```http
POST /payments
Content-Type: application/json
Idempotency-Key: unique-request-key
```

Request:

```json
{
  "user_id": "user-123",
  "amount": "100.50",
  "currency": "USD"
}
```

Successful response: `201 Created`.

Reusing the same idempotency key with the same payload returns the original payment. Reusing it with a different payload returns `409 Conflict`.

### Get Payment

```http
GET /payments/{id}
```

### Move Payment to Processing

```http
POST /payments/{id}/process
```

### Complete Payment

```http
POST /payments/{id}/complete
```

### Cancel Payment

```http
POST /payments/{id}/cancel
```

Invalid state transitions return `409 Conflict`.

## Running Locally

### Prerequisites

- Docker
- Docker Compose
- Go 1.26.2 (for local development)

### Environment Configuration

Create a `.env` file in the project root:

```env
POSTGRES_DB==******
POSTGRES_USER=******
POSTGRES_PASSWORD=******

DATABASE_URL==******
TEST_DATABASE_URL==******

NOTIFICATION_SERVICE_URL==******

OTEL_EXPORTER_OTLP_ENDPOINT==******
```

Use appropriate credentials for your environment. Do not commit secrets or the `.env` file to Git.

### Start Services

```bash
docker compose up -d --build
```

This starts:

- PostgreSQL
- Payment API
- Outbox Worker
- Prometheus
- Grafana
- Jaeger

The Notification Platform is a separate service and must be running on the shared Docker network `backend-network`.

### Service Endpoints

| Service | URL |
|---|---|
| Payment API | http://localhost:8080 |
| PostgreSQL | localhost:5432 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 |
| Jaeger UI | http://localhost:16686 |

### View Logs

API:

```bash
docker compose logs -f api
```

Worker:

```bash
docker compose logs -f worker
```

### Stop Services

```bash
docker compose down
```

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with race detection:

```bash
go test -race ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

## Engineering Goals

The project is developed incrementally, focusing on understanding the engineering decisions behind each component.

Key areas of exploration:

- Domain modeling and business invariants.
- Separation of concerns and dependency boundaries.
- Database transactions and data consistency.
- Idempotency and safe request retries.
- Transactional Outbox and asynchronous processing.
- At-least-once delivery and failure handling.
- Structured logging and observability.
- Automated testing.
- Containerized service architecture.

## Roadmap

- [x] Payment lifecycle and domain rules.
- [x] Idempotent payment creation.
- [x] PostgreSQL persistence.
- [x] Transactional Outbox.
- [x] Separate Outbox Worker.
- [x] Notification HTTP client integration.
- [x] Docker Compose integration for API and Worker.
- [x] Prometheus and Grafana integration.
- [x] OpenTelemetry and Jaeger integration.
- [ ] Improve Worker retry and failure handling.
- [ ] Add notification idempotency.
- [ ] Add integration tests for Outbox processing.
- [ ] Improve multi-worker concurrency handling.
- [ ] Expand monitoring and alerting.
- [ ] Kubernetes deployment.
- [ ] AWS infrastructure exploration.

---

**This project is a work in progress and is intended for practical backend engineering and portfolio development.**