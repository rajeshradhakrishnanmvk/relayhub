# RelayHub — Roadmap

## v1.0 — MVP (Production-Credible Foundation)

**Target**: 8-10 weeks

### Core Server
- [x] WebSocket server with connection lifecycle management
- [x] JSON-based event protocol
- [x] Hub/channel routing
- [x] Group join/leave/broadcast
- [x] Direct messaging to specific connections
- [x] Hub-wide broadcast
- [x] Acknowledgement (request/response) pattern
- [x] Connection lifecycle hooks
- [x] Configurable message size limits

### Authentication
- [x] JWT middleware (HS256, RS256)
- [x] API key middleware
- [x] Auth bypass for development mode
- [x] Identity context on connections

### Backplane
- [x] Backplane interface
- [x] Redis Pub/Sub implementation
- [x] Local (in-memory) implementation for single-instance mode
- [x] Origin-based deduplication

### Client SDK (TypeScript)
- [x] WebSocket connection management
- [x] Auto-reconnect with exponential backoff
- [x] Event emitter pattern
- [x] Hub join/leave
- [x] Group join/leave
- [x] Send/receive messages
- [x] Acknowledgement support
- [x] TypeScript types and documentation

### Infrastructure
- [x] Docker image (multi-stage build, distroless)
- [x] Docker Compose (server + Redis)
- [x] Helm chart (Deployment, Service, Ingress, ConfigMap, Secret)
- [x] GitHub Actions CI (lint, test, build, Docker push)

### Observability
- [x] Prometheus metrics endpoint
- [x] Structured JSON logging
- [x] Health probes (/healthz, /readyz)

### Documentation
- [x] README with quickstart
- [x] Architecture overview
- [x] Protocol specification
- [x] API reference
- [x] Deployment guide
- [x] Example app (chat + notifications + presence)

---

## v1.1 — Hardening & Developer Experience (4-6 weeks after v1.0)

### Enhancements
- [ ] Connection metadata and custom properties
- [ ] Message validation middleware
- [ ] Per-hub authentication rules
- [ ] Connection count limits per identity
- [ ] Wildcard group subscriptions
- [ ] Binary message support (MessagePack option)

### Observability
- [ ] Grafana dashboard templates (JSON export)
- [ ] OpenTelemetry tracing integration
- [ ] Audit logging for security events

### Developer Experience
- [ ] CLI tool for testing (`relayhub-cli`)
- [ ] Connection inspector / debug UI
- [ ] Hot-reload configuration
- [ ] Additional client SDKs: Python, Go

### Security
- [ ] TLS termination guide
- [ ] Rate limiting middleware
- [ ] IP allowlist/blocklist
- [ ] CORS configuration

### Testing
- [ ] Comprehensive benchmark suite
- [ ] Chaos testing (backplane failure, pod eviction)
- [ ] Load testing harness with k6

---

## v2.0 — Enterprise & Advanced Features (6-12 months)

### Transport
- [ ] Server-Sent Events (SSE) transport
- [ ] HTTP long-polling fallback
- [ ] Transport auto-negotiation

### Scalability
- [ ] Redis Cluster support
- [ ] NATS backplane option
- [ ] Kafka backplane option
- [ ] Sharded connection registry

### Enterprise Features
- [ ] Multi-tenancy (namespace isolation)
- [ ] Admin REST API
- [ ] Admin web dashboard
- [ ] Message replay / durable subscriptions (opted-in)
- [ ] Webhooks for connection events
- [ ] Plugin system for custom middleware

### Ecosystem
- [ ] Client SDKs: Java, C#/.NET, Swift, Kotlin
- [ ] Framework integrations: Next.js, NestJS, Spring Boot
- [ ] Terraform provider for infrastructure
- [ ] Operator for Kubernetes (CRD-based management)
