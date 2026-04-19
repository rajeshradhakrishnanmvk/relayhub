# ADR-001: Server Language — Go

## Status
Accepted

## Context
We need a server runtime for a WebSocket-heavy, horizontally-scalable real-time messaging server. Candidates: Go, Node.js (TypeScript), Rust.

## Decision
**Go** is the server language.

## Rationale
- **Concurrency model**: Goroutines handle thousands of concurrent WebSocket connections with minimal memory (~4KB per goroutine vs ~1MB per OS thread).
- **Single binary**: `go build` produces one static binary. Docker image is ~15MB with `scratch` or `distroless` base.
- **Ecosystem**: Mature WebSocket libraries (`nhooyr.io/websocket`), excellent Redis clients (`github.com/redis/go-redis`), first-class `net/http` with middleware support.
- **Operational simplicity**: No runtime to install, no `node_modules`, no JVM. Ideal for minimal container images.
- **Performance**: Competitive with Node.js for I/O-bound workloads; significantly better for CPU-bound operations (JSON parsing at scale).

## Alternatives Considered
| Alternative | Pros | Cons |
|-------------|------|------|
| Node.js (TS) | Familiar to frontend devs, single language for server+client | Single-threaded event loop, larger runtime, heavier images |
| Rust | Maximum performance, memory safety | Steeper learning curve, slower development velocity, smaller contributor pool |

## Consequences
- Client SDK remains TypeScript (separate concern)
- Contributors need Go experience (widely available)
- Build toolchain is simple: `go build`, `go test`, `go vet`
