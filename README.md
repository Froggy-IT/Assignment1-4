# AP2 Assignment 4 - Performance Optimization & External Integrations

This repository contains three Go microservices:

- Order Service
- Payment Service
- Notification Service

Assignment 4 adds Redis caching, Redis-backed idempotency, background notification retries, and provider adapters.

## How to Run

```bash
docker compose up --build
```

Order Service HTTP API:

```text
POST http://localhost:8080/orders
GET  http://localhost:8080/orders/:id
```

RabbitMQ Management:

```text
http://localhost:15672
```

Default credentials:

```text
guest / guest
```

## Redis Cache-Aside Strategy

The Order Service uses Redis for `GET /orders/:id`.

Read path:

1. The use case checks Redis key `order:{id}`.
2. If the key exists, the cached order is returned immediately.
3. If the key does not exist, the order is loaded from the repository.
4. The order is serialized to Redis with `ORDER_CACHE_TTL_SECONDS`.

Invalidation:

When payment finishes, `UpdateAndNotify` updates the order status in the repository and immediately deletes `order:{id}` from Redis. The next `GET /orders/:id` reloads fresh data and stores it again with TTL. This prevents stale `PENDING` data after a payment changes the order status.

## Redis Rate Limiter Bonus

The Order Service includes Redis-backed rate limiting by client IP.

Config:

```text
RATE_LIMIT_REQUESTS=10
RATE_LIMIT_WINDOW_SECONDS=60
```

When the limit is exceeded, the service returns:

```text
429 Too Many Requests
```

## Notification Worker

The Notification Service consumes `payment.completed` RabbitMQ messages as a background worker. API responses do not wait for the notification provider.

Flow:

1. Payment Service publishes `PaymentCompletedEvent`.
2. Notification Worker receives the event from RabbitMQ.
3. Worker checks Redis key `notification:payment:{payment_id}`.
4. If status is `SENT`, the message is acknowledged and skipped.
5. If not sent, the worker acquires a Redis processing lock with `SETNX`.
6. Worker calls the configured provider adapter.
7. On success, Redis status becomes `SENT`.
8. On failure, worker retries with exponential backoff.

Retry policy:

```text
attempt 1 -> provider call
attempt 2 -> waits 2s
attempt 3 -> waits 4s
```

The base delay and max retries are configured in `.env`:

```text
NOTIFICATION_MAX_RETRIES=3
NOTIFICATION_BACKOFF_SECONDS=2
```

## Provider Adapter Pattern

Notification business logic depends on the `EmailSender` interface, not on SMTP or mock implementation details.

Provider mode is selected by environment variable:

```text
PROVIDER_MODE=SIMULATED
```

Available providers:

- `SIMULATED`: logs the email, sleeps to simulate network latency, and randomly fails.
- `REAL`: sends through SMTP using standard Go `net/smtp`.

## Architecture

```mermaid
flowchart LR
    Client["Client"] --> OrderAPI["Order Service HTTP API"]
    OrderAPI --> RateLimiter["Redis Rate Limiter"]
    OrderAPI --> OrderUC["Order Use Case"]
    OrderUC --> Cache["Redis Order Cache"]
    OrderUC --> OrderRepo["Order Repository"]
    OrderAPI --> PaymentGrpc["Payment Service gRPC"]
    PaymentGrpc --> PaymentRepo["Payment Repository"]
    PaymentGrpc --> RabbitMQ["RabbitMQ payment.completed"]
    RabbitMQ --> Worker["Notification Background Worker"]
    Worker --> Idempotency["Redis Idempotency Store"]
    Worker --> Provider["EmailSender Adapter"]
    Provider --> Mock["Simulated Provider"]
    Provider --> SMTP["SMTP Provider"]
```

## Configuration

All Assignment 4 configuration lives in `.env`:

```text
ORDER_CACHE_TTL_SECONDS=300
RATE_LIMIT_REQUESTS=10
RATE_LIMIT_WINDOW_SECONDS=60
PROVIDER_MODE=SIMULATED
MOCK_PROVIDER_LATENCY_MS=500
MOCK_PROVIDER_FAILURE_RATE=30
NOTIFICATION_MAX_RETRIES=3
NOTIFICATION_BACKOFF_SECONDS=2
NOTIFICATION_IDEMPOTENCY_TTL_HOURS=24
NOTIFICATION_LOCK_TTL_SECONDS=120
```
