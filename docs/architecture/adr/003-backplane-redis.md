# ADR-003: Backplane — Redis Pub/Sub

## Status
Accepted

## Context
When running multiple server instances, a message sent to one instance must reach clients connected to other instances. This requires a distributed pub/sub mechanism.

## Decision
**Redis Pub/Sub** is the backplane for cross-instance message distribution.

## Rationale
- **Simplicity**: Redis Pub/Sub is trivial to set up — `SUBSCRIBE` and `PUBLISH`, no topics, partitions, or consumer groups.
- **Ubiquity**: Redis is available on every cloud, every Kubernetes cluster, every developer's laptop.
- **Performance**: Sub-millisecond publish latency for typical workloads.
- **No persistence needed**: Real-time messages are ephemeral — if no subscriber is listening, the message is lost. This is acceptable for live communication.
- **Low operational overhead**: Single Redis instance handles tens of thousands of pub/sub channels.

## Alternatives Considered
| Alternative | Pros | Cons |
|-------------|------|------|
| NATS | Purpose-built pub/sub, clustering | Additional dependency, less universally deployed |
| Redis Streams | Persistence, consumer groups | Over-engineered for ephemeral fanout |
| Kafka | Persistence, ordering | Massive operational overhead, wrong tool for ephemeral messaging |
| In-process only | Zero dependencies | No horizontal scaling |

## Channel Design
```
relayhub:{hub}:broadcast           → all clients in a hub
relayhub:{hub}:group:{groupName}   → all clients in a group
relayhub:{hub}:conn:{connectionId} → specific connection (direct message)
```

## Consequences
- Redis becomes the only external dependency
- Single-instance mode uses a local (in-memory) backplane — no Redis required for development
- Backplane interface allows swapping to NATS/Kafka in the future
- Redis must be configured with sufficient `client-output-buffer-limit` for pub/sub workloads
