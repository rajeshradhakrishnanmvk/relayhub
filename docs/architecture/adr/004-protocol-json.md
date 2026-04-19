# ADR-004: Wire Protocol — JSON Frames

## Status
Accepted

## Context
We need a message framing protocol over WebSocket. Options: JSON, MessagePack, Protocol Buffers, custom binary.

## Decision
**JSON text frames** with a fixed envelope structure.

## Rationale
- **Human-readable**: Developers can inspect messages in browser DevTools without tooling.
- **Universal**: Every language has JSON support. Client SDKs in any language are trivial to write.
- **Good enough performance**: For the target throughput (thousands of msgs/sec, not millions), JSON parsing is not a bottleneck.
- **Schema-flexible**: Payload (`data`) is arbitrary JSON — no proto compilation step.

## Frame Format

### Client → Server
```json
{
  "id": "msg-uuid-123",
  "type": "group.send",
  "hub": "chat",
  "group": "room-42",
  "to": null,
  "data": { "text": "Hello, world!" },
  "ack": true
}
```

### Server → Client
```json
{
  "id": "msg-uuid-123",
  "type": "group.message",
  "hub": "chat",
  "group": "room-42",
  "from": "conn-abc-789",
  "data": { "text": "Hello, world!" },
  "ts": 1700000000000
}
```

### Acknowledgement
```json
{
  "id": "msg-uuid-123",
  "type": "ack",
  "status": "ok",
  "error": null
}
```

### System Events
```json
{
  "type": "system.welcome",
  "connectionId": "conn-abc-789",
  "serverTime": 1700000000000
}
```

## Field Descriptions
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | For ack | Unique message ID, used for request/response correlation |
| `type` | string | Yes | Event type (see protocol spec for full list) |
| `hub` | string | No | Target hub name (default: "default") |
| `group` | string | No | Target group name |
| `to` | string | No | Target connection ID for direct messages |
| `from` | string | No | Sender connection ID (server-injected, never trust from client) |
| `data` | any | No | Application payload |
| `ack` | bool | No | Request acknowledgement from server |
| `ts` | number | No | Server timestamp (milliseconds since epoch) |
| `status` | string | No | Ack status: "ok" or "error" |
| `error` | string | No | Error description |

## Consequences
- Slightly larger wire size than binary protocols (~2x)
- No schema enforcement at the protocol level (validated in application layer)
- Future: optional MessagePack support as a negotiated encoding
