/**
 * Configuration options for the RelayHub client.
 */
export interface RelayHubOptions {
  /** JWT token for authentication */
  token?: string;

  /** API key for authentication */
  apiKey?: string;

  /** Enable automatic reconnection (default: true) */
  autoReconnect?: boolean;

  /** Maximum number of reconnection attempts (default: Infinity) */
  maxReconnectAttempts?: number;

  /** Base delay in ms for reconnection backoff (default: 1000) */
  reconnectBaseDelay?: number;

  /** Maximum delay in ms for reconnection backoff (default: 30000) */
  reconnectMaxDelay?: number;

  /** Timeout in ms for acknowledgement responses (default: 5000) */
  ackTimeout?: number;

  /** Protocols to request during WebSocket handshake */
  protocols?: string[];
}

/**
 * Protocol frame — the universal message envelope.
 */
export interface Frame {
  id?: string;
  type: string;
  hub?: string;
  group?: string;
  to?: string;
  from?: string;
  connectionId?: string;
  data?: unknown;
  ack?: boolean;
  ts?: number;
  status?: string;
  error?: string;
  code?: string;
  serverTime?: number;
}

/**
 * Connection state of the client.
 */
export type ConnectionState =
  | 'disconnected'
  | 'connecting'
  | 'connected'
  | 'reconnecting';

/**
 * Event handler function type.
 */
export type EventHandler = (frame: Frame) => void;

/**
 * Response from an acknowledged message.
 */
export interface AckResponse {
  status: 'ok' | 'error';
  error?: string;
}
