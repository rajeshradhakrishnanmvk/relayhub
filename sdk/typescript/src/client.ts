import type {
  RelayHubOptions,
  Frame,
  ConnectionState,
  EventHandler,
  AckResponse,
} from './types';

/**
 * RelayHubClient provides a high-level API for connecting to a RelayHub server
 * over WebSocket with automatic reconnection and event handling.
 */
export class RelayHubClient {
  private url: string;
  private options: Required<RelayHubOptions>;
  private ws: WebSocket | null = null;
  private state: ConnectionState = 'disconnected';
  private connectionId: string | null = null;
  private reconnectAttempts = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  /** Event handlers by event type */
  private handlers = new Map<string, Set<EventHandler>>();

  /** Pending acknowledgement callbacks */
  private pendingAcks = new Map<
    string,
    { resolve: (v: AckResponse) => void; reject: (e: Error) => void; timer: ReturnType<typeof setTimeout> }
  >();

  constructor(url: string, options: RelayHubOptions = {}) {
    this.url = url;
    this.options = {
      token: options.token ?? '',
      apiKey: options.apiKey ?? '',
      autoReconnect: options.autoReconnect ?? true,
      maxReconnectAttempts: options.maxReconnectAttempts ?? Infinity,
      reconnectBaseDelay: options.reconnectBaseDelay ?? 1000,
      reconnectMaxDelay: options.reconnectMaxDelay ?? 30000,
      ackTimeout: options.ackTimeout ?? 5000,
      protocols: options.protocols ?? [],
    };
  }

  // ─── Connection Management ──────────────────────────────────

  /** Connect to the RelayHub server. */
  connect(): void {
    if (this.state === 'connected' || this.state === 'connecting') {
      return;
    }

    this.setState('connecting');

    const connectUrl = this.buildUrl();

    try {
      this.ws = new WebSocket(connectUrl, this.options.protocols);
    } catch (err) {
      this.emit('error', { type: 'error', error: String(err) } as Frame);
      this.scheduleReconnect();
      return;
    }

    this.ws.onopen = () => {
      this.reconnectAttempts = 0;
    };

    this.ws.onmessage = (event) => {
      this.handleMessage(event.data as string);
    };

    this.ws.onclose = (event) => {
      const wasConnected = this.state === 'connected';
      this.setState('disconnected');
      this.connectionId = null;

      this.emit('disconnected', {
        type: 'disconnected',
        code: String(event.code),
        error: event.reason,
      } as Frame);

      if (wasConnected && this.options.autoReconnect) {
        this.scheduleReconnect();
      }
    };

    this.ws.onerror = () => {
      this.emit('error', { type: 'error', error: 'WebSocket error' } as Frame);
    };
  }

  /** Disconnect from the server. */
  disconnect(): void {
    this.options.autoReconnect = false;
    this.clearReconnectTimer();

    if (this.ws) {
      this.ws.close(1000, 'client disconnect');
      this.ws = null;
    }

    this.setState('disconnected');
    this.connectionId = null;

    // Reject all pending acks
    for (const [id, pending] of this.pendingAcks) {
      clearTimeout(pending.timer);
      pending.reject(new Error('disconnected'));
      this.pendingAcks.delete(id);
    }
  }

  /** Get the current connection state. */
  getState(): ConnectionState {
    return this.state;
  }

  /** Get the connection ID assigned by the server. */
  getConnectionId(): string | null {
    return this.connectionId;
  }

  // ─── Hub Operations ─────────────────────────────────────────

  /** Join a hub. */
  joinHub(hub: string): Promise<AckResponse> {
    return this.sendWithAck({ type: 'hub.join', hub, ack: true });
  }

  /** Leave a hub. */
  leaveHub(hub: string): Promise<AckResponse> {
    return this.sendWithAck({ type: 'hub.leave', hub, ack: true });
  }

  // ─── Group Operations ───────────────────────────────────────

  /** Join a group within a hub. */
  joinGroup(hub: string, group: string): Promise<AckResponse> {
    return this.sendWithAck({ type: 'group.join', hub, group, ack: true });
  }

  /** Leave a group. */
  leaveGroup(hub: string, group: string): Promise<AckResponse> {
    return this.sendWithAck({ type: 'group.leave', hub, group, ack: true });
  }

  /** Send a message to a group. */
  sendToGroup(hub: string, group: string, data: unknown, requestAck = false): Promise<AckResponse> | void {
    const frame: Frame = { type: 'group.send', hub, group, data };
    if (requestAck) {
      frame.ack = true;
      return this.sendWithAck(frame);
    }
    this.sendFrame(frame);
  }

  // ─── Broadcast ──────────────────────────────────────────────

  /** Broadcast a message to all clients in a hub. */
  broadcast(hub: string, data: unknown, requestAck = false): Promise<AckResponse> | void {
    const frame: Frame = { type: 'broadcast.send', hub, data };
    if (requestAck) {
      frame.ack = true;
      return this.sendWithAck(frame);
    }
    this.sendFrame(frame);
  }

