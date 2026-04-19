# RelayHub — Redis Backplane Design

## Overview

The Redis backplane enables horizontal scaling by distributing messages across RelayHub server instances using Redis Pub/Sub.

## Channel Naming Convention

```
relayhub:{hub}:broadcast                  → Hub-wide broadcast
relayhub:{hub}:group:{groupName}          → Group-targeted messages
relayhub:{hub}:conn:{connectionId}        → Direct messages to a specific connection
relayhub:system:presence                  → Presence updates (future)
```

## Message Envelope (Redis)

Messages published to Redis are wrapped in an internal envelope:

```json
{
  "origin": "instance-uuid-abc",
  "frame": {
    "id": "msg-uuid-123",
    "type": "group.message",
    "hub": "chat",
    "group": "room-42",
    "from": "conn-xyz",
    "data": {"text": "Hello!"},
    "ts": 1700000000000
  }
}
```

The `origin` field identifies the publishing instance. When a server receives a message from Redis, it checks if `origin` matches its own instance ID — if so, it skips delivery (the message was already delivered locally).

## Subscription Strategy

Each server instance subscribes to:
1. `relayhub:*:broadcast` — pattern subscription for all hub broadcasts
2. `relayhub:{hub}:group:{groupName}` — subscribe when first local client joins a group
3. `relayhub:*:conn:{localConnectionId}` — pattern subscription for direct messages to local connections

### Subscription Lifecycle
```mermaid
sequenceDiagram
    participant Client as Client
    participant Server as Server Instance
    participant Redis as Redis

    Client->>Server: group.join "room-42"
    Server->>Server: Add client to local group registry
    alt First local member of "room-42"
        Server->>Redis: SUBSCRIBE relayhub:chat:group:room-42
    end

    Note over Server: ...time passes...

    Client->>Server: group.leave "room-42"
    Server->>Server: Remove client from local group registry
    alt Last local member of "room-42"
        Server->>Redis: UNSUBSCRIBE relayhub:chat:group:room-42
    end
```

## Performance Considerations

### Redis Configuration
```conf
# Increase pub/sub output buffer for high-throughput
client-output-buffer-limit pubsub 256mb 64mb 60
```

### Instance ID
Each server instance generates a UUID at startup, used as the `origin` field to prevent re-delivery of self-published messages.

### Connection Pooling
- One dedicated Redis connection for all SUBSCRIBE operations (Redis requirement: subscribed connections can't do other commands)
- One connection pool for PUBLISH operations
- Separate connection for health checks

## Failure Modes

| Scenario | Behavior |
|----------|----------|
| Redis temporarily unavailable | Messages delivered locally only, cross-instance delivery paused, reconnect with backoff |
| Redis connection lost | Re-subscribe to all active channels on reconnect |
| High message volume | Redis handles ~500K msg/sec on commodity hardware; scale Redis if needed |
| Large messages | Configurable max size; oversized messages rejected before publish |

## Backplane Interface

```go
type Backplane interface {
    // Publish sends a message to the backplane for cross-instance delivery
    Publish(ctx context.Context, channel string, msg *Frame) error

    // Subscribe registers a handler for messages on a channel
    Subscribe(ctx context.Context, channel string, handler func(*Frame)) error

    // Unsubscribe removes a subscription
    Unsubscribe(ctx context.Context, channel string) error

    // Close gracefully shuts down the backplane connection
    Close() error
}
```
