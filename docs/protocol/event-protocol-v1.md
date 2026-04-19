# RelayHub — Event Protocol Specification v1.0

## Overview

RelayHub uses a JSON-based event protocol over WebSocket text frames. Every message is a JSON object with a required `type` field that determines how the message is routed and processed.

## Connection Lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server

    C->>S: HTTP GET /ws?token=<jwt>
    S->>S: Validate auth
    S->>C: WebSocket Upgrade (101)
    S->>C: {"type": "system.welcome", "connectionId": "...", "serverTime": ...}

    loop Heartbeat
        S->>C: WebSocket Ping
        C->>S: WebSocket Pong
    end

    C->>S: {"type": "hub.join", "hub": "chat"}
    S->>C: {"type": "ack", "id": "...", "status": "ok"}

    C->>S: {"type": "group.join", "hub": "chat", "group": "room-1"}
    S->>C: {"type": "ack", "id": "...", "status": "ok"}

    Note over C,S: Normal messaging...

    C->>S: WebSocket Close Frame
    S->>S: Cleanup connection, remove from groups
```

## Event Types

### Client → Server Events

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `hub.join` | Join a hub | `hub` |
| `hub.leave` | Leave a hub | `hub` |
| `group.join` | Join a group within a hub | `hub`, `group` |
| `group.leave` | Leave a group | `hub`, `group` |
| `group.send` | Send message to a group | `hub`, `group`, `data` |
| `broadcast.send` | Broadcast to all clients in a hub | `hub`, `data` |
| `direct.send` | Send to a specific connection | `hub`, `to`, `data` |
| `ping` | Client-level ping (application layer) | — |

### Server → Client Events

| Type | Description | Fields |
|------|-------------|--------|
| `system.welcome` | Sent on connection establishment | `connectionId`, `serverTime` |
| `system.error` | Server-side error | `error`, `code` |
| `group.message` | Message from a group | `hub`, `group`, `from`, `data`, `ts` |
| `broadcast.message` | Broadcast message | `hub`, `from`, `data`, `ts` |
| `direct.message` | Direct message | `hub`, `from`, `data`, `ts` |
| `group.joined` | Notification: member joined group | `hub`, `group`, `connectionId` |
| `group.left` | Notification: member left group | `hub`, `group`, `connectionId` |
| `ack` | Acknowledgement response | `id`, `status`, `error` |
| `pong` | Response to client ping | — |

## Error Codes

| Code | Description |
|------|-------------|
| `AUTH_FAILED` | Authentication failed |
| `AUTH_EXPIRED` | Token expired |
| `HUB_NOT_FOUND` | Referenced hub doesn't exist |
| `GROUP_NOT_FOUND` | Referenced group doesn't exist |
| `CONNECTION_NOT_FOUND` | Target connection for direct message not found |
| `INVALID_FRAME` | Malformed JSON or missing required fields |
| `MESSAGE_TOO_LARGE` | Message exceeds size limit |
| `RATE_LIMITED` | Too many messages (future) |
| `INTERNAL_ERROR` | Server-side error |

## Message Constraints

| Constraint | Default | Configurable |
|------------|---------|--------------|
| Max message size | 64 KB | Yes |
| Max hub name length | 128 chars | No |
| Max group name length | 256 chars | No |
| Max groups per connection | 100 | Yes |
| Ping interval | 30s | Yes |
| Pong timeout | 10s | Yes |
| Message ID format | UUID v4 | No |

## Acknowledgement Pattern

When a client sends a message with `"ack": true`, the server responds with an `ack` event:

```json
// Client sends
{"id": "550e8400-e29b-41d4-a716-446655440000", "type": "group.send", "hub": "chat", "group": "room-1", "data": {"text": "hello"}, "ack": true}

// Server responds
{"id": "550e8400-e29b-41d4-a716-446655440000", "type": "ack", "status": "ok"}

// Or on error
{"id": "550e8400-e29b-41d4-a716-446655440000", "type": "ack", "status": "error", "error": "GROUP_NOT_FOUND"}
```

## Reserved Prefixes

- `system.*` — Reserved for server-generated system events
- `internal.*` — Reserved for backplane communication (never sent to clients)