  // ─── Direct Messaging ──────────────────────────────────────

  /** Send a direct message to a specific connection. */
  sendDirect(hub: string, to: string, data: unknown, requestAck = false): Promise<AckResponse> | void {
    const frame: Frame = { type: 'direct.send', hub, to, data };
    if (requestAck) {
      frame.ack = true;
      return this.sendWithAck(frame);
    }
    this.sendFrame(frame);
  }

  // ─── Event Handling ─────────────────────────────────────────

  /** Register an event handler. */
  on(eventType: string, handler: EventHandler): () => void {
    if (!this.handlers.has(eventType)) {
      this.handlers.set(eventType, new Set());
    }
    this.handlers.get(eventType)!.add(handler);

    // Return unsubscribe function
    return () => {
      this.handlers.get(eventType)?.delete(handler);
    };
  }

  /** Remove an event handler. */
  off(eventType: string, handler: EventHandler): void {
    this.handlers.get(eventType)?.delete(handler);
  }

  /** Remove all handlers for an event type, or all handlers if no type specified. */
  removeAllListeners(eventType?: string): void {
    if (eventType) {
      this.handlers.delete(eventType);
    } else {
      this.handlers.clear();
    }
  }

  // ─── Internal ───────────────────────────────────────────────

  private buildUrl(): string {
    const url = new URL(this.url);
    if (this.options.token) {
      url.searchParams.set('token', this.options.token);
    }
    if (this.options.apiKey) {
      url.searchParams.set('apikey', this.options.apiKey);
    }
    return url.toString();
  }

  private handleMessage(raw: string): void {
    let frame: Frame;
    try {
      frame = JSON.parse(raw);
    } catch {
      console.warn('[RelayHub] Failed to parse message:', raw);
      return;
    }

    // Handle system.welcome
    if (frame.type === 'system.welcome') {
      this.connectionId = frame.connectionId ?? null;
      this.setState('connected');
      this.emit('connected', frame);
      return;
    }

    // Handle acknowledgements
    if (frame.type === 'ack' && frame.id) {
      const pending = this.pendingAcks.get(frame.id);
      if (pending) {
        clearTimeout(pending.timer);
        this.pendingAcks.delete(frame.id);
        pending.resolve({
          status: (frame.status as 'ok' | 'error') ?? 'ok',
          error: frame.error,
        });
      }
      return;
    }

    // Emit to registered handlers
    this.emit(frame.type, frame);
  }

  private emit(eventType: string, frame: Frame): void {
    const handlers = this.handlers.get(eventType);
    if (handlers) {
      for (const handler of handlers) {
        try {
          handler(frame);
        } catch (err) {
          console.error(`[RelayHub] Error in handler for "${eventType}":`, err);
        }
      }
    }

    // Also emit to wildcard handlers
    const wildcardHandlers = this.handlers.get('*');
    if (wildcardHandlers) {
      for (const handler of wildcardHandlers) {
        try {
          handler(frame);
        } catch (err) {
          console.error('[RelayHub] Error in wildcard handler:', err);
        }
      }
    }
  }

  private sendFrame(frame: Frame): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      console.warn('[RelayHub] Cannot send: not connected');
      return;
    }

    if (!frame.id) {
      frame.id = crypto.randomUUID();
    }

    this.ws.send(JSON.stringify(frame));
  }

  private sendWithAck(frame: Frame): Promise<AckResponse> {
    return new Promise((resolve, reject) => {
      if (!frame.id) {
        frame.id = crypto.randomUUID();
      }

      const timer = setTimeout(() => {
        this.pendingAcks.delete(frame.id!);
        reject(new Error(`Ack timeout for message ${frame.id}`));
      }, this.options.ackTimeout);

      this.pendingAcks.set(frame.id!, { resolve, reject, timer });
      this.sendFrame(frame);
    });
  }

  private setState(newState: ConnectionState): void {
    this.state = newState;
  }

  private scheduleReconnect(): void {
    if (this.reconnectAttempts >= this.options.maxReconnectAttempts) {
      this.emit('reconnect_failed', {
        type: 'reconnect_failed',
        error: 'Max reconnect attempts reached',
      } as Frame);
      return;
    }

    this.setState('reconnecting');
    this.reconnectAttempts++;

    // Exponential backoff with jitter
    const delay = Math.min(
      this.options.reconnectBaseDelay * Math.pow(2, this.reconnectAttempts - 1) +
        Math.random() * 1000,
      this.options.reconnectMaxDelay
    );

    this.emit('reconnecting', {
      type: 'reconnecting',
      data: { attempt: this.reconnectAttempts, delay },
    } as Frame);

    this.reconnectTimer = setTimeout(() => {
      this.connect();
    }, delay);
  }

  private clearReconnectTimer(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }
}
