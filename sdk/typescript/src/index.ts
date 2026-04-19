/**
 * RelayHub TypeScript Client SDK
 *
 * A lightweight WebSocket client for connecting to RelayHub servers
 * with automatic reconnection, event handling, and acknowledgement support.
 *
 * @example
 * ```typescript
 * import { RelayHubClient } from '@relayhub/client';
 *
 * const client = new RelayHubClient('ws://localhost:8080/ws');
 *
 * client.on('connected', ({ connectionId }) => {
 *   console.log('Connected:', connectionId);
 *   client.joinGroup('chat', 'room-1');
 * });
 *
 * client.on('group.message', (frame) => {
 *   console.log('Message:', frame.data);
 * });
 *
 * client.connect();
 * ```
 */

export { RelayHubClient } from './client';
export type {
  RelayHubOptions,
  Frame,
  ConnectionState,
  EventHandler,
  AckResponse,
} from './types';
