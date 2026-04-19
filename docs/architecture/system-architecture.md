# RelayHub — System Architecture

## Architecture Overview

RelayHub follows a **layered, stateless-server architecture** where each server instance maintains only an in-memory connection registry. Cross-instance communication is handled entirely through a Redis pub/sub backplane.

```mermaid
graph TB
    subgraph Clients
        C1[Browser App]
        C2[Node.js Service]
        C3[Mobile App]
    end

    subgraph "Load Balancer"
        LB[Nginx / K8s Ingress<br/>WebSocket Upgrade Support]
    end

    subgraph "RelayHub Cluster"
        S1[RelayHub Instance 1]
        S2[RelayHub Instance 2]
        S3[RelayHub Instance N]
    end

    subgraph "Backplane"
        R[(Redis Pub/Sub)]
    end

    subgraph "Observability"
        P[Prometheus]
        G[Grafana]
    end

    C1 & C2 & C3 -->|WebSocket| LB
    LB -->|Route| S1 & S2 & S3
    S1 & S2 & S3 <-->|Pub/Sub| R
    S1 & S2 & S3 -->|/metrics| P
    P --> G
```

## Internal Server Architecture

```mermaid
graph LR
    subgraph "Transport Layer"
        WS[WebSocket Handler]
    end

    subgraph "Auth Layer"
        JWT[JWT Middleware]
        AK[API Key Middleware]
    end

    subgraph "Routing Layer"
        HUB[Hub Router]
        EV[Event Dispatcher]
    end

    subgraph "Session Layer"
        CR[Connection Registry]
        GR[Group Registry]
    end

    subgraph "Backplane Layer"
        BP[Backplane Interface]
        RBP[Redis Backplane]
        LBP[Local Backplane]
    end

    subgraph "Observability"
        MET[Metrics Collector]
        LOG[Structured Logger]
        HP[Health Probes]
    end

    WS --> JWT & AK
    JWT & AK --> HUB
    HUB --> EV
    EV --> CR & GR
    CR & GR --> BP
    BP --> RBP & LBP
    EV --> MET & LOG
```

## Layer Responsibilities

### 1. Transport Layer (`internal/transport/`)
- Accepts HTTP upgrade requests to WebSocket
- Manages per-connection read/write goroutines
- Handles ping/pong for connection health
- Enforces message size limits and read deadlines

**Justification**: Isolates WebSocket protocol details from business logic. Future SSE/long-polling transports plug in here.

### 2. Auth Layer (`internal/auth/`)
- Validates JWT tokens (HS256/RS256) from query param or first message
- Validates API keys from headers
- Extracts identity claims for downstream use
- Skippable via config for development

**Justification**: Auth is cross-cutting but must not leak into transport or routing. Middleware pattern keeps it composable.

### 3. Routing Layer (`internal/hub/`)
- Routes incoming events to registered handlers
- Supports named hubs (logical channels for different domains)
- Dispatches events by `type` field in the protocol frame

**Justification**: The core abstraction that makes RelayHub more than a raw WebSocket server. Hubs provide logical separation.

### 4. Session Layer (`internal/session/`)
- Connection Registry: Maps connection IDs to WebSocket connections
- Group Registry: Maps group names to sets of connection IDs
- Provides lookup for targeted sends and group broadcasts

**Justification**: The only in-memory state the server holds. Kept minimal and local to each instance.

### 5. Backplane Layer (`internal/backplane/`)
- Abstracts cross-instance message distribution
- Redis implementation uses pub/sub channels per hub
- Local implementation for single-instance development
- Implements the `Backplane` interface for testability

**Justification**: Enables horizontal scaling. Interface-based design allows swapping Redis for NATS, Kafka, etc.

### 6. Observability (`internal/observability/`)
- Prometheus metrics: connections, messages, errors, latency histograms
- Structured JSON logging via `slog`
- `/healthz` (liveness) and `/readyz` (readiness) endpoints

**Justification**: Non-negotiable for production Kubernetes deployments.

## Data Flow: Client Sends Message to Group

```mermaid
sequenceDiagram
    participant Client as Client A
    participant S1 as Server Instance 1
    participant Redis as Redis Pub/Sub
    participant S2 as Server Instance 2
    participant GroupB as Client B (same group)
    participant GroupC as Client C (same group)

    Client->>S1: WebSocket Frame: {type: "group.send", group: "room-42", data: {...}}
    S1->>S1: Auth check + route to hub handler
    S1->>S1: Lookup local connections in group "room-42"
    S1->>GroupB: Forward to local group members
    S1->>Redis: PUBLISH relayhub:hub:default:group:room-42 {payload}
    Redis->>S2: Deliver to subscribers
    S2->>S2: Lookup local connections in group "room-42"
    S2->>GroupC: Forward to local group members
```

## Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Language | Go | Single binary, excellent concurrency, low memory footprint |
| Transport | WebSocket (gorilla/websocket → nhooyr/websocket) | Industry standard, bidirectional, widely supported |
| Backplane | Redis Pub/Sub | Simple, fast, universally available, no Streams complexity needed |
| Protocol | JSON frames | Human-readable, debuggable, sufficient performance for target use cases |
| Auth | JWT + API Key | Covers both user-facing and service-to-service patterns |
| Session state | In-memory only | Stateless servers, no database dependency |
| Scaling model | Horizontal + Redis fanout | Each instance is independent, Redis handles cross-instance routing |
| Config | Environment variables + YAML | 12-factor app compatible, Kubernetes ConfigMap friendly |

## Scaling Considerations

### Sticky Sessions
Not strictly required. Any instance can receive any message and fan it out via Redis. However, for WebSocket connections:
- The initial HTTP upgrade and subsequent frames must go to the same instance
- Kubernetes `Ingress` with `nginx.ingress.kubernetes.io/affinity: "cookie"` handles this
- Alternatively, use IP hash in the load balancer

### Connection Limits
- Default: 10,000 connections per instance (configurable)
- File descriptor limits must be tuned in container deployments
- Horizontal scaling: add more replicas behind the load balancer

### Redis Considerations
- Redis Pub/Sub is fire-and-forget — no persistence
- For high-throughput: consider Redis Cluster or separate Redis instances per hub
- Message size limit: configurable, default 64KB
