<h1 align="center">⚡ RelayHub</h1>

<p align="center">
  <strong>Lightweight, self-hostable, Kubernetes-native real-time messaging</strong>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#client-sdk">Client SDK</a> •
  <a href="#deployment">Deployment</a> •
  <a href="#documentation">Docs</a> •
  <a href="#contributing">Contributing</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License">
  <img src="https://img.shields.io/badge/go-1.22+-00ADD8.svg" alt="Go Version">
  <img src="https://img.shields.io/badge/status-alpha-orange.svg" alt="Status">
</p>

---

## What is RelayHub?

RelayHub is a **WebSocket-first real-time communication framework** for enterprise teams. Think of it as a simpler, lighter alternative to SignalR or Socket.IO that's designed from the ground up for Kubernetes deployments.

**Zero external dependencies beyond Redis.** One binary. One config file. Production-ready.

## Features

- 🔌 **WebSocket server** with hub/channel routing
- 👥 **Groups** — join, leave, broadcast to group
- 📡 **Broadcast** — send to all connected clients
- 💬 **Direct messaging** — send to a specific connection
- ✅ **Acknowledgements** — request/response pattern
- 🔐 **Authentication** — JWT and API key middleware
- 📊 **Observability** — Prometheus metrics, structured logs, health probes
- 🔄 **Horizontal scaling** — Redis Pub/Sub backplane
- 🐳 **Docker** — Multi-stage build, ~15MB image
- ☸️ **Kubernetes** — Helm chart with Ingress, HPA, and health probes
- 🔌 **TypeScript SDK** — Auto-reconnect, event handling, acknowledgements

## Quick Start

### Option 1: Docker Compose (recommended)

```bash
git clone https://github.com/relayhub/relayhub.git
cd relayhub
docker compose up
```

Server is now running at `ws://localhost:8080/ws`. Open `examples/chat-app/index.html` in your browser.

### Option 2: Go binary

```bash
# Build
go build -o relayhub ./cmd/relayhub

# Run (single-instance mode, no Redis needed)
./relayhub --config config.yaml
```

### Option 3: Kubernetes

```bash
helm install relayhub deploy/helm/relayhub \
  --set config.backplane.type=redis \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=relayhub.example.com
```

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Client A  │     │   Client B  │     │   Client C  │
└──────┬──────┘     └──────┬──────┘     └──────┬──────┘
       │ WebSocket         │ WebSocket         │ WebSocket
       ▼                   ▼                   ▼
┌──────────────┐    ┌──────────────┐
│  RelayHub #1 │◄──►│  RelayHub #2 │    ← Stateless instances
└──────┬───────┘    └──────┬───────┘
       │                   │
       └─────────┬─────────┘
                 │ Pub/Sub
           ┌─────▼─────┐
           │   Redis    │               ← Only external dependency
           └───────────┘
```

**Layers:**
- **Transport** — WebSocket upgrade, read/write pumps
- **Auth** — JWT / API key middleware
- **Hub** — Event routing, group management, broadcast
- **Session** — Connection registry, group registry
- **Backplane** — Redis Pub/Sub for multi-instance fanout
- **Observability** — Prometheus, structured logging, health probes

See [Architecture Docs](docs/architecture/) for detailed design.

## Client SDK

### TypeScript

```typescript
import { RelayHubClient } from '@relayhub/client';

const client = new RelayHubClient('ws://localhost:8080/ws', {
  token: 'your-jwt-token',
  autoReconnect: true,
});

client.on('connected', async ({ connectionId }) => {
  console.log('Connected:', connectionId);
  await client.joinGroup('chat', 'general');
});

client.on('group.message', (frame) => {
  console.log(`[${frame.from}]:`, frame.data);
});

client.connect();

// Send messages
client.sendToGroup('chat', 'general', { text: 'Hello!' });
client.broadcast('notifications', { alert: 'System update' });
client.sendDirect('chat', 'target-id', { text: 'Private message' });
```

See [SDK README](sdk/typescript/README.md) for full API reference.

## Protocol

RelayHub uses a simple JSON-based protocol:

```json
// Client → Server: Send to group
{"type": "group.send", "hub": "chat", "group": "room-1", "data": {"text": "Hello!"}, "ack": true}

