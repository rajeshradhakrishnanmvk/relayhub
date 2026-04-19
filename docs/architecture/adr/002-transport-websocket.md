# ADR-002: Transport — WebSocket First

## Status
Accepted

## Context
Real-time communication requires a persistent bidirectional channel. Options: WebSocket, Server-Sent Events (SSE), HTTP long-polling, gRPC streaming, WebTransport.

## Decision
**WebSocket is the only transport in v1.** The transport layer is interface-based to allow future SSE/long-polling additions.

## Rationale
- **Bidirectional**: Client and server can send messages independently — required for real-time messaging.
- **Universal support**: Every modern browser, every backend language, every proxy/load balancer supports WebSocket.
- **Simple**: HTTP upgrade handshake, then framed messages. No complex streaming protocol.
- **Debuggable**: Browser DevTools show WebSocket frames natively.

## Consequences
- Environments that block WebSocket (some corporate proxies) won't work in v1
- Transport interface (`Transport`) is defined to allow future additions without refactoring
- Client SDK implements WebSocket with reconnection logic
