# RelayHub Example: Chat + Notifications + Presence

A self-contained example demonstrating RelayHub's core features:
- **Chat**: Send and receive messages in rooms/groups
- **Presence**: See who's online in real-time
- **Notifications**: Receive system notifications for join/leave events

## Run Locally

### 1. Start the server
```bash
# From the project root
docker compose up
```

### 2. Open the example
Open `index.html` directly in your browser (no build step needed).

### 3. Connect
1. Enter your name
2. Ensure the server URL is `ws://localhost:8080/ws`
3. Choose a room name (default: `general`)
4. Click **Connect**

### 4. Try it out
- Open multiple browser tabs to simulate multiple users
- Send messages — they appear in real-time across all tabs
- Watch the presence sidebar update as users join/leave
- Check the notifications panel for system events

## How It Works

This example uses raw WebSocket connections to communicate with RelayHub. In a real application, you would use the `@relayhub/client` SDK:

```typescript
import { RelayHubClient } from '@relayhub/client';

const client = new RelayHubClient('ws://localhost:8080/ws');

client.on('connected', () => {
  client.joinGroup('chat', 'general');
});

client.on('group.message', (frame) => {
  console.log(frame.data);
});

client.connect();
```