// Server → Client: Group message
{"type": "group.message", "hub": "chat", "group": "room-1", "from": "conn-abc", "data": {"text": "Hello!"}, "ts": 1700000000000}

// Server → Client: Acknowledgement
{"type": "ack", "id": "msg-uuid", "status": "ok"}
```

See [Protocol Spec](docs/protocol/event-protocol-v1.md) for the full specification.

## Configuration

```yaml
server:
  port: 8080
  maxMessageSize: 65536
  maxConnectionsPerInstance: 10000

auth:
  enabled: true
  method: "jwt"
  jwt:
    secret: "${RELAYHUB_JWT_SECRET}"

backplane:
  type: "redis"
  redis:
    addr: "redis:6379"

log:
  level: "info"
  format: "json"
```

All settings can be overridden with environment variables: `RELAYHUB_PORT`, `RELAYHUB_LOG_LEVEL`, etc.

## Deployment

| Method | Command |
|--------|---------|
| Docker Compose | `docker compose up` |
| Kubernetes | `helm install relayhub deploy/helm/relayhub` |
| Binary | `./relayhub --config config.yaml` |

See [Kubernetes Deployment Guide](docs/architecture/kubernetes-deployment.md) for production setup.

## Documentation

| Document | Description |
|----------|-------------|
| [Product Brief](docs/architecture/product-brief.md) | Project vision and scope |
| [System Architecture](docs/architecture/system-architecture.md) | Architecture overview with diagrams |
| [Event Protocol](docs/protocol/event-protocol-v1.md) | Wire protocol specification |
| [Redis Backplane](docs/architecture/redis-backplane-design.md) | Backplane design and channel naming |
| [K8s Deployment](docs/architecture/kubernetes-deployment.md) | Kubernetes deployment guide |
| [Observability](docs/architecture/observability-plan.md) | Metrics, logging, health probes |
| [Benchmark Plan](docs/architecture/benchmark-plan.md) | Performance testing plan |
| [Security Checklist](docs/SECURITY_CHECKLIST.md) | Security review checklist |
| [Roadmap](docs/ROADMAP.md) | Feature roadmap for v1, v1.1, v2 |
| **ADRs** | |
| [001 — Language](docs/architecture/adr/001-language-choice.md) | Why Go |
| [002 — Transport](docs/architecture/adr/002-transport-websocket.md) | Why WebSocket-first |
| [003 — Backplane](docs/architecture/adr/003-backplane-redis.md) | Why Redis Pub/Sub |
| [004 — Protocol](docs/architecture/adr/004-protocol-json.md) | Why JSON frames |
| [005 — Auth](docs/architecture/adr/005-auth-strategy.md) | Why JWT + API Key |

## Project Structure

```
relayhub/
├── cmd/relayhub/          # Server entry point
│   └── main.go
├── internal/              # Server implementation (not importable)
│   ├── auth/              # JWT & API key authentication
│   ├── backplane/         # Backplane interface + Redis/local implementations
│   ├── config/            # Configuration loading (YAML + env vars)
│   ├── hub/               # Hub routing and event dispatch
│   ├── observability/     # Metrics, logging, health probes
│   ├── protocol/          # Wire protocol frame definitions
│   ├── session/           # Connection & group registries
│   └── transport/         # WebSocket handler
├── sdk/typescript/        # TypeScript client SDK
├── deploy/
│   ├── helm/relayhub/     # Helm chart
│   └── prometheus/        # Prometheus config
├── examples/chat-app/     # Example: chat + notifications + presence
├── tools/loadtest/        # Load testing tool
├── docs/                  # Architecture, protocol, ADRs
├── .github/workflows/     # CI/CD pipelines
├── config.yaml            # Default server configuration
├── docker-compose.yml     # Local development setup
├── Dockerfile             # Multi-stage Docker build
├── Makefile               # Development task runner
└── go.mod                 # Go module definition
```

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License — see [LICENSE](LICENSE).
