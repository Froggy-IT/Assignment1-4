# Architecture Diagram

```mermaid
sequenceDiagram
    participant C as Client
    participant O as Order Service
    participant R as Redis
    participant P as Payment Service
    participant Q as RabbitMQ
    participant N as Notification Worker
    participant E as Email Provider

    C->>O: POST /orders
    O->>P: ProcessPayment gRPC
    P->>Q: Publish payment.completed
    P-->>O: Payment status
    O->>O: Update order status
    O->>R: DEL order:{id}
    O-->>C: Response

    C->>O: GET /orders/{id}
    O->>R: GET order:{id}
    alt cache hit
        R-->>O: Cached order
    else cache miss
        O->>O: Load order repository
        O->>R: SET order:{id} TTL
    end
    O-->>C: Order details

    Q->>N: payment.completed
    N->>R: Check notification:payment:{payment_id}
    alt already SENT
        N-->>Q: ACK duplicate
    else not sent
        N->>R: SETNX PROCESSING
        N->>E: Send notification
        alt provider succeeds
            N->>R: SET SENT
            N-->>Q: ACK
        else provider fails
            N->>N: Retry with 2s, 4s, 8s backoff
            N-->>Q: NACK requeue if all retries fail
        end
    end
```
