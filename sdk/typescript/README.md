# @relayhub/client

TypeScript client SDK for [RelayHub](https://github.com/relayhub/relayhub) — a lightweight, self-hostable real-time communication framework.

## Installation

```bash
npm install @relayhub/client
```

## Quick Start

```typescript
import { RelayHubClient } from '@relayhub/client';

const client = new RelayHubClient('ws://localhost:8080/ws', {
  token: 'your-jwt-token', // optional
});

// Connection events
client.on('connected', ({ connectionId }) => {
  console.log('Connected with ID:', connectionId);
});

client.on('disconnected', () => {
  console.log('Disconnected');
});

client.on('reconnecting', ({ data }) => {
  console.log(`Reconnecting (attempt ${data.attempt})...`);
});

// Join a group and listen for messages
client.on('connected', async () => {
  await client.joinGroup('chat', 'general');
});

client.on('group.message', (frame) => {
  console.log(`[${frame.from}]: ${frame.data.text}`);
});

// Connect
client.connect();

// Send a message
client.sendToGroup('chat', 'general', { text: 'Hello, world!' });

// Send with acknowledgement
const ack = await client.sendToGroup('chat', 'general', { text: 'Important!' }, true);
console.log('Server acknowledged:', ack.status);

// Direct message
client.sendDirect('chat', 'target-connection-id', { text: 'Private message' });

// Broadcast to all
client.broadcast('chat', { type: 'notification', text: 'System update' });

// Disconnect
client.disconnect();
```

## API Reference

### `new RelayHubClient(url, options?)`

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `token` | `string` | `''` | JWT token for authentication |
| `apiKey` | `string` | `''` | API key for authentication |
| `autoReconnect` | `boolean` | `true` | Auto-reconnect on disconnect |
| `maxReconnectAttempts` | `number` | `Infinity` | Max reconnection attempts |
| `reconnectBaseDelay` | `number` | `1000` | Base delay (ms) for backoff |
| `reconnectMaxDelay` | `number` | `30000` | Max delay (ms) for backoff |
| `ackTimeout` | `number` | `5000` | Timeout (ms) for ack responses |

### Methods

- `connect()` — Connect to the server
- `disconnect()` — Disconnect from the server
- `getState()` — Get connection state
- `getConnectionId()` — Get server-assigned connection ID
- `joinHub(hub)` — Join a hub
- `leaveHub(hub)` — Leave a hub
- `joinGroup(hub, group)` — Join a group
- `leaveGroup(hub, group)` — Leave a group
- `sendToGroup(hub, group, data, ack?)` — Send to group
- `broadcast(hub, data, ack?)` — Broadcast to hub
- `sendDirect(hub, to, data, ack?)` — Direct message
- `on(event, handler)` — Listen for events (returns unsubscribe fn)
- `off(event, handler)` — Remove event listener
- `removeAllListeners(event?)` — Remove all listeners

### Events

| Event | Description |
|-------|-------------|
| `connected` | Connected to server |
| `disconnected` | Disconnected from server |
| `reconnecting` | Attempting reconnection |
| `reconnect_failed` | All reconnection attempts exhausted |
| `error` | Connection error |
| `group.message` | Message received from a group |
| `broadcast.message` | Broadcast message received |
| `direct.message` | Direct message received |
| `group.joined` | Member joined a group |
| `group.left` | Member left a group |
| `*` | Wildcard — receives all events |

## License

MIT
