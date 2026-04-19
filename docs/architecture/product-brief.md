# RelayHub — Product Brief

## One-Liner

A lightweight, self-hostable, Kubernetes-native real-time messaging framework for enterprise teams.

## Problem

Enterprise teams building internal dashboards, collaboration tools, device telemetry, and notification systems need real-time communication. Existing options are either:

- **Too heavy**: SignalR requires the full .NET ecosystem; Socket.IO carries legacy baggage and complex clustering.
- **Too managed**: Pusher, Ably, and Firebase are SaaS-only — unacceptable for data-sovereign enterprise environments.
- **Too raw**: Raw WebSocket servers lack routing, groups, auth middleware, and horizontal scaling out of the box.

## Solution

**RelayHub** is a WebSocket-first real-time messaging server written in Go, with a TypeScript client SDK, designed to be:

- **Deployed in 5 minutes** via Docker Compose or Helm chart
- **Horizontally scalable** via Redis pub/sub backplane
- **Enterprise-ready** with JWT/API-key auth, structured logging, Prometheus metrics, and health probes
- **Developer-friendly** with a hub/channel abstraction, groups, direct messaging, broadcast, and acknowledgement support

## Target Users

| Persona | Use Case |
|---------|----------|
| Platform engineers | Self-hosted real-time infra for internal apps |
| Full-stack developers | Adding live updates to dashboards and admin panels |
| DevOps teams | Deploying scalable WebSocket services on Kubernetes |
| IoT / telemetry teams | Fan-out device data to monitoring UIs |

## Key Differentiators

1. **Zero external dependencies beyond Redis** — no Kafka, no RabbitMQ, no database required
2. **Single binary server** — Go compiles to one binary, ~15MB Docker image
3. **First-class Kubernetes support** — Helm chart, readiness/liveness probes, graceful shutdown
4. **Simple protocol** — JSON-based event frames, no custom binary protocol to debug
5. **MIT licensed** — permissive, enterprise-friendly

## MVP Scope (v1.0)

- WebSocket server with hub/channel routing
- JWT and API-key authentication middleware
- Groups: join, leave, broadcast-to-group
- Direct messaging to specific connections
- Broadcast to all connected clients
- Request/response acknowledgement pattern
- Connection lifecycle hooks (connect, disconnect, error)
- Redis backplane for multi-instance fanout
- TypeScript client SDK with auto-reconnect
- Docker Compose for local development
- Helm chart for Kubernetes deployment
- Prometheus metrics endpoint
- Example app: chat + notifications + presence

## Non-Goals for v1

- SSE or long-polling transports
- Persistent message history / replay
- Built-in rate limiting (defer to API gateway)
- Multi-tenancy
- Admin UI

## Success Criteria

- A developer can go from `git clone` to a running multi-instance cluster in under 10 minutes
- The server handles 10,000 concurrent connections on a single instance with p99 latency < 50ms for message fanout
- The protocol is simple enough that a developer can write a client in any language by reading the spec

## License

MIT License
